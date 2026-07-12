import type { AdminIdentity, AuditEvent, Route } from "./api";

export const identity: AdminIdentity = {
  subject: "subject-1",
  loginId: "operator@example.test",
  groups: ["mcp-router-admin"],
  csrfToken: "csrf-test",
};

export const route: Route = {
  id: "b1234567-89ab-4cde-8123-456789abcdef",
  mcpName: "weather",
  displayName: "Weather MCP",
  description: "Weather tools",
  upstreamUrl: "https://mcp.example.test/rpc",
  upstreamAuthMode: "static_bearer",
  removeUpstreamSecret: false,
  secretConfigured: true,
  enabled: true,
  requestTimeoutMs: 15_000,
  version: 3,
  createdAt: "2026-01-01T00:00:00Z",
  updatedAt: "2026-01-02T03:04:05Z",
};

export const auditEvent: AuditEvent = {
  id: "c1234567-89ab-4cde-8123-456789abcdef",
  actorSubject: "subject-1",
  actorLoginId: "operator@example.test",
  action: "route.updated",
  resourceType: "route",
  resourceId: route.id,
  requestId: "req-123",
  beforeData: { displayName: "Weather", upstreamSecret: "hidden" },
  afterData: { displayName: "Weather MCP", token: "hidden" },
  createdAt: "2026-01-02T03:04:05Z",
};
