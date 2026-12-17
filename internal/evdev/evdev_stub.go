//go:build !linux

package evdev

import "errors"

// DiscoverDevices returns a simulated G502 entry on non-Linux hosts so the UI can be previewed.
func DiscoverDevices() ([]DeviceInfo, error) {
	return []DeviceInfo{
		{
			Path:         "sim://g502",
			Name:         "Simulated Logitech G502 HERO (non-Linux preview)",
			Phys:         "sim/usb-g502/input0",
			Vendor:       VendorLogitech,
			Product:      ProductG502Hero,
			Version:      0x0111,
			IsG502:       true,
			HasRelAxes:   true,
			HasMouseBtns: true,
			HasKeys:      true,
			Readable:     true,
		},
	}, nil
}

// OpenDevices is only supported on Linux; use NewSimulatedSource on non-Linux hosts.
func OpenDevices(paths []string) (EventSource, error) {
	return nil, errors.New("Linux evdev is only available on Linux; use simulation mode (--sim)")
}
