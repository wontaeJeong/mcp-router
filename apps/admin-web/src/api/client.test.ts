import { afterEach, expect, it, vi } from "vitest";

import { httpAdminApi } from "./client";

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
