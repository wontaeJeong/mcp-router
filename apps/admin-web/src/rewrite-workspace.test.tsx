import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { RewritePreview } from "./rewrite-preview";
import { RewriteWorkspace } from "./rewrite-workspace";
import { RuleBuilder } from "./rule-builder";
import { isAllowedPointer } from "./rule-operation";
import { identity, route } from "./test-fixtures";

const { api } = vi.hoisted(() => ({
  api: {
    createRule: vi.fn(),
    deleteRule: vi.fn(),
    listRules: vi.fn(),
    preview: vi.fn(),
    updateRule: vi.fn(),
  },
}));
vi.mock("./api", async (importOriginal) => ({
  ...(await importOriginal<typeof import("./api")>()),
  adminApi: api,
}));
const wrapper = (child: React.ReactNode) => (
  <QueryClientProvider client={new QueryClient()}>{child}</QueryClientProvider>
);

describe("rewrite tooling", () => {
  it("accepts only documented rewrite target depths", () => {
    expect(isAllowedPointer("/params/arguments/tenant")).toBe(true);
    expect(isAllowedPointer("/params/custom/nested")).toBe(false);
    expect(isAllowedPointer("/method")).toBe(false);
  });

  it("builds delete operations and rejects invalid JSON Pointers", async () => {
    const user = userEvent.setup();
    render(wrapper(<RuleBuilder identity={identity} routeId="route-1" />));
    await user.selectOptions(screen.getByLabelText("Operation"), "delete");
    const pointer = screen.getByLabelText("Operation 1 JSON Pointer");
    await user.clear(pointer);
    await user.type(pointer, "/method");
    await user.click(screen.getByRole("button", { name: "Create rule" }));
    expect(screen.getByRole("alert")).toHaveTextContent("under /params");
    await user.clear(pointer);
    await user.type(pointer, "/params/arguments/tenant");
    vi.mocked(api.createRule).mockResolvedValueOnce({
      id: "rule",
      routeId: "route-1",
      name: "Identity context",
      enabled: true,
      priority: 100,
      match: { method: null, name: null },
      operations: [{ op: "delete", path: "/params/arguments/tenant" }],
      version: 1,
      createdAt: "2026-01-01T00:00:00Z",
      updatedAt: "2026-01-01T00:00:00Z",
    });
    await user.click(screen.getByRole("button", { name: "Create rule" }));
    expect(api.createRule).toHaveBeenCalledWith(
      "route-1",
      expect.objectContaining({
        operations: [{ op: "delete", path: "/params/arguments/tenant" }],
      }),
      "csrf-test",
    );
  });

  it("disables and deletes existing rules with optimistic versions", async () => {
    const user = userEvent.setup();
    const rule = {
      id: "rule-1",
      routeId: route.id,
      name: "Identity context",
      enabled: true,
      priority: 10,
      match: { method: "tools/call", name: "weather" },
      operations: [{ op: "delete" as const, path: "/params/arguments/legacy" }],
      version: 4,
      createdAt: route.createdAt,
      updatedAt: route.updatedAt,
    };
    vi.mocked(api.listRules).mockResolvedValue([rule]);
    vi.mocked(api.updateRule).mockResolvedValue({ ...rule, enabled: false });
    vi.mocked(api.deleteRule).mockResolvedValue(undefined);
    render(wrapper(<RewriteWorkspace identity={identity} route={route} />));
    await user.click(await screen.findByRole("button", { name: "Disable" }));
    expect(api.updateRule).toHaveBeenCalledWith(
      route.id,
      rule.id,
      expect.objectContaining({ enabled: false, version: 4 }),
      identity.csrfToken,
    );
    await user.click(screen.getByRole("button", { name: "Delete" }));
    expect(api.deleteRule).toHaveBeenCalledWith(
      route.id,
      rule.id,
      4,
      identity.csrfToken,
    );
  });

  it("renders the transformed preview, matches, trace, and warnings", async () => {
    const user = userEvent.setup();
    vi.mocked(api.preview).mockResolvedValueOnce({
      matchedRules: ["tenant"],
      before: { params: {} },
      after: { params: { tenant: "operator@example.test" } },
      operations: [
        { op: "set", path: "/params/tenant", value: "operator@example.test" },
      ],
      warnings: ["sample warning"],
    });
    render(wrapper(<RewritePreview identity={identity} routeId="route-1" />));
    await user.click(screen.getByRole("button", { name: "Run preview" }));
    expect(await screen.findByText("tenant")).toBeInTheDocument();
    expect(screen.getByText("sample warning")).toBeInTheDocument();
    expect(screen.getByText("/params/tenant")).toBeInTheDocument();
    expect(
      screen.getByText(/operator@example.test/, { selector: "pre" }),
    ).toBeInTheDocument();
    expect(
      screen.getByText(/"params": \{\}/, { selector: "pre" }),
    ).toBeInTheDocument();
  });
});
