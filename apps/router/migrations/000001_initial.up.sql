BEGIN;

CREATE TABLE mcp_routes (
    id UUID PRIMARY KEY,
    slug TEXT NOT NULL UNIQUE CHECK (slug ~ '^[a-z][a-z0-9-]{1,62}$'),
    display_name TEXT NOT NULL CHECK (length(display_name) BETWEEN 1 AND 200),
    description TEXT NOT NULL DEFAULT '',
    upstream_url TEXT NOT NULL,
    upstream_auth_mode TEXT NOT NULL CHECK (upstream_auth_mode IN ('none', 'static_bearer', 'static_headers')),
    encrypted_upstream_secret BYTEA,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    request_timeout_ms INTEGER NOT NULL DEFAULT 30000 CHECK (request_timeout_ms BETWEEN 100 AND 300000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0)
);

CREATE TABLE rewrite_rules (
    id UUID PRIMARY KEY,
    route_id UUID NOT NULL REFERENCES mcp_routes(id) ON DELETE CASCADE,
    name TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    priority INTEGER NOT NULL DEFAULT 100,
    match_method TEXT,
    match_name TEXT,
    operations JSONB NOT NULL CHECK (jsonb_typeof(operations) = 'array'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0),
    UNIQUE (route_id, name)
);

CREATE INDEX rewrite_rules_route_priority_idx
    ON rewrite_rules (route_id, enabled, priority ASC, id);

CREATE TABLE admin_sessions (
    id_hash BYTEA PRIMARY KEY,
    subject TEXT NOT NULL,
    login_id TEXT NOT NULL,
    groups JSONB NOT NULL CHECK (jsonb_typeof(groups) = 'array'),
    csrf_secret BYTEA NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    absolute_expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX admin_sessions_expires_at_idx ON admin_sessions (expires_at);

CREATE TABLE audit_events (
    id UUID PRIMARY KEY,
    actor_subject TEXT NOT NULL,
    actor_login_id TEXT NOT NULL,
    action TEXT NOT NULL,
    resource_type TEXT NOT NULL,
    resource_id TEXT,
    request_id TEXT NOT NULL,
    before_data JSONB,
    after_data JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX audit_events_created_at_idx ON audit_events (created_at DESC, id DESC);
CREATE INDEX audit_events_resource_idx ON audit_events (resource_type, resource_id, created_at DESC);

COMMIT;
