package admin

import (
	"context"

	"mcp-router/apps/router/internal/rewrite"
	"mcp-router/apps/router/internal/routing"
)

type RouteRepository interface {
	Create(ctx context.Context, route routing.Route) (routing.Route, error)
	Get(ctx context.Context, id string) (routing.Route, error)
	Update(ctx context.Context, route routing.Route) (routing.Route, error)
	Delete(ctx context.Context, id string, version int64) error
}

type RewriteRuleRepository interface {
	Create(ctx context.Context, rule rewrite.RewriteRule) (rewrite.RewriteRule, error)
	Update(ctx context.Context, rule rewrite.RewriteRule) (rewrite.RewriteRule, error)
	Delete(ctx context.Context, routeID string, ruleID string, version int64) error
}
