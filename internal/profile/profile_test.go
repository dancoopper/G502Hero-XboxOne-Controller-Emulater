package profile

import (
	"testing"

	"g502-xbox/internal/xbox"
)

func TestBuiltInPresetsValid(t *testing.T) {
	presets := BuiltInPresets()
	if len(presets) < 3 {
		t.Fatalf("expected at least 3 built-in presets, got %d", len(presets))
	}
	for _, p := range presets {
		if err := p.Validate(); err != nil {
			t.Errorf("preset %q failed validation: %v", p.ID, err)
		}
	}
}

func TestStoreCRUDAndPresetReset(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	// Save a custom profile
	custom := Profile{
		Name: "Halo G502",
		Base: LayerConfig{
			MouseStick: MouseStickConfig{Target: xbox.StickRight, Mode: StickModeVelocity, Sensitivity: 1.8},
			Bindings:   []Binding{{Input: "BTN_LEFT", Target: xbox.TargetRT}},
		},
		Shift: LayerConfig{
			MouseStick: MouseStickConfig{Target: xbox.StickLeft, Mode: StickModeVelocity, Sensitivity: 1.2},
		},
	}
	saved, err := store.Save(custom)
	if err != nil {
		t.Fatalf("Save custom failed: %v", err)
	}
	if saved.ID != "halo-g502" {
		t.Fatalf("expected sanitized ID halo-g502, got %q", saved.ID)
	}

	// Reload from disk to verify persistence
	store2, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore reload failed: %v", err)
	}
	got, ok := store2.Get("halo-g502")
	if !ok || got.Name != "Halo G502" {
		t.Fatalf("reloaded profile missing or mismatched: ok=%v, got=%+v", ok, got)
	}

	// Override built-in preset and then reset it
	bal, _ := store2.Get("g502-balanced")
	bal.ScrollPulseMs = 250
	if _, err := store2.Save(bal); err != nil {
		t.Fatalf("Save built-in override failed: %v", err)
	}
	reset, err := store2.Delete("g502-balanced")
	if err != nil || !reset {
		t.Fatalf("expected reset=true, err=nil; got reset=%v, err=%v", reset, err)
	}
	balAfter, _ := store2.Get("g502-balanced")
	if balAfter.ScrollPulseMs != 90 {
		t.Fatalf("expected preset reset to 90ms, got %d", balAfter.ScrollPulseMs)
	}

	// Delete custom profile
	reset, err = store2.Delete("halo-g502")
	if err != nil || reset {
		t.Fatalf("expected custom delete reset=false, err=nil; got reset=%v, err=%v", reset, err)
	}
	if _, ok := store2.Get("halo-g502"); ok {
		t.Fatal("expected custom profile to be deleted")
	}
}
