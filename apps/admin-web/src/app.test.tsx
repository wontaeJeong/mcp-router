import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it, vi } from "vitest";

import { ApiError } from "./api";
import { App } from "./app";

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

function renderApp() {
  return render(
    <QueryClientProvider
      client={
        new QueryClient({ defaultOptions: { queries: { retry: false } } })
      }
    >
      <MemoryRouter>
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
