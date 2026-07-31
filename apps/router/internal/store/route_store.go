package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"mcp-router/apps/router/internal/admin"
	"mcp-router/apps/router/internal/routing"
)

type RouteStore struct {
	pool   *pgxpool.Pool
	cipher *SecretCipher
}

var ErrMissingSecretCipher = errors.New("store: route store requires a secret cipher")

var _ admin.RouteRepository = (*RouteStore)(nil)
var _ routing.Resolver = (*RouteStore)(nil)

func NewRouteStore(pool *pgxpool.Pool, cipher *SecretCipher) (*RouteStore, error) {
	if cipher == nil {
		return nil, ErrMissingSecretCipher
	}
	return &RouteStore{pool: pool, cipher: cipher}, nil
}

func (store *RouteStore) Create(ctx context.Context, write admin.RouteWrite) (admin.Route, error) {
	id, err := newUUID()
	if err != nil {
		return admin.Route{}, err
	}
	secret, err := store.encrypt(write.UpstreamSecret)
	if err != nil {
		return admin.Route{}, err
	}
	route, err := store.queryRoute(ctx, createRouteSQL, id, write.Slug, write.DisplayName, write.Description,
		write.UpstreamURL, write.UpstreamAuthMode, secret, write.Enabled, int64(write.RequestTimeout/time.Millisecond))
	if isUniqueViolation(err) {
		return admin.Route{}, admin.ErrConflict
	}
	return route, err
}

func (store *RouteStore) Get(ctx context.Context, id string) (admin.Route, error) {
	route, err := store.queryRoute(ctx, getRouteSQL, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return admin.Route{}, routing.ErrRouteNotFound
	}
	return route, err
}

func (store *RouteStore) List(ctx context.Context, query admin.RouteListQuery) (admin.RoutePage, error) {
	if !query.Valid() {
		return admin.RoutePage{}, admin.ErrInvalidPage
	}
	rows, err := store.pool.Query(ctx, listRoutesSQL, query.AfterID, query.Enabled, query.Limit+1)
	if err != nil {
		return admin.RoutePage{}, fmt.Errorf("list routes: %w", err)
	}
	defer rows.Close()
	items := make([]admin.Route, 0, query.Limit)
	for rows.Next() {
		route, err := scanRoute(rows)
		if err != nil {
			return admin.RoutePage{}, err
		}
		items = append(items, route)
	}
	if err := rows.Err(); err != nil {
		return admin.RoutePage{}, fmt.Errorf("iterate routes: %w", err)
	}
	page := admin.RoutePage{Items: items}
	if len(items) > query.Limit {
		page.NextCursor = items[query.Limit-1].ID
		page.Items = items[:query.Limit]
	}
	return page, nil
}

func (store *RouteStore) Update(ctx context.Context, write admin.RouteWrite) (admin.Route, error) {
	secret, err := store.encrypt(write.UpstreamSecret)
	if err != nil {
		return admin.Route{}, err
	}
	route, err := store.queryRoute(ctx, updateRouteSQL, write.ID, write.Slug, write.DisplayName,
		write.Description, write.UpstreamURL, write.UpstreamAuthMode, secret, write.RemoveUpstreamSecret,
		write.Enabled, int64(write.RequestTimeout/time.Millisecond), write.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return admin.Route{}, admin.ErrConflict
	}
	if isUniqueViolation(err) {
		return admin.Route{}, admin.ErrConflict
	}
	return route, err
}

func (store *RouteStore) Delete(ctx context.Context, id string, version int64) error {
	command, err := store.pool.Exec(ctx, disableRouteSQL, id, version)
	if err != nil {
		return fmt.Errorf("disable route: %w", err)
	}
	if command.RowsAffected() == 0 {
		return admin.ErrConflict
	}
	return nil
}

func (store *RouteStore) ResolveBySlug(ctx context.Context, slug string) (routing.Route, error) {
	row := store.pool.QueryRow(ctx, resolveRouteSQL, slug)
	var route routing.Route
	var timeoutMilliseconds int64
	if err := row.Scan(&route.ID, &route.Slug, &route.DisplayName, &route.Description, &route.UpstreamURL,
		&route.UpstreamAuthMode, &route.EncryptedSecret, &route.Enabled, &timeoutMilliseconds, &route.Version); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return routing.Route{}, routing.ErrRouteNotFound
		}
		return routing.Route{}, fmt.Errorf("resolve route by slug: %w", err)
	}
	route.RequestTimeout = time.Duration(timeoutMilliseconds) * time.Millisecond
	return route, nil
}

func (store *RouteStore) encrypt(secret *admin.UpstreamSecret) ([]byte, error) {
	if secret == nil {
		return nil, nil
	}
	plaintext, err := json.Marshal(secret)
	if err != nil {
		return nil, fmt.Errorf("encode route secret: %w", err)
	}
	ciphertext, err := store.cipher.Encrypt(plaintext)
	if err != nil {
		return nil, fmt.Errorf("encrypt route secret: %w", err)
	}
	return ciphertext, nil
}

func (store *RouteStore) queryRoute(ctx context.Context, sql string, arguments ...any) (admin.Route, error) {
	row := store.pool.QueryRow(ctx, sql, arguments...)
	route, err := scanRoute(row)
	if err != nil {
		return admin.Route{}, err
	}
	return route, nil
}

type routeScanner interface {
	Scan(dest ...any) error
}

func scanRoute(row routeScanner) (admin.Route, error) {
	var route admin.Route
	var timeoutMilliseconds int64
	if err := row.Scan(&route.ID, &route.Slug, &route.DisplayName, &route.Description, &route.UpstreamURL,
		&route.UpstreamAuthMode, &route.SecretConfigured, &route.Enabled, &timeoutMilliseconds, &route.Version,
		&route.CreatedAt, &route.UpdatedAt); err != nil {
		return admin.Route{}, fmt.Errorf("scan route: %w", err)
	}
	route.RequestTimeout = time.Duration(timeoutMilliseconds) * time.Millisecond
	return route, nil
}

const routeFields = `id, slug, display_name, description, upstream_url, upstream_auth_mode,
 encrypted_upstream_secret IS NOT NULL, enabled, request_timeout_ms, version, created_at, updated_at`

const createRouteSQL = `INSERT INTO mcp_routes (id, slug, display_name, description, upstream_url, upstream_auth_mode, encrypted_upstream_secret, enabled, request_timeout_ms)
 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING ` + routeFields

const getRouteSQL = `SELECT ` + routeFields + ` FROM mcp_routes WHERE id = $1`

const listRoutesSQL = `SELECT ` + routeFields + ` FROM mcp_routes
 WHERE ($1 = '' OR id > NULLIF($1, '')::uuid) AND ($2::boolean IS NULL OR enabled = $2)
 ORDER BY id ASC LIMIT $3`

const updateRouteSQL = `UPDATE mcp_routes SET slug = $2, display_name = $3, description = $4, upstream_url = $5,
	 upstream_auth_mode = $6, encrypted_upstream_secret = CASE WHEN $6 = 'none' OR $8 THEN NULL WHEN $7::bytea IS NULL THEN encrypted_upstream_secret ELSE $7 END,
	 enabled = $9, request_timeout_ms = $10, version = version + 1, updated_at = now()
	 WHERE id = $1 AND version = $11 AND (upstream_auth_mode = $6 OR $6 = 'none' OR $7::bytea IS NOT NULL) RETURNING ` + routeFields

const disableRouteSQL = `UPDATE mcp_routes SET enabled = FALSE, version = version + 1, updated_at = now() WHERE id = $1 AND version = $2`

const resolveRouteSQL = `SELECT id, slug, display_name, description, upstream_url, upstream_auth_mode,
 encrypted_upstream_secret, enabled, request_timeout_ms, version FROM mcp_routes WHERE slug = $1`
