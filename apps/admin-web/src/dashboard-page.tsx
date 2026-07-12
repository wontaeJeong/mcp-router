import { useQuery, useQueryClient } from "@tanstack/react-query";

import { adminApi, type ConnectionTestResult } from "./api";
import { DataState, ErrorMessage, Panel } from "./ui";

async function countRoutes(enabled: boolean): Promise<number> {
  let total = 0;
  let cursor: string | undefined;
  do {
    const page = await adminApi.listRoutes({
      enabled,
      ...(cursor === undefined ? {} : { cursor }),
    });
    total += page.items.length;
    cursor = typeof page.nextCursor === "string" ? page.nextCursor : undefined;
  } while (cursor !== undefined);
  return total;
}

export function DashboardPage() {
  const cache = useQueryClient();
  const routes = useQuery({
    queryKey: ["dashboard-route-counts"],
    queryFn: async () => {
      const [enabled, disabled] = await Promise.all([
        countRoutes(true),
        countRoutes(false),
      ]);
      return { enabled, disabled };
    },
  });
  const audit = useQuery({
    queryKey: ["dashboard-audit"],
    queryFn: () => adminApi.listAuditEvents({}),
  });
  if (routes.isPending || audit.isPending)
    return (
      <main className="page">
        <DataState title="Loading dashboard" />
      </main>
    );
  if (routes.error instanceof Error)
    return (
      <main className="page">
        <ErrorMessage error={routes.error} />
      </main>
    );
  if (audit.error instanceof Error)
    return (
      <main className="page">
        <ErrorMessage error={audit.error} />
      </main>
    );
  const enabled = routes.data?.enabled ?? 0;
  const disabled = routes.data?.disabled ?? 0;
  const recent = audit.data?.items[0];
  const connection = cache.getQueryData<ConnectionTestResult>([
    "recent-connection-test",
  ]);
  return (
    <main className="page">
      <header className="page-head">
        <div>
          <p className="eyebrow">Control plane</p>
          <h1>Dashboard</h1>
          <p className="muted">
            Operational summary from the current route and audit pages.
          </p>
        </div>
      </header>
      <div className="workspace-grid">
        <Panel title="Routes">
          <strong>{enabled + disabled} total</strong>
          <p className="muted">
            {enabled} enabled, {disabled} disabled
          </p>
        </Panel>
        <Panel title="Recent audit">
          <strong>{recent?.action ?? "No events"}</strong>
          <p className="muted">{recent?.actorLoginId ?? "No recorded actor"}</p>
        </Panel>
      </div>
      <Panel title="Recent connection test">
        {connection === undefined ? (
          <p className="muted">
            No test has run in this browser session. The API does not expose
            connection-test history.
          </p>
        ) : (
          <p>
            {connection.httpResponded ? "HTTP response received" : "Failed"} in{" "}
            {connection.latencyMs}ms; policy{" "}
            {connection.policyAllowed ? "allowed" : "blocked"}.
          </p>
        )}
      </Panel>
    </main>
  );
}
