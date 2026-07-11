import type { AddressInfo } from "node:net";
import { afterEach, describe, expect, it } from "vitest";

import { createApp } from "./server.js";

const servers: ReturnType<ReturnType<typeof createApp>["listen"]>[] = [];

afterEach(() => {
  for (const server of servers) {
    server.close();
  }
  servers.length = 0;
});

describe("mock MCP health endpoint", () => {
  it("returns ok", async () => {
    const server = createApp().listen(0);
    servers.push(server);
    const address = server.address();

    if (address === null || typeof address === "string") {
      throw new TypeError("expected a TCP listener address");
    }

    const response = await fetch(
      `http://127.0.0.1:${(address satisfies AddressInfo).port}/healthz`,
    );

    expect(response.status).toBe(200);
    await expect(response.text()).resolves.toBe("ok\n");
  });
});
