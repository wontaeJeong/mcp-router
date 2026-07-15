import type { Server } from "node:http";
import { request as httpRequest } from "node:http";
import { Client } from "@modelcontextprotocol/sdk/client/index.js";
import { StreamableHTTPClientTransport } from "@modelcontextprotocol/sdk/client/streamableHttp.js";
import { CallToolResultSchema } from "@modelcontextprotocol/sdk/types.js";
import { afterEach, describe, expect, it } from "vitest";
import { z } from "zod";

import { createApp, waitForDelay } from "./server.js";

const servers: Server[] = [];
const transports: StreamableHTTPClientTransport[] = [];

const WeatherResponseSchema = z.object({
  city: z.string(),
  unit: z.enum(["celsius", "fahrenheit"]),
  requester_loginid: z.string().optional(),
  router_source: z.string().optional(),
  condition: z.literal("sunny"),
  temperature: z.number(),
});

afterEach(async () => {
  await Promise.all(transports.map((transport) => transport.close()));
  transports.length = 0;
  await Promise.all(servers.map(closeServer));
  servers.length = 0;
});

describe("mock MCP service", () => {
  it("returns healthy and ready responses", async () => {
    // Given: a running direct Mock MCP service
    const baseUrl = await startApp();

    // When: health and readiness probes are requested
    const [healthz, readyz] = await Promise.all([
      fetch(new URL("/healthz", baseUrl)),
      fetch(new URL("/readyz", baseUrl)),
    ]);

    // Then: each probe reports its distinct success value
    expect(healthz.status).toBe(200);
    expect(readyz.status).toBe(200);
    await expect(healthz.text()).resolves.toBe("ok\n");
    await expect(readyz.text()).resolves.toBe("ready\n");
  });

  it("allows the Docker service host without disabling host validation", async () => {
    // Given: a Mock MCP service reached through its Compose service hostname
    const baseUrl = await startApp();

    // When: trusted and untrusted Host headers reach the service
    const [dockerHost, untrustedHost] = await Promise.all([
      requestStatus(new URL("/healthz", baseUrl), "mock-mcp:3000"),
      requestStatus(new URL("/healthz", baseUrl), "untrusted.example"),
    ]);

    // Then: Router proxying works while DNS rebinding protection remains active
    expect(dockerHost).toBe(200);
    expect(untrustedHost).toBe(403);
  });

  it("exposes exactly the expected MCP tools and weather values", async () => {
    // Given: a direct Streamable HTTP MCP client
    const client = await connectClient(await startApp());

    // When: tools are listed and weather is requested with router values
    const [tools, weather] = await Promise.all([
      client.listTools(),
      client.callTool({
        name: "get_weather",
        arguments: {
          city: "Seoul",
          unit: "celsius",
          requester_loginid: "alex",
          router_source: "local-lab",
        },
      }),
    ]);

    // Then: no extra tools exist and the fixed weather preserves the supplied values
    expect(tools.tools.map((tool) => tool.name).sort()).toEqual([
      "echo_arguments",
      "get_weather",
      "slow_weather",
    ]);
    expect(parseToolText(weather, WeatherResponseSchema)).toEqual({
      city: "Seoul",
      unit: "celsius",
      requester_loginid: "alex",
      router_source: "local-lab",
      condition: "sunny",
      temperature: 21,
    });
  });

  it("echoes received tool arguments", async () => {
    // Given: a direct Streamable HTTP MCP client
    const client = await connectClient(await startApp());
    const argumentsToEcho = { nested: { value: "preserved" }, count: 2 };

    // When: echo_arguments receives structured arguments
    const result = await client.callTool({
      name: "echo_arguments",
      arguments: argumentsToEcho,
    });

    // Then: the returned content represents the original argument object
    expect(
      parseToolText(
        result,
        z.object({
          nested: z.object({ value: z.literal("preserved") }),
          count: z.literal(2),
        }),
      ),
    ).toEqual(argumentsToEcho);
  });

  it("delegates GET and DELETE requests to the Streamable HTTP transport", async () => {
    // Given: a running direct Mock MCP service
    const baseUrl = await startApp();

    // When: Streamable HTTP GET and DELETE requests reach the MCP path
    const getResponse = await fetch(new URL("/mcp", baseUrl), {
      headers: { accept: "text/event-stream" },
    });
    const deleteResponse = await fetch(new URL("/mcp", baseUrl), {
      method: "DELETE",
    });

    // Then: the SDK transport accepts both protocol methods
    expect(getResponse.status).toBe(200);
    expect(getResponse.headers.get("content-type")).toContain(
      "text/event-stream",
    );
    expect(deleteResponse.status).toBe(200);
    if (getResponse.body !== null) {
      await getResponse.body.cancel();
    }
  });

  it("clears a slow-weather timer when its SDK handler signal is cancelled", async () => {
    // Given: a pending slow-weather delay and its request cancellation signal
    const controller = new AbortController();
    const pendingDelay = waitForDelay(60_000, controller.signal);

    // When: the MCP request signal is aborted
    controller.abort();

    // Then: the delay rejects immediately instead of retaining its timer
    await expect(pendingDelay).rejects.toMatchObject({ name: "AbortError" });
  });
});

function closeServer(server: Server): Promise<void> {
  return new Promise((resolve, reject) => {
    server.close((error) => {
      if (error === undefined) {
        resolve();
        return;
      }
      reject(error);
    });
  });
}

function startApp(): Promise<URL> {
  return new Promise((resolve, reject) => {
    const server = createApp().listen(0, "127.0.0.1", () => {
      servers.push(server);
      const address = server.address();
      if (address === null || typeof address === "string") {
        reject(new TypeError("expected a TCP listener address"));
        return;
      }
      resolve(new URL(`http://127.0.0.1:${address.port}`));
    });
    server.once("error", reject);
  });
}

function requestStatus(url: URL, host: string): Promise<number> {
  return new Promise((resolve, reject) => {
    const request = httpRequest(url, { headers: { host } }, (response) => {
      response.resume();
      response.once("end", () => resolve(response.statusCode ?? 0));
    });
    request.once("error", reject);
    request.end();
  });
}

async function connectClient(baseUrl: URL): Promise<Client> {
  const transport = new StreamableHTTPClientTransport(new URL("/mcp", baseUrl));
  const client = new Client({ name: "mock-mcp-test", version: "0.0.0" });
  await client.connect(transport);
  transports.push(transport);
  return client;
}

function parseToolText<TSchema extends z.ZodType>(
  result: unknown,
  schema: TSchema,
): z.infer<TSchema> {
  const content = CallToolResultSchema.parse(result).content[0];
  if (content?.type !== "text") {
    throw new TypeError("expected a text tool result");
  }
  return schema.parse(JSON.parse(content.text));
}
