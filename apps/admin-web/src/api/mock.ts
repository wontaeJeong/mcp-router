import type {
  AdminApi,
  AuditEventPage,
  RewriteRule,
  Route,
  RoutePage,
} from "./types";

const route: Route = {
  id: "b1234567-89ab-4cde-8123-456789abcdef",
  slug: "operations",
  displayName: "Operations MCP",
  description: "Production operations tooling",
  upstreamUrl: "https://mcp.example.net",
  upstreamAuthMode: "none",
  removeUpstreamSecret: false,
  secretConfigured: false,
  enabled: true,
  requestTimeoutMs: 15_000,
  version: 1,
  createdAt: "2026-01-01T00:00:00Z",
  updatedAt: "2026-01-02T00:00:00Z",
};
const routes: RoutePage = { items: [route], nextCursor: null };
const rewriteRules: readonly RewriteRule[] = [
  {
    id: "d1234567-89ab-4cde-8123-456789abcdef",
    routeId: route.id,
    name: "Department context",
    enabled: true,
    priority: 100,
    match: { method: "tools/list", name: null },
    operations: [
      { op: "set", path: "/params/department", value: `\${claims.department}` },
    ],
    version: 1,
    createdAt: "2026-01-01T00:00:00Z",
    updatedAt: "2026-01-02T00:00:00Z",
    usedClaims: [`\${claims.department}`],
  },
];
const audit: AuditEventPage = {
  items: [
    {
      id: "c1234567-89ab-4cde-8123-456789abcdef",
      actorSubject: "admin-subject",
      actorLoginId: "operator@example.test",
      action: "route.updated",
      resourceType: "route",
      resourceId: route.id,
      requestId: "req_demo",
      beforeData: null,
      afterData: null,
      createdAt: "2026-01-02T00:00:00Z",
    },
  ],
  nextCursor: null,
};

export const mockAdminApi: AdminApi = {
  getIdentity: async () => ({
    subject: "admin-subject",
    loginId: "operator@example.test",
    groups: ["mcp-router-admin"],
    csrfToken: "mock-csrf",
  }),
  logout: async () => undefined,
  listRoutes: async () => routes,
  getRoute: async () => route,
  createRoute: async (input) => routeFromWrite(input, crypto.randomUUID()),
  updateRoute: async (_id, input) => routeFromWrite(input, route.id),
  deleteRoute: async () => undefined,
  testConnection: async () => ({
    policyAllowed: true,
    tcpConnected: true,
    tlsConnected: true,
    httpResponded: true,
    latencyMs: 42,
    statusCode: 200,
    contentType: "application/json",
    errorCode: null,
  }),
  getRewriteContextSchema: async () => ({
    entries: [
      {
        key: `\${claims.department}`,
        label: "Department",
        type: "string",
        description: "Allowlisted custom OIDC claim.",
      },
    ],
  }),
  listRules: async () => rewriteRules,
  createRule: async (id, input) => ({
    ...input,
    id: crypto.randomUUID(),
    routeId: id,
    createdAt: new Date().toISOString(),
    updatedAt: new Date().toISOString(),
    usedClaims: [],
  }),
  updateRule: async (id, ruleId, input) => ({
    ...input,
    id: ruleId,
    routeId: id,
    createdAt: route.createdAt,
    updatedAt: new Date().toISOString(),
    usedClaims: [],
  }),
  deleteRule: async () => undefined,
  preview: async (_id, input) => ({
    matchedRules: [],
    before: input.body,
    after: input.body,
    operations: [],
    warnings: [],
  }),
  listAuditEvents: async () => audit,
};

function routeFromWrite(
  input: Parameters<AdminApi["createRoute"]>[0],
  id: string,
): Route {
  const { upstreamSecret, ...write } = input;
  return {
    ...write,
    id,
    secretConfigured:
      upstreamSecret === undefined || upstreamSecret === null
        ? route.secretConfigured && !input.removeUpstreamSecret
        : true,
    createdAt: route.createdAt,
    updatedAt: new Date().toISOString(),
  };
}
