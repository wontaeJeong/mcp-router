package audit

import (
	"context"
	"encoding/json"
	"time"
)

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

type Repository interface {
	Append(ctx context.Context, event Event) error
}
