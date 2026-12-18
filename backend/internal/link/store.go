package link

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrSlugTaken = errors.New("slug taken")

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Create(ctx context.Context, ownerID int64, slug, url string, expires *time.Time) (Row, error) {
	var row Row
	err := s.pool.QueryRow(ctx, `
		INSERT INTO short_links (owner_id, slug, original_url, expires_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, owner_id, slug, original_url, expires_at, deleted_at, disabled_at, created_at, updated_at`,
		ownerID, slug, url, expires,
	).Scan(&row.ID, &row.OwnerID, &row.Slug, &row.OriginalURL, &row.ExpiresAt,
		&row.DeletedAt, &row.DisabledAt, &row.CreatedAt, &row.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return Row{}, ErrSlugTaken
		}
		return Row{}, err
	}
	return row, nil
}

func (s *Store) GetBySlug(ctx context.Context, slug string) (Row, error) {
	var row Row
	err := s.pool.QueryRow(ctx, `
		SELECT id, owner_id, slug, original_url, expires_at, deleted_at, disabled_at, created_at, updated_at
		FROM short_links WHERE slug = $1`, slug,
	).Scan(&row.ID, &row.OwnerID, &row.Slug, &row.OriginalURL, &row.ExpiresAt,
		&row.DeletedAt, &row.DisabledAt, &row.CreatedAt, &row.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Row{}, nil
	}
	return row, err
}

func (s *Store) ListByOwner(ctx context.Context, ownerID int64) ([]Row, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, owner_id, slug, original_url, expires_at, deleted_at, disabled_at, created_at, updated_at
		FROM short_links
		WHERE owner_id = $1 AND deleted_at IS NULL
		ORDER BY created_at DESC`, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Row
	for rows.Next() {
		var r Row
		if err := rows.Scan(&r.ID, &r.OwnerID, &r.Slug, &r.OriginalURL, &r.ExpiresAt,
			&r.DeletedAt, &r.DisabledAt, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) ListAll(ctx context.Context) ([]Row, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, owner_id, slug, original_url, expires_at, deleted_at, disabled_at, created_at, updated_at
		FROM short_links
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Row
	for rows.Next() {
		var r Row
		if err := rows.Scan(&r.ID, &r.OwnerID, &r.Slug, &r.OriginalURL, &r.ExpiresAt,
			&r.DeletedAt, &r.DisabledAt, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) GetOwned(ctx context.Context, id, ownerID int64) (Row, error) {
	var r Row
	err := s.pool.QueryRow(ctx, `
		SELECT id, owner_id, slug, original_url, expires_at, deleted_at, disabled_at, created_at, updated_at
		FROM short_links WHERE id = $1 AND owner_id = $2`, id, ownerID,
	).Scan(&r.ID, &r.OwnerID, &r.Slug, &r.OriginalURL, &r.ExpiresAt,
		&r.DeletedAt, &r.DisabledAt, &r.CreatedAt, &r.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Row{}, nil
	}
	return r, err
}

func (s *Store) SoftDelete(ctx context.Context, id, ownerID int64) (Row, error) {
	var r Row
	err := s.pool.QueryRow(ctx, `
		UPDATE short_links
		SET deleted_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND owner_id = $2 AND deleted_at IS NULL
		RETURNING id, owner_id, slug, original_url, expires_at, deleted_at, disabled_at, created_at, updated_at`,
		id, ownerID,
	).Scan(&r.ID, &r.OwnerID, &r.Slug, &r.OriginalURL, &r.ExpiresAt,
		&r.DeletedAt, &r.DisabledAt, &r.CreatedAt, &r.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Row{}, nil
	}
	return r, err
}

func (s *Store) GetByID(ctx context.Context, id int64) (Row, error) {
	var r Row
	err := s.pool.QueryRow(ctx, `
		SELECT id, owner_id, slug, original_url, expires_at, deleted_at, disabled_at, created_at, updated_at
		FROM short_links WHERE id = $1`, id,
	).Scan(&r.ID, &r.OwnerID, &r.Slug, &r.OriginalURL, &r.ExpiresAt,
		&r.DeletedAt, &r.DisabledAt, &r.CreatedAt, &r.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Row{}, nil
	}
	return r, err
}

func (s *Store) SetDisabled(ctx context.Context, id int64, disabled bool) (Row, error) {
	var r Row
	var err error
	if disabled {
		err = s.pool.QueryRow(ctx, `
			UPDATE short_links
			SET disabled_at = COALESCE(disabled_at, NOW()), updated_at = NOW()
			WHERE id = $1 AND deleted_at IS NULL
			RETURNING id, owner_id, slug, original_url, expires_at, deleted_at, disabled_at, created_at, updated_at`, id,
		).Scan(&r.ID, &r.OwnerID, &r.Slug, &r.OriginalURL, &r.ExpiresAt,
			&r.DeletedAt, &r.DisabledAt, &r.CreatedAt, &r.UpdatedAt)
	} else {
		err = s.pool.QueryRow(ctx, `
			UPDATE short_links
			SET disabled_at = NULL, updated_at = NOW()
			WHERE id = $1 AND deleted_at IS NULL
			RETURNING id, owner_id, slug, original_url, expires_at, deleted_at, disabled_at, created_at, updated_at`, id,
		).Scan(&r.ID, &r.OwnerID, &r.Slug, &r.OriginalURL, &r.ExpiresAt,
			&r.DeletedAt, &r.DisabledAt, &r.CreatedAt, &r.UpdatedAt)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return Row{}, nil
	}
	return r, err
}

func (s *Store) RecordClick(ctx context.Context, linkID int64, ua string, ipHash []byte) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO click_events (short_link_id, user_agent, ip_hash)
		VALUES ($1, $2, $3)`, linkID, ua, ipHash)
	return err
}

type DayCount struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

func (s *Store) StatsLast30Days(ctx context.Context, linkID int64, loc *time.Location) ([]DayCount, error) {
	now := time.Now().In(loc)
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc).AddDate(0, 0, -29)

	rows, err := s.pool.Query(ctx, `
		SELECT (clicked_at AT TIME ZONE $2)::date AS d, COUNT(*)::int
		FROM click_events
		WHERE short_link_id = $1
		  AND clicked_at >= $3
		GROUP BY d
		ORDER BY d`, linkID, loc.String(), start.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := map[string]int{}
	for rows.Next() {
		var d time.Time
		var c int
		if err := rows.Scan(&d, &c); err != nil {
			return nil, err
		}
		counts[d.Format("2006-01-02")] = c
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var out []DayCount
	for i := 0; i < 30; i++ {
		day := start.AddDate(0, 0, i)
		key := day.Format("2006-01-02")
		out = append(out, DayCount{Date: key, Count: counts[key]})
	}
	return out, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}