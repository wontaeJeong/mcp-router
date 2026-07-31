BEGIN;

DO $$
DECLARE
    conflicting_ids TEXT;
BEGIN
    WITH duplicate_keys AS (
        SELECT route_id, btrim(name) AS normalized_name
        FROM rewrite_rules
        GROUP BY route_id, btrim(name)
        HAVING count(*) > 1
    ), conflicting_rules AS (
        SELECT rule.route_id, rule.id
        FROM rewrite_rules AS rule
        LEFT JOIN duplicate_keys AS duplicate
            ON duplicate.route_id = rule.route_id
            AND duplicate.normalized_name = btrim(rule.name)
        WHERE duplicate.route_id IS NOT NULL
            OR btrim(rule.name) = ''
            OR length(btrim(rule.name)) > 200
            OR rule.priority NOT BETWEEN 0 AND 1000000
    )
    SELECT string_agg(route_id::text || '/' || id::text, ',' ORDER BY route_id, id)
    INTO conflicting_ids
    FROM conflicting_rules;

    IF conflicting_ids IS NOT NULL THEN
        RAISE EXCEPTION 'conflicting rewrite rule IDs: %', conflicting_ids;
    END IF;
END $$;

UPDATE rewrite_rules SET name = btrim(name);

ALTER TABLE rewrite_rules DROP CONSTRAINT rewrite_rules_route_id_name_key;
ALTER TABLE rewrite_rules
    ADD CONSTRAINT rewrite_rules_name_trimmed_nonempty_check
        CHECK (name = btrim(name) AND length(name) BETWEEN 1 AND 200),
    ADD CONSTRAINT rewrite_rules_priority_range_check
        CHECK (priority BETWEEN 0 AND 1000000);

CREATE UNIQUE INDEX rewrite_rules_route_trimmed_name_key
    ON rewrite_rules (route_id, btrim(name));

DROP INDEX rewrite_rules_route_priority_idx;
CREATE INDEX rewrite_rules_route_priority_idx
    ON rewrite_rules (route_id, enabled, priority ASC, created_at ASC, id ASC);

COMMIT;
