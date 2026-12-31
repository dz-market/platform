package config

import (
	"fmt"
	"reflect"
	"strings"
)

func (e *expander) prepare(node any, target reflect.Type, tag reflect.StructTag, path string, onResolve ResolutionCallback) (any, error) {
	if node == nil {
		return nil, nil //nolint:nilnil // YAML null is a valid value.
	}

	for target.Kind() == reflect.Pointer {
		target = target.Elem()
	}

	value := reflect.New(target)

	if ref, ok := reflect.TypeAssert[deferredReference](value); ok {
		policy, err := e.refreshPolicy(node, tag)
		if err != nil {
			return nil, err
		}

		ref.init(node, e.resolvers, path, policy, onResolve)

		return value.Elem().Interface(), nil
	}

	switch v := node.(type) {
	case map[string]any:
		for key, child := range v {
			childType, childTag := lookupField(target, key)
			if childType == nil {
				continue
			}

			childPath := key

			if path != "" {
				childPath = path + "." + key
			}

			prepared, err := e.prepare(child, childType, childTag, childPath, onResolve)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", key, err)
			}

			v[key] = prepared
		}

	case []any:
		if target.Kind() != reflect.Slice && target.Kind() != reflect.Array {
			return node, nil
		}

		for i, child := range v {
			childPath := fmt.Sprintf("%s[%d]", path, i)

			prepared, err := e.prepare(child, target.Elem(), "", childPath, onResolve)
			if err != nil {
				return nil, fmt.Errorf("[%d]: %w", i, err)
			}

			v[i] = prepared
		}
	}

	return node, nil
}

func (e *expander) refreshPolicy(node any, tag reflect.StructTag) (refreshPolicy, error) {
	refresh, err := parseRefreshTag(tag)
	if err != nil {
		return refreshPolicy{}, err
	}

	var policy refreshPolicy

	if err := e.inspectReferences(node, &policy); err != nil {
		return refreshPolicy{}, err
	}

	if !refresh {
		policy.interval = 0
	}

	return policy, nil
}

func lookupField(target reflect.Type, key string) (reflect.Type, reflect.StructTag) {
	switch target.Kind() {
	case reflect.Map:
		return target.Elem(), ""

	case reflect.Struct:
		for field := range target.Fields() {
			name := fieldName(field)

			if name != "" && strings.EqualFold(name, key) {
				return field.Type, field.Tag
			}
		}
	}

	return nil, ""
}

func fieldName(field reflect.StructField) string {
	if !field.IsExported() {
		return ""
	}

	name, _, _ := strings.Cut(field.Tag.Get("yaml"), ",")

	switch name {
	case "-":
		return ""
	case "":
		return field.Name
	default:
		return name
	}
}

func parseRefreshTag(tag reflect.StructTag) (bool, error) {
	switch value := tag.Get("config"); value {
	case "", "refresh=true":
		return true, nil
	case "refresh=false":
		return false, nil
	default:
		return false, fmt.Errorf("%w: unsupported config tag %q", ErrInvalidConfig, value)
	}
}
