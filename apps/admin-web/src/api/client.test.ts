import { afterEach, describe, expect, it, vi } from "vitest";

import { httpAdminApi } from "./client";
import type { ApiError, RewritePreviewRequest } from "./types";

type RecordedRequest = {
  readonly body: unknown;
  readonly credentials: RequestCredentials;
  readonly csrfToken: string | null;
  readonly method: string;
  readonly pathname: string;
  readonly search: string;
};

const requests: RecordedRequest[] = [];

function recordRequests(responseStatus = 200): void {
  vi.stubGlobal("fetch", async (input: RequestInfo | URL) => {
    const request = input instanceof Request ? input : new Request(input);
    const text = await request.clone().text();
    const url = new URL(request.url);
    requests.push({
      body: text === "" ? undefined : JSON.parse(text),
      credentials: request.credentials,
      csrfToken: request.headers.get("X-CSRF-Token"),
      method: request.method,
      pathname: url.pathname,
      search: url.search,
    });
    return responseStatus === 204
      ? new Response(null, { status: responseStatus })
      : new Response(JSON.stringify({}), {
          headers: { "Content-Type": "application/json" },
          status: responseStatus,
        });
  });
}

afterEach(() => {
  requests.length = 0;
  vi.unstubAllGlobals();
});

describe("Admin API v1 request contract", () => {
  it("records exact MCP CRUD paths, fields, query parameters, and mutation headers", async () => {
    recordRequests();
    const write = {
      displayName: "Weather MCP",
      mcpName: "weather",
      description: "Weather tools",
      upstreamUrl: "https://mcp.example.test/rpc",
      upstreamAuthMode: "none",
      removeUpstreamSecret: false,
      enabled: true,
      requestTimeoutMs: 15_000,
      version: 1,
    } as const;

    await httpAdminApi.listRoutes({ cursor: "next", enabled: true });
    await httpAdminApi.getRoute("mcp/id");
    await httpAdminApi.createRoute(write, "csrf-value");
    await httpAdminApi.updateRoute("mcp/id", write, "csrf-value");
    await httpAdminApi.deleteRoute("mcp/id", 3, "csrf-value");
    await httpAdminApi.testConnection("mcp/id", "csrf-value");

    expect(requests).toEqual([
      {
        body: undefined,
        credentials: "include",
        csrfToken: null,
        method: "GET",
        pathname: "/api/v1/mcps",
        search: "?cursor=next&enabled=true&limit=50",
      },
      {
        body: undefined,
        credentials: "include",
        csrfToken: null,
        method: "GET",
        pathname: "/api/v1/mcps/mcp%2Fid",
        search: "",
      },
      {
        body: write,
        credentials: "include",
        csrfToken: "csrf-value",
        method: "POST",
        pathname: "/api/v1/mcps",
        search: "",
      },
      {
        body: write,
        credentials: "include",
        csrfToken: "csrf-value",
        method: "PUT",
        pathname: "/api/v1/mcps/mcp%2Fid",
        search: "",
      },
      {
        body: undefined,
        credentials: "include",
        csrfToken: "csrf-value",
        method: "DELETE",
        pathname: "/api/v1/mcps/mcp%2Fid",
        search: "?version=3",
      },
      {
        body: undefined,
        credentials: "include",
        csrfToken: "csrf-value",
        method: "POST",
        pathname: "/api/v1/mcps/mcp%2Fid/connection-test",
        search: "",
      },
    ]);
  });

  it("records exact rewrite and audit v1 paths and fields", async () => {
    recordRequests();
    const rule = {
      name: "Identity context",
      enabled: true,
      priority: 10,
      match: { method: "tools/call", name: "weather" },
      operations: [
        { op: "set", path: "/params/user", value: `\${identity.sub}` },
      ],
      version: 2,
    } as const;
    const preview: RewritePreviewRequest = {
      identity: { sub: "subject", loginid: "operator", issuer: "issuer" },
      body: { jsonrpc: "2.0", method: "tools/list" },
    };

    await httpAdminApi.getRewriteContextSchema();
    await httpAdminApi.listRules("mcp/id");
    await httpAdminApi.createRule("mcp/id", rule, "csrf-value");
    await httpAdminApi.updateRule("mcp/id", "rule/id", rule, "csrf-value");
    await httpAdminApi.deleteRule("mcp/id", "rule/id", 2, "csrf-value");
    await httpAdminApi.preview("mcp/id", preview, "csrf-value");
    await httpAdminApi.listAuditEvents({
      cursor: "next",
      action: "mcp.updated",
    });

    expect(
      requests.map(({ method, pathname, search }) => ({
        method,
        pathname,
        search,
      })),
    ).toEqual([
      { method: "GET", pathname: "/api/v1/rewrite-context-schema", search: "" },
      {
        method: "GET",
        pathname: "/api/v1/mcps/mcp%2Fid/rewrite-rules",
        search: "",
      },
      {
        method: "POST",
        pathname: "/api/v1/mcps/mcp%2Fid/rewrite-rules",
        search: "",
      },
      {
        method: "PUT",
        pathname: "/api/v1/mcps/mcp%2Fid/rewrite-rules/rule%2Fid",
        search: "",
      },
      {
        method: "DELETE",
        pathname: "/api/v1/mcps/mcp%2Fid/rewrite-rules/rule%2Fid",
        search: "?version=2",
      },
      {
        method: "POST",
        pathname: "/api/v1/mcps/mcp%2Fid/rewrite-preview",
        search: "",
      },
      {
        method: "GET",
        pathname: "/api/v1/audit-events",
        search: "?cursor=next&action=mcp.updated&limit=50",
      },
    ]);
    expect(requests[2]?.body).toEqual(rule);
    expect(requests[3]?.body).toEqual(rule);
    expect(requests[5]?.body).toEqual(preview);
  });
});

describe.each([401, 403, 409, 422])("ApiError for HTTP %i", (status) => {
  it("preserves the problem status, title, and request ID", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(
        new Response(
          JSON.stringify({
            type: "about:blank",
            title: `Problem ${status}`,
            status,
            requestId: "req-123",
          }),
          { status, headers: { "Content-Type": "application/problem+json" } },
        ),
      ),
    );

    const outcome = httpAdminApi.createRoute(
      {
        displayName: "Weather MCP",
        mcpName: "weather",
        description: "Weather tools",
        upstreamUrl: "https://mcp.example.test/rpc",
        upstreamAuthMode: "none",
        removeUpstreamSecret: false,
        enabled: true,
        requestTimeoutMs: 15_000,
        version: 0,
      },
      "csrf-value",
    );

    await expect(outcome).rejects.toEqual(
      expect.objectContaining<ApiError>({
        message: `Problem ${status}`,
        name: "ApiError",
        requestId: "req-123",
        status,
        title: `Problem ${status}`,
      }),
    );
  });
});

it("returns a sanitized ApiError for a malformed problem response", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn().mockResolvedValue(
      new Response("not-json", {
        status: 422,
        headers: { "Content-Type": "application/problem+json" },
      }),
    ),
  );

  await expect(httpAdminApi.getIdentity()).rejects.toEqual(
    expect.objectContaining<ApiError>({
      message: "Admin API request failed",
      name: "ApiError",
      status: 422,
      title: "Admin API request failed",
    }),
  );
});
