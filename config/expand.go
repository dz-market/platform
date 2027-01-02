package config

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

var refPattern = regexp.MustCompile(`\$\$|\$\{[^{}]*\}`)

type expander struct {
	resolvers map[string]registeredResolver
	cache     map[string]ResolveResult
	errs      map[string]error
}

func newExpander(resolvers map[string]registeredResolver) *expander {
	return &expander{
		resolvers: resolvers,
		cache:     make(map[string]ResolveResult),
		errs:      make(map[string]error),
	}
}

func (e *expander) expand(ctx context.Context, node any) (any, error) {
	groups := e.collectReferences(node)

	e.resolveGroups(ctx, groups)

	expanded := e.node(ctx, node)

	if err := e.err(); err != nil {
		return nil, err
	}

	return expanded, nil
}

func (e *expander) node(ctx context.Context, node any) any {
	switch v := node.(type) {
	case string:
		return e.string(ctx, v)

	case map[string]any:
		expanded := make(map[string]any, len(v))

		for key, child := range v {
			expanded[key] = e.node(ctx, child)
		}

		return expanded

	case []any:
		expanded := make([]any, 0, len(v))

		for _, child := range v {
			expanded = append(expanded, e.node(ctx, child))
		}

		return expanded

	default:
		return node
	}
}

func (e *expander) string(ctx context.Context, text string) any {
	match := refPattern.FindString(text)

	if match != "" && match != "$$" && match == text {
		return e.ref(ctx, match)
	}

	return refPattern.ReplaceAllStringFunc(
		text, func(match string) string {
			if match == "$$" {
				return "$"
			}

			switch value := e.ref(ctx, match).(type) {
			case string:
				return value

			case bool, json.Number:
				return fmt.Sprint(value)

			default:
				e.errs[match] = fmt.Errorf("%w: %s: unsupported value for text interpolation", ErrInvalidValue, match)

				return ""
			}
		},
	)
}

func (e *expander) ref(ctx context.Context, match string) any {
	ref, err := parseReference(match)
	if err != nil {
		e.errs[match] = err

		return ""
	}

	value, err := e.resolve(ctx, ref)
	if err != nil {
		e.errs[match] = err

		return ""
	}

	return value
}

func (e *expander) err() error {
	errs := slices.SortedFunc(
		maps.Values(e.errs), func(a, b error) int {
			return strings.Compare(a.Error(), b.Error())
		},
	)

	return errors.Join(errs...)
}
