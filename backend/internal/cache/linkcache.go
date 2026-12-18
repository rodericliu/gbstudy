package cache

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rodericliu/gbstudy/backend/internal/link"
)

type Entry struct {
	Version   int64              `json:"v"` // unix nano of updated_at
	Status    link.ResolveReason `json:"status"`
	LinkID    int64              `json:"link_id,omitempty"`
	URL       string             `json:"url,omitempty"`
	ExpiresAt *time.Time         `json:"expires_at,omitempty"`
}

func Key(slug string) string {
	return "link:" + slug
}

type LinkCache struct {
	rdb *redis.Client
}

func NewLinkCache(rdb *redis.Client) *LinkCache {
	return &LinkCache{rdb: rdb}
}

func versionFrom(t time.Time) int64 {
	return t.UTC().UnixNano()
}

func (c *LinkCache) Get(ctx context.Context, slug string) (*Entry, error) {
	if c == nil || c.rdb == nil {
		return nil, redis.Nil
	}
	raw, err := c.rdb.Get(ctx, Key(slug)).Bytes()
	if err != nil {
		return nil, err
	}
	var e Entry
	if err := json.Unmarshal(raw, &e); err != nil {
		return nil, err
	}
	return &e, nil
}

func (c *LinkCache) SetIfNewer(ctx context.Context, slug string, e Entry, ttl time.Duration) {
	if c == nil || c.rdb == nil {
		return
	}
	if ttl < time.Second {
		ttl = time.Second
	}
	existing, err := c.Get(ctx, slug)
	if err == nil && existing != nil && existing.Version >= e.Version {
		return
	}
	body, _ := json.Marshal(e)
	if err := c.rdb.Set(ctx, Key(slug), body, ttl).Err(); err != nil {
		log.Printf("redis set %s: %v", slug, err)
	}
}

func TTLFor(row link.Row, now time.Time) time.Duration {
	const maxTTL = 60 * time.Second
	if row.ResolveReason(now) != link.ReasonActive {
		return maxTTL
	}
	ttl := maxTTL
	if row.ExpiresAt != nil {
		rem := row.ExpiresAt.Sub(now)
		if rem < ttl {
			ttl = rem
		}
		if ttl < time.Second {
			ttl = time.Second
		}
	}
	return ttl
}

func EntryFromRow(row link.Row, now time.Time) Entry {
	reason := row.ResolveReason(now)
	e := Entry{
		Version: versionFrom(row.UpdatedAt),
		Status:  reason,
	}
	if reason == link.ReasonActive {
		e.LinkID = row.ID
		e.URL = row.OriginalURL
		e.ExpiresAt = row.ExpiresAt
	}
	return e
}