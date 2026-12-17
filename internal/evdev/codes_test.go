package evdev

import "testing"

func TestKeyCodeRoundTrip(t *testing.T) {
	cases := []struct {
		code uint16
		name string
	}{
		{BtnLeft, "BTN_LEFT"},
		{BtnRight, "BTN_RIGHT"},
		{BtnMiddle, "BTN_MIDDLE"},
		{BtnSide, "BTN_SIDE"},
		{BtnExtra, "BTN_EXTRA"},
		{BtnForward, "BTN_FORWARD"},
		{BtnBack, "BTN_BACK"},
		{BtnTask, "BTN_TASK"},
		{183, "KEY_F13"},
		{57, "KEY_SPACE"},
		{0x125, "BTN_0x125"},
		{240, "KEY_240"},
	}

	for _, tc := range cases {
		gotName := KeyCodeName(tc.code)
		if gotName != tc.name {
			t.Errorf("KeyCodeName(0x%x) = %q, want %q", tc.code, gotName, tc.name)
		}
		gotCode, ok := ParseKeyCode(tc.name)
		if !ok || gotCode != tc.code {
			t.Errorf("ParseKeyCode(%q) = (0x%x, %v), want (0x%x, true)", tc.name, gotCode, ok, tc.code)
		}
	}
}

func TestIsG502Device(t *testing.T) {
	if !IsG502Device(VendorLogitech, ProductG502Hero, "Logitech USB Receiver") {
		t.Fatal("expected G502 Hero VID/PID to be recognized")
	}
	if !IsG502Device(0, 0, "Logitech G502 HERO Gaming Mouse Keyboard") {
		t.Fatal("expected G502 name match to be recognized")
	}
	if IsG502Device(VendorLogitech, 0xc077, "Logitech M105 Optical Mouse") {
		t.Fatal("did not expect generic Logitech mouse to be recognized as G502")
	}
}
