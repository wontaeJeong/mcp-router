package rewrite

import (
	"context"
	"encoding/json"
	"time"

	"mcp-router/apps/router/internal/identity"
	"mcp-router/apps/router/internal/routing"
)

type OperationType string

const (
	OperationSet         OperationType = "set"
	OperationDelete      OperationType = "delete"
	OperationReplaceBody OperationType = "replace_body"
)

type RewriteOperation struct {
	Op    OperationType
	Path  string
	Value json.RawMessage
}

type RewriteRule struct {
	ID          string
	RouteID     string
	Name        string
	Enabled     bool
	Priority    int
	MatchMethod string
	MatchName   string
	Operations  []RewriteOperation
	Version     int64
	CreatedAt   time.Time
}

type Request struct {
	Body      []byte
	Identity  identity.Identity
	Route     routing.Route
	RequestID string
}

type Result struct {
	Body         []byte
	MatchedRules []string
	Operations   []RewriteOperation
	Warnings     []string
}

type Engine interface {
	Rewrite(ctx context.Context, request Request) (Result, error)
}

type Repository interface {
	ListEnabledByRouteID(ctx context.Context, routeID string) ([]RewriteRule, error)
}
