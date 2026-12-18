package user

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rodericliu/gbstudy/backend/internal/email"
)

type User struct {
	ID           int64
	Email        string
	PasswordHash *string
	IsAdmin      bool
}

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Create(ctx context.Context, normalizedEmail, passwordHash string, isAdmin bool) (User, error) {
	var u User
	var ph *string
	if passwordHash != "" {
		ph = &passwordHash
	}
	err := s.pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, is_admin)
		VALUES ($1, $2, $3)
		RETURNING id, email, password_hash, is_admin`,
		normalizedEmail, ph, isAdmin,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.IsAdmin)
	return u, err
}

func (s *Store) ByNormalizedEmail(ctx context.Context, normalized string) (User, error) {
	var u User
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, password_hash, is_admin FROM users
		WHERE LOWER(BTRIM(email)) = $1`, normalized,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.IsAdmin)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, nil
	}
	return u, err
}

func (s *Store) ClearPasswordHash(ctx context.Context, userID int64, hash string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE users SET password_hash = NULL, updated_at = NOW()
		WHERE id = $1 AND password_hash = $2`, userID, hash)
	return err
}

func (s *Store) SetPasswordHashIfEmpty(ctx context.Context, userID int64, hash string) (bool, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE users SET password_hash = $2, updated_at = NOW()
		WHERE id = $1 AND (password_hash IS NULL OR password_hash = '')`, userID, hash)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (s *Store) EnsureAdmin(ctx context.Context, normalizedEmail string) (User, bool, error) {
	u, err := s.ByNormalizedEmail(ctx, normalizedEmail)
	if err != nil {
		return User{}, false, err
	}
	if u.ID != 0 {
		return u, false, nil
	}
	u, err = s.Create(ctx, normalizedEmail, "", true)
	return u, true, err
}

func NormalizeRegisterInput(raw string) string {
	return email.Normalize(raw)
}