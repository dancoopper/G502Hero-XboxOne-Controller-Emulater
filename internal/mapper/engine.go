package mapper

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"

	"g502-xbox/internal/evdev"
	"g502-xbox/internal/profile"
	"g502-xbox/internal/xbox"
)

// TelemetryUpdate is broadcast to UI subscribers whenever controller state or status changes.
type TelemetryUpdate struct {
	Type         string       `json:"type"` // "state", "event", "learned", "status"
	Running      bool         `json:"running"`
	Simulated    bool         `json:"simulated"`
	Grabbed      bool         `json:"grabbed"`
	ShiftActive  bool         `json:"shiftActive"`
	Learning     bool         `json:"learning"`
	ProfileID    string       `json:"profileId"`
	DeviceName   string       `json:"deviceName"`
	Devices      []string     `json:"devices"`
	ActiveInputs []string     `json:"activeInputs"`
	XboxState    xbox.State   `json:"xboxState"`
	Event        *EventLog    `json:"event,omitempty"`
	LearnedInput string       `json:"learnedInput,omitempty"`
	Message      string       `json:"message,omitempty"`
	Timestamp    int64        `json:"timestamp"`
}

// EventLog records a human-readable raw input -> mapped Xbox action line.
type EventLog struct {
	Time   string `json:"time"`
	Input  string `json:"input"`
	Action string `json:"action"`
	Layer  string `json:"layer"`
	Value  string `json:"value"`
	Device string `json:"device"`
}

type activePress struct {
	input  string
	target string
	mode   profile.BindingMode
	layer  string
}

type wheelPulse struct {
	input   string
	target  string
	expires time.Time
}

// Engine connects an evdev.EventSource to a xbox.VirtualController using a profile.Profile.
type Engine struct {
	mu sync.Mutex

	prof       profile.Profile
	source     evdev.EventSource
	simSource  *evdev.SimulatedSource
	controller xbox.VirtualController

	running     bool
	simulated   bool
	devicePaths []string
	cancel      context.CancelFunc
	loopDone    chan struct{}

	// Input / remapper runtime state (protected by mu)
	physicalDown   map[string]bool
	activePresses  map[string]activePress
	toggledTargets map[string]bool
	wheelPulses    map[string]wheelPulse
	shiftHeldCount int
	shiftToggled   bool

	// Continuous analog stick state (-1.0..1.0)
	lx, ly float64
	rx, ry float64

	// Safety ungrab chord (LMB + RMB + MMB held >= 1.5s)
	chordStart time.Time

	// Learn / capture mode
	learning  bool
	learnChan chan string

	// Recent logs & SSE subscribers
	recentLogs []EventLog
	subs       map[chan TelemetryUpdate]struct{}
	lastSent   xbox.State
}

// NewEngine creates an Engine loaded with the initial profile.
func NewEngine(initial profile.Profile) *Engine {
	initial.Normalize()
	return &Engine{
		prof:           initial.Clone(),
		physicalDown:   make(map[string]bool),
		activePresses:  make(map[string]activePress),
		toggledTargets: make(map[string]bool),
		wheelPulses:    make(map[string]wheelPulse),
		subs:           make(map[chan TelemetryUpdate]struct{}),
	}
}

// Subscribe registers a channel for live TelemetryUpdate broadcasts.
func (e *Engine) Subscribe() (<-chan TelemetryUpdate, func()) {
	ch := make(chan TelemetryUpdate, 64)
	e.mu.Lock()
	e.subs[ch] = struct{}{}
	snap := e.snapshotLocked("status", "")
	e.mu.Unlock()

	select {
	case ch <- snap:
	default:
	}

	unsub := func() {
		e.mu.Lock()
		if _, ok := e.subs[ch]; ok {
			delete(e.subs, ch)
			close(ch)
		}
		e.mu.Unlock()
	}
	return ch, unsub
}

func (e *Engine) broadcastLocked(u TelemetryUpdate) {
	for ch := range e.subs {
		select {
		case ch <- u:
		default:
			// Drop oldest or skip if subscriber is slow so real-time loop never stalls.
		}
	}
}

// Profile returns a copy of the currently active profile.
func (e *Engine) Profile() profile.Profile {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.prof.Clone()
}

// SetProfile swaps the active remapping profile on the fly and clears latched inputs safely.
func (e *Engine) SetProfile(p profile.Profile) error {
	p.Normalize()
	if err := p.Validate(); err != nil {
		return err
	}

	e.mu.Lock()
	e.prof = p.Clone()
	e.resetInputsLocked()
	ctrl := e.controller
	state := e.computeXboxStateLocked()
	e.mu.Unlock()

	if ctrl != nil {
		_ = ctrl.Sync(state)
	}

	e.mu.Lock()
	e.lastSent = state
	e.broadcastLocked(e.snapshotLocked("status", fmt.Sprintf("Loaded profile: %s", p.Name)))
	e.mu.Unlock()
	return nil
}

// Start opens the input devices (or simulation source) and virtual Xbox controller and starts remapping.
func (e *Engine) Start(devicePaths []string, simulate bool, grab bool) error {
	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return errors.New("remapper is already running")
	}
	e.mu.Unlock()

	var (
		src    evdev.EventSource
		simSrc *evdev.SimulatedSource
		ctrl   xbox.VirtualController
		err    error
	)

	if simulate {
		simSrc = evdev.NewSimulatedSource()
		src = simSrc
		ctrl = xbox.NewSimulatedController("Microsoft X-Box One S pad (Simulated)")
		devicePaths = []string{"sim://g502"}
	} else {
		if len(devicePaths) == 0 {
			return errors.New("select at least one input device or enable simulation mode")
		}
		src, err = evdev.OpenDevices(devicePaths)
		if err != nil {
			return fmt.Errorf("open input devices: %w", err)
		}
		ctrl, err = xbox.NewUInputController("Microsoft X-Box One S pad")
		if err != nil {
			_ = src.Close()
			return fmt.Errorf("create virtual Xbox One controller: %w", err)
		}
		if grab {
			if gerr := src.SetGrab(true); gerr != nil {
				_ = ctrl.Close()
				_ = src.Close()
				return fmt.Errorf("grab input device: %w", gerr)
			}
		}
	}

	return e.StartWith(src, simSrc, ctrl, devicePaths, simulate)
}

// StartWith starts the engine with pre-constructed EventSource and VirtualController (useful for testing).
func (e *Engine) StartWith(src evdev.EventSource, simSrc *evdev.SimulatedSource, ctrl xbox.VirtualController, devicePaths []string, simulate bool) error {
	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return errors.New("remapper is already running")
	}

	ctx, cancel := context.WithCancel(context.Background())
	e.source = src
	e.simSource = simSrc
	e.controller = ctrl
	e.devicePaths = append([]string(nil), devicePaths...)
	e.simulated = simulate
	e.running = true
	e.cancel = cancel
	e.loopDone = make(chan struct{})
	e.resetInputsLocked()

	msg := "Virtual Xbox One controller started"
	if simulate {
		msg = "Simulation mode started (no /dev/uinput required)"
	}
	e.broadcastLocked(e.snapshotLocked("status", msg))
	e.mu.Unlock()

	go e.runLoop(ctx, src, ctrl)
	return nil
}

// Stop shuts down the active remapping session and destroys the virtual controller.
func (e *Engine) Stop() error {
	e.mu.Lock()
	if !e.running {
		e.mu.Unlock()
		return nil
	}
	cancel := e.cancel
	done := e.loopDone
	src := e.source
	ctrl := e.controller
	e.running = false
	e.cancel = nil
	e.source = nil
	e.simSource = nil
	e.controller = nil
	e.resetInputsLocked()
	e.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if src != nil {
		_ = src.Close()
	}
	if done != nil {
		<-done
	}
	if ctrl != nil {
		_ = ctrl.Sync(xbox.State{})
		_ = ctrl.Close()
	}

	e.mu.Lock()
	e.lastSent = xbox.State{}
	e.broadcastLocked(e.snapshotLocked("status", "Remapper stopped"))
	e.mu.Unlock()
	return nil
}

// SetGrab toggles exclusive grab (EVIOCGRAB) on the active evdev source.
func (e *Engine) SetGrab(grab bool) error {
	e.mu.Lock()
	src := e.source
	running := e.running
	e.mu.Unlock()

	if !running || src == nil {
		return errors.New("remapper is not running")
	}
	if err := src.SetGrab(grab); err != nil {
		return err
	}

	e.mu.Lock()
	msg := "Exclusive mouse grab disabled"
	if grab {
		msg = "Exclusive mouse grab enabled (hold LMB+RMB+Middle for 1.5s to emergency ungrab)"
	}
	e.broadcastLocked(e.snapshotLocked("status", msg))
	e.mu.Unlock()
	return nil
}

// Snapshot returns the current status and controller state.
func (e *Engine) Snapshot() TelemetryUpdate {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.snapshotLocked("status", "")
}

// RecentLogs returns the most recent mapped event logs.
func (e *Engine) RecentLogs() []EventLog {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]EventLog(nil), e.recentLogs...)
}

// LearnNext waits for the next digital button/key/wheel input and returns its canonical ID.
func (e *Engine) LearnNext(ctx context.Context) (string, error) {
	e.mu.Lock()
	if !e.running {
		e.mu.Unlock()
		return "", errors.New("start the remapper (or simulation mode) before capturing a button")
	}
	if e.learning && e.learnChan != nil {
		close(e.learnChan)
	}
	ch := make(chan string, 1)
	e.learning = true
	e.learnChan = ch
	e.broadcastLocked(e.snapshotLocked("status", "Press any G502 button or scroll wheel direction..."))
	e.mu.Unlock()

	defer func() {
		e.mu.Lock()
		if e.learnChan == ch {
			e.learning = false
			e.learnChan = nil
			e.broadcastLocked(e.snapshotLocked("status", ""))
		}
		e.mu.Unlock()
	}()

	select {
	case id, ok := <-ch:
		if !ok {
			return "", errors.New("capture cancelled")
		}
		return id, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// CancelLearn cancels an in-progress button capture.
func (e *Engine) CancelLearn() {
	e.mu.Lock()
	if e.learning && e.learnChan != nil {
		close(e.learnChan)
		e.learning = false
		e.learnChan = nil
		e.broadcastLocked(e.snapshotLocked("status", "Button capture cancelled"))
	}
	e.mu.Unlock()
}

// InjectInput lets the UI or tests simulate a G502 button press/release, scroll tick, or motion.
func (e *Engine) InjectInput(inputID string, pressed bool) error {
	e.mu.Lock()
	sim := e.simSource
	running := e.running
	e.mu.Unlock()

	if !running {
		return errors.New("remapper is not running")
	}

	// Allow direct injection into the engine in simulation mode (or as test trigger).
	if evdev.IsWheelInput(inputID) {
		if !pressed {
			return nil
		}
		var code uint16
		var val int32
		switch inputID {
		case evdev.InputWheelUp:
			code, val = evdev.RelWheel, 1
		case evdev.InputWheelDown:
			code, val = evdev.RelWheel, -1
		case evdev.InputWheelLeft:
			code, val = evdev.RelHWheel, -1
		case evdev.InputWheelRight:
			code, val = evdev.RelHWheel, 1
		}
		raw := evdev.RawEvent{Type: evdev.EvRel, Code: code, Value: val, DeviceName: "UI Test", Timestamp: time.Now()}
		if sim != nil {
			sim.Inject(raw)
			return nil
		}
		e.handleRawEvent(raw, time.Now())
		return nil
	}

	code, ok := evdev.ParseKeyCode(inputID)
	if !ok {
		return fmt.Errorf("unknown input %q", inputID)
	}
	var val int32
	if pressed {
		val = 1
	}
	raw := evdev.RawEvent{Type: evdev.EvKey, Code: code, Value: val, DeviceName: "UI Test", Timestamp: time.Now()}
	if sim != nil {
		sim.Inject(raw)
		return nil
	}
	e.handleRawEvent(raw, time.Now())
	return nil
}

// InjectMotion injects relative mouse movement (dx, dy) for simulation or testing.
func (e *Engine) InjectMotion(dx, dy int32) error {
	e.mu.Lock()
	sim := e.simSource
	running := e.running
	e.mu.Unlock()

	if !running {
		return errors.New("remapper is not running")
	}
	now := time.Now()
	if dx != 0 {
		ev := evdev.RawEvent{Type: evdev.EvRel, Code: evdev.RelX, Value: dx, DeviceName: "UI Test", Timestamp: now}
		if sim != nil {
			sim.Inject(ev)
		} else {
			e.handleRawEvent(ev, now)
		}
	}
	if dy != 0 {
		ev := evdev.RawEvent{Type: evdev.EvRel, Code: evdev.RelY, Value: dy, DeviceName: "UI Test", Timestamp: now}
		if sim != nil {
			sim.Inject(ev)
		} else {
			e.handleRawEvent(ev, now)
		}
	}
	return nil
}

func (e *Engine) resetInputsLocked() {
	e.physicalDown = make(map[string]bool)
	e.activePresses = make(map[string]activePress)
	e.toggledTargets = make(map[string]bool)
	e.wheelPulses = make(map[string]wheelPulse)
	e.shiftHeldCount = 0
	e.shiftToggled = false
	e.lx, e.ly, e.rx, e.ry = 0, 0, 0, 0
	e.chordStart = time.Time{}
}

func (e *Engine) runLoop(ctx context.Context, src evdev.EventSource, ctrl xbox.VirtualController) {
	defer func() {
		e.mu.Lock()
		if e.loopDone != nil {
			close(e.loopDone)
		}
		e.mu.Unlock()
	}()

	ticker := time.NewTicker(time.Second / 120) // 120Hz smooth stick decay & pulse expiration
	defer ticker.Stop()

	lastTick := time.Now()
	events := src.Events()

	for {
		select {
		case <-ctx.Done():
			return
		case raw, ok := <-events:
			if !ok {
				return
			}
			e.handleRawEvent(raw, time.Now())
		case now := <-ticker.C:
			dt := now.Sub(lastTick).Seconds()
			if dt <= 0 || dt > 0.25 {
				dt = 1.0 / 120.0
			}
			lastTick = now
			e.tick(now, dt, src, ctrl)
		}
	}
}

func (e *Engine) handleRawEvent(raw evdev.RawEvent, now time.Time) {
	e.mu.Lock()
	ctrl := e.controller

	switch raw.Type {
	case evdev.EvKey:
		// Ignore key auto-repeat (value == 2) to keep toggle/hold clean.
		if raw.Value == 2 {
			e.mu.Unlock()
			return
		}
		inputID := evdev.KeyCodeName(raw.Code)
		pressed := raw.Value == 1

		// Capture mode intercepts the first press.
		if e.learning && pressed && e.learnChan != nil {
			ch := e.learnChan
			e.learning = false
			e.learnChan = nil
			e.broadcastLocked(TelemetryUpdate{
				Type:         "learned",
				Running:      e.running,
				Simulated:    e.simulated,
				LearnedInput: inputID,
				ProfileID:    e.prof.ID,
				Timestamp:    now.UnixMilli(),
			})
			e.mu.Unlock()
			select {
			case ch <- inputID:
			default:
			}
			return
		}

		e.handleDigitalInputLocked(inputID, pressed, raw.DeviceName, now)

	case evdev.EvRel:
		switch raw.Code {
		case evdev.RelX:
			e.applyMouseDeltaLocked(float64(raw.Value), 0)
		case evdev.RelY:
			e.applyMouseDeltaLocked(0, float64(raw.Value))
		case evdev.RelWheel:
			if raw.Value == 0 {
				e.mu.Unlock()
				return
			}
			inputID := evdev.InputWheelUp
			if raw.Value < 0 {
				inputID = evdev.InputWheelDown
			}
			if e.learning && e.learnChan != nil {
				ch := e.learnChan
				e.learning = false
				e.learnChan = nil
				e.broadcastLocked(TelemetryUpdate{
					Type:         "learned",
					Running:      e.running,
					Simulated:    e.simulated,
					LearnedInput: inputID,
					ProfileID:    e.prof.ID,
					Timestamp:    now.UnixMilli(),
				})
				e.mu.Unlock()
				select {
				case ch <- inputID:
				default:
				}
				return
			}
			e.triggerWheelPulseLocked(inputID, raw.DeviceName, now)

		case evdev.RelHWheel:
			if raw.Value == 0 {
				e.mu.Unlock()
				return
			}
			inputID := evdev.InputWheelRight
			if raw.Value < 0 {
				inputID = evdev.InputWheelLeft
			}
			if e.learning && e.learnChan != nil {
				ch := e.learnChan
				e.learning = false
				e.learnChan = nil
				e.broadcastLocked(TelemetryUpdate{
					Type:         "learned",
					Running:      e.running,
					Simulated:    e.simulated,
					LearnedInput: inputID,
					ProfileID:    e.prof.ID,
					Timestamp:    now.UnixMilli(),
				})
				e.mu.Unlock()
				select {
				case ch <- inputID:
				default:
				}
				return
			}
			e.triggerWheelPulseLocked(inputID, raw.DeviceName, now)
		default:
			e.mu.Unlock()
			return
		}
	default:
		e.mu.Unlock()
		return
	}

	nextState := e.computeXboxStateLocked()
	changed := nextState != e.lastSent
	if changed {
		e.lastSent = nextState
	}
	snap := e.snapshotLocked("state", "")
	e.mu.Unlock()

	if ctrl != nil && changed {
		_ = ctrl.Sync(nextState)
	}
	if changed {
		e.mu.Lock()
		e.broadcastLocked(snap)
		e.mu.Unlock()
	}
}

func (e *Engine) resolveBindingLocked(inputID string) (binding profile.Binding, layerName string, found bool) {
	shiftActive := e.shiftHeldCount > 0 || e.shiftToggled

	if shiftActive {
		// Check explicit binding in Shift layer (including explicit disable if Target == "").
		for _, b := range e.prof.Shift.Bindings {
			if b.Input == inputID {
				return b, "Shift", b.Target != xbox.TargetNone
			}
		}
	}

	// Check Base layer.
	for _, b := range e.prof.Base.Bindings {
		if b.Input == inputID {
			return b, "Base", b.Target != xbox.TargetNone
		}
	}
	return profile.Binding{}, "Base", false
}

func (e *Engine) handleDigitalInputLocked(inputID string, pressed bool, devName string, now time.Time) {
	if pressed {
		e.physicalDown[inputID] = true
		b, layerName, ok := e.resolveBindingLocked(inputID)
		if !ok {
			e.recordLogLocked(now, inputID, "(unmapped)", layerName, "down", devName)
			return
		}

		// Special remapper targets
		switch b.Target {
		case xbox.TargetShiftLayer:
			if _, already := e.activePresses[inputID]; !already {
				e.activePresses[inputID] = activePress{input: inputID, target: b.Target, mode: profile.ModeHold, layer: layerName}
				e.shiftHeldCount++
			}
			e.recordLogLocked(now, inputID, "SHIFT_LAYER", layerName, "down", devName)
			return
		case xbox.TargetShiftToggle:
			e.shiftToggled = !e.shiftToggled
			val := "off"
			if e.shiftToggled {
				val = "on"
			}
			e.recordLogLocked(now, inputID, "SHIFT_TOGGLE", layerName, val, devName)
			return
		case xbox.TargetCenterSticks:
			e.lx, e.ly, e.rx, e.ry = 0, 0, 0, 0
			e.recordLogLocked(now, inputID, "CENTER_STICKS", layerName, "trigger", devName)
			return
		}

		if b.Mode == profile.ModeToggle {
			e.toggledTargets[b.Target] = !e.toggledTargets[b.Target]
			val := "toggle-off"
			if e.toggledTargets[b.Target] {
				val = "toggle-on"
			}
			e.recordLogLocked(now, inputID, b.Target, layerName, val, devName)
			return
		}

		e.activePresses[inputID] = activePress{
			input:  inputID,
			target: b.Target,
			mode:   profile.ModeHold,
			layer:  layerName,
		}
		e.recordLogLocked(now, inputID, b.Target, layerName, "down", devName)
		return
	}

	// Released
	delete(e.physicalDown, inputID)
	ap, existed := e.activePresses[inputID]
	if !existed {
		return
	}
	delete(e.activePresses, inputID)

	if ap.target == xbox.TargetShiftLayer {
		if e.shiftHeldCount > 0 {
			e.shiftHeldCount--
		}
		e.recordLogLocked(now, inputID, "SHIFT_LAYER", ap.layer, "up", devName)
		return
	}

	e.recordLogLocked(now, inputID, ap.target, ap.layer, "up", devName)
}

func (e *Engine) triggerWheelPulseLocked(inputID, devName string, now time.Time) {
	b, layerName, ok := e.resolveBindingLocked(inputID)
	if !ok {
		e.recordLogLocked(now, inputID, "(unmapped)", layerName, "pulse", devName)
		return
	}

	switch b.Target {
	case xbox.TargetShiftToggle:
		e.shiftToggled = !e.shiftToggled
		e.recordLogLocked(now, inputID, "SHIFT_TOGGLE", layerName, "toggle", devName)
		return
	case xbox.TargetCenterSticks:
		e.lx, e.ly, e.rx, e.ry = 0, 0, 0, 0
		e.recordLogLocked(now, inputID, "CENTER_STICKS", layerName, "trigger", devName)
		return
	case xbox.TargetShiftLayer:
		// Pulsing shift briefly makes little sense; treat as toggle.
		e.shiftToggled = !e.shiftToggled
		return
	}

	if b.Mode == profile.ModeToggle {
		e.toggledTargets[b.Target] = !e.toggledTargets[b.Target]
		e.recordLogLocked(now, inputID, b.Target, layerName, "toggle", devName)
		return
	}

	dur := time.Duration(e.prof.ScrollPulseMs) * time.Millisecond
	if dur <= 0 {
		dur = 90 * time.Millisecond
	}
	e.wheelPulses[inputID] = wheelPulse{
		input:   inputID,
		target:  b.Target,
		expires: now.Add(dur),
	}
	e.recordLogLocked(now, inputID, b.Target, layerName, "pulse", devName)
}

func (e *Engine) activeStickConfigLocked() profile.MouseStickConfig {
	if e.shiftHeldCount > 0 || e.shiftToggled {
		return e.prof.Shift.MouseStick
	}
	return e.prof.Base.MouseStick
}

func (e *Engine) applyMouseDeltaLocked(dx, dy float64) {
	cfg := e.activeStickConfigLocked()
	if cfg.Target == xbox.StickNone {
		return
	}
	if cfg.InvertX {
		dx = -dx
	}
	if cfg.InvertY {
		dy = -dy
	}

	scale := 140.0
	if cfg.Mode == profile.StickModeDeflection {
		scale = 240.0
	}
	sx := (dx * cfg.Sensitivity) / scale
	sy := (dy * cfg.Sensitivity) / scale

	switch cfg.Target {
	case xbox.StickLeft:
		e.lx, e.ly = clampCircle(e.lx+sx, e.ly+sy)
	case xbox.StickRight:
		e.rx, e.ry = clampCircle(e.rx+sx, e.ry+sy)
	}
}

func (e *Engine) tick(now time.Time, dt float64, src evdev.EventSource, ctrl xbox.VirtualController) {
	e.mu.Lock()

	// 1. Expire scroll wheel pulses.
	for id, wp := range e.wheelPulses {
		if !now.Before(wp.expires) {
			delete(e.wheelPulses, id)
		}
	}

	// 2. Smooth velocity decay for sticks.
	activeCfg := e.activeStickConfigLocked()
	decayAxis := func(x, y *float64, decay float64) {
		if *x == 0 && *y == 0 {
			return
		}
		if decay <= 0 {
			decay = 0.24
		}
		if decay >= 1.0 {
			*x, *y = 0, 0
			return
		}
		factor := math.Pow(1.0-decay, dt*60.0)
		*x *= factor
		*y *= factor
		if math.Hypot(*x, *y) < 0.012 {
			*x, *y = 0, 0
		}
	}

	// Decay left stick if it's in velocity mode OR not currently driven in deflection mode.
	if activeCfg.Target == xbox.StickLeft {
		if activeCfg.Mode == profile.StickModeVelocity {
			decayAxis(&e.lx, &e.ly, activeCfg.Decay)
		}
	} else {
		// Inactive stick decays back to center if its layer uses velocity (avoid freezing off-center after releasing Shift).
		if e.prof.Base.MouseStick.Target != xbox.StickLeft || e.prof.Base.MouseStick.Mode != profile.StickModeDeflection {
			decayAxis(&e.lx, &e.ly, 0.28)
		}
	}

	// Decay right stick similarly.
	if activeCfg.Target == xbox.StickRight {
		if activeCfg.Mode == profile.StickModeVelocity {
			decayAxis(&e.rx, &e.ry, activeCfg.Decay)
		}
	} else {
		if e.prof.Base.MouseStick.Target != xbox.StickRight || e.prof.Base.MouseStick.Mode != profile.StickModeDeflection {
			decayAxis(&e.rx, &e.ry, 0.28)
		}
	}

	// 3. Check safety ungrab chord: LMB + RMB + MMB held simultaneously for 1.5s.
	emergencyUngrab := false
	if src != nil && src.Grabbed() {
		if e.physicalDown["BTN_LEFT"] && e.physicalDown["BTN_RIGHT"] && e.physicalDown["BTN_MIDDLE"] {
			if e.chordStart.IsZero() {
				e.chordStart = now
			} else if now.Sub(e.chordStart) >= 1500*time.Millisecond {
				emergencyUngrab = true
				e.chordStart = time.Time{}
			}
		} else {
			e.chordStart = time.Time{}
		}
	} else {
		e.chordStart = time.Time{}
	}

	nextState := e.computeXboxStateLocked()
	changed := nextState != e.lastSent
	if changed {
		e.lastSent = nextState
	}
	var snap TelemetryUpdate
	if changed {
		snap = e.snapshotLocked("state", "")
	}
	e.mu.Unlock()

	if emergencyUngrab && src != nil {
		_ = src.SetGrab(false)
		e.mu.Lock()
		e.broadcastLocked(e.snapshotLocked("status", "Emergency ungrab triggered (LMB+RMB+Middle chord)"))
		e.mu.Unlock()
	}

	if changed {
		if ctrl != nil {
			_ = ctrl.Sync(nextState)
		}
		e.mu.Lock()
		e.broadcastLocked(snap)
		e.mu.Unlock()
	}
}

func (e *Engine) computeXboxStateLocked() xbox.State {
	activeTargets := make(map[string]bool)
	for _, ap := range e.activePresses {
		activeTargets[ap.target] = true
	}
	for t, on := range e.toggledTargets {
		if on {
			activeTargets[t] = true
		}
	}
	for _, wp := range e.wheelPulses {
		activeTargets[wp.target] = true
	}

	var st xbox.State
	st.A = activeTargets[xbox.TargetA]
	st.B = activeTargets[xbox.TargetB]
	st.X = activeTargets[xbox.TargetX]
	st.Y = activeTargets[xbox.TargetY]
	st.LB = activeTargets[xbox.TargetLB]
	st.RB = activeTargets[xbox.TargetRB]
	st.LS = activeTargets[xbox.TargetLS]
	st.RS = activeTargets[xbox.TargetRS]
	st.View = activeTargets[xbox.TargetView]
	st.Menu = activeTargets[xbox.TargetMenu]
	st.Guide = activeTargets[xbox.TargetGuide]

	if activeTargets[xbox.TargetLT] {
		st.LT = xbox.TriggerMax
	}
	if activeTargets[xbox.TargetRT] {
		st.RT = xbox.TriggerMax
	}

	if activeTargets[xbox.TargetDPadLeft] {
		st.DPadX--
	}
	if activeTargets[xbox.TargetDPadRight] {
		st.DPadX++
	}
	if activeTargets[xbox.TargetDPadUp] {
		st.DPadY--
	}
	if activeTargets[xbox.TargetDPadDown] {
		st.DPadY++
	}

	// Analog sticks from optical sensor + deadzone
	activeCfg := e.activeStickConfigLocked()
	lDead := e.prof.Base.MouseStick.Deadzone
	rDead := e.prof.Shift.MouseStick.Deadzone
	if activeCfg.Target == xbox.StickLeft {
		lDead = activeCfg.Deadzone
	} else if activeCfg.Target == xbox.StickRight {
		rDead = activeCfg.Deadzone
	}

	lx, ly := applyDeadzone(e.lx, e.ly, lDead)
	rx, ry := applyDeadzone(e.rx, e.ry, rDead)

	// Digital stick direction overrides (if any button is bound to LS_UP / RS_RIGHT / etc.)
	if activeTargets[xbox.TargetLSLeft] {
		lx = -1.0
	}
	if activeTargets[xbox.TargetLSRight] {
		lx = 1.0
	}
	if activeTargets[xbox.TargetLSLeft] && activeTargets[xbox.TargetLSRight] {
		lx = 0
	}
	if activeTargets[xbox.TargetLSUp] {
		ly = -1.0
	}
	if activeTargets[xbox.TargetLSDown] {
		ly = 1.0
	}
	if activeTargets[xbox.TargetLSUp] && activeTargets[xbox.TargetLSDown] {
		ly = 0
	}

	if activeTargets[xbox.TargetRSLeft] {
		rx = -1.0
	}
	if activeTargets[xbox.TargetRSRight] {
		rx = 1.0
	}
	if activeTargets[xbox.TargetRSLeft] && activeTargets[xbox.TargetRSRight] {
		rx = 0
	}
	if activeTargets[xbox.TargetRSUp] {
		ry = -1.0
	}
	if activeTargets[xbox.TargetRSDown] {
		ry = 1.0
	}
	if activeTargets[xbox.TargetRSUp] && activeTargets[xbox.TargetRSDown] {
		ry = 0
	}

	st.LX = floatToStick(lx)
	st.LY = floatToStick(ly)
	st.RX = floatToStick(rx)
	st.RY = floatToStick(ry)
	return st
}

func clampCircle(x, y float64) (float64, float64) {
	r := math.Hypot(x, y)
	if r > 1.0 {
		return x / r, y / r
	}
	return x, y
}

func applyDeadzone(x, y, dz float64) (float64, float64) {
	r := math.Hypot(x, y)
	if r <= dz || r == 0 {
		return 0, 0
	}
	if dz <= 0 {
		return clampCircle(x, y)
	}
	scaled := (r - dz) / (1.0 - dz)
	if scaled > 1.0 {
		scaled = 1.0
	}
	return (x / r) * scaled, (y / r) * scaled
}

func floatToStick(v float64) int32 {
	if v >= 1.0 {
		return xbox.StickMax
	}
	if v <= -1.0 {
		return xbox.StickMin
	}
	if v < 0 {
		return xbox.ClampStick(int32(math.Round(v * float64(-xbox.StickMin))))
	}
	return xbox.ClampStick(int32(math.Round(v * float64(xbox.StickMax))))
}

func (e *Engine) recordLogLocked(now time.Time, input, action, layer, val, dev string) {
	entry := EventLog{
		Time:   now.Format("15:04:05.000"),
		Input:  input,
		Action: action,
		Layer:  layer,
		Value:  val,
		Device: dev,
	}
	e.recentLogs = append(e.recentLogs, entry)
	if len(e.recentLogs) > 40 {
		e.recentLogs = e.recentLogs[len(e.recentLogs)-40:]
	}
	snap := e.snapshotLocked("event", "")
	snap.Event = &entry
	e.broadcastLocked(snap)
}

func (e *Engine) snapshotLocked(typ, msg string) TelemetryUpdate {
	inputs := make([]string, 0, len(e.physicalDown)+len(e.wheelPulses))
	seen := make(map[string]bool)
	for k := range e.physicalDown {
		inputs = append(inputs, k)
		seen[k] = true
	}
	for k := range e.wheelPulses {
		if !seen[k] {
			inputs = append(inputs, k)
		}
	}
	sort.Strings(inputs)

	grabbed := false
	if e.source != nil {
		grabbed = e.source.Grabbed()
	}
	devName := ""
	if e.controller != nil {
		devName = e.controller.DeviceName()
	}

	return TelemetryUpdate{
		Type:         typ,
		Running:      e.running,
		Simulated:    e.simulated,
		Grabbed:      grabbed,
		ShiftActive:  e.shiftHeldCount > 0 || e.shiftToggled,
		Learning:     e.learning,
		ProfileID:    e.prof.ID,
		DeviceName:   devName,
		Devices:      append([]string(nil), e.devicePaths...),
		ActiveInputs: inputs,
		XboxState:    e.computeXboxStateLocked(),
		Message:      msg,
		Timestamp:    time.Now().UnixMilli(),
	}
}
