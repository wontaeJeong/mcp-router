import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it, vi } from "vitest";

import { ApiError } from "./api";
import { App } from "./app";
import { identity, route } from "./test-fixtures";

const { api } = vi.hoisted(() => ({
  api: {
    getIdentity: vi.fn(),
    logout: vi.fn(),
    listRoutes: vi.fn(),
    getRoute: vi.fn(),
    createRoute: vi.fn(),
    updateRoute: vi.fn(),
    deleteRoute: vi.fn(),
    testConnection: vi.fn(),
    getRewriteContextSchema: vi.fn(),
    listRules: vi.fn(),
    createRule: vi.fn(),
    preview: vi.fn(),
    listAuditEvents: vi.fn(),
  },
}));

vi.mock("./api", async (importOriginal) => ({
  ...(await importOriginal<typeof import("./api")>()),
  adminApi: api,
}));

function renderApp(initialEntries: readonly string[] = ["/"]) {
  return render(
    <QueryClientProvider
      client={
        new QueryClient({ defaultOptions: { queries: { retry: false } } })
      }
    >
      <MemoryRouter initialEntries={[...initialEntries]}>
        <App />
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

describe("App session states", () => {
  it("shows an OIDC login action when the session is absent", async () => {
    vi.mocked(api.getIdentity).mockRejectedValueOnce(
      new ApiError(401, "Session expired"),
    );
    renderApp();
    expect(
      await screen.findByRole("link", { name: "Continue with OIDC" }),
    ).toHaveAttribute("href", "/admin/login");
  });

  it("shows a forbidden state when the user lacks the admin group", async () => {
    vi.mocked(api.getIdentity).mockRejectedValueOnce(
      new ApiError(403, "Forbidden"),
    );
    renderApp();
    expect(await screen.findByText("Access denied")).toBeInTheDocument();
  });

  it("renders route navigation for an authorized administrator", async () => {
    vi.mocked(api.getIdentity).mockResolvedValueOnce({
      subject: "subject",
      loginId: "operator@example.test",
      groups: [],
      csrfToken: "csrf",
    });
    vi.mocked(api.listRoutes).mockResolvedValue({
      items: [],
      nextCursor: null,
    });
    vi.mocked(api.listAuditEvents).mockResolvedValueOnce({
      items: [],
      nextCursor: null,
    });
    renderApp();
    expect(
      await screen.findByRole("heading", { name: "Dashboard" }),
    ).toBeInTheDocument();
  });

  it("shows public login without protected refetches when logout completes", async () => {
    vi.mocked(api.getIdentity).mockResolvedValueOnce(identity);
    vi.mocked(api.getRoute).mockResolvedValue(route);
    vi.mocked(api.listRules).mockResolvedValue([]);
    vi.mocked(api.getRewriteContextSchema).mockResolvedValue({ entries: [] });
    vi.mocked(api.logout).mockResolvedValueOnce(undefined);
    renderApp([`/routes/${route.id}`]);
    await screen.findByRole("heading", { name: route.displayName });
    const protectedCalls = {
      route: api.getRoute.mock.calls.length,
      rules: api.listRules.mock.calls.length,
      schema: api.getRewriteContextSchema.mock.calls.length,
    };

    await userEvent.click(screen.getByRole("button", { name: "Log out" }));

    expect(
      await screen.findByRole("link", { name: "Continue with OIDC" }),
    ).toBeVisible();
    expect(screen.queryByRole("navigation")).not.toBeInTheDocument();
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    expect(api.getRoute).toHaveBeenCalledTimes(protectedCalls.route);
    expect(api.listRules).toHaveBeenCalledTimes(protectedCalls.rules);
    expect(api.getRewriteContextSchema).toHaveBeenCalledTimes(
      protectedCalls.schema,
    );
  });

  it("never stores authentication tokens in localStorage", async () => {
    const storage = vi.spyOn(Storage.prototype, "setItem");
    vi.mocked(api.getIdentity).mockResolvedValueOnce({
      subject: "subject",
      loginId: "operator@example.test",
      groups: [],
      csrfToken: "csrf",
    });
    vi.mocked(api.listRoutes).mockResolvedValue({
      items: [],
      nextCursor: null,
    });
    vi.mocked(api.listAuditEvents).mockResolvedValueOnce({
      items: [],
      nextCursor: null,
    });
    renderApp();
    await screen.findByRole("heading", { name: "Dashboard" });
    expect(storage).not.toHaveBeenCalled();
    storage.mockRestore();
  });
});
