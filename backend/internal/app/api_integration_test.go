//go:build integration

package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/rodericliu/gbstudy/backend/internal/app"
	"github.com/rodericliu/gbstudy/backend/internal/auth"
	"github.com/rodericliu/gbstudy/backend/internal/cache"
	"github.com/rodericliu/gbstudy/backend/internal/config"
	"github.com/rodericliu/gbstudy/backend/internal/db"
	"github.com/rodericliu/gbstudy/backend/internal/reserved"
	"github.com/rodericliu/gbstudy/backend/internal/user"
)

func testEnv(t *testing.T) (config.Config, *pgxpool.Pool, *redis.Client) {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://shortlink:shortlink@localhost:5432/shortlink_test?sslmode=disable"
	}
	cfg := config.Config{
		DatabaseURL: dsn,
		RedisURL:    envOr("REDIS_URL", "redis://localhost:6379/1"),
		SessionTTL:  24 * time.Hour,
		IPHMACKey:   []byte("test-key"),
		AppBaseURL:  "http://example.com",
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	if err := db.RunMigrations(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	_, _ = pool.Exec(ctx, `TRUNCATE click_events, sessions, short_links, users RESTART IDENTITY CASCADE`)

	opt, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		t.Fatalf("redis url: %v", err)
	}
	rdb := redis.NewClient(opt)
	if err := rdb.FlushDB(ctx).Err(); err != nil {
		t.Fatalf("redis flush: %v", err)
	}
	t.Cleanup(func() { pool.Close(); _ = rdb.Close() })
	return cfg, pool, rdb
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

type errBody struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func newServer(t *testing.T, cfg config.Config, pool *pgxpool.Pool, rdb *redis.Client) *httptest.Server {
	t.Helper()
	srv := app.NewServer(cfg, pool, rdb)
	return httptest.NewServer(srv.Handler())
}

func clientWithJar(t *testing.T) *http.Client {
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Client{Jar: jar}
}

func apiPost(t *testing.T, c *http.Client, base, path string, body any) (*http.Response, []byte) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req, err := http.NewRequest(http.MethodPost, base+path, &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://example.com")
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	return resp, b
}

func noRedirectClient(c *http.Client) *http.Client {
	if c == nil {
		c = &http.Client{}
	}
	c2 := *c
	c2.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &c2
}

func apiGet(t *testing.T, c *http.Client, base, path string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, base+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := noRedirectClient(c).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	return resp, b
}

func apiDelete(t *testing.T, c *http.Client, base, path string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodDelete, base+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", "http://example.com")
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	return resp, b
}

func TestRegisterLoginReservedEmail(t *testing.T) {
	cfg, pool, rdb := testEnv(t)
	ts := newServer(t, cfg, pool, rdb)
	defer ts.Close()
	c := clientWithJar(t)

	resp, body := apiPost(t, c, ts.URL, "/api/auth/register", map[string]string{
		"email": "RodericLiu@gmail.com", "password": "secret123456",
	})
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("reserved email: %d %s", resp.StatusCode, body)
	}
	var eb errBody
	_ = json.Unmarshal(body, &eb)
	if eb.Error != "email_reserved" {
		t.Fatalf("got %#v", eb)
	}

	resp, _ = apiPost(t, c, ts.URL, "/api/auth/register", map[string]string{
		"email": "user@example.com", "password": "secret123456",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register: %d", resp.StatusCode)
	}

	resp, _ = apiPost(t, c, ts.URL, "/api/auth/login", map[string]string{
		"email": "user@example.com", "password": "wrong",
	})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("login bad pw: %d", resp.StatusCode)
	}

	resp, _ = apiPost(t, c, ts.URL, "/api/auth/login", map[string]string{
		"email": "user@example.com", "password": "secret123456",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login: %d", resp.StatusCode)
	}
}

func TestUnauthenticatedRejected(t *testing.T) {
	cfg, pool, rdb := testEnv(t)
	ts := newServer(t, cfg, pool, rdb)
	defer ts.Close()
	c := &http.Client{}
	resp, _ := apiPost(t, c, ts.URL, "/api/links", map[string]string{"url": "https://a.com"})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestLinkRulesRedirectCache(t *testing.T) {
	cfg, pool, rdb := testEnv(t)
	ts := newServer(t, cfg, pool, rdb)
	defer ts.Close()
	c := clientWithJar(t)

	_, _ = apiPost(t, c, ts.URL, "/api/auth/register", map[string]string{
		"email": "alice@example.com", "password": "secret123456",
	})

	resp, body := apiPost(t, c, ts.URL, "/api/links", map[string]string{"url": "ftp://bad.com"})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("ftp: %d %s", resp.StatusCode, body)
	}

	resp, body = apiPost(t, c, ts.URL, "/api/links", map[string]string{
		"url": "https://example.com", "slug": "login",
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("reserved slug: %d %s", resp.StatusCode, body)
	}
	var eb errBody
	_ = json.Unmarshal(body, &eb)
	if eb.Error != "slug_reserved" {
		t.Fatalf("%#v", eb)
	}

	resp, _ = apiPost(t, c, ts.URL, "/api/links", map[string]string{
		"url": "https://example.com", "slug": "MyLink",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create: %d", resp.StatusCode)
	}

	resp, _ = apiPost(t, clientWithJar(t), ts.URL, "/api/auth/register", map[string]string{
		"email": "bob@example.com", "password": "secret123456",
	})
	// bob without cookie on same jar - use new client and login
	bob := clientWithJar(t)
	_, _ = apiPost(t, bob, ts.URL, "/api/auth/login", map[string]string{
		"email": "bob@example.com", "password": "secret123456",
	})
	resp, _ = apiPost(t, bob, ts.URL, "/api/links", map[string]string{
		"url": "https://other.com", "slug": "MyLink",
	})
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("slug conflict: %d", resp.StatusCode)
	}

	resp, html := apiGet(t, &http.Client{}, ts.URL, "/MyLink")
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("302: %d", resp.StatusCode)
	}
	if loc := resp.Header.Get("Location"); loc != "https://example.com" {
		t.Fatalf("location %q", loc)
	}

	resp, html = apiGet(t, &http.Client{}, ts.URL, "/missing-xxxx")
	if resp.StatusCode != http.StatusNotFound || !bytes.Contains(html, []byte(`data-reason="not_found"`)) {
		t.Fatalf("404: %d %s", resp.StatusCode, html)
	}

	past := time.Now().UTC().Add(-time.Hour)
	resp, _ = apiPost(t, c, ts.URL, "/api/links", map[string]any{
		"url": "https://expired.example", "slug": "exp1", "expires_at": past,
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("past expiry create: %d", resp.StatusCode)
	}
	soon := time.Now().UTC().Add(2 * time.Second)
	resp, _ = apiPost(t, c, ts.URL, "/api/links", map[string]any{
		"url": "https://expired.example", "slug": "exp2", "expires_at": soon,
	})
	time.Sleep(2500 * time.Millisecond)
	resp, html = apiGet(t, &http.Client{}, ts.URL, "/exp2")
	if resp.StatusCode != http.StatusGone || !bytes.Contains(html, []byte(`data-reason="expired"`)) {
		t.Fatalf("expired: %d %s", resp.StatusCode, html)
	}

	// admin disable/enable + cache
	seedAdmin(t, pool, "secret123456")
	adm := clientWithJar(t)
	_, _ = apiPost(t, adm, ts.URL, "/api/auth/login", map[string]string{
		"email": reserved.AdminEmail, "password": "secret123456",
	})

	var list struct {
		Links []struct {
			ID   int64  `json:"id"`
			Slug string `json:"slug"`
		} `json:"links"`
	}
	resp, b := apiGet(t, c, ts.URL, "/api/links")
	_ = json.Unmarshal(b, &list)
	var id int64
	for _, lk := range list.Links {
		if lk.Slug == "MyLink" {
			id = lk.ID
			break
		}
	}
	if id == 0 {
		t.Fatal("MyLink not in list")
	}

	resp, _ = apiPost(t, adm, ts.URL, "/api/admin/links/"+strconv.FormatInt(id, 10)+"/disable", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("disable: %d", resp.StatusCode)
	}

	resp, html = apiGet(t, &http.Client{}, ts.URL, "/MyLink")
	if resp.StatusCode != http.StatusGone || !bytes.Contains(html, []byte(`data-reason="disabled"`)) {
		t.Fatalf("disabled: %d", resp.StatusCode)
	}

	lc := cache.NewLinkCache(rdb)
	entry, err := lc.Get(context.Background(), "MyLink")
	if err != nil {
		t.Fatalf("cache: %v", err)
	}
	if entry.Status != "disabled" {
		t.Fatalf("cache status %q", entry.Status)
	}

	resp, _ = apiPost(t, adm, ts.URL, "/api/admin/links/"+strconv.FormatInt(id, 10)+"/enable", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("enable: %d", resp.StatusCode)
	}

	entry, _ = lc.Get(context.Background(), "MyLink")
	if entry.Status != "active" {
		t.Fatalf("after enable cache %q", entry.Status)
	}

	resp, _ = apiGet(t, &http.Client{}, ts.URL, "/MyLink")
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("after enable redirect: %d", resp.StatusCode)
	}

	resp, _ = apiPost(t, adm, ts.URL, "/api/admin/links/"+strconv.FormatInt(id, 10)+"/disable", nil)
	resp, _ = apiDelete(t, c, ts.URL, "/api/links/"+strconv.FormatInt(id, 10))
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete: %d", resp.StatusCode)
	}

	resp, html = apiGet(t, &http.Client{}, ts.URL, "/MyLink")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("deleted: %d", resp.StatusCode)
	}

	resp, _ = apiGet(t, bob, ts.URL, "/api/links/"+strconv.FormatInt(id, 10)+"/stats")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("bob stats: %d", resp.StatusCode)
	}

	resp, _ = apiPost(t, bob, ts.URL, "/api/admin/links/"+strconv.FormatInt(id, 10)+"/disable", nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("bob admin: %d", resp.StatusCode)
	}
}

func seedAdmin(t *testing.T, pool *pgxpool.Pool, password string) {
	t.Helper()
	ctx := context.Background()
	users := user.NewStore(pool)
	norm := reserved.AdminEmail
	u, _ := users.ByNormalizedEmail(ctx, norm)
	if u.ID == 0 {
		var err error
		u, _, err = users.EnsureAdmin(ctx, norm)
		if err != nil {
			t.Fatal(err)
		}
	}
	hash, _ := auth.HashPassword(password)
	_, _ = users.SetPasswordHashIfEmpty(ctx, u.ID, hash)
}