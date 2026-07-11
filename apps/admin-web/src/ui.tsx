import type { ReactNode } from "react";

export function DataState({
  children,
  title,
}: {
  readonly children?: ReactNode;
  readonly title: string;
}) {
  return (
    <section className="data-state">
      <strong>{title}</strong>
      {children}
    </section>
  );
}

export function Button({
  children,
  kind = "quiet",
  ...props
}: React.ButtonHTMLAttributes<HTMLButtonElement> & {
  readonly kind?: "primary" | "quiet" | "danger";
}) {
  return (
    <button {...props} className={`button button-${kind}`}>
      {children}
    </button>
  );
}

export function Panel({
  children,
  title,
}: {
  readonly children: ReactNode;
  readonly title?: string;
}) {
  return (
    <section className="panel">
      {title === undefined ? null : <h2>{title}</h2>}
      {children}
    </section>
  );
}

export function Status({ enabled }: { readonly enabled: boolean }) {
  return (
    <span className={enabled ? "status status-ok" : "status status-muted"}>
      {enabled ? "Enabled" : "Disabled"}
    </span>
  );
}

export function ErrorMessage({ error }: { readonly error: Error }) {
  return (
    <p className="error" role="alert">
      {error.message}
    </p>
  );
}
