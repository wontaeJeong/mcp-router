import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import { ApiError } from "./api";
import { RuleBuilder } from "./rule-builder";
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

function renderBuilder() {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <RuleBuilder identity={identity} routeId="route-1" />
    </QueryClientProvider>,
  );
}

describe("RuleBuilder validation interactions", () => {
  beforeEach(() => {
    vi.resetAllMocks();
    vi.mocked(api.getRewriteContextSchema).mockResolvedValue({ entries: [] });
  });

  it("shows trimmed-name validation without saving", async () => {
    const user = userEvent.setup();
    renderBuilder();
    await user.clear(screen.getByLabelText("Name"));
    await user.type(screen.getByLabelText("Name"), "   ");
    await user.click(screen.getByRole("button", { name: "Create rule" }));
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Name must not be blank",
    );
    expect(api.createRule).not.toHaveBeenCalled();
  });

  it("shows priority validation without saving", async () => {
    const user = userEvent.setup();
    renderBuilder();
    await user.clear(screen.getByLabelText("Priority"));
    await user.type(screen.getByLabelText("Priority"), "1000001");
    await user.click(screen.getByRole("button", { name: "Create rule" }));
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Priority must be between 0 and 1000000",
    );
    expect(api.createRule).not.toHaveBeenCalled();
  });

  it("saves repeated set operations", async () => {
    const user = userEvent.setup();
    vi.mocked(api.createRule).mockResolvedValueOnce({});
    renderBuilder();
    await user.click(screen.getByRole("button", { name: "Add operation" }));
    await user.click(screen.getByRole("button", { name: "Create rule" }));
    expect(api.createRule).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("saves delete then set on the identical path", async () => {
    const user = userEvent.setup();
    vi.mocked(api.createRule).mockResolvedValueOnce({});
    renderBuilder();
    await user.selectOptions(screen.getByLabelText("Operation"), "delete");
    await user.click(screen.getByRole("button", { name: "Add operation" }));
    await user.click(screen.getByRole("button", { name: "Create rule" }));
    expect(api.createRule).toHaveBeenCalledWith(
      "route-1",
      {
        name: "Identity context",
        enabled: true,
        priority: 100,
        match: { method: null, name: null },
        operations: [
          { op: "delete", path: "/params/arguments/tenant" },
          {
            op: "set",
            path: "/params/arguments/tenant",
            value: "",
          },
        ],
        version: 0,
      },
      "csrf-test",
    );
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("saves an ancestor set before a descendant set", async () => {
    const user = userEvent.setup();
    vi.mocked(api.createRule).mockResolvedValueOnce({});
    renderBuilder();
    await user.clear(screen.getByLabelText("Operation 1 JSON Pointer"));
    await user.type(screen.getByLabelText("Operation 1 JSON Pointer"), "/a");
    await user.click(screen.getByRole("button", { name: "Add operation" }));
    await user.clear(screen.getByLabelText("Operation 2 JSON Pointer"));
    await user.type(screen.getByLabelText("Operation 2 JSON Pointer"), "/a/b");
    await user.click(screen.getByRole("button", { name: "Create rule" }));
    expect(api.createRule).toHaveBeenCalledWith(
      "route-1",
      {
        name: "Identity context",
        enabled: true,
        priority: 100,
        match: { method: null, name: null },
        operations: [
          { op: "set", path: "/a", value: "" },
          { op: "set", path: "/a/b", value: "" },
        ],
        version: 0,
      },
      "csrf-test",
    );
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("rejects a replacement mixed with another operation", async () => {
    const user = userEvent.setup();
    renderBuilder();
    await user.selectOptions(
      screen.getByLabelText("Operation"),
      "replace_body",
    );
    await user.selectOptions(screen.getByLabelText("Value source"), "raw_json");
    await user.click(screen.getByLabelText("Raw JSON value"));
    await user.paste('{"jsonrpc":"2.0"}');
    await user.click(screen.getByRole("button", { name: "Add operation" }));
    await user.click(screen.getByRole("button", { name: "Create rule" }));
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "replace_body must be the sole operation",
    );
    expect(api.createRule).not.toHaveBeenCalled();
  });

  it("rejects a descendant operation after delete", async () => {
    const user = userEvent.setup();
    renderBuilder();
    await user.selectOptions(screen.getByLabelText("Operation"), "delete");
    await user.clear(screen.getByLabelText("Operation 1 JSON Pointer"));
    await user.type(
      screen.getByLabelText("Operation 1 JSON Pointer"),
      "/params",
    );
    await user.click(screen.getByRole("button", { name: "Add operation" }));
    await user.click(screen.getByRole("button", { name: "Create rule" }));
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "descendant of an earlier delete",
    );
    expect(api.createRule).not.toHaveBeenCalled();
  });

  it.each([
    409, 422,
  ])("displays server %i without a success state", async (status) => {
    const user = userEvent.setup();
    vi.mocked(api.createRule).mockRejectedValueOnce(
      new ApiError(status, `Server rejected rule (${status})`),
    );
    renderBuilder();
    await user.click(screen.getByRole("button", { name: "Create rule" }));
    expect(await screen.findByRole("alert")).toHaveTextContent(
      `Server rejected rule (${status})`,
    );
    expect(api.createRule).toHaveBeenCalledTimes(1);
    expect(screen.getByRole("button", { name: "Create rule" })).toBeEnabled();
  });
});
