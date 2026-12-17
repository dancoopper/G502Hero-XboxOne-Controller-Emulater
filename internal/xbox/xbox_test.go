package xbox

import "testing"

func TestClampingAndValidation(t *testing.T) {
	if got := ClampStick(50000); got != StickMax {
		t.Fatalf("ClampStick(50000) = %d, want %d", got, StickMax)
	}
	if got := ClampStick(-50000); got != StickMin {
		t.Fatalf("ClampStick(-50000) = %d, want %d", got, StickMin)
	}
	if got := ClampTrigger(2000); got != TriggerMax {
		t.Fatalf("ClampTrigger(2000) = %d, want %d", got, TriggerMax)
	}
	if TriggerMax != 1023 {
		t.Fatalf("TriggerMax = %d, want 1023 (10-bit Xbox One trigger)", TriggerMax)
	}
	if got := ClampTrigger(-10); got != TriggerMin {
		t.Fatalf("ClampTrigger(-10) = %d, want %d", got, TriggerMin)
	}

	for _, valid := range []string{TargetA, TargetRT, TargetDPadUp, TargetShiftLayer, TargetNone} {
		if !IsValidTarget(valid) {
			t.Errorf("expected %q to be valid target", valid)
		}
	}
	if IsValidTarget("INVALID_BUTTON") {
		t.Error("expected INVALID_BUTTON to be rejected")
	}
}

func TestSimulatedController(t *testing.T) {
	c := NewSimulatedController("")
	defer c.Close()

	want := State{A: true, RT: TriggerMax, LX: 12000, DPadY: -1}
	if err := c.Sync(want); err != nil {
		t.Fatalf("Sync failed: %v", err)
	}
	if got := c.State(); got != want {
		t.Fatalf("State() = %+v, want %+v", got, want)
	}
}
