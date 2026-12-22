package health

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type checkerState uint8

const (
	stateCreated checkerState = iota
	stateRunning
	stateStopped
)

type Checker struct {
	opts Options

	mu           sync.RWMutex
	state        checkerState
	ready        bool
	dependencies map[string]*dependency
	cancel       context.CancelFunc
	checksDone   chan struct{}

	pendingChanges    []bool
	readyChanged      chan struct{}
	notificationsDone chan struct{}
}

func New(opts Options) (*Checker, error) {
	opts.setDefaults()

	if err := opts.validate(); err != nil {
		return nil, err
	}

	return &Checker{
		opts:              opts,
		dependencies:      make(map[string]*dependency),
		checksDone:        make(chan struct{}),
		readyChanged:      make(chan struct{}, 1),
		notificationsDone: make(chan struct{}),
	}, nil
}

func (c *Checker) Register(name string, opts DependencyOptions, ping func(context.Context) error) error {
	if name == "" {
		return errors.New("dependency name must not be empty")
	}

	if ping == nil {
		return errors.New("dependency ping function must not be nil")
	}

	opts.setDefaults(c.opts)

	if err := opts.validate(); err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.state != stateCreated {
		return errors.New("dependencies can only be registered before run")
	}

	if _, ok := c.dependencies[name]; ok {
		return fmt.Errorf("dependency %q is already registered", name)
	}

	c.dependencies[name] = &dependency{
		opts: opts,
		ping: ping,
	}

	return nil
}

func (c *Checker) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.state != stateCreated {
		c.mu.Unlock()

		return errors.New("checker can only be run once")
	}

	ctx, cancel := context.WithCancel(ctx)

	c.cancel = cancel
	c.state = stateRunning

	if ctx.Err() == nil {
		c.updateReadinessLocked()
	}

	c.mu.Unlock()

	defer close(c.notificationsDone)

	go c.runChecks(ctx)

	for {
		select {
		case <-c.readyChanged:
			c.notifyReadinessChanges()

		case <-ctx.Done():
			c.stop()
			c.notifyReadinessChanges()

			return nil
		}
	}
}

func (c *Checker) Shutdown(ctx context.Context) error {
	c.stop()

	select {
	case <-c.checksDone:
		return nil
	default:
	}

	select {
	case <-c.checksDone:
		return nil

	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *Checker) Ready() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.ready
}

func (c *Checker) Status(name string) (DependencyStatus, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	dep, ok := c.dependencies[name]
	if !ok {
		return DependencyStatus{}, false
	}

	return dep.status, true
}

func (c *Checker) MarkUnavailable(name string, err error) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	dep, ok := c.dependencies[name]
	if !ok {
		return fmt.Errorf("dependency %q is not registered", name)
	}

	dep.markUnavailable(err)
	c.updateReadinessLocked()

	return nil
}

func (c *Checker) runChecks(ctx context.Context) {
	defer func() {
		c.stop()
		<-c.notificationsDone
		close(c.checksDone)
	}()

	timer := time.NewTimer(0)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}

		if ctx.Err() != nil {
			return
		}

		c.check(ctx)

		timer.Reset(c.opts.Period)
	}
}

func (c *Checker) check(ctx context.Context) {
	var wg sync.WaitGroup

	for _, dep := range c.dependencies {
		wg.Go(
			func() {
				c.mu.Lock()
				dep.invalidated = false
				c.mu.Unlock()

				err := dep.check(ctx)

				c.mu.Lock()
				defer c.mu.Unlock()

				if c.state != stateRunning || dep.invalidated || ctx.Err() != nil {
					return
				}

				dep.recordResult(err)
				c.updateReadinessLocked()
			},
		)
	}

	wg.Wait()
}

func (c *Checker) readyLocked() bool {
	if c.state != stateRunning {
		return false
	}

	for _, dep := range c.dependencies {
		if !dep.status.Ready {
			return false
		}
	}

	return true
}

func (c *Checker) updateReadinessLocked() {
	ready := c.readyLocked()

	if c.ready == ready {
		return
	}

	c.ready = ready

	if c.opts.OnReadyChange == nil {
		return
	}

	c.pendingChanges = append(c.pendingChanges, ready)

	select {
	case c.readyChanged <- struct{}{}:
	default:
	}
}

func (c *Checker) notifyReadinessChanges() {
	c.mu.Lock()

	changes := c.pendingChanges
	c.pendingChanges = nil

	c.mu.Unlock()

	for _, ready := range changes {
		c.opts.OnReadyChange(ready)
	}
}

func (c *Checker) stop() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.state == stateStopped {
		return
	}

	previous := c.state
	c.state = stateStopped

	c.updateReadinessLocked()

	if c.cancel != nil {
		c.cancel()
	}

	if previous == stateCreated {
		close(c.checksDone)
	}
}
