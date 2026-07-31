import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Link, useParams } from "react-router-dom";

import { type AdminIdentity, adminApi, type RouteWrite } from "./api";
import { publicMcpPath } from "./public-route";
import { RewriteWorkspace } from "./rewrite-workspace";
import { ConflictNotice, RouteForm } from "./route-form";
import { Button, DataState, ErrorMessage, Panel, Status } from "./ui";

export function RouteDetailPage({
  identity,
}: {
  readonly identity: AdminIdentity;
}) {
  const id = useParams().id;
  const cache = useQueryClient();
  const [editing, setEditing] = useState(false);
  const route = useQuery({
    queryKey: ["route", id],
    queryFn: () => adminApi.getRoute(id ?? ""),
    enabled: id !== undefined,
  });
  const update = useMutation({
    mutationFn: (input: RouteWrite) =>
      adminApi.updateRoute(id ?? "", input, identity.csrfToken),
    onSuccess: () => {
      setEditing(false);
      cache.invalidateQueries({ queryKey: ["route", id] });
      cache.invalidateQueries({ queryKey: ["routes"] });
    },
  });
  const test = useMutation({
    mutationFn: () => adminApi.testConnection(id ?? "", identity.csrfToken),
    onSuccess: (result) =>
      cache.setQueryData(["recent-connection-test"], result),
  });
  if (route.isPending)
    return (
      <main className="page">
        <DataState title="Loading route" />
      </main>
    );
  if (route.error instanceof Error)
    return (
      <main className="page">
        <ErrorMessage error={route.error} />
      </main>
    );
  if (route.data === undefined)
    return (
      <main className="page">
        <DataState title="Route not found" />
      </main>
    );
  const current = route.data;
  return (
    <main className="page">
      <header className="page-head">
        <div>
          <Link className="back" to="/routes">
            Routes
          </Link>
          <h1>{current.displayName}</h1>
          <code>{publicMcpPath(current.mcpName)}</code>
        </div>
        <div className="actions">
          <Button onClick={() => test.mutate()} disabled={test.isPending}>
            Test connection
          </Button>
          <Button kind="primary" onClick={() => setEditing(true)}>
            Edit route
          </Button>
        </div>
      </header>
      {test.data === undefined ? null : (
        <Panel title="Connection test">
          <p>
            {test.data.httpResponded
              ? "HTTP response received"
              : "Connection failed"}
            ; policy {test.data.policyAllowed ? "allowed" : "blocked"};{" "}
            {test.data.latencyMs}ms.
          </p>
        </Panel>
      )}
      {test.error instanceof Error ? <ErrorMessage error={test.error} /> : null}
      <ConflictNotice
        error={update.error instanceof Error ? update.error : null}
      />
      {editing ? (
        <RouteForm
          route={current}
          onCancel={() => setEditing(false)}
          onSave={update.mutateAsync}
        />
      ) : (
        <Panel title="Configuration">
          <dl className="details">
            <div>
              <dt>Upstream</dt>
              <dd>
                <code>{current.upstreamUrl}</code>
              </dd>
            </div>
            <div>
              <dt>Authentication</dt>
              <dd>
                {current.upstreamAuthMode};{" "}
                {current.secretConfigured
                  ? "Secret configured"
                  : "Secret not configured"}
              </dd>
            </div>
            <div>
              <dt>Status</dt>
              <dd>
                <Status enabled={current.enabled} />
              </dd>
            </div>
            <div>
              <dt>Timeout</dt>
              <dd>{current.requestTimeoutMs}ms</dd>
            </div>
          </dl>
        </Panel>
      )}
      <RewriteWorkspace identity={identity} route={current} />
    </main>
  );
}
