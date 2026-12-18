package config

import (
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr            string
	DatabaseURL     string
	RedisURL        string
	SessionTTL      time.Duration
	IPHMACKey       []byte
	TrustedProxies  []*net.IPNet
	TrustedProxyIPs []net.IP
	AppBaseURL      string // scheme://host for same-origin checks
	FrontendDist    string // Vite build output; empty disables static/SPA serving
}

func Load() (Config, error) {
	ipKey, err := loadIPHMACKey()
	if err != nil {
		return Config{}, err
	}
	c := Config{
		Addr:        env("HTTP_ADDR", ":8080"),
		DatabaseURL: env("DATABASE_URL", "postgres://shortlink:shortlink@localhost:5432/shortlink?sslmode=disable"),
		RedisURL:    env("REDIS_URL", "redis://localhost:6379/0"),
		SessionTTL:  envDuration("SESSION_TTL", 7*24*time.Hour),
		IPHMACKey:   ipKey,
		AppBaseURL:  env("APP_BASE_URL", "http://localhost:8080"),
	}
	c.TrustedProxies, c.TrustedProxyIPs = ParseTrusted(env("TRUSTED_PROXIES", "127.0.0.1,::1"))
	c.FrontendDist = env("FRONTEND_DIST", "")
	return c, nil
}

// ParseTrusted splits TRUSTED_PROXIES-style config into CIDR nets and host IPs.
func ParseTrusted(s string) ([]*net.IPNet, []net.IP) {
	return parseTrusted(s)
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func envDuration(k string, def time.Duration) time.Duration {
	if v := os.Getenv(k); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func parseTrusted(s string) ([]*net.IPNet, []net.IP) {
	var nets []*net.IPNet
	var ips []net.IP
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.Contains(part, "/") {
			_, n, err := net.ParseCIDR(part)
			if err == nil {
				nets = append(nets, n)
			}
		} else {
			if ip := net.ParseIP(part); ip != nil {
				ips = append(ips, ip)
			}
		}
	}
	return nets, ips
}

func (c Config) IsTrustedProxy(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	for _, t := range c.TrustedProxyIPs {
		if t.Equal(ip) {
			return true
		}
	}
	for _, n := range c.TrustedProxies {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

func (c Config) SameOrigin(rOrigin, rReferer string) bool {
	base := strings.TrimRight(c.AppBaseURL, "/")
	check := func(raw string) bool {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return false
		}
		return strings.HasPrefix(raw, base+"/") || raw == base
	}
	if check(rOrigin) {
		return true
	}
	return check(rReferer)
}

func EnvInt(k string, def int) int {
	if v := os.Getenv(k); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}