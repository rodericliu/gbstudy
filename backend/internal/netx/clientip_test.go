package netx

import (
	"net/http/httptest"
	"testing"

	"github.com/rodericliu/gbstudy/backend/internal/config"
)

func TestClientIPUntrustedIgnoresXFF(t *testing.T) {
	cfg := config.Config{
		TrustedProxyIPs: nil,
		TrustedProxies:  nil,
	}
	cfg.TrustedProxies, cfg.TrustedProxyIPs = config.ParseTrusted("127.0.0.1")

	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "203.0.113.50:12345"
	req.Header.Set("X-Forwarded-For", "8.8.8.8")

	got := ClientIP(req, cfg)
	if got != "203.0.113.50" {
		t.Fatalf("untrusted: got %q want connection IP", got)
	}
}

func TestClientIPTrustedUsesXFF(t *testing.T) {
	cfg := config.Config{}
	cfg.TrustedProxies, cfg.TrustedProxyIPs = config.ParseTrusted("127.0.0.1")

	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "127.0.0.1:44321"
	req.Header.Set("X-Forwarded-For", "203.0.113.1, 10.0.0.5")

	got := ClientIP(req, cfg)
	if got != "203.0.113.1" {
		t.Fatalf("trusted: got %q want first XFF hop", got)
	}
}