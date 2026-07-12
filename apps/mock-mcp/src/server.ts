import { createMcpExpressApp } from "@modelcontextprotocol/sdk/server/express.js";
import { McpServer } from "@modelcontextprotocol/sdk/server/mcp.js";
import { StreamableHTTPServerTransport } from "@modelcontextprotocol/sdk/server/streamableHttp.js";
import type { CallToolResult } from "@modelcontextprotocol/sdk/types.js";
import express, {
  type NextFunction,
  type Request,
  type Response,
} from "express";
import { z } from "zod";

const MASKED_AUTHORIZATION = "[REDACTED]";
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
  readonly authorization?: typeof MASKED_AUTHORIZATION;
};

type CreateAppOptions = {
  readonly observe?: (observation: RequestObservation) => void;
};

export function createApp(options: CreateAppOptions = {}) {
  const app = createMcpExpressApp({ host: "0.0.0.0" });
  app.use((request: Request, _response: Response, next: NextFunction) => {
    observeRequest(
      request.method,
      request.path,
      request.header("authorization"),
      options.observe,
    );
    next();
  });
  app.use(express.json({ limit: "2mb" }));

  app.get("/healthz", (_request: Request, response: Response) => {
    response.status(200).type("text/plain").send("ok\n");
  });
  app.get("/readyz", (_request: Request, response: Response) => {
    response.status(200).type("text/plain").send("ready\n");
  });
  app.all(
    "/mcp",
    async (request: Request, response: Response, next: NextFunction) => {
      const server = createMcpServer();
      const transport = new StreamableHTTPServerTransport({
        sessionIdGenerator: undefined,
      });

      response.once("close", () => {
        void server.close();
      });

      try {
        await server.connect(transport);
        await transport.handleRequest(request, response, request.body);
      } catch (error) {
        next(error);
      }
    },
  );

  app.use(
    (
      error: unknown,
      _request: Request,
      response: Response,
      _next: NextFunction,
    ) => {
      console.error("mock-mcp request failed", error);
      if (!response.headersSent) {
        response.status(500).json({
          jsonrpc: "2.0",
          error: { code: -32603, message: "Internal server error" },
          id: null,
        });
      }
    },
  );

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
  authorization: string | undefined,
  observe: ((observation: RequestObservation) => void) | undefined,
): void {
  if (observe === undefined) {
    return;
  }
  observe({
    method,
    path,
    ...(authorization === undefined
      ? {}
      : { authorization: MASKED_AUTHORIZATION }),
  });
}
