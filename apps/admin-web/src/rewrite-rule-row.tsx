import { useMutation, useQueryClient } from "@tanstack/react-query";

import { type AdminIdentity, adminApi, type RewriteRule } from "./api";
import { ConflictNotice } from "./route-form";
import { Button, ErrorMessage, Status } from "./ui";

export function RewriteRuleRow({
  identity,
  routeId,
  rule,
}: {
  readonly identity: AdminIdentity;
  readonly routeId: string;
  readonly rule: RewriteRule;
}) {
  const cache = useQueryClient();
  const refresh = () =>
    cache.invalidateQueries({ queryKey: ["rules", routeId] });
  const update = useMutation({
    mutationFn: () =>
      adminApi.updateRule(
        routeId,
        rule.id,
        {
          name: rule.name,
          enabled: !rule.enabled,
          priority: rule.priority,
          match: rule.match,
          operations: rule.operations,
          version: rule.version,
        },
        identity.csrfToken,
      ),
    onSuccess: refresh,
  });
  const remove = useMutation({
    mutationFn: () =>
      adminApi.deleteRule(routeId, rule.id, rule.version, identity.csrfToken),
    onSuccess: refresh,
  });
  return (
    <article className="rule">
      <strong>
        {rule.priority} · {rule.name}
      </strong>
      <Status enabled={rule.enabled} />
      <span>Method: {rule.match.method ?? "Any"}</span>
      <span>params.name: {rule.match.name ?? "Any"}</span>
      <span>
        {rule.operations.length} operation
        {rule.operations.length === 1 ? "" : "s"}
      </span>
      <span>Claims: {rule.usedClaims.join(", ") || "None"}</span>
      <time dateTime={rule.updatedAt}>
        Updated {new Date(rule.updatedAt).toLocaleString()}
      </time>
      <div className="actions">
        <Button onClick={() => update.mutate()} disabled={update.isPending}>
          {rule.enabled ? "Disable" : "Enable"}
        </Button>
        <Button
          kind="danger"
          onClick={() => remove.mutate()}
          disabled={remove.isPending}
        >
          Delete
        </Button>
      </div>
      <ConflictNotice
        error={update.error instanceof Error ? update.error : null}
      />
      {remove.error instanceof Error ? (
        <ErrorMessage error={remove.error} />
      ) : null}
    </article>
  );
}
