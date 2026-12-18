package config

import (
	"testing"
)

func TestRequireIPHMACKeyRejectsEmpty(t *testing.T) {
	t.Setenv("REQUIRE_IP_HMAC_KEY", "true")
	t.Setenv("IP_HMAC_KEY", "")
	_, err := Load()
	if err == nil {
		t.Fatal("expected error for empty IP_HMAC_KEY")
	}
}

func TestRequireIPHMACKeyAcceptsValue(t *testing.T) {
	t.Setenv("REQUIRE_IP_HMAC_KEY", "true")
	t.Setenv("IP_HMAC_KEY", "test-only-key-not-for-production")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if string(cfg.IPHMACKey) != "test-only-key-not-for-production" {
		t.Fatalf("unexpected key length/state")
	}
}