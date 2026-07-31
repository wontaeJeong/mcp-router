import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { ApiError } from "./api";
import { RoutesPage } from "./routes-page";
import { identity, route } from "./test-fixtures";

const { api } = vi.hoisted(() => ({
  api: {
    listRoutes: vi.fn(),
    createRoute: vi.fn(),
    updateRoute: vi.fn(),
    testConnection: vi.fn(),
  },
}));
vi.mock("./api", async (importOriginal) => ({
  ...(await importOriginal<typeof import("./api")>()),
  adminApi: api,
}));

function renderPage() {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <MemoryRouter>
        <RoutesPage identity={identity} />
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

describe("RoutesPage", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(api.listRoutes).mockResolvedValue({
      items: [route],
      nextCursor: null,
    });
  });

  it("renders every route-list field and action", async () => {
    renderPage();
    expect(await screen.findByText("Weather MCP")).toBeInTheDocument();
    expect(screen.getByText("weather")).toBeInTheDocument();
    expect(
      screen.getByText(`${window.location.origin}/weather/mcp`),
    ).toHaveAttribute("title", `${window.location.origin}/weather/mcp`);
    expect(screen.getByText(route.upstreamUrl)).toBeInTheDocument();
    expect(screen.getByText("static_bearer")).toBeInTheDocument();
    expect(
      screen.getByText("Enabled", { selector: ".status" }),
    ).toBeInTheDocument();
    expect(screen.getByText("15000ms")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Test" })).toBeInTheDocument();
  });

  it("disables with only RouteWrite fields", async () => {
    const user = userEvent.setup();
    vi.mocked(api.updateRoute).mockResolvedValueOnce({
      ...route,
      enabled: false,
    });
    renderPage();
    await user.click(await screen.findByRole("button", { name: "Disable" }));
    expect(api.updateRoute).toHaveBeenCalledWith(
      route.id,
      {
        mcpName: route.mcpName,
        displayName: route.displayName,
        description: route.description,
        upstreamUrl: route.upstreamUrl,
        upstreamAuthMode: route.upstreamAuthMode,
        removeUpstreamSecret: false,
        enabled: false,
        requestTimeoutMs: route.requestTimeoutMs,
        version: route.version,
      },
      identity.csrfToken,
    );
  });

  it("shows a conflict without crashing the page", async () => {
    const user = userEvent.setup();
    vi.mocked(api.createRoute).mockRejectedValueOnce(
      new ApiError(409, "Conflict"),
    );
    renderPage();
    await user.click(
      await screen.findByRole("button", { name: "Create route" }),
    );
    await user.type(screen.getByLabelText("Slug"), "new-route");
    await user.type(screen.getByLabelText("Display name"), "New route");
    await user.clear(screen.getByLabelText("Upstream URL"));
    await user.type(
      screen.getByLabelText("Upstream URL"),
      "https://mcp.example.test",
    );
    await user.click(screen.getByRole("button", { name: "Save route" }));
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Reload the latest version",
    );
    expect(screen.getByRole("heading", { name: "Routes" })).toBeInTheDocument();
  });
});
