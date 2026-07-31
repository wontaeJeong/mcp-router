BEGIN;

INSERT INTO mcp_routes (
    id,
    slug,
    display_name,
    description,
    upstream_url,
    upstream_auth_mode,
    encrypted_upstream_secret,
    enabled,
    request_timeout_ms
)
VALUES (
    'd3a22be1-c9f7-4b0b-9e4d-10bdc42e0a01',
    'mock',
    'Local Mock MCP',
    'Disposable local Mock MCP route.',
    'http://mock-mcp:3000/mcp',
    'none',
    NULL,
    TRUE,
    30000
)
ON CONFLICT (slug) DO UPDATE SET
    display_name = EXCLUDED.display_name,
    description = EXCLUDED.description,
    upstream_url = EXCLUDED.upstream_url,
    upstream_auth_mode = EXCLUDED.upstream_auth_mode,
    encrypted_upstream_secret = NULL,
    enabled = EXCLUDED.enabled,
    request_timeout_ms = EXCLUDED.request_timeout_ms;

INSERT INTO rewrite_rules (
    id,
    route_id,
    name,
    enabled,
    priority,
    match_method,
    match_name,
    operations
)
SELECT
    'd3a22be1-c9f7-4b0b-9e4d-10bdc42e0a02',
    id,
    'Inject local requester metadata',
    TRUE,
    100,
    'tools/call',
    'get_weather',
    '[
      {"op":"set","path":"/params/arguments/requester_loginid","value":"${identity.loginid}"},
      {"op":"set","path":"/params/arguments/router_source","value":"mcp-router"}
    ]'::jsonb
FROM mcp_routes
WHERE slug = 'mock'
ON CONFLICT (route_id, btrim(name)) DO UPDATE SET
    enabled = EXCLUDED.enabled,
    priority = EXCLUDED.priority,
    match_method = EXCLUDED.match_method,
    match_name = EXCLUDED.match_name,
    operations = EXCLUDED.operations;

COMMIT;
