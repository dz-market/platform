package jwt

import "errors"

var (
	ErrInvalidToken         = errors.New("invalid token")
	ErrPublicKeyUnavailable = errors.New("public key unavailable")
)
