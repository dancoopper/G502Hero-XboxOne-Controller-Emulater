package xbox

// Canonical Xbox controller target identifiers used in remap profiles and API.
const (
	TargetNone = ""

	// Face buttons
	TargetA = "A"
	TargetB = "B"
	TargetX = "X"
	TargetY = "Y"

	// Bumpers & Triggers
	TargetLB = "LB"
	TargetRB = "RB"
	TargetLT = "LT"
	TargetRT = "RT"

	// Stick clicks
	TargetLS = "LS"
	TargetRS = "RS"

	// Menu / system buttons
	TargetView  = "VIEW"
	TargetMenu  = "MENU"
	TargetGuide = "GUIDE"

	// D-Pad
	TargetDPadUp    = "DPAD_UP"
	TargetDPadDown  = "DPAD_DOWN"
	TargetDPadLeft  = "DPAD_LEFT"
	TargetDPadRight = "DPAD_RIGHT"

	// Digital stick directions (useful for binding buttons/tilt wheel to stick axes)
	TargetLSUp    = "LS_UP"
	TargetLSDown  = "LS_DOWN"
	TargetLSLeft  = "LS_LEFT"
	TargetLSRight = "LS_RIGHT"
	TargetRSUp    = "RS_UP"
	TargetRSDown  = "RS_DOWN"
	TargetRSLeft  = "RS_LEFT"
	TargetRSRight = "RS_RIGHT"

	// Special remapper actions
	TargetShiftLayer   = "SHIFT_LAYER"
	TargetShiftToggle  = "SHIFT_TOGGLE"
	TargetCenterSticks = "CENTER_STICKS"
)

// StickTarget selects which Xbox analog stick mouse movement drives.
type StickTarget string

const (
	StickNone  StickTarget = "NONE"
	StickLeft  StickTarget = "LEFT_STICK"
	StickRight StickTarget = "RIGHT_STICK"
)

// Linux input event codes for a standard Xbox One controller (xpad XTYPE_XBOXONE convention).
const (
	EvSyn uint16 = 0x00
	EvKey uint16 = 0x01
	EvAbs uint16 = 0x03

	SynReport uint16 = 0x00

	BtnSouth  uint16 = 0x130 // A
	BtnEast   uint16 = 0x131 // B
	BtnNorth  uint16 = 0x133 // X (xpad maps BTN_X = 0x133)
	BtnWest   uint16 = 0x134 // Y (xpad maps BTN_Y = 0x134)
	BtnTL     uint16 = 0x136 // LB
	BtnTR     uint16 = 0x137 // RB
	BtnSelect uint16 = 0x13a // View
	BtnStart  uint16 = 0x13b // Menu
	BtnMode   uint16 = 0x13c // Xbox Guide
	BtnThumbL uint16 = 0x13d // Left Stick Click
	BtnThumbR uint16 = 0x13e // Right Stick Click

	AbsX     uint16 = 0x00 // Left Stick X (-32768..32767)
	AbsY     uint16 = 0x01 // Left Stick Y (-32768..32767)
	AbsZ     uint16 = 0x02 // Left Trigger (0..1023, 10-bit Xbox One)
	AbsRX    uint16 = 0x03 // Right Stick X (-32768..32767)
	AbsRY    uint16 = 0x04 // Right Stick Y (-32768..32767)
	AbsRZ    uint16 = 0x05 // Right Trigger (0..1023, 10-bit Xbox One)
	AbsHat0X uint16 = 0x10 // D-Pad X (-1..1)
	AbsHat0Y uint16 = 0x11 // D-Pad Y (-1..1)
)

const (
	StickMin   int32 = -32768
	StickMax   int32 = 32767
	TriggerMin int32 = 0
	TriggerMax int32 = 1023
)

// ControlInfo describes a selectable Xbox target for the UI.
type ControlInfo struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Category string `json:"category"`
	SVGId    string `json:"svgId,omitempty"`
}

// Controls lists all supported Xbox targets in display order.
var Controls = []ControlInfo{
	{ID: TargetA, Label: "A Button", Category: "Face", SVGId: "xb-a"},
	{ID: TargetB, Label: "B Button", Category: "Face", SVGId: "xb-b"},
	{ID: TargetX, Label: "X Button", Category: "Face", SVGId: "xb-x"},
	{ID: TargetY, Label: "Y Button", Category: "Face", SVGId: "xb-y"},

	{ID: TargetLB, Label: "LB (Left Bumper)", Category: "Shoulders", SVGId: "xb-lb"},
	{ID: TargetRB, Label: "RB (Right Bumper)", Category: "Shoulders", SVGId: "xb-rb"},
	{ID: TargetLT, Label: "LT (Left Trigger)", Category: "Shoulders", SVGId: "xb-lt"},
	{ID: TargetRT, Label: "RT (Right Trigger)", Category: "Shoulders", SVGId: "xb-rt"},

	{ID: TargetDPadUp, Label: "D-Pad Up", Category: "D-Pad", SVGId: "xb-dpad-up"},
	{ID: TargetDPadDown, Label: "D-Pad Down", Category: "D-Pad", SVGId: "xb-dpad-down"},
	{ID: TargetDPadLeft, Label: "D-Pad Left", Category: "D-Pad", SVGId: "xb-dpad-left"},
	{ID: TargetDPadRight, Label: "D-Pad Right", Category: "D-Pad", SVGId: "xb-dpad-right"},

	{ID: TargetLS, Label: "LS (Left Stick Click)", Category: "Sticks", SVGId: "xb-ls"},
	{ID: TargetRS, Label: "RS (Right Stick Click)", Category: "Sticks", SVGId: "xb-rs"},
	{ID: TargetView, Label: "View / Back", Category: "Menu", SVGId: "xb-view"},
	{ID: TargetMenu, Label: "Menu / Start", Category: "Menu", SVGId: "xb-menu"},
	{ID: TargetGuide, Label: "Xbox Guide", Category: "Menu", SVGId: "xb-guide"},

	{ID: TargetLSUp, Label: "Left Stick Up", Category: "Stick Directions", SVGId: "xb-ls"},
	{ID: TargetLSDown, Label: "Left Stick Down", Category: "Stick Directions", SVGId: "xb-ls"},
	{ID: TargetLSLeft, Label: "Left Stick Left", Category: "Stick Directions", SVGId: "xb-ls"},
	{ID: TargetLSRight, Label: "Left Stick Right", Category: "Stick Directions", SVGId: "xb-ls"},
	{ID: TargetRSUp, Label: "Right Stick Up", Category: "Stick Directions", SVGId: "xb-rs"},
	{ID: TargetRSDown, Label: "Right Stick Down", Category: "Stick Directions", SVGId: "xb-rs"},
	{ID: TargetRSLeft, Label: "Right Stick Left", Category: "Stick Directions", SVGId: "xb-rs"},
	{ID: TargetRSRight, Label: "Right Stick Right", Category: "Stick Directions", SVGId: "xb-rs"},

	{ID: TargetShiftLayer, Label: "Hold Shift (Layer 2)", Category: "Special"},
	{ID: TargetShiftToggle, Label: "Toggle Shift (Layer 2)", Category: "Special"},
	{ID: TargetCenterSticks, Label: "Re-center Analog Sticks", Category: "Special"},
}

var validTargets map[string]bool

func init() {
	validTargets = make(map[string]bool, len(Controls)+1)
	validTargets[TargetNone] = true
	for _, c := range Controls {
		validTargets[c.ID] = true
	}
}

// IsValidTarget reports whether id is a valid Xbox target or special action.
func IsValidTarget(id string) bool {
	return validTargets[id]
}

// State captures the complete instantaneous state of an Xbox One controller.
type State struct {
	A     bool `json:"A"`
	B     bool `json:"B"`
	X     bool `json:"X"`
	Y     bool `json:"Y"`
	LB    bool `json:"LB"`
	RB    bool `json:"RB"`
	LS    bool `json:"LS"`
	RS    bool `json:"RS"`
	View  bool `json:"VIEW"`
	Menu  bool `json:"MENU"`
	Guide bool `json:"GUIDE"`

	LT int32 `json:"LT"` // 0..1023
	RT int32 `json:"RT"` // 0..1023

	LX int32 `json:"LX"` // -32768..32767
	LY int32 `json:"LY"` // -32768..32767
	RX int32 `json:"RX"` // -32768..32767
	RY int32 `json:"RY"` // -32768..32767

	DPadX int32 `json:"DPAD_X"` // -1, 0, 1
	DPadY int32 `json:"DPAD_Y"` // -1, 0, 1
}

// ClampStick clamps an integer to the Xbox One signed 16-bit axis range.
func ClampStick(v int32) int32 {
	if v < StickMin {
		return StickMin
	}
	if v > StickMax {
		return StickMax
	}
	return v
}

// ClampTrigger clamps an integer to the Xbox One 10-bit trigger range (0..1023).
func ClampTrigger(v int32) int32 {
	if v < TriggerMin {
		return TriggerMin
	}
	if v > TriggerMax {
		return TriggerMax
	}
	return v
}
