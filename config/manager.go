package config

import (
	"context"
	"errors"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

type managerState uint8

const (
	stateCreated managerState = iota
	stateRunning
	stateStopped
)

type Options struct {
	StartupTimeout time.Duration `yaml:"startup_timeout"`
}

type Manager struct {
	opts Options
	refs []deferredReference

	mu     sync.RWMutex
	state  managerState
	cancel context.CancelFunc
	done   chan struct{}
}

func newManager(opts Options) (*Manager, error) {
	if err := opts.validate(); err != nil {
		return nil, err
	}

	return &Manager{
		opts: opts,
		done: make(chan struct{}),
	}, nil
}

func (m *Manager) Run(ctx context.Context) error {
	m.mu.Lock()

	if m.state != stateCreated {
		m.mu.Unlock()

		return errors.New("manager can only be run once")
	}

	ctx, cancel := context.WithCancel(ctx)
	m.cancel = cancel
	m.state = stateRunning

	m.mu.Unlock()

	defer func() {
		cancel()

		m.mu.Lock()
		m.state = stateStopped
		close(m.done)
		m.mu.Unlock()
	}()

	if err := m.initialize(ctx); err != nil {
		return runError(ctx, err)
	}

	if err := m.runRefreshes(ctx); err != nil {
		return runError(ctx, err)
	}

	<-ctx.Done()

	return nil
}

func (m *Manager) Ready() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.state != stateRunning {
		return false
	}

	for _, ref := range m.refs {
		if !ref.Ready() {
			return false
		}
	}

	return true
}

func (m *Manager) Check(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if !m.Ready() {
		return ErrReferencesNotReady
	}

	return nil
}

func (m *Manager) Refresh(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	m.mu.RLock()
	stopped := m.state == stateStopped
	m.mu.RUnlock()

	if stopped {
		return ErrManagerStopped
	}

	var wg sync.WaitGroup

	//nolint:makezero // Preallocate entries to allow concurrent writes without additional synchronization.
	errs := make([]error, len(m.refs))

	for i, ref := range m.refs {
		wg.Go(
			func() {
				errs[i] = ref.Refresh(ctx)
			},
		)
	}

	wg.Wait()

	return errors.Join(errs...)
}

func (m *Manager) Shutdown(ctx context.Context) error {
	m.mu.Lock()

	switch m.state {
	case stateCreated:
		m.state = stateStopped
		close(m.done)

	case stateRunning:
		m.cancel()
		m.mu.Unlock()

		select {
		case <-m.done:
			return nil

		case <-ctx.Done():
			return ctx.Err()
		}

	case stateStopped:
	}

	m.mu.Unlock()

	return nil
}

func (m *Manager) initialize(ctx context.Context) error {
	if m.opts.StartupTimeout > 0 {
		var cancel context.CancelFunc

		ctx, cancel = context.WithTimeout(ctx, m.opts.StartupTimeout)
		defer cancel()
	}

	g, ctx := errgroup.WithContext(ctx)

	for _, ref := range m.refs {
		if ref.Ready() {
			continue
		}

		g.Go(
			func() error {
				return ref.refresh(ctx, false)
			},
		)
	}

	return g.Wait()
}

func (m *Manager) runRefreshes(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)

	for _, ref := range m.refs {
		interval := ref.refreshInterval()

		if interval == 0 {
			continue
		}

		g.Go(
			func() error {
				timer := time.NewTimer(interval)
				defer timer.Stop()

				for {
					select {
					case <-ctx.Done():
						return nil

					case <-timer.C:
					}

					if err := ref.refresh(ctx, false); err != nil {
						return err
					}

					timer.Reset(interval)
				}
			},
		)
	}

	return g.Wait()
}

func (o Options) validate() error {
	if o.StartupTimeout < 0 {
		return errors.New("startup timeout must not be negative")
	}

	return nil
}

func runError(ctx context.Context, err error) error {
	if ctx.Err() != nil && errors.Is(err, ctx.Err()) {
		return nil
	}

	return err
}
