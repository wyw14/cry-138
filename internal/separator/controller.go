package separator

import (
	"errors"
	"time"
)

type DrainAction func() error

type Controller struct {
	state *State
	open  DrainAction
	close DrainAction
}

func NewController(state *State, open, close DrainAction) *Controller {
	return &Controller{state: state, open: open, close: close}
}

func (c *Controller) Drain(now time.Time) error {
	if c.open == nil || c.close == nil {
		return errors.New("separator drain actuator is unavailable")
	}
	if err := c.open(); err != nil {
		c.state.Fail(err.Error(), now)
		return err
	}
	c.state.SetDrain(true, now)
	if err := c.close(); err != nil {
		c.state.Fail(err.Error(), now)
		return err
	}
	c.state.SetDrain(false, now)
	c.state.Clear(now)
	return nil
}

func (c *Controller) IsSafe() bool {
	_, _, safe, _, _ := c.state.Snapshot()
	return safe
}

func (c *Controller) LastFailure() string {
	_, _, _, message, _ := c.state.Snapshot()
	return message
}
