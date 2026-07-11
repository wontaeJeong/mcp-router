import { useRef } from "react";

import type { AuditEvent } from "./api";
import { Button } from "./ui";

const sensitiveField = /authorization|cookie|credential|secret|session|token/i;

function safeAuditData(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(safeAuditData);
  if (value === null || typeof value !== "object") return value;
  return Object.fromEntries(
    Object.entries(value)
      .filter(([key]) => !sensitiveField.test(key))
      .map(([key, entry]) => [key, safeAuditData(entry)]),
  );
}

function AuditData({
  label,
  value,
}: {
  readonly label: string;
  readonly value: Record<string, unknown> | null | undefined;
}) {
  if (value === null || value === undefined) return null;
  return (
    <section>
      <h3>{label}</h3>
      <pre>{JSON.stringify(safeAuditData(value), null, 2)}</pre>
    </section>
  );
}

export function AuditDrawer({
  event,
  onClose,
}: {
  readonly event: AuditEvent;
  readonly onClose: () => void;
}) {
  const drawer = useRef<HTMLElement | null>(null);
  return (
    <aside
      ref={drawer}
      className="drawer"
      aria-labelledby="audit-detail"
      aria-modal="true"
      role="dialog"
      onKeyDown={(keyboardEvent) => {
        if (keyboardEvent.key === "Escape") onClose();
        if (keyboardEvent.key !== "Tab") return;
        const controls = drawer.current?.querySelectorAll<HTMLElement>(
          "button, [href], input, select, textarea, [tabindex]:not([tabindex='-1'])",
        );
        const first = controls?.item(0);
        const last = controls?.item((controls?.length ?? 1) - 1);
        if (first === undefined || last === undefined) return;
        if (keyboardEvent.shiftKey && document.activeElement === first) {
          keyboardEvent.preventDefault();
          last.focus();
        } else if (!keyboardEvent.shiftKey && document.activeElement === last) {
          keyboardEvent.preventDefault();
          first.focus();
        }
      }}
    >
      <div className="drawer-head">
        <h2 id="audit-detail">Audit event</h2>
        <Button autoFocus onClick={onClose}>
          Close
        </Button>
      </div>
      <dl className="details">
        <div>
          <dt>Actor</dt>
          <dd>{event.actorLoginId}</dd>
        </div>
        <div>
          <dt>Action</dt>
          <dd>{event.action}</dd>
        </div>
        <div>
          <dt>Resource</dt>
          <dd>
            {event.resourceType} {event.resourceId ?? ""}
          </dd>
        </div>
        <div>
          <dt>Request</dt>
          <dd>
            <code>{event.requestId}</code>
          </dd>
        </div>
        <div>
          <dt>Timestamp</dt>
          <dd>{new Date(event.createdAt).toLocaleString()}</dd>
        </div>
      </dl>
      <AuditData label="Before" value={event.beforeData} />
      <AuditData label="After" value={event.afterData} />
    </aside>
  );
}
