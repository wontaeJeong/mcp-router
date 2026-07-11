import { useQuery } from "@tanstack/react-query";
import { useRef, useState } from "react";

import { type AuditEvent, adminApi } from "./api";
import { AuditDrawer } from "./audit-drawer";
import { Button, DataState, ErrorMessage, Panel } from "./ui";

export function AuditPage() {
  const [action, setAction] = useState("");
  const [selected, setSelected] = useState<AuditEvent | null>(null);
  const trigger = useRef<HTMLButtonElement | null>(null);
  const [cursors, setCursors] = useState<readonly string[]>([]);
  const cursor = cursors.at(-1);
  const filter = {
    ...(action === "" ? {} : { action }),
    ...(cursor === undefined ? {} : { cursor }),
  };
  const events = useQuery({
    queryKey: ["audit", filter],
    queryFn: () => adminApi.listAuditEvents(filter),
  });
  return (
    <main className="page">
      <header className="page-head">
        <div>
          <p className="eyebrow">Accountability</p>
          <h1>Audit log</h1>
          <p className="muted">
            Stored projections are already redacted. Secrets and session
            material are never shown.
          </p>
        </div>
      </header>
      <Panel>
        <label>
          Action filter
          <input
            value={action}
            onChange={(event) => {
              setAction(event.target.value);
              setCursors([]);
            }}
            placeholder="route.updated"
          />
        </label>
        {events.isPending ? <DataState title="Loading audit events" /> : null}
        {events.error instanceof Error ? (
          <ErrorMessage error={events.error} />
        ) : null}
        {events.data?.items.length === 0 ? (
          <DataState title="No audit events match this filter" />
        ) : (
          <div className="audit-list">
            <div className="audit-columns" aria-hidden="true">
              <span>Timestamp</span>
              <span>Actor</span>
              <span>Action</span>
              <span>Resource</span>
              <span>Request ID</span>
            </div>
            {events.data?.items.map((event) => (
              <button
                type="button"
                className="audit-row"
                key={event.id}
                onClick={(clickEvent) => {
                  trigger.current = clickEvent.currentTarget;
                  setSelected(event);
                }}
              >
                <time data-label="Timestamp" dateTime={event.createdAt}>
                  {new Date(event.createdAt).toLocaleString()}
                </time>
                <span data-label="Actor">{event.actorLoginId}</span>
                <span data-label="Action">{event.action}</span>
                <span data-label="Resource">
                  {event.resourceType} {event.resourceId ?? ""}
                </span>
                <code data-label="Request ID">{event.requestId}</code>
              </button>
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
            disabled={typeof events.data?.nextCursor !== "string"}
            onClick={() => {
              const next = events.data?.nextCursor;
              if (typeof next === "string")
                setCursors((current) => [...current, next]);
            }}
          >
            Next
          </Button>
        </div>
      </Panel>
      {selected === null ? null : (
        <AuditDrawer
          event={selected}
          onClose={() => {
            setSelected(null);
            requestAnimationFrame(() => trigger.current?.focus());
          }}
        />
      )}
    </main>
  );
}
