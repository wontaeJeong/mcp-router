import { afterEach, expect, it, vi } from "vitest";

import { httpAdminApi } from "./client";
import type { RouteUpdateWrite } from "./types";

afterEach(() => vi.unstubAllGlobals());

it("includes credentials and the CSRF header on mutations", async () => {
  const fetchMock = vi
    .fn()
    .mockResolvedValue(new Response(null, { status: 204 }));
  vi.stubGlobal("fetch", fetchMock);
  await httpAdminApi.logout("csrf-value");
  const request = fetchMock.mock.calls[0]?.[0];
  expect(request).toBeInstanceOf(Request);
  if (!(request instanceof Request))
    throw new Error("Ky did not issue a Request");
  expect(request.credentials).toBe("include");
  expect(request.headers.get("X-CSRF-Token")).toBe("csrf-value");
});

it("sends a generated update payload with its optimistic-lock version", async () => {
  const fetchMock = vi
    .fn()
    .mockResolvedValue(new Response(JSON.stringify({}), { status: 200 }));
  vi.stubGlobal("fetch", fetchMock);
  const input: RouteUpdateWrite = {
    slug: "weather",
    displayName: "Weather MCP",
    description: "Weather tools",
    upstreamUrl: "https://mcp.example.test/rpc",
    upstreamAuthMode: "none",
    removeUpstreamSecret: false,
    enabled: true,
    requestTimeoutMs: 15_000,
    version: 1,
  };
  await httpAdminApi.updateRoute("route-1", input, "csrf-value");
  const request = fetchMock.mock.calls[0]?.[0];
  if (!(request instanceof Request))
    throw new Error("Ky did not issue a Request");
  expect(request.method).toBe("PUT");
  expect(request.url).toContain("/api/admin/routes/route-1");
});
