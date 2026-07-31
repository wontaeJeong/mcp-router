import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { type AdminIdentity, adminApi, type RewriteRuleWrite } from "./api";
import {
  initialOperation,
  type OperationDraft,
  operationFromDraft,
  RuleOperation,
} from "./rule-operation";
import { validateRuleWrite } from "./rule-validation";
import { Button, DataState, ErrorMessage, Panel } from "./ui";

export function RuleBuilder({
  identity,
  routeId,
}: {
  readonly identity: AdminIdentity;
  readonly routeId: string;
}) {
  const cache = useQueryClient();
  const [name, setName] = useState("Identity context");
  const [priority, setPriority] = useState("100");
  const [method, setMethod] = useState("");
  const [parameterName, setParameterName] = useState("");
  const [operations, setOperations] = useState<readonly OperationDraft[]>([
    initialOperation(),
  ]);
  const [validationError, setValidationError] = useState<string | null>(null);
  const schema = useQuery({
    queryKey: ["rewrite-context-schema"],
    queryFn: adminApi.getRewriteContextSchema,
    retry: false,
  });
  const create = useMutation({
    mutationFn: (input: RewriteRuleWrite) =>
      adminApi.createRule(routeId, input, identity.csrfToken),
    onSuccess: () => cache.invalidateQueries({ queryKey: ["rules", routeId] }),
  });
  const updateOperation = (id: string, patch: Partial<OperationDraft>) => {
    setValidationError(null);
    setOperations((current) =>
      current.map((operation) =>
        operation.id === id ? { ...operation, ...patch } : operation,
      ),
    );
  };
  const submit = () => {
    try {
      const result = validateRuleWrite({
        name,
        enabled: true,
        priority: Number(priority),
        match: { method: method || null, name: parameterName || null },
        operations: operations.map((operation) =>
          operationFromDraft(operation, schema.data?.entries ?? []),
        ),
        version: 0,
      });
      if (!result.success) {
        setValidationError(result.error.issues[0]?.message ?? "Invalid rule");
        return;
      }
      setValidationError(null);
      create.mutate(result.data);
    } catch (error) {
      setValidationError(
        error instanceof Error ? error.message : "Invalid operation",
      );
    }
  };
  return (
    <Panel title="Rule builder">
      <div className="form-grid">
        <label>
          Name
          <input
            value={name}
            onChange={(event) => setName(event.target.value)}
          />
        </label>
        <label>
          Priority
          <input
            type="number"
            value={priority}
            onChange={(event) => setPriority(event.target.value)}
          />
        </label>
        <label>
          Method matcher
          <input
            placeholder="Any method"
            value={method}
            onChange={(event) => setMethod(event.target.value)}
          />
        </label>
        <label>
          params.name matcher
          <input
            placeholder="Any name"
            value={parameterName}
            onChange={(event) => setParameterName(event.target.value)}
          />
        </label>
      </div>
      {operations.map((operation, index) => (
        <RuleOperation
          index={index}
          key={operation.id}
          operation={operation}
          removable={operations.length > 1}
          onChange={(patch) => updateOperation(operation.id, patch)}
          onRemove={() =>
            setOperations((current) =>
              current.filter((item) => item.id !== operation.id),
            )
          }
          schema={schema.data?.entries ?? []}
        />
      ))}
      {schema.isPending ? (
        <DataState title="Loading allowed OIDC claims" />
      ) : null}
      {schema.error instanceof Error ? (
        <ErrorMessage error={schema.error} />
      ) : null}
      {schema.data?.entries.length === 0 ? (
        <p className="hint">
          No allowed OIDC claims are available for this environment.
        </p>
      ) : null}
      <div className="actions">
        <Button
          onClick={() =>
            setOperations((current) => [...current, initialOperation()])
          }
        >
          Add operation
        </Button>
        <Button kind="primary" disabled={create.isPending} onClick={submit}>
          Create rule
        </Button>
      </div>
      {validationError === null ? null : (
        <p className="error" role="alert">
          {validationError}
        </p>
      )}
      {create.error instanceof Error ? (
        <ErrorMessage error={create.error} />
      ) : null}
    </Panel>
  );
}
