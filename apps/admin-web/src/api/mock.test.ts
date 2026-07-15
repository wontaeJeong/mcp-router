import { describe, expect, expectTypeOf, it } from "vitest";

import {
  createMockAdminApi,
  type MockAdminApiOverrides,
  type MockOutcome,
  mockAdminApi,
} from "./mock";
import {
  ApiError,
  type RewritePreviewResult,
  type RewriteRule,
  type Route,
} from "./types";

const createdRoute: Route = {
  id: "a1234567-89ab-4cde-8123-456789abcdef",
  mcpName: "created",
  displayName: "Created MCP",
  description: "Caller-supplied fixture",
  upstreamUrl: "https://created.example.test",
  upstreamAuthMode: "static_bearer",
  secretConfigured: true,
  enabled: true,
  requestTimeoutMs: 9_000,
  version: 17,
  createdAt: "2030-01-01T00:00:00Z",
  updatedAt: "2030-01-02T00:00:00Z",
};

const routeWrite = {
  mcpName: "untrusted-clone-source",
  displayName: "Must not become the response",
  description: "Input is not a backend fixture",
  upstreamUrl: "https://input.example.test",
  upstreamAuthMode: "none",
  removeUpstreamSecret: true,
  enabled: false,
  requestTimeoutMs: 1_000,
  version: 2,
} as const;

const createdRule: RewriteRule = {
  id: "e1234567-89ab-4cde-8123-456789abcdef",
  mcpId: createdRoute.id,
  name: "Caller fixture",
  enabled: false,
  priority: 17,
  match: { method: null, name: null },
  operations: [{ op: "delete", path: "/fixture" }],
  version: 23,
  createdAt: "2030-01-01T00:00:00Z",
  updatedAt: "2030-01-02T00:00:00Z",
  usedClaims: [],
};

describe("mock Admin API consumer contract", () => {
  it("returns deterministic fixtures instead of cloning route writes", async () => {
    const first = await mockAdminApi.createRoute(routeWrite, "csrf");
    const second = await mockAdminApi.updateRoute(
      "stale-id",
      routeWrite,
      "csrf",
    );

    expect(first).toBe(second);
    expect(first.mcpName).toBe("operations");
    expect(first.version).toBe(1);
    expect(first.secretConfigured).toBe(false);
  });

  it("returns the caller-supplied success fixture verbatim", async () => {
    const api = createMockAdminApi({
      listRoutes: {
        kind: "success",
        value: { items: [createdRoute], nextCursor: "fixture-cursor" },
      },
      getRoute: { kind: "success", value: createdRoute },
      createRoute: { kind: "success", value: createdRoute },
      updateRoute: { kind: "success", value: createdRoute },
      deleteRoute: { kind: "success", value: undefined },
      createRule: { kind: "success", value: createdRule },
      updateRule: { kind: "success", value: createdRule },
      deleteRule: { kind: "success", value: undefined },
    });

    await expect(api.listRoutes({ enabled: false })).resolves.toEqual({
      items: [createdRoute],
      nextCursor: "fixture-cursor",
    });
    await expect(api.getRoute("ignored")).resolves.toBe(createdRoute);
    await expect(api.createRoute(routeWrite, "csrf")).resolves.toBe(
      createdRoute,
    );
    await expect(api.updateRoute("ignored", routeWrite, "csrf")).resolves.toBe(
      createdRoute,
    );
    await expect(api.deleteRoute("ignored", 999, "csrf")).resolves.toBe(
      undefined,
    );
    await expect(api.createRule("ignored", createdRule, "csrf")).resolves.toBe(
      createdRule,
    );
    await expect(
      api.updateRule("ignored", "ignored", createdRule, "csrf"),
    ).resolves.toBe(createdRule);
    await expect(
      api.deleteRule("ignored", "ignored", 999, "csrf"),
    ).resolves.toBe(undefined);
  });

  it("rejects with the caller-supplied ApiError without stale-version emulation", async () => {
    const conflict = new ApiError(409, "Fixture conflict", "req-fixture");
    const api = createMockAdminApi({
      updateRoute: { kind: "error", error: conflict },
      deleteRoute: { kind: "error", error: conflict },
      createRule: { kind: "error", error: conflict },
    });

    await expect(api.updateRoute("ignored", routeWrite, "csrf")).rejects.toBe(
      conflict,
    );
    await expect(api.deleteRoute("ignored", 999, "csrf")).rejects.toBe(
      conflict,
    );
    await expect(api.createRule("ignored", createdRule, "csrf")).rejects.toBe(
      conflict,
    );
  });

  it("returns an explicit preview fixture instead of applying rewrite semantics", async () => {
    const preview: RewritePreviewResult = {
      matchedRules: ["fixture-rule"],
      before: { source: "fixture-before" },
      after: { source: "fixture-after" },
      operations: [],
      usedClaims: [],
      warnings: [],
      errors: [],
    };
    const api = createMockAdminApi({
      preview: { kind: "success", value: preview },
    });

    const result = await api.preview(
      "ignored",
      {
        identity: { sub: "input", loginid: "input", issuer: "input" },
        body: { source: "request-body" },
      },
      "csrf",
    );

    expect(result).toBe(preview);
    expect(result.before).not.toEqual({ source: "request-body" });
  });

  it("requires overrides to distinguish typed success from ApiError failure", () => {
    expectTypeOf<MockAdminApiOverrides["createRoute"]>().toEqualTypeOf<
      MockOutcome<Route> | undefined
    >();
    expectTypeOf<MockOutcome<Route>>().not.toEqualTypeOf<Route>();
  });
});
