package crypto

import (
	"crypto/ed25519"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func fast() Argon2id { return Argon2id{Memory: 1024, Time: 1, Threads: 1} }

func TestArgon2id(t *testing.T) {
	h, err := fast().Hash("una frase larga")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(h, "$argon2id$v=19$m=1024,t=1,p=1$"))
	assert.True(t, fast().Verify("una frase larga", h))
	assert.False(t, fast().Verify("otra frase larga", h))
	h2, _ := fast().Hash("una frase larga")
	assert.NotEqual(t, h, h2, "sal aleatoria")

	assert.False(t, fast().Verify("no-hay-cuenta", ""), "sin cuenta nunca verifica, ni con la contraseña del hash ficticio")
	assert.False(t, fast().Verify("x", "$bcrypt$..."))
	assert.False(t, fast().Verify("x", "$argon2id$v=19$m=999999999,t=1,p=1$c2FsdA$a2V5"), "parámetros abusivos")
}

func TestJWT(t *testing.T) {
	seed := base64.StdEncoding.EncodeToString(make([]byte, 32))
	j, generated, err := NewJWT(seed, 15*time.Minute)
	require.NoError(t, err)
	assert.False(t, generated)
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

	tok, exp, err := j.Issue("user-1", now)
	require.NoError(t, err)
	assert.Equal(t, now.Add(15*time.Minute), exp)
	sub, err := j.Verify(tok, now.Add(time.Minute))
	require.NoError(t, err)
	assert.Equal(t, "user-1", sub)

	_, err = j.Verify(tok, now.Add(16*time.Minute))
	assert.Error(t, err, "vencido")

	other, _, _ := NewJWT("", time.Minute)
	foreign, _, _ := other.Issue("user-1", now)
	_, err = j.Verify(foreign, now)
	assert.Error(t, err, "firmado con otra clave")

	// alg=none y HS256 con la clave pública como secreto: confusión de algoritmos.
	none, _ := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{"sub": "x"}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	_, err = j.Verify(none, now)
	assert.Error(t, err)
	hs, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: "x", Issuer: issuer,
		Audience: jwt.ClaimStrings{audience}, ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour))}).SignedString([]byte(j.pub))
	_, err = j.Verify(hs, now)
	assert.Error(t, err)

	_, _, err = NewJWT("corta", time.Minute)
	assert.Error(t, err)
	_ = ed25519.SeedSize
}

func TestSealerBindsTheSecretToItsRecord(t *testing.T) {
	s, random, err := NewSealer("")
	require.NoError(t, err)
	require.True(t, random)
	sealed := s.Seal([]byte("whsec_abc"), "webhook:1")
	plain, err := s.Open(sealed, "webhook:1")
	require.NoError(t, err)
	assert.Equal(t, "whsec_abc", string(plain))
	_, err = s.Open(sealed, "webhook:2")
	assert.Error(t, err, "otro registro no puede abrirlo")
	sealed[len(sealed)-1] ^= 1
	_, err = s.Open(sealed, "webhook:1")
	assert.Error(t, err, "un cambio en el cifrado se detecta")
	_, _, err = NewSealer("corta")
	assert.Error(t, err)
}
