package session

import (
	"context"
	"time"
)

type Session struct {
	IDHash     []byte
	Subject    string
	LoginID    string
	Groups     []string
	CSRFSecret []byte
	ExpiresAt  time.Time
	CreatedAt  time.Time
	LastSeenAt time.Time
}

type Repository interface {
	Create(ctx context.Context, session Session) error
	FindByIDHash(ctx context.Context, idHash []byte) (Session, error)
	DeleteByIDHash(ctx context.Context, idHash []byte) error
}
