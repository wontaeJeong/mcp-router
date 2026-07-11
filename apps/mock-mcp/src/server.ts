import { createMcpExpressApp } from "@modelcontextprotocol/sdk/server/express.js";
import { McpServer } from "@modelcontextprotocol/sdk/server/mcp.js";
import { StreamableHTTPServerTransport } from "@modelcontextprotocol/sdk/server/streamableHttp.js";
import express from "express";

export function createApp() {
  const app = createMcpExpressApp();
  app.use(express.json({ limit: "2mb" }));

  app.get("/healthz", (_request, response) => {
    response.status(200).type("text/plain").send("ok\n");
  });

  app.get("/readyz", (_request, response) => {
    response.status(200).type("text/plain").send("ready\n");
  });

  app.post("/mcp", async (request, response) => {
    const server = new McpServer({ name: "mcp-router-mock", version: "0.0.0" });
    const transport = new StreamableHTTPServerTransport({
      sessionIdGenerator: undefined,
    });

    response.on("close", () => {
      void transport.close();
      void server.close();
    });

    await server.connect(transport);
    await transport.handleRequest(request, response, request.body);
  });

  app.get("/mcp", (_request, response) => {
    response.sendStatus(405);
  });

  app.delete("/mcp", (_request, response) => {
    response.sendStatus(405);
  });

  return app;
}
