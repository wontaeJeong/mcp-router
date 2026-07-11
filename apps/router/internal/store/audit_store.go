package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"mcp-router/apps/router/internal/audit"
)

type AuditStore struct {
	pool *pgxpool.Pool
}

var _ audit.Repository = (*AuditStore)(nil)

func NewAuditStore(pool *pgxpool.Pool) *AuditStore {
	return &AuditStore{pool: pool}
}

func (store *AuditStore) Append(ctx context.Context, event audit.Event) (audit.Event, error) {
	if event.ID == "" {
		id, err := newUUID()
		if err != nil {
			return audit.Event{}, err
		}
		event.ID = id
	}
	before, err := audit.RedactDocument(event.BeforeData)
	if err != nil {
		return audit.Event{}, fmt.Errorf("redact audit before data: %w", err)
	}
	after, err := audit.RedactDocument(event.AfterData)
	if err != nil {
		return audit.Event{}, fmt.Errorf("redact audit after data: %w", err)
	}
	if event.CreatedAt.IsZero() {
		return store.insert(ctx, insertAuditEventSQL, event, before, after)
	}
	return store.insert(ctx, insertAuditEventWithTimeSQL, event, before, after, event.CreatedAt)
}

func (store *AuditStore) List(ctx context.Context, query audit.ListQuery) (audit.Page, error) {
	if query.Limit < 1 || query.Limit > 200 {
		return audit.Page{}, audit.ErrInvalidPage
	}
	var createdAt *time.Time
	var id string
	if query.Before != nil {
		createdAt = &query.Before.CreatedAt
		id = query.Before.ID
	}
	rows, err := store.pool.Query(ctx, listAuditEventsSQL, query.Action, createdAt, id, query.Limit+1)
	if err != nil {
		return audit.Page{}, fmt.Errorf("list audit events: %w", err)
	}
	defer rows.Close()
	items := make([]audit.Event, 0, query.Limit)
	for rows.Next() {
		event, err := scanAuditEvent(rows)
		if err != nil {
			return audit.Page{}, err
		}
		items = append(items, event)
	}
	if err := rows.Err(); err != nil {
		return audit.Page{}, fmt.Errorf("iterate audit events: %w", err)
	}
	page := audit.Page{Items: items}
	if len(items) > query.Limit {
		last := items[query.Limit-1]
		page.NextCursor = &audit.Cursor{CreatedAt: last.CreatedAt, ID: last.ID}
		page.Items = items[:query.Limit]
	}
	return page, nil
}

func (store *AuditStore) insert(ctx context.Context, sql string, event audit.Event, before []byte, after []byte, arguments ...any) (audit.Event, error) {
	values := []any{event.ID, event.ActorSubject, event.ActorLoginID, event.Action, event.ResourceType, nullString(event.ResourceID), event.RequestID, before, after}
	values = append(values, arguments...)
	returned, err := scanAuditEvent(store.pool.QueryRow(ctx, sql, values...))
	if err != nil {
		return audit.Event{}, err
	}
	return returned, nil
}

type auditScanner interface{ Scan(dest ...any) error }

func scanAuditEvent(row auditScanner) (audit.Event, error) {
	var event audit.Event
	var resourceID *string
	if err := row.Scan(&event.ID, &event.ActorSubject, &event.ActorLoginID, &event.Action, &event.ResourceType,
		&resourceID, &event.RequestID, &event.BeforeData, &event.AfterData, &event.CreatedAt); err != nil {
		return audit.Event{}, fmt.Errorf("scan audit event: %w", err)
	}
	if resourceID != nil {
		event.ResourceID = *resourceID
	}
	return event, nil
}

const auditFields = `id, actor_subject, actor_login_id, action, resource_type, resource_id, request_id, before_data, after_data, created_at`
const insertAuditEventSQL = `INSERT INTO audit_events (id, actor_subject, actor_login_id, action, resource_type, resource_id, request_id, before_data, after_data) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING ` + auditFields
const insertAuditEventWithTimeSQL = `INSERT INTO audit_events (id, actor_subject, actor_login_id, action, resource_type, resource_id, request_id, before_data, after_data, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING ` + auditFields
const listAuditEventsSQL = `SELECT ` + auditFields + ` FROM audit_events WHERE ($1 = '' OR action = $1) AND ($2::timestamptz IS NULL OR (created_at, id) < ($2, NULLIF($3, '')::uuid)) ORDER BY created_at DESC, id DESC LIMIT $4`
