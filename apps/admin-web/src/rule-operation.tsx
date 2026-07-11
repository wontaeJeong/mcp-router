import type { RewriteOperation } from "./api";
import { Button } from "./ui";

const templates = [
  `\${identity.sub}`,
  `\${identity.loginid}`,
  `\${identity.issuer}`,
  `\${identity.groups}`,
  `\${request.id}`,
  `\${request.route}`,
  `\${request.request_id}`,
] as const;

export type OperationDraft = {
  readonly id: string;
  readonly op: "set" | "delete";
  readonly path: string;
  readonly source: "constant" | "template";
  readonly valueType: "string" | "number" | "boolean" | "null" | "json";
  readonly value: string;
};

export const initialOperation = (): OperationDraft => ({
  id: crypto.randomUUID(),
  op: "set",
  path: "/params/arguments/tenant",
  source: "template",
  valueType: "string",
  value: templates[1],
});

export function isAllowedPointer(path: string): boolean {
  if (!/^\/(?:[^~/]|~[01])+(?:\/(?:[^~/]|~[01])*)*$/.test(path)) return false;
  const segments = path.split("/").slice(1);
  if (segments[0] !== "params") return false;
  if (segments.length <= 2) return true;
  return segments.length === 3 && segments[1] === "arguments";
}

export function operationFromDraft(draft: OperationDraft): RewriteOperation {
  if (!isAllowedPointer(draft.path))
    throw new Error("Use a valid RFC 6901 path under /params.");
  if (draft.op === "delete") return { op: "delete", path: draft.path };
  if (draft.source === "template")
    return { op: "set", path: draft.path, value: draft.value };
  switch (draft.valueType) {
    case "string":
      return { op: "set", path: draft.path, value: draft.value };
    case "number": {
      const number = Number(draft.value);
      if (!Number.isFinite(number))
        throw new Error("Number values must be finite.");
      return { op: "set", path: draft.path, value: number };
    }
    case "boolean":
      return { op: "set", path: draft.path, value: draft.value === "true" };
    case "null":
      return { op: "set", path: draft.path, value: null };
    case "json":
      return { op: "set", path: draft.path, value: JSON.parse(draft.value) };
  }
}

export function RuleOperation({
  index,
  onChange,
  onRemove,
  operation,
  removable,
}: {
  readonly index: number;
  readonly onChange: (patch: Partial<OperationDraft>) => void;
  readonly onRemove: () => void;
  readonly operation: OperationDraft;
  readonly removable: boolean;
}) {
  return (
    <fieldset className="operation">
      <legend>Operation {index + 1}</legend>
      <label>
        Operation
        <select
          value={operation.op}
          onChange={(event) =>
            onChange({ op: event.target.value as OperationDraft["op"] })
          }
        >
          <option value="set">set</option>
          <option value="delete">delete</option>
        </select>
      </label>
      <label>
        JSON Pointer
        <input
          aria-label={`Operation ${index + 1} JSON Pointer`}
          value={operation.path}
          onChange={(event) => onChange({ path: event.target.value })}
        />
      </label>
      {operation.op === "delete" ? null : (
        <>
          <label>
            Value source
            <select
              value={operation.source}
              onChange={(event) =>
                onChange({
                  source: event.target.value as OperationDraft["source"],
                })
              }
            >
              <option value="constant">Constant</option>
              <option value="template">Allowed template</option>
            </select>
          </label>
          {operation.source === "template" ? (
            <label>
              Template
              <select
                value={operation.value}
                onChange={(event) => onChange({ value: event.target.value })}
              >
                {templates.map((template) => (
                  <option key={template}>{template}</option>
                ))}
              </select>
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
                  <option value="string">String</option>
                  <option value="number">Number</option>
                  <option value="boolean">Boolean</option>
                  <option value="null">Null</option>
                  <option value="json">JSON</option>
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
