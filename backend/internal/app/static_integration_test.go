//go:build integration

package app_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func writeTestFrontendDist(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<!DOCTYPE html><html><body>spa-marker</body></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	assets := filepath.Join(dir, "assets")
	if err := os.Mkdir(assets, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assets, "app.txt"), []byte("asset-ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "favicon.svg"), []byte("<svg/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestFrontendRoutingAndShortlinks(t *testing.T) {
	cfg, pool, rdb := testEnv(t)
	cfg.FrontendDist = writeTestFrontendDist(t)
	ts := newServer(t, cfg, pool, rdb)
	defer ts.Close()

	for _, p := range []string{"/", "/login", "/register", "/dashboard", "/admin"} {
		resp, body := apiGet(t, &http.Client{}, ts.URL, p)
		if resp.StatusCode != http.StatusOK || !bytes.Contains(body, []byte("spa-marker")) {
			t.Fatalf("%s: want SPA index, got %d %q", p, resp.StatusCode, body)
		}
	}

	resp, body := apiGet(t, &http.Client{}, ts.URL, "/assets/app.txt")
	if resp.StatusCode != http.StatusOK || string(body) != "asset-ok" {
		t.Fatalf("assets: %d %q", resp.StatusCode, body)
	}
	resp, body = apiGet(t, &http.Client{}, ts.URL, "/favicon.svg")
	if resp.StatusCode != http.StatusOK || !bytes.Contains(body, []byte("<svg")) {
		t.Fatalf("favicon: %d", resp.StatusCode)
	}

	resp, body = apiGet(t, &http.Client{}, ts.URL, "/healthz")
	if resp.StatusCode != http.StatusOK || string(body) != "ok" {
		t.Fatalf("healthz: %d", resp.StatusCode)
	}

	resp, _ = apiPost(t, &http.Client{}, ts.URL, "/api/links", map[string]string{"url": "https://x.com"})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("api still protected: %d", resp.StatusCode)
	}

	resp, body = apiGet(t, &http.Client{}, ts.URL, "/missing-xxxx")
	if resp.StatusCode != http.StatusNotFound || !bytes.Contains(body, []byte(`data-reason="not_found"`)) {
		t.Fatalf("slug 404: %d %s", resp.StatusCode, body)
	}

	resp, body = apiGet(t, &http.Client{}, ts.URL, "/dashboard/extra")
	if resp.StatusCode != http.StatusNotFound || bytes.Contains(body, []byte("spa-marker")) {
		t.Fatalf("multi-segment must not SPA fallback: %d", resp.StatusCode)
	}

	resp, body = apiGet(t, &http.Client{}, ts.URL, "/nowhere/nested/path")
	if resp.StatusCode != http.StatusNotFound || bytes.Contains(body, []byte("spa-marker")) {
		t.Fatalf("unknown nested path: %d", resp.StatusCode)
	}

	// 登录后短链仍 302
	c := clientWithJar(t)
	_, _ = apiPost(t, c, ts.URL, "/api/auth/register", map[string]string{
		"email": "spa@example.com", "password": "secret123456",
	})
	_, _ = apiPost(t, c, ts.URL, "/api/links", map[string]string{
		"url": "https://spa-target.example", "slug": "SpaLnk",
	})
	resp, _ = apiGet(t, &http.Client{}, ts.URL, "/SpaLnk")
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("redirect: %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
}

func TestOwnershipWhileLinkActive(t *testing.T) {
	cfg, pool, rdb := testEnv(t)
	ts := newServer(t, cfg, pool, rdb)
	defer ts.Close()

	alice := clientWithJar(t)
	_, _ = apiPost(t, alice, ts.URL, "/api/auth/register", map[string]string{
		"email": "owner@example.com", "password": "secret123456",
	})
	resp, body := apiPost(t, alice, ts.URL, "/api/links", map[string]string{
		"url": "https://owned.example", "slug": "OwnMe",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create: %d %s", resp.StatusCode, body)
	}

	var created struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(body, &created)

	bob := clientWithJar(t)
	_, _ = apiPost(t, bob, ts.URL, "/api/auth/register", map[string]string{
		"email": "intruder@example.com", "password": "secret123456",
	})

	resp, b := apiGet(t, bob, ts.URL, "/api/links")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("bob list: %d", resp.StatusCode)
	}
	var list struct {
		Links []struct {
			ID int64 `json:"id"`
		} `json:"links"`
	}
	_ = json.Unmarshal(b, &list)
	for _, lk := range list.Links {
		if lk.ID == created.ID {
			t.Fatal("bob must not see alice link in list")
		}
	}

	resp, _ = apiGet(t, bob, ts.URL, "/api/links/"+strconv.FormatInt(created.ID, 10)+"/stats")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("bob stats on active link: %d", resp.StatusCode)
	}
}