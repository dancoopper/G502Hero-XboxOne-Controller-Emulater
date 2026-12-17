package mapper

import (
	"context"
	"testing"
	"time"

	"g502-xbox/internal/evdev"
	"g502-xbox/internal/profile"
	"g502-xbox/internal/xbox"
)

func waitForState(t *testing.T, ctrl *xbox.SimulatedController, desc string, pred func(xbox.State) bool) xbox.State {
	t.Helper()
	deadline := time.Now().Add(800 * time.Millisecond)
	for time.Now().Before(deadline) {
		st := ctrl.State()
		if pred(st) {
			return st
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s; last state=%+v", desc, ctrl.State())
	return xbox.State{}
}

func TestEngineButtonAndShiftLayerNoStuckButtons(t *testing.T) {
	prof := profile.BuiltInPresets()[0] // g502-balanced: Base LMB=A, G4(BTN_SIDE)=SHIFT; Shift LMB=LT
	eng := NewEngine(prof)
	src := evdev.NewSimulatedSource()
	ctrl := xbox.NewSimulatedController("test-xbox")

	if err := eng.StartWith(src, src, ctrl, []string{"sim://g502"}, true); err != nil {
		t.Fatalf("StartWith failed: %v", err)
	}
	defer eng.Stop()

	// 1. Press LMB on Base layer -> A should be true.
	src.Inject(evdev.RawEvent{Type: evdev.EvKey, Code: evdev.BtnLeft, Value: 1})
	waitForState(t, ctrl, "A pressed", func(s xbox.State) bool { return s.A })

	// 2. While holding LMB, hold Shift (BTN_SIDE), then release LMB.
	// A MUST be released cleanly (no stuck button!).
	src.Inject(evdev.RawEvent{Type: evdev.EvKey, Code: evdev.BtnSide, Value: 1})
	time.Sleep(15 * time.Millisecond)
	src.Inject(evdev.RawEvent{Type: evdev.EvKey, Code: evdev.BtnLeft, Value: 0})
	waitForState(t, ctrl, "A released after shift switch", func(s xbox.State) bool { return !s.A })

	// 3. Now press LMB while Shift is active -> LT should be 255, A stays false.
	src.Inject(evdev.RawEvent{Type: evdev.EvKey, Code: evdev.BtnLeft, Value: 1})
	waitForState(t, ctrl, "LT pressed in shift layer", func(s xbox.State) bool { return s.LT == xbox.TriggerMax && !s.A })

	// 4. Release Shift first, then release LMB -> LT MUST release cleanly!
	src.Inject(evdev.RawEvent{Type: evdev.EvKey, Code: evdev.BtnSide, Value: 0})
	time.Sleep(15 * time.Millisecond)
	src.Inject(evdev.RawEvent{Type: evdev.EvKey, Code: evdev.BtnLeft, Value: 0})
	waitForState(t, ctrl, "LT released cleanly", func(s xbox.State) bool { return s.LT == 0 })
}

func TestEngineToggleAndScrollPulse(t *testing.T) {
	prof := profile.Profile{
		ID:            "test-toggle",
		Name:          "Test Toggle",
		ScrollPulseMs: 60,
		Base: profile.LayerConfig{
			MouseStick: profile.MouseStickConfig{Target: xbox.StickNone, Mode: profile.StickModeVelocity},
			Bindings: []profile.Binding{
				{Input: "BTN_LEFT", Target: xbox.TargetX, Mode: profile.ModeToggle},
				{Input: "WHEEL_UP", Target: xbox.TargetRB, Mode: profile.ModeHold},
			},
		},
		Shift: profile.LayerConfig{
			MouseStick: profile.MouseStickConfig{Target: xbox.StickNone, Mode: profile.StickModeVelocity},
		},
	}

	eng := NewEngine(prof)
	src := evdev.NewSimulatedSource()
	ctrl := xbox.NewSimulatedController("test-xbox")
	if err := eng.StartWith(src, src, ctrl, []string{"sim://g502"}, true); err != nil {
		t.Fatalf("StartWith failed: %v", err)
	}
	defer eng.Stop()

	// Tap LMB -> X toggles ON and stays ON after release.
	src.Inject(evdev.RawEvent{Type: evdev.EvKey, Code: evdev.BtnLeft, Value: 1})
	src.Inject(evdev.RawEvent{Type: evdev.EvKey, Code: evdev.BtnLeft, Value: 0})
	waitForState(t, ctrl, "X toggled ON", func(s xbox.State) bool { return s.X })
	time.Sleep(30 * time.Millisecond)
	if !ctrl.State().X {
		t.Fatal("expected X to remain toggled ON after release")
	}

	// Tap LMB again -> X toggles OFF.
	src.Inject(evdev.RawEvent{Type: evdev.EvKey, Code: evdev.BtnLeft, Value: 1})
	src.Inject(evdev.RawEvent{Type: evdev.EvKey, Code: evdev.BtnLeft, Value: 0})
	waitForState(t, ctrl, "X toggled OFF", func(s xbox.State) bool { return !s.X })

	// Scroll wheel up -> RB pulses ON, then expires automatically after ~60ms.
	src.Inject(evdev.RawEvent{Type: evdev.EvRel, Code: evdev.RelWheel, Value: 1})
	waitForState(t, ctrl, "RB pulsed ON", func(s xbox.State) bool { return s.RB })
	waitForState(t, ctrl, "RB pulse auto-released", func(s xbox.State) bool { return !s.RB })
}

func TestEngineOpposingDPad(t *testing.T) {
	prof := profile.Profile{
		ID:   "test-dpad",
		Name: "Test DPad",
		Base: profile.LayerConfig{
			MouseStick: profile.MouseStickConfig{Target: xbox.StickNone, Mode: profile.StickModeVelocity},
			Bindings: []profile.Binding{
				{Input: "BTN_LEFT", Target: xbox.TargetDPadLeft, Mode: profile.ModeHold},
				{Input: "BTN_RIGHT", Target: xbox.TargetDPadRight, Mode: profile.ModeHold},
			},
		},
		Shift: profile.LayerConfig{
			MouseStick: profile.MouseStickConfig{Target: xbox.StickNone, Mode: profile.StickModeVelocity},
		},
	}

	eng := NewEngine(prof)
	src := evdev.NewSimulatedSource()
	ctrl := xbox.NewSimulatedController("test-xbox")
	if err := eng.StartWith(src, src, ctrl, []string{"sim://g502"}, true); err != nil {
		t.Fatalf("StartWith failed: %v", err)
	}
	defer eng.Stop()

	src.Inject(evdev.RawEvent{Type: evdev.EvKey, Code: evdev.BtnLeft, Value: 1})
	waitForState(t, ctrl, "DPad left", func(s xbox.State) bool { return s.DPadX == -1 })

	// Holding both left and right cancels to 0.
	src.Inject(evdev.RawEvent{Type: evdev.EvKey, Code: evdev.BtnRight, Value: 1})
	waitForState(t, ctrl, "DPad neutral when both held", func(s xbox.State) bool { return s.DPadX == 0 })

	// Releasing left immediately restores right (+1).
	src.Inject(evdev.RawEvent{Type: evdev.EvKey, Code: evdev.BtnLeft, Value: 0})
	waitForState(t, ctrl, "DPad right restored", func(s xbox.State) bool { return s.DPadX == 1 })
}

func TestEngineMouseStickVelocityAndDeflection(t *testing.T) {
	prof := profile.Profile{
		ID:   "test-stick",
		Name: "Test Stick",
		Base: profile.LayerConfig{
			MouseStick: profile.MouseStickConfig{
				Target:      xbox.StickLeft,
				Mode:        profile.StickModeDeflection,
				Sensitivity: 2.0,
				Deadzone:    0.02,
			},
			Bindings: []profile.Binding{
				{Input: "BTN_MIDDLE", Target: xbox.TargetCenterSticks, Mode: profile.ModeHold},
			},
		},
		Shift: profile.LayerConfig{
			MouseStick: profile.MouseStickConfig{
				Target:      xbox.StickRight,
				Mode:        profile.StickModeVelocity,
				Sensitivity: 2.0,
				Decay:       0.4,
				Deadzone:    0.02,
			},
		},
	}

	eng := NewEngine(prof)
	src := evdev.NewSimulatedSource()
	ctrl := xbox.NewSimulatedController("test-xbox")
	if err := eng.StartWith(src, src, ctrl, []string{"sim://g502"}, true); err != nil {
		t.Fatalf("StartWith failed: %v", err)
	}
	defer eng.Stop()

	// Deflection mode holds position until re-centered.
	src.Inject(evdev.RawEvent{Type: evdev.EvRel, Code: evdev.RelX, Value: 60})
	waitForState(t, ctrl, "LX deflected positive", func(s xbox.State) bool { return s.LX > 10000 })
	time.Sleep(60 * time.Millisecond)
	if ctrl.State().LX <= 10000 {
		t.Fatalf("expected deflection mode to hold LX, got %d", ctrl.State().LX)
	}

	// Middle click triggers CENTER_STICKS.
	src.Inject(evdev.RawEvent{Type: evdev.EvKey, Code: evdev.BtnMiddle, Value: 1})
	waitForState(t, ctrl, "LX centered", func(s xbox.State) bool { return s.LX == 0 })
}

func TestEngineLearnModeInterceptsButton(t *testing.T) {
	prof := profile.BuiltInPresets()[0]
	eng := NewEngine(prof)
	src := evdev.NewSimulatedSource()
	ctrl := xbox.NewSimulatedController("test-xbox")
	if err := eng.StartWith(src, src, ctrl, []string{"sim://g502"}, true); err != nil {
		t.Fatalf("StartWith failed: %v", err)
	}
	defer eng.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	resCh := make(chan string, 1)
	errCh := make(chan error, 1)
	go func() {
		id, err := eng.LearnNext(ctx)
		if err != nil {
			errCh <- err
			return
		}
		resCh <- id
	}()

	time.Sleep(25 * time.Millisecond)
	// Inject KEY_F13 (183) like a Piper-mapped G9 button.
	src.Inject(evdev.RawEvent{Type: evdev.EvKey, Code: 183, Value: 1})

	select {
	case err := <-errCh:
		t.Fatalf("LearnNext failed: %v", err)
	case got := <-resCh:
		if got != "KEY_F13" {
			t.Fatalf("LearnNext captured %q, want KEY_F13", got)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for LearnNext")
	}

	// Ensure Guide button wasn't fired during capture.
	if ctrl.State().Guide {
		t.Fatal("expected capture mode to suppress virtual controller output")
	}
}
