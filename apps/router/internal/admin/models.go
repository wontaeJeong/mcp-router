package admin

import (
	"errors"
	"time"

	"mcp-router/apps/router/internal/rewrite"
	"mcp-router/apps/router/internal/routing"
)

var (
	ErrConflict     = errors.New("admin: optimistic lock conflict")
	ErrInvalidRule  = errors.New("admin: invalid rewrite rule")
	ErrRuleNotFound = errors.New("admin: rewrite rule not found")
	ErrInvalidPage  = errors.New("admin: invalid page")
)

type Route struct {
	ID               string
	Slug             string
	DisplayName      string
	Description      string
	UpstreamURL      string
	UpstreamAuthMode routing.UpstreamAuthMode
	SecretConfigured bool
	Enabled          bool
	RequestTimeout   time.Duration
	Version          int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type RouteWrite struct {
	ID                   string
	Slug                 string
	DisplayName          string
	Description          string
	UpstreamURL          string
	UpstreamAuthMode     routing.UpstreamAuthMode
	UpstreamSecret       *UpstreamSecret
	RemoveUpstreamSecret bool
	Enabled              bool
	RequestTimeout       time.Duration
	Version              int64
}

type UpstreamSecret struct {
	BearerToken *string           `json:"bearerToken,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
}

type RouteListQuery struct {
	AfterID string
	Limit   int
	Enabled *bool
}

type RoutePage struct {
	Items      []Route
	NextCursor string
}

type RewriteRule struct {
	ID          string
	RouteID     string
	Name        string
	Enabled     bool
	Priority    int
	MatchMethod string
	MatchName   string
	Operations  []rewrite.RewriteOperation
	Version     int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type RewriteRuleWrite struct {
	ID          string
	RouteID     string
	Name        string
	Enabled     bool
	Priority    int
	MatchMethod string
	MatchName   string
	Operations  []rewrite.RewriteOperation
	Version     int64
}

func (query RouteListQuery) Valid() bool {
	return query.Limit >= 1 && query.Limit <= 200
}
