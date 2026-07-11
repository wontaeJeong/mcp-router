package session

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("session: not found")

type Session struct {
	IDHash            []byte
	Subject           string
	LoginID           string
	Groups            []string
	CSRFSecret        []byte
	ExpiresAt         time.Time
	AbsoluteExpiresAt time.Time
	CreatedAt         time.Time
	LastSeenAt        time.Time
}

type Touch struct {
	IDHash          []byte
	ExpiresAt       time.Time
	SeenAt          time.Time
	MinimumInterval time.Duration
}

type Repository interface {
	Create(ctx context.Context, session Session) error
	Rotate(ctx context.Context, previousIDHash []byte, next Session) error
	FindByIDHash(ctx context.Context, idHash []byte) (Session, error)
	FindActiveByIDHash(ctx context.Context, idHash []byte, now time.Time) (Session, error)
	Touch(ctx context.Context, touch Touch) error
	DeleteByIDHash(ctx context.Context, idHash []byte) error
	DeleteExpired(ctx context.Context, now time.Time) (int64, error)
}
