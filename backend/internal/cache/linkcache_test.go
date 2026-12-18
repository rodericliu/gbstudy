//go:build integration

package cache_test

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rodericliu/gbstudy/backend/internal/cache"
	"github.com/rodericliu/gbstudy/backend/internal/link"
)

func testRedis(t *testing.T) *redis.Client {
	t.Helper()
	url := os.Getenv("REDIS_URL")
	if url == "" {
		url = "redis://localhost:6379/1"
	}
	opt, err := redis.ParseURL(url)
	if err != nil {
		t.Fatalf("redis url: %v", err)
	}
	rdb := redis.NewClient(opt)
	if err := rdb.FlushDB(context.Background()).Err(); err != nil {
		t.Fatalf("flush: %v", err)
	}
	t.Cleanup(func() { _ = rdb.Close() })
	return rdb
}

func TestSetIfNewerRejectsStaleOverwrite(t *testing.T) {
	rdb := testRedis(t)
	lc := cache.NewLinkCache(rdb)
	ctx := context.Background()
	slug := "CacheRace"

	newer := cache.Entry{Version: 2000, Status: link.ReasonNotFound}
	older := cache.Entry{Version: 1000, Status: link.ReasonActive, URL: "https://stale.example"}

	if !lc.SetIfNewer(ctx, slug, newer, time.Minute) {
		t.Fatal("expected newer tombstone to write")
	}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			lc.SetIfNewer(ctx, slug, older, time.Minute)
		}()
	}
	wg.Wait()

	got, err := lc.Get(ctx, slug)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != link.ReasonNotFound || got.Version != newer.Version {
		t.Fatalf("stale overwrote cache: %+v", got)
	}
}

func TestSetIfNewerConcurrentNewerWins(t *testing.T) {
	rdb := testRedis(t)
	lc := cache.NewLinkCache(rdb)
	ctx := context.Background()
	slug := "VerWin"

	base := cache.Entry{Version: 500, Status: link.ReasonActive, URL: "https://a.example"}
	_ = lc.SetIfNewer(ctx, slug, base, time.Minute)

	win := cache.Entry{Version: 900, Status: link.ReasonDisabled}
	lose := cache.Entry{Version: 800, Status: link.ReasonActive, URL: "https://b.example"}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); lc.SetIfNewer(ctx, slug, lose, time.Minute) }()
		go func() { defer wg.Done(); lc.SetIfNewer(ctx, slug, win, time.Minute) }()
	}
	wg.Wait()

	got, err := lc.Get(ctx, slug)
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != win.Version || got.Status != link.ReasonDisabled {
		t.Fatalf("expected disabled v900, got %+v", got)
	}
}