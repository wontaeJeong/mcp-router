import type {
  AdminApi,
  AdminIdentity,
  ApiError,
  AuditEventPage,
  ConnectionTestResult,
  RewriteContextSchema,
  RewritePreviewResult,
  RewriteRule,
  Route,
  RoutePage,
} from "./types";

const route: Route = {
  id: "b1234567-89ab-4cde-8123-456789abcdef",
  mcpName: "operations",
  displayName: "Operations MCP",
  description: "Production operations tooling",
  upstreamUrl: "https://mcp.example.net",
  upstreamAuthMode: "none",
  secretConfigured: false,
  enabled: true,
  requestTimeoutMs: 15_000,
  version: 1,
  createdAt: "2026-01-01T00:00:00Z",
  updatedAt: "2026-01-02T00:00:00Z",
};
const routes: RoutePage = { items: [route], nextCursor: null };
const rewriteRule: RewriteRule = {
  id: "d1234567-89ab-4cde-8123-456789abcdef",
  mcpId: route.id,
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
};
const rewriteRules: readonly RewriteRule[] = [rewriteRule];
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

const identity: AdminIdentity = {
  subject: "admin-subject",
  loginId: "operator@example.test",
  groups: ["mcp-router-admin"],
  csrfToken: "mock-csrf",
};
const connectionTest: ConnectionTestResult = {
  policyAllowed: true,
  tcpConnected: true,
  tlsConnected: true,
  httpResponded: true,
  latencyMs: 42,
  statusCode: 200,
  contentType: "application/json",
  errorCode: null,
};
const rewriteContext: RewriteContextSchema = {
  entries: [
    {
      key: `\${claims.department}`,
      label: "Department",
      type: "string",
      description: "Allowlisted custom OIDC claim.",
    },
  ],
};
const preview: RewritePreviewResult = {
  matchedRules: [rewriteRule.id],
  before: { params: {} },
  after: { params: { department: "operations" } },
  operations: [{ op: "set", path: "/params/department", value: "operations" }],
  usedClaims: [`\${claims.department}`],
  warnings: [],
  errors: [],
};

export type MockOutcome<Value> =
  | { readonly kind: "success"; readonly value: Value }
  | { readonly kind: "error"; readonly error: ApiError };

export type MockAdminApiOverrides = {
  readonly [Method in keyof AdminApi]?: MockOutcome<
    Awaited<ReturnType<AdminApi[Method]>>
  >;
};

const success = <Value>(value: Value): MockOutcome<Value> => ({
  kind: "success",
  value,
});

const defaults: Required<MockAdminApiOverrides> = {
  getIdentity: success(identity),
  logout: success(undefined),
  listRoutes: success(routes),
  getRoute: success(route),
  createRoute: success(route),
  updateRoute: success(route),
  deleteRoute: success(undefined),
  testConnection: success(connectionTest),
  getRewriteContextSchema: success(rewriteContext),
  listRules: success(rewriteRules),
  createRule: success(rewriteRule),
  updateRule: success(rewriteRule),
  deleteRule: success(undefined),
  preview: success(preview),
  listAuditEvents: success(audit),
};

function resolve<Value>(outcome: MockOutcome<Value>): Value {
  switch (outcome.kind) {
    case "success":
      return outcome.value;
    case "error":
      throw outcome.error;
    default:
      return assertNever(outcome);
  }
}

function assertNever(value: never): never {
  throw new TypeError(`Unhandled mock outcome: ${String(value)}`);
}

export function createMockAdminApi(
  overrides: MockAdminApiOverrides = {},
): AdminApi {
  const outcome = <Method extends keyof AdminApi>(method: Method) =>
    overrides[method] ?? defaults[method];

  return {
    getIdentity: async () => resolve(outcome("getIdentity")),
    logout: async () => resolve(outcome("logout")),
    listRoutes: async () => resolve(outcome("listRoutes")),
    getRoute: async () => resolve(outcome("getRoute")),
    createRoute: async () => resolve(outcome("createRoute")),
    updateRoute: async () => resolve(outcome("updateRoute")),
    deleteRoute: async () => resolve(outcome("deleteRoute")),
    testConnection: async () => resolve(outcome("testConnection")),
    getRewriteContextSchema: async () =>
      resolve(outcome("getRewriteContextSchema")),
    listRules: async () => resolve(outcome("listRules")),
    createRule: async () => resolve(outcome("createRule")),
    updateRule: async () => resolve(outcome("updateRule")),
    deleteRule: async () => resolve(outcome("deleteRule")),
    preview: async () => resolve(outcome("preview")),
    listAuditEvents: async () => resolve(outcome("listAuditEvents")),
  };
}

export const mockAdminApi: AdminApi = createMockAdminApi();
