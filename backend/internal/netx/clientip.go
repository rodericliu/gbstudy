package netx

import (
	"crypto/hmac"
	"crypto/sha256"
	"net"
	"net/http"
	"strings"

	"github.com/rodericliu/gbstudy/backend/internal/config"
)

func ClientIP(r *http.Request, cfg config.Config) string {
	remote := r.RemoteAddr
	if cfg.IsTrustedProxy(remote) {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			if ip := strings.TrimSpace(parts[0]); ip != "" {
				return ip
			}
		}
	}
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		return remote
	}
	return host
}

func IPHash(key []byte, ip string) []byte {
	m := hmac.New(sha256.New, key)
	_, _ = m.Write([]byte(ip))
	return m.Sum(nil)
}