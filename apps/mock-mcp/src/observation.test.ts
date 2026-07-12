import type { Server } from "node:http";
import { afterEach, describe, expect, it } from "vitest";
import { z } from "zod";

import { createApp } from "./server.js";

const servers: Server[] = [];
const ObservationSchema = z.object({
  method: z.string(),
  path: z.string(),
  authorizationPresent: z.boolean(),
  routerSubjectPresent: z.boolean(),
  routerLoginIdPresent: z.boolean(),
  routerGroupsPresent: z.boolean(),
  routerIssuerPresent: z.boolean(),
  routerRequestIdPresent: z.boolean(),
});

afterEach(async () => {
  await Promise.all(servers.map(closeServer));
  servers.length = 0;
});

describe("local Mock observation", () => {
  it("does not expose observation when the local test option is disabled", async () => {
    // Given: a normal Mock service without local test observation
    const baseUrl = await startUnobservedApp();

    // When: the local observation path is requested
    const response = await fetch(new URL("/local-test/observation", baseUrl));

    // Then: no observation endpoint is available
    expect(response.status).toBe(404);
  });

  it("reports absent authorization for router stripping assertions", async () => {
    // Given: a local observation-enabled Mock service
    const baseUrl = await startObservedApp();

    // When: an upstream-style MCP request contains no Authorization header
    const request = await fetch(new URL("/mcp", baseUrl), {
      method: "POST",
      headers: {
        accept: "application/json, text/event-stream",
        "content-type": "application/json",
        "x-mcp-router-subject": "trusted-subject",
      },
      body: JSON.stringify({ jsonrpc: "2.0", id: 1, method: "tools/list" }),
    });
    const observation = await fetch(
      new URL("/local-test/observation", baseUrl),
    );

    // Then: an E2E caller can assert stripped Authorization without seeing values
    expect(request.status).toBe(200);
    expect(ObservationSchema.parse(await observation.json())).toMatchObject({
      authorizationPresent: false,
      routerSubjectPresent: true,
    });
  });

  it("reports only header-presence booleans and clears after reading", async () => {
    // Given: a local observation-enabled Mock service
    const baseUrl = await startObservedApp();
    const token = "Bearer token-that-must-not-appear";
    const subject = "subject-that-must-not-appear";

    // When: a request containing credentials and trusted-router headers is received
    const request = await fetch(new URL("/mcp", baseUrl), {
      method: "POST",
      headers: {
        accept: "application/json, text/event-stream",
        authorization: token,
        "content-type": "application/json",
        "x-mcp-router-subject": subject,
        "x-mcp-router-loginid": "login-that-must-not-appear",
        "x-mcp-router-groups": "groups-that-must-not-appear",
        "x-mcp-router-issuer": "issuer-that-must-not-appear",
        "x-mcp-router-request-id": "request-that-must-not-appear",
      },
      body: JSON.stringify({ jsonrpc: "2.0", id: 1, method: "tools/list" }),
    });
    const observation = await fetch(
      new URL("/local-test/observation", baseUrl),
    );
    const clearedObservation = await fetch(
      new URL("/local-test/observation", baseUrl),
    );

    // Then: the observation exposes presence only and is one-shot
    expect(request.status).toBe(200);
    const observationText = await observation.text();
    expect(ObservationSchema.parse(JSON.parse(observationText))).toEqual({
      method: "POST",
      path: "/mcp",
      authorizationPresent: true,
      routerSubjectPresent: true,
      routerLoginIdPresent: true,
      routerGroupsPresent: true,
      routerIssuerPresent: true,
      routerRequestIdPresent: true,
    });
    expect(clearedObservation.status).toBe(404);
    expect(observationText).not.toContain(token);
    expect(observationText).not.toContain(subject);
  });

  it("observes malformed requests without retaining authorization", async () => {
    // Given: a local observation-enabled Mock service
    const baseUrl = await startObservedApp();

    // When: a malformed MCP JSON-RPC request is sent with Authorization
    const response = await fetch(new URL("/mcp", baseUrl), {
      method: "POST",
      headers: {
        accept: "application/json, text/event-stream",
        authorization: "Bearer token-that-must-not-appear",
        "content-type": "application/json",
      },
      body: "{}",
    });
    const observation = await fetch(
      new URL("/local-test/observation", baseUrl),
    );

    // Then: the malformed request is rejected while the safe observation remains available
    expect(response.status).toBe(400);
    expect(ObservationSchema.parse(await observation.json())).toEqual({
      method: "POST",
      path: "/mcp",
      authorizationPresent: true,
      routerSubjectPresent: false,
      routerLoginIdPresent: false,
      routerGroupsPresent: false,
      routerIssuerPresent: false,
      routerRequestIdPresent: false,
    });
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

function startObservedApp(): Promise<URL> {
  return startApp(true);
}

function startUnobservedApp(): Promise<URL> {
  return startApp(false);
}

function startApp(observationEnabled: boolean): Promise<URL> {
  return new Promise((resolve, reject) => {
    const app = observationEnabled
      ? createApp({ observe: () => undefined })
      : createApp();
    const server = app.listen(0, "127.0.0.1", () => {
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
