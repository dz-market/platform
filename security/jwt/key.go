package jwt

import (
	"context"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"math/big"

	jwtgo "github.com/golang-jwt/jwt/v5"
)

const minKeyBits = 2048

type PublicKeySet map[string]*rsa.PublicKey

type PublicKeySource interface {
	Get() (PublicKeySet, bool)
	Refresh(ctx context.Context) error
}

// UnmarshalMapstructure decodes PEM-encoded RSA public keys
// and indexes them by their JWK thumbprints.
// It implements the mapstructure.Unmarshaler interface.
func (s *PublicKeySet) UnmarshalMapstructure(input any) error {
	var keys map[string]string

	switch values := input.(type) {
	case map[string]string:
		keys = values

	case map[string]any:
		keys = make(map[string]string, len(values))

		for id, value := range values {
			keyPEM, ok := value.(string)
			if !ok {
				return fmt.Errorf("key %q: expected string, got %T", id, value)
			}

			keys[id] = keyPEM
		}

	default:
		return fmt.Errorf("expected public key map, got %T", input)
	}

	set, err := ParsePublicKeySet(keys)
	if err != nil {
		return err
	}

	*s = set

	return nil
}

func ParsePublicKeySet(keys map[string]string) (PublicKeySet, error) {
	if len(keys) == 0 {
		return nil, errors.New("public key set must not be empty")
	}

	set := make(PublicKeySet, len(keys))

	for id, keyPEM := range keys {
		key, err := ParsePublicKey([]byte(keyPEM))
		if err != nil {
			return nil, fmt.Errorf("key %q: %w", id, err)
		}

		kid := Thumbprint(key)

		if _, ok := set[kid]; ok {
			return nil, fmt.Errorf("key %q: duplicate thumbprint %q", id, kid)
		}

		set[kid] = key
	}

	return set, nil
}

func ParsePublicKey(data []byte) (*rsa.PublicKey, error) {
	key, err := jwtgo.ParseRSAPublicKeyFromPEM(data)
	if err != nil {
		return nil, fmt.Errorf("parse RSA public key: %w", err)
	}

	if bits := key.N.BitLen(); bits < minKeyBits {
		return nil, fmt.Errorf("RSA public key must be at least %d bits, got %d", minKeyBits, bits)
	}

	return key, nil
}

func Thumbprint(key *rsa.PublicKey) string {
	exponent := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes())
	modulus := base64.RawURLEncoding.EncodeToString(key.N.Bytes())

	canonicalJWK := fmt.Sprintf(`{"e":%q,"kty":"RSA","n":%q}`, exponent, modulus)

	sum := sha256.Sum256([]byte(canonicalJWK))

	return base64.RawURLEncoding.EncodeToString(sum[:])
}
