package domain

import (
	"net/netip"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBlockedAddr(t *testing.T) {
	blocked := []string{"127.0.0.1", "10.1.2.3", "172.16.0.1", "192.168.1.1", "169.254.169.254", "100.64.0.1",
		"0.0.0.0", "::1", "::", "fe80::1", "fd00::1", "::ffff:127.0.0.1", "::ffff:169.254.169.254", "64:ff9b::a9fe:a9fe", "224.0.0.1"}
	for _, s := range blocked {
		assert.True(t, BlockedAddr(netip.MustParseAddr(s)), s)
	}
	for _, s := range []string{"8.8.8.8", "1.1.1.1", "2606:4700:4700::1111", "190.85.1.1"} {
		assert.False(t, BlockedAddr(netip.MustParseAddr(s)), s)
	}
}

func TestWebhookInputValidate(t *testing.T) {
	ok := WebhookInput{URL: " https://lobbyco.example/hooks/clutch ", Events: []string{EventMatchCompleted, EventTournamentStarted}}
	assert.NoError(t, ok.Validate())
	assert.Equal(t, "https://lobbyco.example/hooks/clutch", ok.URL)
	assert.Equal(t, []string{EventMatchCompleted, EventTournamentStarted}, ok.Events)

	bad := map[string]string{
		"http://lobbyco.example/h":           "https",
		"https://localhost/h":                "dominio público",
		"https://api.localhost/h":            "dominio público",
		"https://metadata.google.internal/h": "dominio público",
		"https://intranet/h":                 "dominio público",
		"https://127.0.0.1/h":                "privada",
		"https://169.254.169.254/latest":     "privada",
		"https://[::1]/h":                    "privada",
		"https://[::ffff:10.0.0.1]/h":        "privada",
		"https://user:pass@lobbyco.example/": "usuario",
		"https://lobbyco.example/h#x":        "fragmento",
		"ftp://lobbyco.example/":             "https",
		"no es una url":                      "",
	}
	for raw, want := range bad {
		err := (&WebhookInput{URL: raw, Events: []string{EventMatchCompleted}}).Validate()
		if assert.Error(t, err, raw) && want != "" {
			assert.Contains(t, err.Error(), want, raw)
		}
	}
	assert.Error(t, (&WebhookInput{URL: "https://a.example/", Events: nil}).Validate())
	assert.Error(t, (&WebhookInput{URL: "https://a.example/", Events: []string{"user.deleted"}}).Validate())
	assert.Error(t, (&WebhookInput{URL: "https://a.example/", Events: []string{EventMatchCompleted, EventMatchCompleted}}).Validate())
}
