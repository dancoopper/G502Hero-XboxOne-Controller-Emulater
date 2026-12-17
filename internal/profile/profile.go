package profile

import (
	"fmt"
	"strings"

	"g502-xbox/internal/xbox"
)

// BindingMode controls how a digital button responds to presses.
type BindingMode string

const (
	ModeHold   BindingMode = "hold"
	ModeToggle BindingMode = "toggle"
)

// StickMode controls how relative mouse motion maps onto an analog stick.
type StickMode string

const (
	StickModeVelocity   StickMode = "velocity"
	StickModeDeflection StickMode = "deflection"
)

// Binding maps a single mouse/key input ID to an Xbox target or special action.
type Binding struct {
	Input  string      `json:"input"`
	Target string      `json:"target"`
	Mode   BindingMode `json:"mode,omitempty"`
}

// MouseStickConfig configures how optical sensor REL_X/REL_Y maps to an Xbox stick.
type MouseStickConfig struct {
	Target      xbox.StickTarget `json:"target"`
	Mode        StickMode        `json:"mode"`
	Sensitivity float64          `json:"sensitivity"`
	Decay       float64          `json:"decay"`
	Deadzone    float64          `json:"deadzone"`
	InvertX     bool             `json:"invertX"`
	InvertY     bool             `json:"invertY"`
}

// LayerConfig defines all bindings and stick mapping for a single layer (Base or Shift).
type LayerConfig struct {
	Bindings   []Binding        `json:"bindings"`
	MouseStick MouseStickConfig `json:"mouseStick"`
}

// Profile is a complete saved remapping configuration.
type Profile struct {
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Description   string      `json:"description,omitempty"`
	ScrollPulseMs int         `json:"scrollPulseMs"`
	Base          LayerConfig `json:"base"`
	Shift         LayerConfig `json:"shift"`
	BuiltIn       bool        `json:"builtIn,omitempty"`
}

// Normalize fills default values for omitted fields and trims identifiers.
func (p *Profile) Normalize() {
	p.ID = strings.TrimSpace(p.ID)
	p.Name = strings.TrimSpace(p.Name)
	if p.ScrollPulseMs <= 0 {
		p.ScrollPulseMs = 90
	}
	if p.ScrollPulseMs > 1000 {
		p.ScrollPulseMs = 1000
	}
	normalizeLayer(&p.Base)
	normalizeLayer(&p.Shift)
}

func normalizeLayer(l *LayerConfig) {
	if l.MouseStick.Target == "" {
		l.MouseStick.Target = xbox.StickNone
	}
	if l.MouseStick.Mode == "" {
		l.MouseStick.Mode = StickModeVelocity
	}
	if l.MouseStick.Sensitivity <= 0 {
		l.MouseStick.Sensitivity = 1.4
	}
	if l.MouseStick.Decay <= 0 {
		l.MouseStick.Decay = 0.24
	}
	if l.MouseStick.Deadzone < 0 {
		l.MouseStick.Deadzone = 0
	}
	if l.MouseStick.Deadzone > 0.6 {
		l.MouseStick.Deadzone = 0.6
	}
	for i := range l.Bindings {
		l.Bindings[i].Input = strings.ToUpper(strings.TrimSpace(l.Bindings[i].Input))
		l.Bindings[i].Target = strings.ToUpper(strings.TrimSpace(l.Bindings[i].Target))
		if l.Bindings[i].Mode == "" {
			l.Bindings[i].Mode = ModeHold
		}
	}
}

// Validate verifies that the profile has valid targets, stick settings, and IDs.
func (p *Profile) Validate() error {
	if strings.TrimSpace(p.ID) == "" {
		return fmt.Errorf("profile id is required")
	}
	if strings.TrimSpace(p.Name) == "" {
		return fmt.Errorf("profile name is required")
	}
	if err := validateLayer("base", &p.Base); err != nil {
		return err
	}
	if err := validateLayer("shift", &p.Shift); err != nil {
		return err
	}
	return nil
}

func validateLayer(name string, l *LayerConfig) error {
	switch l.MouseStick.Target {
	case xbox.StickNone, xbox.StickLeft, xbox.StickRight:
	default:
		return fmt.Errorf("%s layer: invalid mouse stick target %q", name, l.MouseStick.Target)
	}
	switch l.MouseStick.Mode {
	case StickModeVelocity, StickModeDeflection:
	default:
		return fmt.Errorf("%s layer: invalid stick mode %q", name, l.MouseStick.Mode)
	}
	for _, b := range l.Bindings {
		if b.Input == "" {
			return fmt.Errorf("%s layer: binding has empty input", name)
		}
		if !xbox.IsValidTarget(b.Target) {
			return fmt.Errorf("%s layer: invalid Xbox target %q for input %q", name, b.Target, b.Input)
		}
		if b.Mode != ModeHold && b.Mode != ModeToggle {
			return fmt.Errorf("%s layer: invalid mode %q for input %q", name, b.Mode, b.Input)
		}
	}
	return nil
}

// Clone returns a deep copy of the profile.
func (p Profile) Clone() Profile {
	cp := p
	cp.Base.Bindings = append([]Binding(nil), p.Base.Bindings...)
	cp.Shift.Bindings = append([]Binding(nil), p.Shift.Bindings...)
	return cp
}

// LookupBinding finds the binding for an input ID in the layer.
func (l *LayerConfig) LookupBinding(input string) (Binding, bool) {
	for _, b := range l.Bindings {
		if b.Input == input && b.Target != xbox.TargetNone {
			return b, true
		}
	}
	return Binding{}, false
}
