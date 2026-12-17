package evdev

import (
	"fmt"
	"strconv"
	"strings"
)

// Linux input event types (from linux/input-event-codes.h).
const (
	EvSyn uint16 = 0x00
	EvKey uint16 = 0x01
	EvRel uint16 = 0x02
	EvAbs uint16 = 0x03
	EvMsc uint16 = 0x04
)

// Linux SYN codes.
const (
	SynReport uint16 = 0x00
)

// Linux relative axis codes.
const (
	RelX         uint16 = 0x00
	RelY         uint16 = 0x01
	RelZ         uint16 = 0x02
	RelHWheel    uint16 = 0x06
	RelDial      uint16 = 0x07
	RelWheel     uint16 = 0x08
	RelWheelHi   uint16 = 0x0b
	RelHWheelHi  uint16 = 0x0c
)

// Linux mouse button codes.
const (
	BtnMouse   uint16 = 0x110
	BtnLeft    uint16 = 0x110
	BtnRight   uint16 = 0x111
	BtnMiddle  uint16 = 0x112
	BtnSide    uint16 = 0x113
	BtnExtra   uint16 = 0x114
	BtnForward uint16 = 0x115
	BtnBack    uint16 = 0x116
	BtnTask    uint16 = 0x117
)

// Synthetic input IDs for scroll wheel directions (derived from REL_WHEEL / REL_HWHEEL).
const (
	InputWheelUp    = "WHEEL_UP"
	InputWheelDown  = "WHEEL_DOWN"
	InputWheelLeft  = "WHEEL_LEFT"
	InputWheelRight = "WHEEL_RIGHT"
)

// Common Logitech G502 USB IDs.
const (
	VendorLogitech         uint16 = 0x046d
	ProductG502Hero        uint16 = 0xc08b
	ProductG502HeroSE      uint16 = 0xc08d
	ProductG502ProteusCore uint16 = 0xc07d
	ProductG502ProteusSpec uint16 = 0xc332
	ProductG502Lightspeed  uint16 = 0xc08f
	ProductG502X           uint16 = 0xc099
	ProductG502XPlus       uint16 = 0xc09d
)

// G502Control describes a physical control on the Logitech G502 Hero for UI presentation.
type G502Control struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	G502Name    string `json:"g502Name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	SVGId       string `json:"svgId"`
}

// G502Controls lists the primary Logitech G502 Hero buttons and wheel actions.
var G502Controls = []G502Control{
	{ID: "BTN_LEFT", Label: "Left Click", G502Name: "G1 (Left Click)", Category: "Primary", Description: "Main left mouse button", SVGId: "g502-lmb"},
	{ID: "BTN_RIGHT", Label: "Right Click", G502Name: "G2 (Right Click)", Category: "Primary", Description: "Main right mouse button", SVGId: "g502-rmb"},
	{ID: "BTN_MIDDLE", Label: "Middle Click", G502Name: "G3 (Wheel Click)", Category: "Wheel", Description: "Scroll wheel click", SVGId: "g502-mmb"},
	{ID: "WHEEL_UP", Label: "Scroll Up", G502Name: "Wheel Up", Category: "Wheel", Description: "Scroll wheel notch up (pulsed)", SVGId: "g502-wheel-up"},
	{ID: "WHEEL_DOWN", Label: "Scroll Down", G502Name: "Wheel Down", Category: "Wheel", Description: "Scroll wheel notch down (pulsed)", SVGId: "g502-wheel-down"},
	{ID: "WHEEL_LEFT", Label: "Wheel Tilt Left", G502Name: "Wheel Tilt Left", Category: "Wheel", Description: "Push scroll wheel left (pulsed)", SVGId: "g502-wheel-left"},
	{ID: "WHEEL_RIGHT", Label: "Wheel Tilt Right", G502Name: "Wheel Tilt Right", Category: "Wheel", Description: "Push scroll wheel right (pulsed)", SVGId: "g502-wheel-right"},
	{ID: "BTN_SIDE", Label: "Thumb Back", G502Name: "G4 (Thumb Back)", Category: "Thumb", Description: "Rear thumb side button", SVGId: "g502-g4"},
	{ID: "BTN_EXTRA", Label: "Thumb Forward", G502Name: "G5 (Thumb Forward)", Category: "Thumb", Description: "Front thumb side button", SVGId: "g502-g5"},
	{ID: "BTN_FORWARD", Label: "Sniper / DPI Shift", G502Name: "Sniper (Thumb Target)", Category: "Thumb", Description: "Thumb sniper button (assign BTN_FORWARD or a key in Piper)", SVGId: "g502-sniper"},
	{ID: "BTN_BACK", Label: "G7 (DPI Down)", G502Name: "G7 (Index Rear)", Category: "Index", Description: "Index rear button (assign BTN_BACK or a key in Piper)", SVGId: "g502-g7"},
	{ID: "BTN_TASK", Label: "G8 (DPI Up)", G502Name: "G8 (Index Front)", Category: "Index", Description: "Index front button (assign BTN_TASK or a key in Piper)", SVGId: "g502-g8"},
	{ID: "KEY_F13", Label: "G9 / Custom F13", G502Name: "G9 (Top Center / Piper)", Category: "Extra", Description: "Extra programmable button mapped via Piper/onboard profile", SVGId: "g502-g9"},
}

// keyCodeNames maps Linux EV_KEY codes to canonical names.
var keyCodeNames = map[uint16]string{
	// Mouse buttons
	BtnLeft:    "BTN_LEFT",
	BtnRight:   "BTN_RIGHT",
	BtnMiddle:  "BTN_MIDDLE",
	BtnSide:    "BTN_SIDE",
	BtnExtra:   "BTN_EXTRA",
	BtnForward: "BTN_FORWARD",
	BtnBack:    "BTN_BACK",
	BtnTask:    "BTN_TASK",

	// Common keyboard keys (useful when G502 onboard memory maps G7/G8/G9/Sniper to keys)
	1:   "KEY_ESC",
	2:   "KEY_1",
	3:   "KEY_2",
	4:   "KEY_3",
	5:   "KEY_4",
	6:   "KEY_5",
	7:   "KEY_6",
	8:   "KEY_7",
	9:   "KEY_8",
	10:  "KEY_9",
	11:  "KEY_0",
	12:  "KEY_MINUS",
	13:  "KEY_EQUAL",
	14:  "KEY_BACKSPACE",
	15:  "KEY_TAB",
	16:  "KEY_Q",
	17:  "KEY_W",
	18:  "KEY_E",
	19:  "KEY_R",
	20:  "KEY_T",
	21:  "KEY_Y",
	22:  "KEY_U",
	23:  "KEY_I",
	24:  "KEY_O",
	25:  "KEY_P",
	28:  "KEY_ENTER",
	29:  "KEY_LEFTCTRL",
	30:  "KEY_A",
	31:  "KEY_S",
	32:  "KEY_D",
	33:  "KEY_F",
	34:  "KEY_G",
	35:  "KEY_H",
	36:  "KEY_J",
	37:  "KEY_K",
	38:  "KEY_L",
	42:  "KEY_LEFTSHIFT",
	44:  "KEY_Z",
	45:  "KEY_X",
	46:  "KEY_C",
	47:  "KEY_V",
	48:  "KEY_B",
	49:  "KEY_N",
	50:  "KEY_M",
	54:  "KEY_RIGHTSHIFT",
	56:  "KEY_LEFTALT",
	57:  "KEY_SPACE",
	59:  "KEY_F1",
	60:  "KEY_F2",
	61:  "KEY_F3",
	62:  "KEY_F4",
	63:  "KEY_F5",
	64:  "KEY_F6",
	65:  "KEY_F7",
	66:  "KEY_F8",
	67:  "KEY_F9",
	68:  "KEY_F10",
	87:  "KEY_F11",
	88:  "KEY_F12",
	97:  "KEY_RIGHTCTRL",
	100: "KEY_RIGHTALT",
	102: "KEY_HOME",
	103: "KEY_UP",
	104: "KEY_PAGEUP",
	105: "KEY_LEFT",
	106: "KEY_RIGHT",
	107: "KEY_END",
	108: "KEY_DOWN",
	109: "KEY_PAGEDOWN",
	110: "KEY_INSERT",
	111: "KEY_DELETE",
	113: "KEY_MUTE",
	114: "KEY_VOLUMEDOWN",
	115: "KEY_VOLUMEUP",
	125: "KEY_LEFTMETA",
	183: "KEY_F13",
	184: "KEY_F14",
	185: "KEY_F15",
	186: "KEY_F16",
	187: "KEY_F17",
	188: "KEY_F18",
	189: "KEY_F19",
	190: "KEY_F20",
	191: "KEY_F21",
	192: "KEY_F22",
	193: "KEY_F23",
	194: "KEY_F24",
}

var nameToKeyCode map[string]uint16

func init() {
	nameToKeyCode = make(map[string]uint16, len(keyCodeNames))
	for code, name := range keyCodeNames {
		nameToKeyCode[name] = code
	}
}

// KeyCodeName returns the canonical name for a Linux EV_KEY code.
func KeyCodeName(code uint16) string {
	if name, ok := keyCodeNames[code]; ok {
		return name
	}
	if code >= 0x100 && code < 0x160 {
		return fmt.Sprintf("BTN_0x%03x", code)
	}
	return fmt.Sprintf("KEY_%d", code)
}

// ParseKeyCode resolves a canonical key/button name back to its Linux EV_KEY code.
// Returns (0, false) for synthetic wheel inputs or unrecognized names.
func ParseKeyCode(name string) (uint16, bool) {
	upper := strings.ToUpper(strings.TrimSpace(name))
	if code, ok := nameToKeyCode[upper]; ok {
		return code, true
	}
	if strings.HasPrefix(upper, "BTN_0X") {
		v, err := strconv.ParseUint(strings.TrimPrefix(upper, "BTN_0X"), 16, 16)
		if err == nil {
			return uint16(v), true
		}
	}
	if strings.HasPrefix(upper, "KEY_") {
		v, err := strconv.ParseUint(strings.TrimPrefix(upper, "KEY_"), 10, 16)
		if err == nil {
			return uint16(v), true
		}
	}
	return 0, false
}

// IsWheelInput reports whether an input ID is one of the synthetic scroll wheel inputs.
func IsWheelInput(id string) bool {
	switch strings.ToUpper(strings.TrimSpace(id)) {
	case InputWheelUp, InputWheelDown, InputWheelLeft, InputWheelRight:
		return true
	default:
		return false
	}
}

// IsG502Device returns true if the USB vendor/product IDs or device name indicate a Logitech G502.
func IsG502Device(vendor, product uint16, name string) bool {
	if vendor == VendorLogitech {
		switch product {
		case ProductG502Hero,
			ProductG502HeroSE,
			ProductG502ProteusCore,
			ProductG502ProteusSpec,
			ProductG502Lightspeed,
			ProductG502X,
			ProductG502XPlus:
			return true
		}
	}
	lower := strings.ToLower(name)
	return strings.Contains(lower, "g502")
}

// FriendlyInputLabel returns a human-friendly label for an input ID.
func FriendlyInputLabel(id string) string {
	for _, c := range G502Controls {
		if c.ID == id {
			return c.G502Name
		}
	}
	return id
}
