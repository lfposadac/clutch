package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDevelopmentDefaultsAreValid(t *testing.T) {
	c, err := Load()
	require.NoError(t, err)
	assert.Equal(t, ":8080", c.Addr)
	assert.False(t, c.Production)
}

func TestProductionRejectsInsecureSettings(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("ENGINE_URL", "http://engine:8081")
	t.Setenv("DATABASE_URL", "postgres://u:p@db/clutch?sslmode=disable")
	t.Setenv("CORS_ORIGINS", "http://clutch.example")
	t.Setenv("WEBHOOK_ALLOW_PRIVATE", "true")
	_, err := Load()
	require.Error(t, err)
	for _, want := range []string{"ENGINE_URL debe usar https", "ENGINE_TOKEN", "sslmode", "CORS_ORIGINS", "JWT_PRIVATE_KEY",
		"WEBHOOK_KEY", "WEBHOOK_ALLOW_PRIVATE"} {
		assert.Contains(t, err.Error(), want)
	}

	t.Setenv("ENGINE_URL", "https://engine.example")
	t.Setenv("ENGINE_TOKEN", "0123456789abcdef0123456789abcdef")
	t.Setenv("DATABASE_URL", "postgres://u:p@db/clutch?sslmode=require")
	t.Setenv("CORS_ORIGINS", "https://clutch.example")
	t.Setenv("JWT_PRIVATE_KEY", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
	t.Setenv("WEBHOOK_KEY", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
	t.Setenv("WEBHOOK_ALLOW_PRIVATE", "")
	_, err = Load()
	require.NoError(t, err)
}
