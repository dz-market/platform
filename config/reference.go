package config

import (
	"fmt"
	"strings"
)

type reference struct {
	raw         string
	scheme      string
	target      string
	fallback    string
	hasFallback bool
}

func parseReference(match string) (reference, error) {
	inner := match[2 : len(match)-1]

	scheme, rest, ok := strings.Cut(inner, ":")
	if !ok || scheme == "" {
		return reference{}, fmt.Errorf("%w: %s: missing scheme", ErrInvalidReference, match)
	}

	target, fallback, hasFallback := strings.Cut(rest, ":-")

	return reference{
		raw:         match,
		scheme:      scheme,
		target:      target,
		fallback:    fallback,
		hasFallback: hasFallback,
	}, nil
}

func (r reference) key() string {
	return r.scheme + ":" + r.target
}
