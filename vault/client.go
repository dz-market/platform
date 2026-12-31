package vault

import (
	"errors"
	"fmt"

	"github.com/hashicorp/vault/api"
)

type Options struct {
	Address string

	OverrideConfig func(*api.Config) error
}

type Client struct {
	api *api.Client
}

func New(opts Options) (*Client, error) {
	if opts.Address == "" {
		return nil, errors.New("address is required")
	}

	cfg := api.DefaultConfig()

	if cfg.Error != nil {
		return nil, fmt.Errorf("configure vault client: %w", cfg.Error)
	}

	cfg.Address = opts.Address
	cfg.AgentAddress = ""

	if opts.OverrideConfig != nil {
		if err := opts.OverrideConfig(cfg); err != nil {
			return nil, fmt.Errorf("override vault config: %w", err)
		}
	}

	if cfg.Address == "" {
		return nil, errors.New("address is required")
	}

	client, err := api.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("create vault client: %w", err)
	}

	return &Client{
		api: client,
	}, nil
}
