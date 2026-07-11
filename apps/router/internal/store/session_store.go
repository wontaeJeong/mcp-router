package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"mcp-router/apps/router/internal/session"
)

type SessionStore struct {
	pool *pgxpool.Pool
}

var _ session.Repository = (*SessionStore)(nil)

func NewSessionStore(pool *pgxpool.Pool) *SessionStore {
	return &SessionStore{pool: pool}
}

func (store *SessionStore) Create(ctx context.Context, value session.Session) error {
	groups, err := json.Marshal(value.Groups)
	if err != nil {
		return fmt.Errorf("marshal session groups: %w", err)
	}
	_, err = store.pool.Exec(ctx, createSessionSQL, value.IDHash, value.Subject, value.LoginID, groups, value.CSRFSecret,
		value.ExpiresAt, value.AbsoluteExpiresAt, value.CreatedAt, value.LastSeenAt)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return nil
}

func (store *SessionStore) Rotate(ctx context.Context, previousIDHash []byte, next session.Session) error {
	groups, err := json.Marshal(next.Groups)
	if err != nil {
		return fmt.Errorf("marshal replacement session groups: %w", err)
	}
	tx, err := store.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin session rotation: %w", err)
	}
	defer tx.Rollback(ctx)
	command, err := tx.Exec(ctx, deleteSessionSQL, previousIDHash)
	if err != nil {
		return fmt.Errorf("delete rotated session: %w", err)
	}
	if command.RowsAffected() == 0 {
		return session.ErrNotFound
	}
	_, err = tx.Exec(ctx, createSessionSQL, next.IDHash, next.Subject, next.LoginID, groups, next.CSRFSecret,
		next.ExpiresAt, next.AbsoluteExpiresAt, next.CreatedAt, next.LastSeenAt)
	if err != nil {
		return fmt.Errorf("create replacement session: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit session rotation: %w", err)
	}
	return nil
}

func (store *SessionStore) FindByIDHash(ctx context.Context, idHash []byte) (session.Session, error) {
	return store.find(ctx, findSessionSQL, idHash)
}

func (store *SessionStore) FindActiveByIDHash(ctx context.Context, idHash []byte, now time.Time) (session.Session, error) {
	return store.find(ctx, findActiveSessionSQL, idHash, now, now)
}

func (store *SessionStore) Touch(ctx context.Context, touch session.Touch) error {
	_, err := store.pool.Exec(ctx, touchSessionSQL, touch.IDHash, touch.ExpiresAt, touch.SeenAt, touch.MinimumInterval)
	if err != nil {
		return fmt.Errorf("touch session: %w", err)
	}
	return nil
}

func (store *SessionStore) DeleteByIDHash(ctx context.Context, idHash []byte) error {
	_, err := store.pool.Exec(ctx, deleteSessionSQL, idHash)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (store *SessionStore) DeleteExpired(ctx context.Context, now time.Time) (int64, error) {
	command, err := store.pool.Exec(ctx, deleteExpiredSessionsSQL, now)
	if err != nil {
		return 0, fmt.Errorf("delete expired sessions: %w", err)
	}
	return command.RowsAffected(), nil
}

func (store *SessionStore) find(ctx context.Context, sql string, arguments ...any) (session.Session, error) {
	row := store.pool.QueryRow(ctx, sql, arguments...)
	var value session.Session
	var groups []byte
	if err := row.Scan(&value.IDHash, &value.Subject, &value.LoginID, &groups, &value.CSRFSecret, &value.ExpiresAt,
		&value.AbsoluteExpiresAt, &value.CreatedAt, &value.LastSeenAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return session.Session{}, session.ErrNotFound
		}
		return session.Session{}, fmt.Errorf("scan session: %w", err)
	}
	if err := json.Unmarshal(groups, &value.Groups); err != nil {
		return session.Session{}, fmt.Errorf("unmarshal session groups: %w", err)
	}
	return value, nil
}

const sessionFields = `id_hash, subject, login_id, groups, csrf_secret, expires_at, absolute_expires_at, created_at, last_seen_at`
const createSessionSQL = `INSERT INTO admin_sessions (` + sessionFields + `) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
const findSessionSQL = `SELECT ` + sessionFields + ` FROM admin_sessions WHERE id_hash = $1`
const findActiveSessionSQL = `SELECT ` + sessionFields + ` FROM admin_sessions WHERE id_hash = $1 AND expires_at > $2 AND absolute_expires_at > $3`
const touchSessionSQL = `UPDATE admin_sessions SET expires_at = LEAST($2, absolute_expires_at), last_seen_at = $3 WHERE id_hash = $1 AND last_seen_at <= $3 - $4::interval`
const deleteSessionSQL = `DELETE FROM admin_sessions WHERE id_hash = $1`
const deleteExpiredSessionsSQL = `DELETE FROM admin_sessions WHERE expires_at <= $1 OR absolute_expires_at <= $1`
