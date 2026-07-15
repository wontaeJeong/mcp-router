import {
  QueryErrorResetBoundary,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { Component, type ReactNode, useEffect, useState } from "react";
import { Navigate, NavLink, Route, Routes } from "react-router-dom";

import { type AdminIdentity, ApiError, adminApi } from "./api";
import { AuditPage } from "./audit-page";
import { DashboardPage } from "./dashboard-page";
import { RouteDetailPage } from "./route-detail-page";
import { RoutesPage } from "./routes-page";
import { Button, DataState, ErrorMessage } from "./ui";

export const applicationTitle = "MCP Router Admin";

export function App() {
  return (
    <QueryErrorResetBoundary>
      {({ reset }) => (
        <AppBoundary onReset={reset}>
          <SessionGate />
        </AppBoundary>
      )}
    </QueryErrorResetBoundary>
  );
}

function SessionGate() {
  const cache = useQueryClient();
  const [loggedOut, setLoggedOut] = useState(false);
  useEffect(() => {
    if (loggedOut) cache.clear();
  }, [cache, loggedOut]);
  if (loggedOut) return <LoginState />;
  return <SessionState onLogout={() => setLoggedOut(true)} />;
}

function SessionState({ onLogout }: { readonly onLogout: () => void }) {
  const session = useQuery({
    queryKey: ["identity"],
    queryFn: adminApi.getIdentity,
    retry: false,
  });
  if (session.isPending)
    return <DataState title="Checking administrator session" />;
  if (session.error instanceof ApiError && session.error.status === 401)
    return <LoginState />;
  if (session.error instanceof ApiError && session.error.status === 403)
    return <ForbiddenState />;
  if (session.error instanceof Error)
    return <ErrorMessage error={session.error} />;
  if (session.data === undefined)
    return <DataState title="Administrator identity unavailable" />;
  return <Shell identity={session.data} onLogout={onLogout} />;
}

function LoginState() {
  return (
    <main className="auth-state">
      <p className="eyebrow">MCP Router</p>
      <h1>Administrator access</h1>
      <p>
        Sign in through your configured identity provider to manage protected
        routes.
      </p>
      <a className="button button-primary" href="/admin/login">
        Continue with OIDC
      </a>
    </main>
  );
}
function ForbiddenState() {
  return (
    <main className="auth-state">
      <p className="eyebrow">Access denied</p>
      <h1>Your account is authenticated but not authorized.</h1>
      <p>Ask an administrator to grant the configured router admin group.</p>
      <a className="button button-quiet" href="/admin/login">
        Try another account
      </a>
    </main>
  );
}

function Shell({
  identity,
  onLogout,
}: {
  readonly identity: AdminIdentity;
  readonly onLogout: () => void;
}) {
  const logout = useMutation({
    mutationFn: () => adminApi.logout(identity.csrfToken),
    onSuccess: onLogout,
  });
  return (
    <div className="app-shell">
      <aside className="rail">
        <a className="brand" href="/admin/">
          MCP <span>Router</span>
        </a>
        <nav aria-label="Main navigation">
          <NavLink to="/dashboard">Dashboard</NavLink>
          <NavLink to="/routes">Routes</NavLink>
          <NavLink to="/audit">Audit log</NavLink>
        </nav>
        <div className="account">
          <span>{identity.loginId}</span>
          <Button onClick={() => logout.mutate()} disabled={logout.isPending}>
            Log out
          </Button>
        </div>
      </aside>
      <section className="content">
        <Routes>
          <Route path="/" element={<Navigate replace to="/dashboard" />} />
          <Route path="/dashboard" element={<DashboardPage />} />
          <Route path="/routes" element={<RoutesPage identity={identity} />} />
          <Route
            path="/routes/:id"
            element={<RouteDetailPage identity={identity} />}
          />
          <Route path="/audit" element={<AuditPage />} />
          <Route path="*" element={<Navigate replace to="/routes" />} />
        </Routes>
      </section>
    </div>
  );
}

class AppBoundary extends Component<
  { readonly children: ReactNode; readonly onReset: () => void },
  { readonly failed: boolean }
> {
  state = { failed: false };
  static getDerivedStateFromError(): { readonly failed: boolean } {
    return { failed: true };
  }
  render() {
    return this.state.failed ? (
      <main className="auth-state">
        <h1>Something went wrong</h1>
        <p>The interface did not complete its last operation.</p>
        <Button
          kind="primary"
          onClick={() => {
            this.setState({ failed: false });
            this.props.onReset();
          }}
        >
          Try again
        </Button>
      </main>
    ) : (
      this.props.children
    );
  }
}
