package jwt_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/dz-market/platform/security/jwt"
)

func TestPublicKeySet_UnmarshalMapstructure(t *testing.T) {
	t.Parallel()

	privateKey, publicKeyPEM := generateKey(t, 2048)
	publicKey := &privateKey.PublicKey

	want := jwt.PublicKeySet{
		jwt.Thumbprint(publicKey): publicKey,
	}

	tests := []struct {
		name    string
		input   any
		want    jwt.PublicKeySet
		wantErr bool
	}{
		{
			name:  "string map",
			input: map[string]string{"1": publicKeyPEM},
			want:  want,
		},
		{
			name:  "any map",
			input: map[string]any{"1": publicKeyPEM},
			want:  want,
		},
		{
			name:    "invalid input type",
			input:   "invalid",
			wantErr: true,
		},
		{
			name:    "non-string value",
			input:   map[string]any{"1": 123},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				t.Parallel()

				var got jwt.PublicKeySet

				err := got.UnmarshalMapstructure(tt.input)

				if tt.wantErr {
					require.Error(t, err)
					require.Nil(t, got)

					return
				}

				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			},
		)
	}
}

func TestParsePublicKeySet(t *testing.T) {
	t.Parallel()

	firstKey, firstPEM := generateKey(t, 2048)
	secondKey, secondPEM := generateKey(t, 2048)

	tests := []struct {
		name    string
		keys    map[string]string
		want    jwt.PublicKeySet
		wantErr bool
	}{
		{
			name: "success",
			keys: map[string]string{
				"1": firstPEM,
				"2": secondPEM,
			},
			want: jwt.PublicKeySet{
				jwt.Thumbprint(&firstKey.PublicKey):  &firstKey.PublicKey,
				jwt.Thumbprint(&secondKey.PublicKey): &secondKey.PublicKey,
			},
		},
		{
			name:    "empty map",
			keys:    map[string]string{},
			wantErr: true,
		},
		{
			name: "invalid key",
			keys: map[string]string{
				"1": firstPEM,
				"2": "invalid",
			},
			wantErr: true,
		},
		{
			name: "duplicate thumbprint",
			keys: map[string]string{
				"1": firstPEM,
				"2": firstPEM,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				t.Parallel()

				got, err := jwt.ParsePublicKeySet(tt.keys)

				if tt.wantErr {
					require.Error(t, err)
					require.Nil(t, got)

					return
				}

				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			},
		)
	}
}

func TestParsePublicKey(t *testing.T) {
	t.Parallel()

	privateKey, publicKeyPEM := generateKey(t, 2048)
	_, smallKeyPEM := generateKey(t, 1024)

	tests := []struct {
		name    string
		data    []byte
		want    *rsa.PublicKey
		wantErr bool
	}{
		{
			name: "success",
			data: []byte(publicKeyPEM),
			want: &privateKey.PublicKey,
		},
		{
			name:    "invalid PEM",
			data:    []byte("invalid"),
			wantErr: true,
		},
		{
			name:    "key too small",
			data:    []byte(smallKeyPEM),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				t.Parallel()

				got, err := jwt.ParsePublicKey(tt.data)

				if tt.wantErr {
					require.Error(t, err)
					require.Nil(t, got)

					return
				}

				require.NoError(t, err)
				require.Equal(t, tt.want, got)
			},
		)
	}
}

func TestThumbprint(t *testing.T) {
	t.Parallel()

	// Test vector from RFC 7638, Section 3.1
	const (
		modulus = "0vx7agoebGcQSuuPiLJXZptN9nndrQmbXEps2aiAFbWhM78LhWx4cbbfAAtVT86zwu1RK7" +
			"aPFFxuhDR1L6tSoc_BJECPebWKRXjBZCiFV4n3oknjhMstn64tZ_2W-5JsGY4Hc5n9yBXA" +
			"rwl93lqt7_RN5w6Cf0h4QyQ5v-65YGjQR0_FDW2QvzqY368QQMicAtaSqzs8KJZgnYb9c7" +
			"d0zgdAZHzu6qMQvRL5hajrn1n91CbOpbISD08qNLyrdkt-bFTWhAI4vMQFh6WeZu0fM4lF" +
			"d2NcRwr3XPksINHaQ-G_xBniIqbw0Ls1jF44-csFCur-kEgU8awapJzKnqDKgw"
		exponent = 65537
		want     = "NzbLsXh8uDCcd-6MNwXF4W_7noWXFZAfHkxZsRGC9Xs"
	)

	n, err := base64.RawURLEncoding.DecodeString(modulus)
	require.NoError(t, err)

	key := &rsa.PublicKey{
		N: new(big.Int).SetBytes(n),
		E: exponent,
	}

	got := jwt.Thumbprint(key)

	require.Equal(t, want, got)
}

func generateKey(t *testing.T, bits int) (*rsa.PrivateKey, string) {
	t.Helper()

	privateKey, err := rsa.GenerateKey(rand.Reader, bits)
	require.NoError(t, err)

	der, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	require.NoError(t, err)

	publicKeyPEM := pem.EncodeToMemory(
		&pem.Block{
			Type:  "PUBLIC KEY",
			Bytes: der,
		},
	)

	return privateKey, string(publicKeyPEM)
}
