BEGIN;

DO $$
BEGIN
    IF to_regclass('public.rewrite_rules') IS NULL THEN
        RETURN;
    END IF;

    DROP INDEX IF EXISTS rewrite_rules_route_trimmed_name_key;
    ALTER TABLE rewrite_rules
        DROP CONSTRAINT IF EXISTS rewrite_rules_name_trimmed_nonempty_check,
        DROP CONSTRAINT IF EXISTS rewrite_rules_priority_range_check;
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conrelid = 'rewrite_rules'::regclass
            AND conname = 'rewrite_rules_route_id_name_key'
    ) THEN
        ALTER TABLE rewrite_rules
            ADD CONSTRAINT rewrite_rules_route_id_name_key UNIQUE (route_id, name);
    END IF;

    DROP INDEX IF EXISTS rewrite_rules_route_priority_idx;
    CREATE INDEX rewrite_rules_route_priority_idx
        ON rewrite_rules (route_id, enabled, priority ASC, id);
END $$;

COMMIT;
