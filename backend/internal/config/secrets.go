package config

import (
	"fmt"
	"os"
	"strings"
)

const devDefaultIPHMACKey = "dev-ip-hmac-key-change-in-production"

func loadIPHMACKey() ([]byte, error) {
	raw, explicit := os.LookupEnv("IP_HMAC_KEY")
	trimmed := strings.TrimSpace(raw)
	require := strings.EqualFold(os.Getenv("REQUIRE_IP_HMAC_KEY"), "1") ||
		strings.EqualFold(os.Getenv("REQUIRE_IP_HMAC_KEY"), "true")

	if require {
		if !explicit || trimmed == "" {
			return nil, fmt.Errorf("REQUIRE_IP_HMAC_KEY is set but IP_HMAC_KEY is missing or empty")
		}
		return []byte(trimmed), nil
	}
	if explicit && trimmed != "" {
		return []byte(trimmed), nil
	}
	return []byte(devDefaultIPHMACKey), nil
}