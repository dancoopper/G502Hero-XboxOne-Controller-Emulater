//go:build !linux

package xbox

import "errors"

// UInputStatus reports uinput unavailability on non-Linux hosts.
func UInputStatus() (bool, string) {
	return false, "Linux /dev/uinput is only available on Linux (running in preview/simulation mode)"
}

// NewUInputController is only available on Linux.
func NewUInputController(name string) (VirtualController, error) {
	return nil, errors.New("Linux /dev/uinput is only available on Linux; use simulation mode")
}
