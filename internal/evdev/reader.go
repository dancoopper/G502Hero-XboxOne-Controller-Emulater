package evdev

import (
	"sync"
	"time"
)

// RawEvent represents a single decoded Linux input event from an evdev device.
type RawEvent struct {
	Type       uint16    `json:"type"`
	Code       uint16    `json:"code"`
	Value      int32     `json:"value"`
	DevicePath string    `json:"devicePath"`
	DeviceName string    `json:"deviceName"`
	Timestamp  time.Time `json:"timestamp"`
}

// DeviceInfo describes a discovered input device under /dev/input/event*.
type DeviceInfo struct {
	Path         string `json:"path"`
	Name         string `json:"name"`
	Phys         string `json:"phys"`
	Vendor       uint16 `json:"vendor"`
	Product      uint16 `json:"product"`
	Version      uint16 `json:"version"`
	IsG502       bool   `json:"isG502"`
	HasRelAxes   bool   `json:"hasRelAxes"`
	HasMouseBtns bool   `json:"hasMouseBtns"`
	HasKeys      bool   `json:"hasKeys"`
	Readable     bool   `json:"readable"`
	Error        string `json:"error,omitempty"`
}

// EventSource streams RawEvents from one or more input devices (real or simulated).
type EventSource interface {
	Events() <-chan RawEvent
	SetGrab(grab bool) error
	Grabbed() bool
	Close() error
}

// SimulatedSource is an in-memory EventSource for UI testing and dry-run mode.
type SimulatedSource struct {
	ch      chan RawEvent
	mu      sync.Mutex
	grabbed bool
	closed  bool
}

// NewSimulatedSource creates a new SimulatedSource.
func NewSimulatedSource() *SimulatedSource {
	return &SimulatedSource{
		ch: make(chan RawEvent, 256),
	}
}

func (s *SimulatedSource) Events() <-chan RawEvent {
	return s.ch
}

func (s *SimulatedSource) SetGrab(grab bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.grabbed = grab
	return nil
}

func (s *SimulatedSource) Grabbed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.grabbed
}

// Inject sends a synthetic RawEvent into the event stream.
func (s *SimulatedSource) Inject(ev RawEvent) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	if ev.Timestamp.IsZero() {
		ev.Timestamp = time.Now()
	}
	if ev.DeviceName == "" {
		ev.DeviceName = "Simulated Logitech G502 HERO"
	}
	if ev.DevicePath == "" {
		ev.DevicePath = "sim://g502"
	}
	ch := s.ch
	s.mu.Unlock()

	select {
	case ch <- ev:
	default:
	}
}

func (s *SimulatedSource) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.closed = true
		close(s.ch)
	}
	return nil
}
