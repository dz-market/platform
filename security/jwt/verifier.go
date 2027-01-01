package jwt

import (
	"context"
	"crypto/rsa"
	"errors"
	"fmt"
	"uuid"

	jwtgo "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	jwtgo.RegisteredClaims

	SessionID uuid.UUID `json:"sid"`
}

type VerifierOptions struct {
	PublicKeys PublicKeySource
	Issuer     string
	Audience   []string
}

type Verifier struct {
	parser     *jwtgo.Parser
	publicKeys PublicKeySource
}

func NewVerifier(opts VerifierOptions) (*Verifier, error) {
	if opts.PublicKeys == nil {
		return nil, errors.New("public key source is required")
	}

	if opts.Issuer == "" {
		return nil, errors.New("issuer is required")
	}

	if len(opts.Audience) == 0 {
		return nil, errors.New("audience is required")
	}

	return &Verifier{
		publicKeys: opts.PublicKeys,
		parser: jwtgo.NewParser(
			jwtgo.WithValidMethods([]string{jwtgo.SigningMethodRS256.Alg()}),
			jwtgo.WithIssuer(opts.Issuer),
			jwtgo.WithAudience(opts.Audience...),
			jwtgo.WithExpirationRequired(),
			jwtgo.WithIssuedAt(),
		),
	}, nil
}

func (v *Verifier) Verify(ctx context.Context, token string) (Claims, error) {
	var claims Claims

	_, err := v.parser.ParseWithClaims(
		token, &claims, func(token *jwtgo.Token) (any, error) {
			kid, ok := token.Header["kid"].(string)
			if !ok || kid == "" {
				return nil, ErrInvalidToken
			}

			return v.resolvePublicKey(ctx, kid)
		},
	)
	if err != nil {
		if errors.Is(err, ErrPublicKeyUnavailable) || errors.Is(err, ErrInvalidToken) {
			return Claims{}, err
		}

		return Claims{}, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}

	return claims, nil
}

func (v *Verifier) resolvePublicKey(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	keys, ok := v.publicKeys.Get()
	if !ok {
		return nil, ErrPublicKeyUnavailable
	}

	publicKey, ok := keys[kid]
	if ok {
		return publicKey, nil
	}

	if err := v.publicKeys.Refresh(ctx); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrPublicKeyUnavailable, err)
	}

	keys, ok = v.publicKeys.Get()
	if !ok || len(keys) == 0 {
		return nil, ErrPublicKeyUnavailable
	}

	publicKey, ok = keys[kid]
	if !ok {
		return nil, ErrInvalidToken
	}

	return publicKey, nil
}
