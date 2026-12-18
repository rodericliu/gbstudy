package service

import (
	"context"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rodericliu/gbstudy/backend/internal/cache"
	"github.com/rodericliu/gbstudy/backend/internal/link"
)

type Link struct {
	Store *link.Store
	Cache *cache.LinkCache
}

func (s *Link) Resolve(ctx context.Context, slug string) (link.ResolveReason, string, link.Row, error) {
	now := time.Now().UTC()
	if s.Cache != nil {
		if e, err := s.Cache.Get(ctx, slug); err == nil && e != nil {
			switch e.Status {
			case link.ReasonNotFound:
				return link.ReasonNotFound, "", link.Row{}, nil
			case link.ReasonDisabled:
				return link.ReasonDisabled, "", link.Row{Slug: slug}, nil
			case link.ReasonExpired:
				return link.ReasonExpired, "", link.Row{Slug: slug}, nil
			case link.ReasonActive:
				if e.ExpiresAt != nil && !e.ExpiresAt.After(now) {
					return link.ReasonExpired, "", link.Row{Slug: slug}, nil
				}
				if e.URL != "" {
					return link.ReasonActive, e.URL, link.Row{ID: e.LinkID, Slug: slug, OriginalURL: e.URL, ExpiresAt: e.ExpiresAt}, nil
				}
			}
		} else if err != nil && err != redis.Nil {
			log.Printf("cache get %s: %v", slug, err)
		}
	}

	row, err := s.Store.GetBySlug(ctx, slug)
	if err != nil {
		return "", "", link.Row{}, err
	}
	reason := row.ResolveReason(now)
	entry := cache.EntryFromRow(row, now)
	ttl := cache.TTLFor(row, now)

	if s.Cache != nil {
		s.Cache.SetIfNewer(ctx, slug, entry, ttl)
	}

	if reason != link.ReasonActive {
		return reason, "", row, nil
	}
	return link.ReasonActive, row.OriginalURL, row, nil
}

func (s *Link) WriteCache(ctx context.Context, row link.Row) {
	if s.Cache == nil {
		return
	}
	now := time.Now().UTC()
	entry := cache.EntryFromRow(row, now)
	s.Cache.SetIfNewer(ctx, row.Slug, entry, cache.TTLFor(row, now))
}