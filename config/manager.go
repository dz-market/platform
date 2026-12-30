package config

import (
	"context"
	"errors"
	"sync"
	"time"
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

func (o *Options) validate() error {
	if o.StartupTimeout < 0 {
		return errors.New("startup timeout must not be negative")
	}

	return nil
}
