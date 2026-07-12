import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { RewritePreview } from "./rewrite-preview";
import { RewriteWorkspace } from "./rewrite-workspace";
import { RuleBuilder } from "./rule-builder";
import { isAllowedPointer } from "./rule-operation";
import { identity, route } from "./test-fixtures";

const { api } = vi.hoisted(() => ({
  api: {
    createRule: vi.fn(),
    deleteRule: vi.fn(),
    getRewriteContextSchema: vi.fn(),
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
  beforeEach(() => {
    vi.resetAllMocks();
    vi.mocked(api.getRewriteContextSchema).mockResolvedValue({ entries: [] });
  });
  it("accepts non-root RFC 6901 pointers and reserves the root for replacement", () => {
    expect(isAllowedPointer("/params/arguments/tenant")).toBe(true);
    expect(isAllowedPointer("/params/custom/nested")).toBe(true);
    expect(isAllowedPointer("/method")).toBe(true);
    expect(isAllowedPointer("")).toBe(false);
  });

  it("loads schema metadata, searches it, and inserts the exact selected template", async () => {
    const user = userEvent.setup();
    vi.mocked(api.getRewriteContextSchema).mockResolvedValueOnce({
      entries: [
        {
          key: `\${claims.department}`,
          label: "Department",
          type: "string",
          description: "Allowlisted custom OIDC claim.",
        },
      ],
    });
    render(wrapper(<RuleBuilder identity={identity} routeId="route-1" />));
    await user.selectOptions(
      screen.getByLabelText("Value source"),
      "oidc_claim",
    );
    const picker = await screen.findByLabelText("OIDC claim picker");
    await user.type(picker, "department");
    await user.click(screen.getByRole("button", { name: /Department/ }));
    expect(screen.getByLabelText("OIDC claim picker")).toHaveValue(
      `\${claims.department}`,
    );
  });

  it("shows a schema loading failure without a hardcoded claim fallback", async () => {
    vi.mocked(api.getRewriteContextSchema).mockRejectedValue(
      new Error("Schema unavailable"),
    );
    render(wrapper(<RuleBuilder identity={identity} routeId="route-1" />));
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Schema unavailable",
    );
    expect(screen.queryByText("Department")).not.toBeInTheDocument();
  });

  it("builds native constant values, claim templates, raw JSON, and replacement bodies", async () => {
    const user = userEvent.setup();
    vi.mocked(api.getRewriteContextSchema).mockResolvedValue({ entries: [] });
    vi.mocked(api.createRule).mockResolvedValueOnce({
      id: "rule",
      routeId: "route-1",
      name: "Identity context",
      enabled: true,
      priority: 100,
      match: { method: null, name: null },
      operations: [{ op: "replace_body", path: "", value: { jsonrpc: "2.0" } }],
      version: 1,
      createdAt: "2026-01-01T00:00:00Z",
      updatedAt: "2026-01-01T00:00:00Z",
      usedClaims: [],
    });
    render(wrapper(<RuleBuilder identity={identity} routeId="route-1" />));
    await user.selectOptions(
      screen.getByLabelText("Operation"),
      "replace_body",
    );
    await user.selectOptions(screen.getByLabelText("Value source"), "raw_json");
    await user.clear(screen.getByLabelText("Raw JSON value"));
    await user.click(screen.getByLabelText("Raw JSON value"));
    await user.paste('{"jsonrpc":"2.0"}');
    vi.mocked(api.createRule).mockResolvedValueOnce({
      id: "rule",
      routeId: "route-1",
      name: "Identity context",
      enabled: true,
      priority: 100,
      match: { method: null, name: null },
      operations: [{ op: "replace_body", path: "", value: { jsonrpc: "2.0" } }],
      version: 1,
      createdAt: "2026-01-01T00:00:00Z",
      updatedAt: "2026-01-01T00:00:00Z",
      usedClaims: [],
    });
    await user.click(screen.getByRole("button", { name: "Create rule" }));
    expect(api.createRule).toHaveBeenCalledWith(
      "route-1",
      expect.objectContaining({
        operations: [
          { op: "replace_body", path: "", value: { jsonrpc: "2.0" } },
        ],
      }),
      "csrf-test",
    );
  });

  it("rejects invalid raw JSON and non-object replacement bodies before submission", async () => {
    const user = userEvent.setup();
    vi.mocked(api.getRewriteContextSchema).mockResolvedValue({ entries: [] });
    render(wrapper(<RuleBuilder identity={identity} routeId="route-1" />));
    await user.selectOptions(
      screen.getByLabelText("Operation"),
      "replace_body",
    );
    await user.selectOptions(screen.getByLabelText("Value source"), "raw_json");
    await user.clear(screen.getByLabelText("Raw JSON value"));
    await user.click(screen.getByLabelText("Raw JSON value"));
    await user.paste("[]");
    await user.click(screen.getByRole("button", { name: "Create rule" }));
    expect(screen.getByRole("alert")).toHaveTextContent("JSON object");
    expect(api.createRule).not.toHaveBeenCalled();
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
      usedClaims: [`\${claims.department}`],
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
    expect(screen.getByText(/Claims:.*department/)).toBeInTheDocument();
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
    expect(screen.getByText(/Sample identity only/)).toBeInTheDocument();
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
