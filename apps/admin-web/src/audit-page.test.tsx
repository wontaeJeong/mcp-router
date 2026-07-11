import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it, vi } from "vitest";

import { AuditPage } from "./audit-page";
import { auditEvent } from "./test-fixtures";

const { api } = vi.hoisted(() => ({ api: { listAuditEvents: vi.fn() } }));
vi.mock("./api", async (importOriginal) => ({
  ...(await importOriginal<typeof import("./api")>()),
  adminApi: api,
}));

it("lists redacted audit fields and opens a detail drawer", async () => {
  vi.mocked(api.listAuditEvents).mockResolvedValueOnce({
    items: [auditEvent],
    nextCursor: null,
  });
  const user = userEvent.setup();
  render(
    <QueryClientProvider client={new QueryClient()}>
      <AuditPage />
    </QueryClientProvider>,
  );
  expect(await screen.findByText("route.updated")).toBeInTheDocument();
  expect(screen.getByText("operator@example.test")).toBeInTheDocument();
  expect(screen.getByText(/route b123/)).toBeInTheDocument();
  expect(screen.getByText("req-123")).toBeInTheDocument();
  const row = screen.getByRole("button", { name: /route.updated/ });
  await user.click(row);
  const dialog = screen.getByRole("dialog", { name: "Audit event" });
  expect(dialog).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Close" })).toHaveFocus();
  expect(within(dialog).getByText(/Weather MCP/)).toBeInTheDocument();
  expect(
    within(dialog).queryByText(/hidden|secret|token/i),
  ).not.toBeInTheDocument();
  await user.keyboard("{Escape}");
  await waitFor(() => expect(row).toHaveFocus());
});
