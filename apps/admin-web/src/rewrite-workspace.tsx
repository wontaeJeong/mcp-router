import { useQuery } from "@tanstack/react-query";

import { type AdminIdentity, adminApi, type Route } from "./api";
import { RewritePreview } from "./rewrite-preview";
import { RewriteRuleRow } from "./rewrite-rule-row";
import { RuleBuilder } from "./rule-builder";
import { DataState, ErrorMessage, Panel } from "./ui";

export function RewriteWorkspace({
  identity,
  route,
}: {
  readonly identity: AdminIdentity;
  readonly route: Route;
}) {
  const rules = useQuery({
    queryKey: ["rules", route.id],
    queryFn: () => adminApi.listRules(route.id),
  });
  return (
    <section className="rewrite-section" aria-labelledby="rewrite-heading">
      <header>
        <h2 id="rewrite-heading">Request rewrite</h2>
        <p className="muted">
          Declarative set, delete, and replace-body operations. The server
          remains authoritative for rewrite validation.
        </p>
      </header>
      <Panel title="Rewrite rules">
        {rules.isPending ? <DataState title="Loading rules" /> : null}
        {rules.error instanceof Error ? (
          <ErrorMessage error={rules.error} />
        ) : null}
        {rules.data?.length === 0 ? (
          <DataState title="No rewrite rules" />
        ) : (
          <div className="rule-list">
            {rules.data?.map((rule) => (
              <RewriteRuleRow
                identity={identity}
                key={rule.id}
                routeId={route.id}
                rule={rule}
              />
            ))}
          </div>
        )}
      </Panel>
      <div className="rewrite-tools">
        <RuleBuilder identity={identity} routeId={route.id} />
        <RewritePreview identity={identity} routeId={route.id} />
      </div>
    </section>
  );
}
