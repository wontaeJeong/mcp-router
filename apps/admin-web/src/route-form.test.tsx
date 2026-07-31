import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { ApiError } from "./api";
import { ConflictNotice, RouteForm } from "./route-form";
import { route } from "./test-fixtures";

describe("RouteForm", () => {
  it("exposes Chrome-compatible native slug constraints", async () => {
    const user = userEvent.setup();
    render(<RouteForm onCancel={vi.fn()} onSave={vi.fn()} />);
    const slug = screen.getByLabelText("Slug");
    const pattern = slug.getAttribute("pattern") ?? "";

    expect(() => new RegExp(pattern, "v")).not.toThrow();
    await user.type(slug, "Invalid slug");
    expect(slug).toBeInvalid();
    await user.clear(slug);
    await user.type(slug, "valid-slug");
    expect(slug).toBeValid();
  });

  it("rejects an invalid slug before creating a route", async () => {
    const user = userEvent.setup();
    const onSave = vi.fn();
    render(<RouteForm onCancel={vi.fn()} onSave={onSave} />);
    await user.type(screen.getByLabelText("Slug"), "Invalid slug");
    await user.type(screen.getByLabelText("Display name"), "Invalid route");
    await user.clear(screen.getByLabelText("Upstream URL"));
    await user.type(
      screen.getByLabelText("Upstream URL"),
      "https://mcp.example.test",
    );
    await user.click(screen.getByRole("button", { name: "Save route" }));
    expect(onSave).not.toHaveBeenCalled();
  });

  it("replaces a configured bearer secret without displaying the old value", async () => {
    const user = userEvent.setup();
    const onSave = vi.fn().mockResolvedValue(undefined);
    render(<RouteForm route={route} onCancel={vi.fn()} onSave={onSave} />);
    expect(screen.getByText("Secret configured")).toBeInTheDocument();
    expect(screen.queryByDisplayValue(/secret/i)).not.toBeInTheDocument();
    await user.click(screen.getByLabelText("Replace secret"));
    await user.type(screen.getByLabelText(/^Replacement secret/), "new-token");
    await user.click(screen.getByRole("button", { name: "Save route" }));
    expect(onSave).toHaveBeenCalledWith({
      mcpName: route.mcpName,
      displayName: route.displayName,
      description: route.description,
      upstreamUrl: route.upstreamUrl,
      upstreamAuthMode: "static_bearer",
      upstreamSecret: { bearerToken: "new-token" },
      removeUpstreamSecret: false,
      enabled: true,
      requestTimeoutMs: route.requestTimeoutMs,
      version: route.version,
    });
  });

  it("wraps static headers in the typed secret payload", async () => {
    const user = userEvent.setup();
    const onSave = vi.fn().mockResolvedValue(undefined);
    render(<RouteForm route={route} onCancel={vi.fn()} onSave={onSave} />);
    await user.selectOptions(
      screen.getByLabelText("Upstream authentication"),
      "static_headers",
    );
    await user.click(screen.getByLabelText("Replace secret"));
    await user.click(screen.getByLabelText(/^Replacement secret/));
    await user.paste('{"X-API-Key":"value","X-Tenant":"router"}');
    await user.click(screen.getByRole("button", { name: "Save route" }));
    expect(onSave).toHaveBeenCalledWith({
      mcpName: route.mcpName,
      displayName: route.displayName,
      description: route.description,
      upstreamUrl: route.upstreamUrl,
      upstreamAuthMode: "static_headers",
      upstreamSecret: {
        headers: { "X-API-Key": "value", "X-Tenant": "router" },
      },
      removeUpstreamSecret: false,
      enabled: true,
      requestTimeoutMs: route.requestTimeoutMs,
      version: route.version,
    });
  });

  it("rejects an invalid URL while editing", async () => {
    const user = userEvent.setup();
    const onSave = vi.fn();
    render(<RouteForm route={route} onCancel={vi.fn()} onSave={onSave} />);
    await user.clear(screen.getByLabelText("Upstream URL"));
    await user.type(screen.getByLabelText("Upstream URL"), "not-a-url");
    await user.click(screen.getByRole("button", { name: "Save route" }));
    expect(onSave).not.toHaveBeenCalled();
  });

  it("explains optimistic lock conflicts", () => {
    render(<ConflictNotice error={new ApiError(409, "Conflict")} />);
    expect(screen.getByRole("alert")).toHaveTextContent(
      "Reload the latest version",
    );
  });
});
