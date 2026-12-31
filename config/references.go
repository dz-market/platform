package config

import (
	"context"
	"fmt"
	"reflect"
)

type References struct {
	refs []deferredReference
}

func Start(ctx context.Context, cfg any) (*References, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	v := reflect.ValueOf(cfg)

	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return nil, fmt.Errorf("%w: expected a non-nil pointer to a struct", ErrInvalidConfig)
	}

	refs := &References{}

	refs.discover(v)
	refs.initialize(ctx)

	return refs, nil
}

func (r *References) Ready() bool {
	for _, ref := range r.refs {
		if !ref.Ready() {
			return false
		}
	}

	return true
}

func (r *References) Check(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if !r.Ready() {
		return ErrReferencesNotReady
	}

	return nil
}

func (r *References) initialize(ctx context.Context) {
	for _, ref := range r.refs {
		if ctx.Err() != nil {
			return
		}

		if ref.Ready() {
			continue
		}

		go func() {
			_ = ref.refresh(ctx, false)
		}()
	}
}
