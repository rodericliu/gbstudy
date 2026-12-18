package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const SessionCookieName = "session"

func NewSessionToken() (string, []byte, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, err
	}
	token := hex.EncodeToString(raw)
	h := sha256.Sum256(raw)
	return token, h[:], nil
}

func TokenHashFromCookie(token string) ([]byte, error) {
	raw, err := hex.DecodeString(token)
	if err != nil || len(raw) != 32 {
		return nil, err
	}
	h := sha256.Sum256(raw)
	return h[:], nil
}

type SessionUser struct {
	UserID   int64
	Email    string
	IsAdmin  bool
	HasPassword bool
}

func CreateSession(ctx context.Context, pool *pgxpool.Pool, userID int64, ttl time.Duration) (token string, expires time.Time, err error) {
	token, hash, err := NewSessionToken()
	if err != nil {
		return "", time.Time{}, err
	}
	expires = time.Now().UTC().Add(ttl)
	_, err = pool.Exec(ctx, `
		INSERT INTO sessions (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)`, userID, hash, expires)
	return token, expires, err
}

func RevokeSession(ctx context.Context, pool *pgxpool.Pool, tokenHash []byte) error {
	_, err := pool.Exec(ctx, `
		UPDATE sessions SET revoked_at = NOW() WHERE token_hash = $1 AND revoked_at IS NULL`, tokenHash)
	return err
}

func LookupSession(ctx context.Context, pool *pgxpool.Pool, token string) (*SessionUser, error) {
	hash, err := TokenHashFromCookie(token)
	if err != nil {
		return nil, err
	}
	var su SessionUser
	var pw *string
	err = pool.QueryRow(ctx, `
		SELECT u.id, u.email, u.is_admin, u.password_hash
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1
		  AND s.revoked_at IS NULL
		  AND s.expires_at > NOW()`, hash).Scan(&su.UserID, &su.Email, &su.IsAdmin, &pw)
	if err != nil {
		return nil, err
	}
	su.HasPassword = pw != nil && *pw != ""
	return &su, nil
}