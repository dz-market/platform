package config

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/docker/go-units"
	"github.com/go-playground/validator/v10"
)

//nolint:gochecknoglobals // Initialize the validator only once.
var getValidator = sync.OnceValues(newValidator)

func newValidator() (*validator.Validate, error) {
	v := validator.New(validator.WithRequiredStructEnabled())

	v.RegisterTagNameFunc(
		func(f reflect.StructField) string {
			return f.Tag.Get("yaml")
		},
	)

	if err := v.RegisterValidation("minsize", sizeAtLeast); err != nil {
		return nil, fmt.Errorf("register minsize: %w", err)
	}

	if err := v.RegisterValidation("maxsize", sizeAtMost); err != nil {
		return nil, fmt.Errorf("register maxsize: %w", err)
	}

	return v, nil
}

func validate(cfg any) error {
	v, err := getValidator()
	if err != nil {
		return err
	}

	return v.Struct(cfg)
}

func validateResolved(value any) error {
	v := reflect.ValueOf(value)

	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return nil
		}

		v = v.Elem()
	}

	switch v.Kind() {
	case reflect.Struct:
		return validate(v.Interface())

	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			if err := validateResolved(v.Index(i).Interface()); err != nil {
				return fmt.Errorf("[%d]: %w", i, err)
			}
		}

	case reflect.Map:
		iter := v.MapRange()

		for iter.Next() {
			if err := validateResolved(iter.Value().Interface()); err != nil {
				return fmt.Errorf("[%v]: %w", iter.Key().Interface(), err)
			}
		}
	}

	return nil
}

func sizeAtLeast(fl validator.FieldLevel) bool {
	limit, err := units.RAMInBytes(fl.Param())

	return err == nil && fl.Field().Int() >= limit
}

func sizeAtMost(fl validator.FieldLevel) bool {
	limit, err := units.RAMInBytes(fl.Param())

	return err == nil && fl.Field().Int() <= limit
}
