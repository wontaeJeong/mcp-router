import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { RuleBuilder } from "./rule-builder";
import {
  isAllowedPointer,
  type OperationDraft,
  operationFromDraft,
} from "./rule-operation";
import { identity } from "./test-fixtures";

const { api } = vi.hoisted(() => ({
  api: {
    createRule: vi.fn(),
    getRewriteContextSchema: vi.fn(),
  },
}));
vi.mock("./api", async (importOriginal) => ({
  ...(await importOriginal<typeof import("./api")>()),
  adminApi: api,
}));

const wrapper = (child: React.ReactNode) => (
  <QueryClientProvider client={new QueryClient()}>{child}</QueryClientProvider>
);

describe("rule claim picker", () => {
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
    expect(screen.getByText(/Selected claim: Department/)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Create rule" }));
    expect(api.createRule).toHaveBeenCalledWith(
      "route-1",
      expect.objectContaining({
        operations: [
          expect.objectContaining({ value: `\${claims.department}` }),
        ],
      }),
      identity.csrfToken,
    );
  });

  it("does not treat claim search text as a selected claim", async () => {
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
    await user.type(
      await screen.findByLabelText("OIDC claim picker"),
      "department",
    );

    await user.click(screen.getByRole("button", { name: "Create rule" }));

    expect(screen.getByRole("alert")).toHaveTextContent(
      "Select an allowed OIDC claim",
    );
    expect(api.createRule).not.toHaveBeenCalled();
    await user.click(screen.getByRole("button", { name: /Department/ }));
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("rejects a selected claim that is no longer in the schema", () => {
    const draft: OperationDraft = {
      id: "operation",
      op: "set",
      path: "/params/department",
      source: "oidc_claim",
      valueType: "string",
      value: `\${claims.department}`,
    };

    expect(() => operationFromDraft(draft, [])).toThrow(
      "Selected OIDC claim is not allowed",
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
});
