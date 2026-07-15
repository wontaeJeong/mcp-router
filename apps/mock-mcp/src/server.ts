import { createMcpExpressApp } from "@modelcontextprotocol/sdk/server/express.js";
import { McpServer } from "@modelcontextprotocol/sdk/server/mcp.js";
import { StreamableHTTPServerTransport } from "@modelcontextprotocol/sdk/server/streamableHttp.js";
import type { CallToolResult } from "@modelcontextprotocol/sdk/types.js";
import express from "express";
import { z } from "zod";

const TemperatureByUnit = {
  celsius: 21,
  fahrenheit: 70,
} as const;

const WeatherArgumentsSchema = z.object({
  city: z.string().min(1),
  unit: z.enum(["celsius", "fahrenheit"]),
  requester_loginid: z.string().min(1).optional(),
  router_source: z.string().min(1).optional(),
});

const SlowWeatherArgumentsSchema = WeatherArgumentsSchema.extend({
  delay_ms: z.number().int().min(0).max(60_000).default(1_000),
});

const EchoArgumentsSchema = z.record(z.string(), z.unknown());

type WeatherArguments = z.infer<typeof WeatherArgumentsSchema>;

export type RequestObservation = {
  readonly method: string;
  readonly path: string;
  readonly authorizationPresent: boolean;
  readonly routerSubjectPresent: boolean;
  readonly routerLoginIdPresent: boolean;
  readonly routerGroupsPresent: boolean;
  readonly routerIssuerPresent: boolean;
  readonly routerRequestIdPresent: boolean;
};

type CreateAppOptions = {
  readonly observe?: (observation: RequestObservation) => void;
};

export function createApp(options: CreateAppOptions = {}) {
  const app = createMcpExpressApp({
    allowedHosts: ["127.0.0.1", "localhost", "[::1]", "mock-mcp"],
  });
  let latestObservation: RequestObservation | undefined;
  if (options.observe !== undefined) {
    app.get("/local-test/observation", (_request, response) => {
      if (latestObservation === undefined) {
        response.sendStatus(404);
        return;
      }
      const observation = latestObservation;
      latestObservation = undefined;
      response.status(200).json(observation);
    });
  }
  app.use((request, _response, next) => {
    if (request.path === "/mcp") {
      const observation = observeRequest(request.method, request.path, request);
      latestObservation = observation;
      options.observe?.(observation);
    }
    next();
  });
  app.use(express.json({ limit: "2mb" }));

  app.get("/healthz", (_request, response) => {
    response.status(200).type("text/plain").send("ok\n");
  });
  app.get("/readyz", (_request, response) => {
    response.status(200).type("text/plain").send("ready\n");
  });
  app.all("/mcp", async (request, response) => {
    const server = createMcpServer();
    const transport = new StreamableHTTPServerTransport({
      sessionIdGenerator: undefined,
    });

    response.once("close", () => {
      void server.close();
    });
    await server.connect(transport);
    await transport.handleRequest(request, response, request.body);
  });

  return app;
}

export function waitForDelay(
  delayMs: number,
  signal: AbortSignal,
): Promise<void> {
  return new Promise((resolve, reject) => {
    let timeout: ReturnType<typeof setTimeout> | undefined;
    const cleanup = () => {
      signal.removeEventListener("abort", cancel);
    };
    const cancel = () => {
      if (timeout !== undefined) {
        clearTimeout(timeout);
      }
      cleanup();
      reject(new DOMException("MCP request cancelled", "AbortError"));
    };
    const complete = () => {
      cleanup();
      resolve();
    };

    if (signal.aborted) {
      cancel();
      return;
    }
    timeout = setTimeout(complete, delayMs);
    signal.addEventListener("abort", cancel, { once: true });
  });
}

function createMcpServer(): McpServer {
  const server = new McpServer({ name: "mcp-router-mock", version: "0.0.0" });
  server.registerTool(
    "get_weather",
    {
      description: "Get fixed weather for a city.",
      inputSchema: WeatherArgumentsSchema,
    },
    (arguments_) => weatherResult(arguments_),
  );
  server.registerTool(
    "echo_arguments",
    {
      description: "Return the received tool arguments.",
      inputSchema: EchoArgumentsSchema,
    },
    (arguments_) => textResult(arguments_),
  );
  server.registerTool(
    "slow_weather",
    {
      description: "Get fixed weather after a cancellation-aware delay.",
      inputSchema: SlowWeatherArgumentsSchema,
    },
    async (arguments_, extra) => {
      await waitForDelay(arguments_.delay_ms, extra.signal);
      return weatherResult(arguments_);
    },
  );
  return server;
}

function weatherResult(arguments_: WeatherArguments): CallToolResult {
  return textResult({
    city: arguments_.city,
    unit: arguments_.unit,
    requester_loginid: arguments_.requester_loginid,
    router_source: arguments_.router_source,
    condition: "sunny",
    temperature: TemperatureByUnit[arguments_.unit],
  });
}

function textResult(value: unknown): CallToolResult {
  return {
    content: [{ type: "text", text: JSON.stringify(value) }],
  };
}

function observeRequest(
  method: string,
  path: string,
  request: express.Request,
): RequestObservation {
  return {
    method,
    path,
    authorizationPresent: request.header("authorization") !== undefined,
    routerSubjectPresent: request.header("x-mcp-router-subject") !== undefined,
    routerLoginIdPresent: request.header("x-mcp-router-loginid") !== undefined,
    routerGroupsPresent: request.header("x-mcp-router-groups") !== undefined,
    routerIssuerPresent: request.header("x-mcp-router-issuer") !== undefined,
    routerRequestIdPresent:
      request.header("x-mcp-router-request-id") !== undefined,
  };
}
