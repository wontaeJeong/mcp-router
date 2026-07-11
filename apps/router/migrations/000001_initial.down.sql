BEGIN;

DROP TABLE IF EXISTS audit_events;
DROP TABLE IF EXISTS admin_sessions;
DROP TABLE IF EXISTS rewrite_rules;
DROP TABLE IF EXISTS mcp_routes;

COMMIT;
