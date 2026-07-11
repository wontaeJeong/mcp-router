package admin

import (
	"context"
)

type RouteRepository interface {
	Create(ctx context.Context, write RouteWrite) (Route, error)
	Get(ctx context.Context, id string) (Route, error)
	List(ctx context.Context, query RouteListQuery) (RoutePage, error)
	Update(ctx context.Context, write RouteWrite) (Route, error)
	Delete(ctx context.Context, id string, version int64) error
}

type RewriteRuleRepository interface {
	Create(ctx context.Context, write RewriteRuleWrite) (RewriteRule, error)
	Get(ctx context.Context, routeID string, ruleID string) (RewriteRule, error)
	ListByRouteID(ctx context.Context, routeID string) ([]RewriteRule, error)
	Update(ctx context.Context, write RewriteRuleWrite) (RewriteRule, error)
	Delete(ctx context.Context, routeID string, ruleID string, version int64) error
}
