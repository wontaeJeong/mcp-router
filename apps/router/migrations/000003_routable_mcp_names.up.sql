BEGIN;

DO $$
DECLARE
    conflicting_ids TEXT;
BEGIN
    SELECT string_agg(id::text, ',' ORDER BY id)
    INTO conflicting_ids
    FROM mcp_routes
    WHERE slug !~ '^[a-z][a-z0-9-]{0,62}$'
        OR slug IN ('admin', 'api', 'healthz', 'readyz', 'metrics', 'debug', 'static', 'assets', 'v1', '.well-known');

    IF conflicting_ids IS NOT NULL THEN
        RAISE EXCEPTION 'unroutable MCP route IDs: %', conflicting_ids;
    END IF;
END $$;

ALTER TABLE mcp_routes DROP CONSTRAINT IF EXISTS mcp_routes_slug_check;
ALTER TABLE mcp_routes
    ADD CONSTRAINT mcp_routes_slug_routable_check
        CHECK (
            slug ~ '^[a-z][a-z0-9-]{0,62}$'
            AND slug NOT IN ('admin', 'api', 'healthz', 'readyz', 'metrics', 'debug', 'static', 'assets', 'v1', '.well-known')
        );

COMMIT;
