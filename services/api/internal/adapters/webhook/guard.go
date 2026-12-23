// Package webhook entrega los eventos de la bandeja de salida a las URLs de
// cada organización, firmados con HMAC-SHA256 y sin poder alcanzar la red
// interna (SSRF).
package webhook

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"

	"github.com/lfposadac/clutch/services/api/internal/domain"
)

var ErrBlocked = errors.New("destino bloqueado: dirección privada o reservada")

// control revisa la IP ya resuelta justo antes de conectar. Así no sirve un
// DNS que responda una IP pública al validar y una privada al entregar.
func control(allowPrivate bool) func(network, address string, _ syscall.RawConn) error {
	return func(network, address string, _ syscall.RawConn) error {
		ap, err := netip.ParseAddrPort(address)
		if err != nil {
			return fmt.Errorf("%w: %s", ErrBlocked, address)
		}
		if !allowPrivate && domain.BlockedAddr(ap.Addr()) {
			return fmt.Errorf("%w: %s", ErrBlocked, ap.Addr())
		}
		return nil
	}
}

// NewClient crea el cliente de entregas: sin proxy del entorno (lo saltaría
// el control de IP), sin seguir redirecciones (podrían llevar a la red
// interna), TLS 1.2+ y 10 s por entrega. allowPrivate solo para pruebas.
func NewClient(allowPrivate bool, tlsConfig *tls.Config) *http.Client {
	dialer := &net.Dialer{Timeout: 5 * time.Second, Control: control(allowPrivate)}
	if tlsConfig == nil {
		tlsConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	return &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			Proxy:                 nil,
			DialContext:           func(ctx context.Context, n, a string) (net.Conn, error) { return dialer.DialContext(ctx, n, a) },
			TLSClientConfig:       tlsConfig,
			TLSHandshakeTimeout:   5 * time.Second,
			ResponseHeaderTimeout: 10 * time.Second,
			MaxIdleConnsPerHost:   2,
			IdleConnTimeout:       30 * time.Second,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}
