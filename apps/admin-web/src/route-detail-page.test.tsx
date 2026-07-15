import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { describe, expect, it, vi } from "vitest";

import { RouteDetailPage } from "./route-detail-page";
import { identity, route } from "./test-fixtures";

const { api } = vi.hoisted(() => ({
  api: {
    getRoute: vi.fn(),
    testConnection: vi.fn(),
    updateRoute: vi.fn(),
  },
}));

vi.mock("./api", async (importOriginal) => ({
  ...(await importOriginal<typeof import("./api")>()),
  adminApi: api,
}));

vi.mock("./rewrite-workspace", () => ({
  RewriteWorkspace: () => null,
}));

describe("RouteDetailPage", () => {
  it("renders the canonical public MCP path", async () => {
    vi.mocked(api.getRoute).mockResolvedValue(route);
    render(
      <QueryClientProvider client={new QueryClient()}>
        <MemoryRouter initialEntries={[`/routes/${route.id}`]}>
          <Routes>
            <Route
              path="/routes/:id"
              element={<RouteDetailPage identity={identity} />}
            />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>,
    );

    expect(
      await screen.findByText(`/${route.mcpName}/mcp`),
    ).toBeInTheDocument();
  });
});
