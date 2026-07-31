BEGIN;

DO $$
DECLARE
    conflicting_ids TEXT;
BEGIN
    IF to_regclass('public.mcp_routes') IS NULL THEN
        RETURN;
    END IF;

    SELECT string_agg(id::text, ',' ORDER BY id)
    INTO conflicting_ids
    FROM mcp_routes
    WHERE slug !~ '^[a-z][a-z0-9-]{1,62}$';

    IF conflicting_ids IS NOT NULL THEN
        RAISE EXCEPTION 'MCP route IDs incompatible with rollback: %', conflicting_ids;
    END IF;

    ALTER TABLE mcp_routes DROP CONSTRAINT IF EXISTS mcp_routes_slug_routable_check;
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'mcp_routes'::regclass
            AND conname = 'mcp_routes_slug_check'
    ) THEN
        ALTER TABLE mcp_routes
            ADD CONSTRAINT mcp_routes_slug_check
                CHECK (slug ~ '^[a-z][a-z0-9-]{1,62}$');
    END IF;
END $$;

COMMIT;
