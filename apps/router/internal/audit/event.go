package audit

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

var ErrInvalidPage = errors.New("audit: invalid page")

type Event struct {
	ID           string
	ActorSubject string
	ActorLoginID string
	Action       string
	ResourceType string
	ResourceID   string
	RequestID    string
	BeforeData   json.RawMessage
	AfterData    json.RawMessage
	CreatedAt    time.Time
}

type Cursor struct {
	CreatedAt time.Time
	ID        string
}

type ListQuery struct {
	Action string
	Before *Cursor
	Limit  int
}

type Page struct {
	Items      []Event
	NextCursor *Cursor
}

type Repository interface {
	Append(ctx context.Context, event Event) (Event, error)
	List(ctx context.Context, query ListQuery) (Page, error)
}
