package jwt

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"uuid"

	jwtgo "github.com/golang-jwt/jwt/v5"
)

var ErrInvalidToken = errors.New("invalid token")

type VerifierOptions struct {
	PublicKey *rsa.PublicKey
	Issuer    string
	Audience  []string
}

type Claims struct {
	jwtgo.RegisteredClaims

	SessionID uuid.UUID `json:"sid"`
}

type Verifier struct {
	parser    *jwtgo.Parser
	publicKey *rsa.PublicKey
}

func NewVerifier(opts VerifierOptions) (*Verifier, error) {
	if opts.PublicKey == nil {
		return nil, errors.New("public key is required")
	}

	if opts.Issuer == "" {
		return nil, errors.New("issuer is required")
	}

	if len(opts.Audience) == 0 {
		return nil, errors.New("audience is required")
	}

	return &Verifier{
		publicKey: opts.PublicKey,
		parser: jwtgo.NewParser(
			jwtgo.WithValidMethods([]string{jwtgo.SigningMethodRS256.Alg()}),
			jwtgo.WithIssuer(opts.Issuer),
			jwtgo.WithAudience(opts.Audience...),
			jwtgo.WithExpirationRequired(),
			jwtgo.WithIssuedAt(),
		),
	}, nil
}

func (v *Verifier) Verify(token string) (Claims, error) {
	var claims Claims

	_, err := v.parser.ParseWithClaims(
		token, &claims, func(*jwtgo.Token) (any, error) {
			return v.publicKey, nil
		},
	)
	if err != nil {
		return Claims{}, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}

	return claims, nil
}
