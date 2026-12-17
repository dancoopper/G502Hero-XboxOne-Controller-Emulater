//go:build linux

package xbox

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"syscall"
	"unsafe"
)

const (
	busUSB            uint16 = 0x03
	vendorMicrosoft   uint16 = 0x045e
	productXboxOnePad uint16 = 0x02ea // Microsoft Xbox One S Controller
	versionXboxOnePad uint16 = 0x0301
	defaultDeviceName        = "Microsoft X-Box One S pad"
	uinputMaxNameSize        = 80
)

const (
	iocNone  = 0
	iocWrite = 1
)

func ioc(dir, typ, nr, size uintptr) uintptr {
	return (dir << 30) | (size << 16) | (typ << 8) | nr
}

type inputID struct {
	Bustype uint16
	Vendor  uint16
	Product uint16
	Version uint16
}

type uinputSetup struct {
	ID           inputID
	Name         [uinputMaxNameSize]byte
	FFEffectsMax uint32
}

type inputAbsInfo struct {
	Value      int32
	Minimum    int32
	Maximum    int32
	Fuzz       int32
	Flat       int32
	Resolution int32
}

type uinputAbsSetup struct {
	Code    uint16
	_       uint16 // explicit padding to match C 4-byte alignment of input_absinfo
	AbsInfo inputAbsInfo
}

type linuxInputEvent struct {
	Time  syscall.Timeval
	Type  uint16
	Code  uint16
	Value int32
}

var (
	uiDevCreate  = ioc(iocNone, 'U', 1, 0)
	uiDevDestroy = ioc(iocNone, 'U', 2, 0)
	uiDevSetup   = ioc(iocWrite, 'U', 3, unsafe.Sizeof(uinputSetup{}))
	uiAbsSetup   = ioc(iocWrite, 'U', 4, unsafe.Sizeof(uinputAbsSetup{}))
	uiSetEvBit   = ioc(iocWrite, 'U', 100, 4)
	uiSetKeyBit  = ioc(iocWrite, 'U', 101, 4)
	uiSetAbsBit  = ioc(iocWrite, 'U', 103, 4)
)

func ioctl(fd int, req, arg uintptr) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), req, arg)
	if errno != 0 {
		return errno
	}
	return nil
}

// UInputStatus reports whether /dev/uinput is accessible on this Linux host.
func UInputStatus() (bool, string) {
	paths := []string{"/dev/uinput", "/dev/input/uinput"}
	var lastErr error
	for _, p := range paths {
		fd, err := syscall.Open(p, syscall.O_WRONLY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
		if err == nil {
			_ = syscall.Close(fd)
			return true, p
		}
		lastErr = err
	}
	if errors.Is(lastErr, os.ErrPermission) || errors.Is(lastErr, syscall.EACCES) {
		return false, "permission denied opening /dev/uinput (run scripts/setup-udev.sh or check uinput group)"
	}
	return false, fmt.Sprintf("cannot open /dev/uinput: %v (try: sudo modprobe uinput)", lastErr)
}

// UInputController emits events to a Linux kernel /dev/uinput virtual Xbox One gamepad.
type UInputController struct {
	mu     sync.Mutex
	fd     int
	name   string
	state  State
	closed bool
}

// NewUInputController creates and registers a virtual Xbox One controller via /dev/uinput.
func NewUInputController(name string) (*UInputController, error) {
	if name == "" {
		name = defaultDeviceName
	}

	var fd int
	var err error
	for _, p := range []string{"/dev/uinput", "/dev/input/uinput"} {
		fd, err = syscall.Open(p, syscall.O_WRONLY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("open /dev/uinput: %w (ensure uinput module is loaded and udev rules grant access)", err)
	}

	fail := func(step string, e error) (*UInputController, error) {
		_ = syscall.Close(fd)
		return nil, fmt.Errorf("uinput %s: %w", step, e)
	}

	// Enable event types.
	for _, ev := range []uint16{EvSyn, EvKey, EvAbs} {
		if err := ioctl(fd, uiSetEvBit, uintptr(ev)); err != nil {
			return fail("UI_SET_EVBIT", err)
		}
	}

	// Enable Xbox One buttons.
	buttons := []uint16{
		BtnSouth, BtnEast, BtnNorth, BtnWest,
		BtnTL, BtnTR,
		BtnSelect, BtnStart, BtnMode,
		BtnThumbL, BtnThumbR,
	}
	for _, btn := range buttons {
		if err := ioctl(fd, uiSetKeyBit, uintptr(btn)); err != nil {
			return fail("UI_SET_KEYBIT", err)
		}
	}

	// Configure Xbox One analog sticks, 10-bit triggers (0..1023), and D-pad hat axes.
	axes := []uinputAbsSetup{
		{Code: AbsX, AbsInfo: inputAbsInfo{Minimum: StickMin, Maximum: StickMax, Fuzz: 16, Flat: 128}},
		{Code: AbsY, AbsInfo: inputAbsInfo{Minimum: StickMin, Maximum: StickMax, Fuzz: 16, Flat: 128}},
		{Code: AbsZ, AbsInfo: inputAbsInfo{Minimum: TriggerMin, Maximum: TriggerMax}},
		{Code: AbsRX, AbsInfo: inputAbsInfo{Minimum: StickMin, Maximum: StickMax, Fuzz: 16, Flat: 128}},
		{Code: AbsRY, AbsInfo: inputAbsInfo{Minimum: StickMin, Maximum: StickMax, Fuzz: 16, Flat: 128}},
		{Code: AbsRZ, AbsInfo: inputAbsInfo{Minimum: TriggerMin, Maximum: TriggerMax}},
		{Code: AbsHat0X, AbsInfo: inputAbsInfo{Minimum: -1, Maximum: 1}},
		{Code: AbsHat0Y, AbsInfo: inputAbsInfo{Minimum: -1, Maximum: 1}},
	}
	for i := range axes {
		if err := ioctl(fd, uiSetAbsBit, uintptr(axes[i].Code)); err != nil {
			return fail("UI_SET_ABSBIT", err)
		}
		if err := ioctl(fd, uiAbsSetup, uintptr(unsafe.Pointer(&axes[i]))); err != nil {
			return fail("UI_ABS_SETUP", err)
		}
	}

	// Configure virtual USB device identity (Microsoft Xbox One S Controller).
	var setup uinputSetup
	setup.ID = inputID{
		Bustype: busUSB,
		Vendor:  vendorMicrosoft,
		Product: productXboxOnePad,
		Version: versionXboxOnePad,
	}
	copy(setup.Name[:uinputMaxNameSize-1], name)

	if err := ioctl(fd, uiDevSetup, uintptr(unsafe.Pointer(&setup))); err != nil {
		return fail("UI_DEV_SETUP", err)
	}
	if err := ioctl(fd, uiDevCreate, 0); err != nil {
		return fail("UI_DEV_CREATE", err)
	}

	return &UInputController{
		fd:   fd,
		name: name,
	}, nil
}

func boolToInt32(b bool) int32 {
	if b {
		return 1
	}
	return 0
}

// Sync diffs next against the previously emitted State and writes only changed events + SYN_REPORT.
func (c *UInputController) Sync(next State) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return errors.New("uinput controller is closed")
	}

	next.LT = ClampTrigger(next.LT)
	next.RT = ClampTrigger(next.RT)
	next.LX = ClampStick(next.LX)
	next.LY = ClampStick(next.LY)
	next.RX = ClampStick(next.RX)
	next.RY = ClampStick(next.RY)

	prev := c.state
	var batch [20]linuxInputEvent
	n := 0

	addKey := func(code uint16, oldVal, newVal bool) {
		if oldVal != newVal {
			batch[n] = linuxInputEvent{Type: EvKey, Code: code, Value: boolToInt32(newVal)}
			n++
		}
	}
	addAbs := func(code uint16, oldVal, newVal int32) {
		if oldVal != newVal {
			batch[n] = linuxInputEvent{Type: EvAbs, Code: code, Value: newVal}
			n++
		}
	}

	addKey(BtnSouth, prev.A, next.A)
	addKey(BtnEast, prev.B, next.B)
	addKey(BtnNorth, prev.X, next.X)
	addKey(BtnWest, prev.Y, next.Y)
	addKey(BtnTL, prev.LB, next.LB)
	addKey(BtnTR, prev.RB, next.RB)
	addKey(BtnThumbL, prev.LS, next.LS)
	addKey(BtnThumbR, prev.RS, next.RS)
	addKey(BtnSelect, prev.View, next.View)
	addKey(BtnStart, prev.Menu, next.Menu)
	addKey(BtnMode, prev.Guide, next.Guide)

	addAbs(AbsZ, prev.LT, next.LT)
	addAbs(AbsRZ, prev.RT, next.RT)
	addAbs(AbsX, prev.LX, next.LX)
	addAbs(AbsY, prev.LY, next.LY)
	addAbs(AbsRX, prev.RX, next.RX)
	addAbs(AbsRY, prev.RY, next.RY)
	addAbs(AbsHat0X, prev.DPadX, next.DPadX)
	addAbs(AbsHat0Y, prev.DPadY, next.DPadY)

	if n == 0 {
		return nil
	}

	// Terminate report frame with SYN_REPORT.
	batch[n] = linuxInputEvent{Type: EvSyn, Code: SynReport, Value: 0}
	n++

	evSize := int(unsafe.Sizeof(linuxInputEvent{}))
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&batch[0])), n*evSize)

	for len(raw) > 0 {
		written, err := syscall.Write(c.fd, raw)
		if err != nil {
			if errors.Is(err, syscall.EINTR) {
				continue
			}
			return fmt.Errorf("uinput write: %w", err)
		}
		raw = raw[written:]
	}

	c.state = next
	return nil
}

func (c *UInputController) State() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

func (c *UInputController) DeviceName() string {
	return c.name
}

func (c *UInputController) IsSimulated() bool {
	return false
}

func (c *UInputController) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	fd := c.fd
	c.fd = -1
	c.state = State{}
	c.mu.Unlock()

	_ = ioctl(fd, uiDevDestroy, 0)
	return syscall.Close(fd)
}
