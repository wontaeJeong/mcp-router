import { useState } from "react";

import type { RewriteContextSchemaEntry, RewriteOperation } from "./api";
import { Button } from "./ui";

const operationKinds = ["set", "delete", "replace_body"] as const;
const sources = ["constant", "oidc_claim", "raw_json"] as const;
const valueTypes = ["string", "number", "boolean", "null"] as const;

export type OperationDraft = {
  readonly id: string;
  readonly op: (typeof operationKinds)[number];
  readonly path: string;
  readonly source: (typeof sources)[number];
  readonly valueType: (typeof valueTypes)[number];
  readonly value: string;
};

export const initialOperation = (): OperationDraft => ({
  id: crypto.randomUUID(),
  op: "set",
  path: "/params/arguments/tenant",
  source: "constant",
  valueType: "string",
  value: "",
});

export function isAllowedPointer(path: string): boolean {
  return /^\/(?:[^~/]|~[01])+(?:\/(?:[^~/]|~[01])*)*$/.test(path);
}

function rawJSON(value: string): unknown {
  try {
    return JSON.parse(value);
  } catch {
    throw new Error("Raw JSON must be valid JSON.");
  }
}

export function operationFromDraft(
  draft: OperationDraft,
  schema: readonly RewriteContextSchemaEntry[],
): RewriteOperation {
  if (draft.op === "delete") {
    if (!isAllowedPointer(draft.path))
      throw new Error("Use a valid non-root RFC 6901 path.");
    return { op: "delete", path: draft.path };
  }
  if (draft.source === "oidc_claim") {
    if (draft.value === "") throw new Error("Select an allowed OIDC claim.");
    if (!schema.some((entry) => entry.key === draft.value))
      throw new Error("Selected OIDC claim is not allowed.");
  }
  const value =
    draft.source === "raw_json" ? rawJSON(draft.value) : nativeValue(draft);
  if (draft.op === "replace_body") {
    if (draft.source === "raw_json" && !isRecord(value))
      throw new Error("Replacement body must be a JSON object.");
    if (typeof value !== "string" && !isRecord(value))
      throw new Error("Replacement body must be a JSON object.");
    return { op: "replace_body", path: "", value };
  }
  if (!isAllowedPointer(draft.path))
    throw new Error("Use a valid non-root RFC 6901 path.");
  return { op: "set", path: draft.path, value };
}

function nativeValue(draft: OperationDraft): string | number | boolean | null {
  if (draft.source === "oidc_claim") return draft.value;
  switch (draft.valueType) {
    case "string":
      return draft.value;
    case "number": {
      const value = Number(draft.value);
      if (!Number.isFinite(value))
        throw new Error("Number values must be finite.");
      return value;
    }
    case "boolean":
      return draft.value === "true";
    case "null":
      return null;
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

export function RuleOperation({
  index,
  onChange,
  onRemove,
  operation,
  removable,
  schema,
}: {
  readonly index: number;
  readonly onChange: (patch: Partial<OperationDraft>) => void;
  readonly onRemove: () => void;
  readonly operation: OperationDraft;
  readonly removable: boolean;
  readonly schema: readonly RewriteContextSchemaEntry[];
}) {
  const [claimSearch, setClaimSearch] = useState("");
  const isDelete = operation.op === "delete";
  const isReplace = operation.op === "replace_body";
  const selectedClaim = schema.find((entry) => entry.key === operation.value);
  const filteredSchema = schema.filter(
    (entry) =>
      entry.label.toLowerCase().includes(claimSearch.toLowerCase()) ||
      entry.key.toLowerCase().includes(claimSearch.toLowerCase()),
  );
  return (
    <fieldset className="operation">
      <legend>Operation {index + 1}</legend>
      <label>
        Operation
        <select
          value={operation.op}
          onChange={(event) =>
            onChange({
              op: event.target.value as OperationDraft["op"],
              path: event.target.value === "replace_body" ? "" : operation.path,
            })
          }
        >
          {operationKinds.map((kind) => (
            <option key={kind} value={kind}>
              {kind}
            </option>
          ))}
        </select>
      </label>
      {isReplace ? (
        <p className="hint">
          replace_body replaces the full JSON-RPC object. Path is the root.
        </p>
      ) : (
        <label>
          JSON Pointer
          <input
            aria-label={`Operation ${index + 1} JSON Pointer`}
            placeholder="/params/arguments/tenant"
            value={operation.path}
            onChange={(event) => onChange({ path: event.target.value })}
          />
          <span className="hint">
            Examples: /method, /params/name, /params/arguments/tenant
          </span>
        </label>
      )}
      {isDelete ? null : (
        <>
          <label>
            Value source
            <select
              value={operation.source}
              onChange={(event) => {
                setClaimSearch("");
                onChange({
                  source: event.target.value as OperationDraft["source"],
                  value: "",
                });
              }}
            >
              <option value="constant">Constant</option>
              <option value="oidc_claim">OIDC claim</option>
              <option value="raw_json">Raw JSON</option>
            </select>
          </label>
          {operation.source === "oidc_claim" ? (
            <>
              <label>
                OIDC claim picker
                <input
                  aria-label="OIDC claim picker"
                  placeholder="Search allowed claims"
                  value={claimSearch}
                  onChange={(event) => setClaimSearch(event.target.value)}
                />
              </label>
              <p className="hint" aria-live="polite">
                {selectedClaim === undefined
                  ? "No claim selected."
                  : `Selected claim: ${selectedClaim.label} (${selectedClaim.key})`}
              </p>
              <div className="claim-picker">
                {filteredSchema.map((entry) => (
                  <button
                    type="button"
                    key={entry.key}
                    className="claim-option"
                    aria-pressed={operation.value === entry.key}
                    onClick={() => onChange({ value: entry.key })}
                  >
                    <strong>{entry.label}</strong>
                    <code>{entry.key}</code>
                    <span>
                      {entry.type} - {entry.description}
                    </span>
                  </button>
                ))}
                {schema.length > 0 && filteredSchema.length === 0 ? (
                  <p className="hint">No allowed claims match this search.</p>
                ) : null}
              </div>
            </>
          ) : operation.source === "raw_json" ? (
            <label>
              Raw JSON value
              <textarea
                aria-label="Raw JSON value"
                rows={4}
                value={operation.value}
                onChange={(event) => onChange({ value: event.target.value })}
              />
            </label>
          ) : (
            <>
              <label>
                Value type
                <select
                  value={operation.valueType}
                  onChange={(event) =>
                    onChange({
                      valueType: event.target
                        .value as OperationDraft["valueType"],
                    })
                  }
                >
                  {valueTypes.map((type) => (
                    <option key={type} value={type}>
                      {type}
                    </option>
                  ))}
                </select>
              </label>
              <label>
                Constant value
                <input
                  value={operation.value}
                  onChange={(event) => onChange({ value: event.target.value })}
                />
              </label>
            </>
          )}
        </>
      )}
      <Button kind="danger" disabled={!removable} onClick={onRemove}>
        Remove operation
      </Button>
    </fieldset>
  );
}
