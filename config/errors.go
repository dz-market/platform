package config

import "errors"

var (
	ErrReadFile      = errors.New("read config file")
	ErrParseYAML     = errors.New("parse config yaml")
	ErrDecodeConfig  = errors.New("decode config")
	ErrValidation    = errors.New("validate config")
	ErrInvalidConfig = errors.New("invalid configuration")

	ErrInvalidReference       = errors.New("invalid reference")
	ErrMissingReference       = errors.New("missing reference")
	ErrUninitializedReference = errors.New("uninitialized reference")
	ErrReferencesNotReady     = errors.New("configuration references are not ready")
	ErrRefreshRateLimited     = errors.New("reference refresh rate limited")
	ErrManagerStopped         = errors.New("configuration manager stopped")

	ErrInvalidValue   = errors.New("invalid configuration value")
	ErrResolverFailed = errors.New("resolver failed")
	ErrNotFound       = errors.New("not found")

	errRefreshInterrupted = errors.New("reference refresh interrupted")
)
