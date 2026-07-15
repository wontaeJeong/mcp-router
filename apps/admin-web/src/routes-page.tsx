import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Link } from "react-router-dom";

import {
  type AdminIdentity,
  adminApi,
  type Route,
  type RouteWrite,
} from "./api";
import { publicMcpPath } from "./public-route";
import { ConflictNotice, RouteForm } from "./route-form";
import { Button, DataState, ErrorMessage, Panel, Status } from "./ui";

type StateFilter = "all" | "enabled" | "disabled";

export function RoutesPage({ identity }: { readonly identity: AdminIdentity }) {
  const cache = useQueryClient();
  const [state, setState] = useState<StateFilter>("all");
  const [search, setSearch] = useState("");
  const [creating, setCreating] = useState(false);
  const [cursors, setCursors] = useState<readonly string[]>([]);
  const cursor = cursors.at(-1);
  const filter = {
    ...(cursor === undefined ? {} : { cursor }),
    ...(state === "all" ? {} : { enabled: state === "enabled" }),
  };
  const routes = useQuery({
    queryKey: ["routes", filter],
    queryFn: () => adminApi.listRoutes(filter),
  });
  const create = useMutation({
    mutationFn: (input: RouteWrite) =>
      adminApi.createRoute(input, identity.csrfToken),
    onSuccess: () => {
      setCreating(false);
      cache.invalidateQueries({ queryKey: ["routes"] });
    },
  });
  const visible =
    routes.data?.items.filter((route) =>
      `${route.mcpName} ${route.displayName} ${route.upstreamUrl}`
        .toLowerCase()
        .includes(search.trim().toLowerCase()),
    ) ?? [];

  return (
    <main className="page">
      <header className="page-head">
        <div>
          <p className="eyebrow">Routing control</p>
          <h1>Routes</h1>
          <p className="muted">Policy-checked upstream MCP endpoints.</p>
        </div>
        <Button kind="primary" onClick={() => setCreating(true)}>
          Create route
        </Button>
      </header>
      {creating ? (
        <RouteForm
          onCancel={() => setCreating(false)}
          onSave={create.mutateAsync}
        />
      ) : null}
      <ConflictNotice
        error={create.error instanceof Error ? create.error : null}
      />
      <Panel>
        <div className="toolbar">
          <label>
            Search routes
            <input
              value={search}
              onChange={(event) => setSearch(event.target.value)}
            />
          </label>
          <label>
            State
            <select
              value={state}
              onChange={(event) => {
                setState(event.target.value as StateFilter);
                setCursors([]);
              }}
            >
              <option value="all">All routes</option>
              <option value="enabled">Enabled</option>
              <option value="disabled">Disabled</option>
            </select>
          </label>
        </div>
        {routes.isPending ? <DataState title="Loading routes" /> : null}
        {routes.error instanceof Error ? (
          <ErrorMessage error={routes.error} />
        ) : null}
        {routes.data !== undefined && visible.length === 0 ? (
          <DataState title="No routes match this view" />
        ) : (
          <div className="route-list">
            <div className="route-columns" aria-hidden="true">
              <span>Name / slug</span>
              <span>Public endpoint</span>
              <span>Upstream URL</span>
              <span>Auth</span>
              <span>Status</span>
              <span>Timeout</span>
              <span>Updated</span>
            </div>
            {visible.map((route) => (
              <RouteRow identity={identity} key={route.id} route={route} />
            ))}
          </div>
        )}
        <div className="pagination">
          <Button
            disabled={cursors.length === 0}
            onClick={() => setCursors((current) => current.slice(0, -1))}
          >
            Previous
          </Button>
          <Button
            disabled={typeof routes.data?.nextCursor !== "string"}
            onClick={() => {
              const next = routes.data?.nextCursor;
              if (typeof next === "string")
                setCursors((current) => [...current, next]);
            }}
          >
            Next
          </Button>
        </div>
      </Panel>
    </main>
  );
}

function RouteRow({
  identity,
  route,
}: {
  readonly identity: AdminIdentity;
  readonly route: Route;
}) {
  const cache = useQueryClient();
  const publicEndpoint = `${window.location.origin}${publicMcpPath(route.mcpName)}`;
  const disable = useMutation({
    mutationFn: () =>
      adminApi.updateRoute(
        route.id,
        {
          mcpName: route.mcpName,
          displayName: route.displayName,
          description: route.description,
          upstreamUrl: route.upstreamUrl,
          upstreamAuthMode: route.upstreamAuthMode,
          removeUpstreamSecret: false,
          enabled: false,
          requestTimeoutMs: route.requestTimeoutMs,
          version: route.version,
        },
        identity.csrfToken,
      ),
    onSuccess: () => cache.invalidateQueries({ queryKey: ["routes"] }),
  });
  const test = useMutation({
    mutationFn: () => adminApi.testConnection(route.id, identity.csrfToken),
    onSuccess: (result) =>
      cache.setQueryData(["recent-connection-test"], result),
  });
  return (
    <article className="route-row">
      <div data-label="Name / slug">
        <Link to={`/routes/${route.id}`}>
          <strong>{route.displayName}</strong>
        </Link>
        <code>{route.mcpName}</code>
      </div>
      <code data-label="Public endpoint" title={publicEndpoint}>
        {publicEndpoint}
      </code>
      <code data-label="Upstream URL" title={route.upstreamUrl}>
        {route.upstreamUrl}
      </code>
      <span data-label="Auth">{route.upstreamAuthMode}</span>
      <span data-label="Status">
        <Status enabled={route.enabled} />
      </span>
      <span data-label="Timeout">{route.requestTimeoutMs}ms</span>
      <time data-label="Updated" dateTime={route.updatedAt}>
        {new Date(route.updatedAt).toLocaleString()}
      </time>
      <div className="actions">
        <Link className="button button-quiet" to={`/routes/${route.id}`}>
          Edit
        </Link>
        <Button onClick={() => test.mutate()} disabled={test.isPending}>
          Test
        </Button>
        <Button
          kind="danger"
          onClick={() => disable.mutate()}
          disabled={!route.enabled || disable.isPending}
        >
          Disable
        </Button>
      </div>
      {test.data === undefined ? null : (
        <small>
          {test.data.httpResponded ? "HTTP response received" : "Failed"} ·{" "}
          {test.data.latencyMs}
          ms
        </small>
      )}
      <ConflictNotice
        error={disable.error instanceof Error ? disable.error : null}
      />
    </article>
  );
}
