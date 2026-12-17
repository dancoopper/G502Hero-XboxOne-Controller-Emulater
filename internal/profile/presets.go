package profile

import "g502-xbox/internal/xbox"

// BuiltInPresets returns the built-in Logitech G502 Hero profiles.
func BuiltInPresets() []Profile {
	presets := []Profile{
		{
			ID:            "g502-balanced",
			Name:          "G502 Hero — Balanced",
			Description:   "Covers a full Xbox controller out of the box. Hold G4 (Thumb Back) to activate Layer 2 (Right Stick + D-Pad + Triggers).",
			ScrollPulseMs: 90,
			BuiltIn:       true,
			Base: LayerConfig{
				MouseStick: MouseStickConfig{
					Target:      xbox.StickLeft,
					Mode:        StickModeVelocity,
					Sensitivity: 1.4,
					Decay:       0.22,
					Deadzone:    0.04,
				},
				Bindings: []Binding{
					{Input: "BTN_LEFT", Target: xbox.TargetA, Mode: ModeHold},
					{Input: "BTN_RIGHT", Target: xbox.TargetB, Mode: ModeHold},
					{Input: "BTN_MIDDLE", Target: xbox.TargetX, Mode: ModeHold},
					{Input: "BTN_EXTRA", Target: xbox.TargetY, Mode: ModeHold},
					{Input: "BTN_SIDE", Target: xbox.TargetShiftLayer, Mode: ModeHold},
					{Input: "WHEEL_UP", Target: xbox.TargetRB, Mode: ModeHold},
					{Input: "WHEEL_DOWN", Target: xbox.TargetLB, Mode: ModeHold},
					{Input: "WHEEL_LEFT", Target: xbox.TargetLT, Mode: ModeHold},
					{Input: "WHEEL_RIGHT", Target: xbox.TargetRT, Mode: ModeHold},
					{Input: "BTN_FORWARD", Target: xbox.TargetLS, Mode: ModeHold},
					{Input: "BTN_BACK", Target: xbox.TargetView, Mode: ModeHold},
					{Input: "BTN_TASK", Target: xbox.TargetMenu, Mode: ModeHold},
					{Input: "KEY_F13", Target: xbox.TargetGuide, Mode: ModeHold},
				},
			},
			Shift: LayerConfig{
				MouseStick: MouseStickConfig{
					Target:      xbox.StickRight,
					Mode:        StickModeVelocity,
					Sensitivity: 1.5,
					Decay:       0.25,
					Deadzone:    0.04,
				},
				Bindings: []Binding{
					{Input: "BTN_LEFT", Target: xbox.TargetLT, Mode: ModeHold},
					{Input: "BTN_RIGHT", Target: xbox.TargetRT, Mode: ModeHold},
					{Input: "BTN_MIDDLE", Target: xbox.TargetRS, Mode: ModeHold},
					{Input: "BTN_EXTRA", Target: xbox.TargetMenu, Mode: ModeHold},
					{Input: "WHEEL_UP", Target: xbox.TargetDPadUp, Mode: ModeHold},
					{Input: "WHEEL_DOWN", Target: xbox.TargetDPadDown, Mode: ModeHold},
					{Input: "WHEEL_LEFT", Target: xbox.TargetDPadLeft, Mode: ModeHold},
					{Input: "WHEEL_RIGHT", Target: xbox.TargetDPadRight, Mode: ModeHold},
					{Input: "BTN_FORWARD", Target: xbox.TargetView, Mode: ModeHold},
					{Input: "BTN_BACK", Target: xbox.TargetGuide, Mode: ModeHold},
				},
			},
		},
		{
			ID:            "g502-fps",
			Name:          "G502 Hero — FPS / Shooter",
			Description:   "Right Stick aim on the sensor, LMB/RMB as RT/LT triggers, side buttons for Jump/Reload. Hold Sniper (or bind Shift) for Left Stick & D-Pad.",
			ScrollPulseMs: 85,
			BuiltIn:       true,
			Base: LayerConfig{
				MouseStick: MouseStickConfig{
					Target:      xbox.StickRight,
					Mode:        StickModeVelocity,
					Sensitivity: 1.6,
					Decay:       0.28,
					Deadzone:    0.03,
				},
				Bindings: []Binding{
					{Input: "BTN_LEFT", Target: xbox.TargetRT, Mode: ModeHold},
					{Input: "BTN_RIGHT", Target: xbox.TargetLT, Mode: ModeHold},
					{Input: "BTN_MIDDLE", Target: xbox.TargetRS, Mode: ModeHold},
					{Input: "BTN_EXTRA", Target: xbox.TargetA, Mode: ModeHold},
					{Input: "BTN_SIDE", Target: xbox.TargetX, Mode: ModeHold},
					{Input: "WHEEL_UP", Target: xbox.TargetY, Mode: ModeHold},
					{Input: "WHEEL_DOWN", Target: xbox.TargetB, Mode: ModeHold},
					{Input: "WHEEL_LEFT", Target: xbox.TargetLB, Mode: ModeHold},
					{Input: "WHEEL_RIGHT", Target: xbox.TargetRB, Mode: ModeHold},
					{Input: "BTN_FORWARD", Target: xbox.TargetShiftLayer, Mode: ModeHold},
					{Input: "BTN_BACK", Target: xbox.TargetView, Mode: ModeHold},
					{Input: "BTN_TASK", Target: xbox.TargetMenu, Mode: ModeHold},
				},
			},
			Shift: LayerConfig{
				MouseStick: MouseStickConfig{
					Target:      xbox.StickLeft,
					Mode:        StickModeVelocity,
					Sensitivity: 1.4,
					Decay:       0.22,
					Deadzone:    0.04,
				},
				Bindings: []Binding{
					{Input: "BTN_LEFT", Target: xbox.TargetLS, Mode: ModeHold},
					{Input: "BTN_RIGHT", Target: xbox.TargetMenu, Mode: ModeHold},
					{Input: "BTN_MIDDLE", Target: xbox.TargetGuide, Mode: ModeHold},
					{Input: "WHEEL_UP", Target: xbox.TargetDPadUp, Mode: ModeHold},
					{Input: "WHEEL_DOWN", Target: xbox.TargetDPadDown, Mode: ModeHold},
					{Input: "WHEEL_LEFT", Target: xbox.TargetDPadLeft, Mode: ModeHold},
					{Input: "WHEEL_RIGHT", Target: xbox.TargetDPadRight, Mode: ModeHold},
				},
			},
		},
		{
			ID:            "g502-platformer",
			Name:          "G502 Hero — Platformer / Racing",
			Description:   "Virtual deflection Left Stick (holds steering/tilt position), Middle Click re-centers stick, LMB=A, RMB=B, tilt wheel=D-Pad Left/Right.",
			ScrollPulseMs: 100,
			BuiltIn:       true,
			Base: LayerConfig{
				MouseStick: MouseStickConfig{
					Target:      xbox.StickLeft,
					Mode:        StickModeDeflection,
					Sensitivity: 1.2,
					Decay:       0.15,
					Deadzone:    0.03,
				},
				Bindings: []Binding{
					{Input: "BTN_LEFT", Target: xbox.TargetA, Mode: ModeHold},
					{Input: "BTN_RIGHT", Target: xbox.TargetB, Mode: ModeHold},
					{Input: "BTN_MIDDLE", Target: xbox.TargetCenterSticks, Mode: ModeHold},
					{Input: "BTN_EXTRA", Target: xbox.TargetX, Mode: ModeHold},
					{Input: "BTN_SIDE", Target: xbox.TargetY, Mode: ModeHold},
					{Input: "WHEEL_UP", Target: xbox.TargetRB, Mode: ModeHold},
					{Input: "WHEEL_DOWN", Target: xbox.TargetLB, Mode: ModeHold},
					{Input: "WHEEL_LEFT", Target: xbox.TargetDPadLeft, Mode: ModeHold},
					{Input: "WHEEL_RIGHT", Target: xbox.TargetDPadRight, Mode: ModeHold},
					{Input: "BTN_FORWARD", Target: xbox.TargetShiftLayer, Mode: ModeHold},
					{Input: "BTN_BACK", Target: xbox.TargetView, Mode: ModeHold},
					{Input: "BTN_TASK", Target: xbox.TargetMenu, Mode: ModeHold},
				},
			},
			Shift: LayerConfig{
				MouseStick: MouseStickConfig{
					Target:      xbox.StickRight,
					Mode:        StickModeVelocity,
					Sensitivity: 1.4,
					Decay:       0.25,
					Deadzone:    0.04,
				},
				Bindings: []Binding{
					{Input: "BTN_LEFT", Target: xbox.TargetRT, Mode: ModeHold},
					{Input: "BTN_RIGHT", Target: xbox.TargetLT, Mode: ModeHold},
					{Input: "WHEEL_UP", Target: xbox.TargetDPadUp, Mode: ModeHold},
					{Input: "WHEEL_DOWN", Target: xbox.TargetDPadDown, Mode: ModeHold},
				},
			},
		},
	}

	for i := range presets {
		presets[i].Normalize()
	}
	return presets
}
