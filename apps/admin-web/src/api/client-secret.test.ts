import { afterEach, describe, expect, it, vi } from "vitest";

import { httpAdminApi } from "./client";
import type { RouteWrite } from "./types";

const bodies: unknown[] = [];

function recordBodies(): void {
  vi.stubGlobal("fetch", async (input: RequestInfo | URL) => {
    const request = input instanceof Request ? input : new Request(input);
    bodies.push(await request.clone().json());
    return new Response(JSON.stringify({}), {
      headers: { "Content-Type": "application/json" },
      status: 200,
    });
  });
}

afterEach(() => {
  bodies.length = 0;
  vi.unstubAllGlobals();
});

describe("Admin API route secret contract", () => {
  it("serializes the exact bearer and static-header payload variants", async () => {
    recordBodies();
    const common = {
      displayName: "Weather MCP",
      mcpName: "weather",
      description: "Weather tools",
      upstreamUrl: "https://mcp.example.test/rpc",
      removeUpstreamSecret: false,
      enabled: true,
      requestTimeoutMs: 15_000,
      version: 1,
    } as const;
    const bearer = {
      ...common,
      upstreamAuthMode: "static_bearer",
      upstreamSecret: { bearerToken: "bearer-value" },
    } satisfies RouteWrite;
    const staticHeaders = {
      ...common,
      upstreamAuthMode: "static_headers",
      upstreamSecret: { headers: { "X-API-Key": "header-value" } },
    } satisfies RouteWrite;

    await httpAdminApi.createRoute(bearer, "csrf-value");
    await httpAdminApi.updateRoute("route-id", staticHeaders, "csrf-value");

    expect(bodies).toEqual([bearer, staticHeaders]);
  });
});
