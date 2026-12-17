package xbox

import "sync"

// VirtualController abstracts an emitted virtual Xbox One gamepad (uinput on Linux or simulated).
type VirtualController interface {
	Sync(next State) error
	State() State
	DeviceName() string
	IsSimulated() bool
	Close() error
}

// SimulatedController is an in-memory VirtualController for dry-run mode, previews, and tests.
type SimulatedController struct {
	mu    sync.RWMutex
	name  string
	state State
}

// NewSimulatedController creates an in-memory virtual Xbox One controller.
func NewSimulatedController(name string) *SimulatedController {
	if name == "" {
		name = "Microsoft X-Box One S pad (Simulated)"
	}
	return &SimulatedController{name: name}
}

func (c *SimulatedController) Sync(next State) error {
	c.mu.Lock()
	c.state = next
	c.mu.Unlock()
	return nil
}

func (c *SimulatedController) State() State {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.state
}

func (c *SimulatedController) DeviceName() string {
	return c.name
}

func (c *SimulatedController) IsSimulated() bool {
	return true
}

func (c *SimulatedController) Close() error {
	c.mu.Lock()
	c.state = State{}
	c.mu.Unlock()
	return nil
}
