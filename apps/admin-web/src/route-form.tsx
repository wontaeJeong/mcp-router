import { useState } from "react";
import { z } from "zod";

import { ApiError, type Route, type RouteWrite } from "./api";
import { Button, ErrorMessage, Panel } from "./ui";

const routeSchema = z.object({
  mcpName: z.string().regex(/^[a-z][a-z0-9-]{0,62}$/),
  displayName: z.string().min(1).max(200),
  description: z.string(),
  upstreamUrl: z.url(),
  requestTimeoutMs: z.coerce.number().int().min(100).max(300_000),
});
const headersSchema = z.record(z.string().min(1), z.string());
type FormValues = z.infer<typeof routeSchema>;

function initialValues(route?: Route): FormValues {
  return route === undefined
    ? {
        mcpName: "",
        displayName: "",
        description: "",
        upstreamUrl: "https://",
        requestTimeoutMs: 15_000,
      }
    : route;
}

export function RouteForm({
  onCancel,
  onSave,
  route,
}: {
  readonly onCancel: () => void;
  readonly onSave: (input: RouteWrite) => Promise<unknown>;
  readonly route?: Route;
}) {
  const values = initialValues(route);
  const [errors, setErrors] = useState<readonly string[]>([]);
  const [authMode, setAuthMode] = useState<RouteWrite["upstreamAuthMode"]>(
    route?.upstreamAuthMode ?? "none",
  );
  const [secretAction, setSecretAction] = useState<
    "keep" | "replace" | "remove"
  >("keep");
  const submit = async (formData: FormData) => {
    const parsed = routeSchema.safeParse(Object.fromEntries(formData));
    if (!parsed.success) {
      setErrors(parsed.error.issues.map((issue) => issue.message));
      return;
    }
    const secret = formData.get("secret");
    let upstreamSecret: RouteWrite["upstreamSecret"] | undefined;
    if (secretAction === "replace") {
      if (typeof secret !== "string" || secret.trim() === "") {
        setErrors(["Enter the replacement secret."]);
        return;
      }
      if (authMode === "static_bearer")
        upstreamSecret = { bearerToken: secret };
      if (authMode === "static_headers") {
        try {
          upstreamSecret = {
            headers: headersSchema.parse(JSON.parse(secret)),
          };
        } catch (error) {
          setErrors([
            error instanceof Error
              ? error.message
              : "Static headers must be a JSON object of string values.",
          ]);
          return;
        }
      }
    }
    setErrors([]);
    try {
      await onSave({
        ...parsed.data,
        upstreamAuthMode: authMode,
        ...(upstreamSecret === undefined ? {} : { upstreamSecret }),
        removeUpstreamSecret: secretAction === "remove",
        enabled: formData.get("enabled") === "on",
        version: route?.version ?? 0,
      });
    } catch (error) {
      if (!(error instanceof Error)) throw error;
    }
  };
  return (
    <Panel title={route === undefined ? "Create route" : "Edit route"}>
      <form action={submit} className="form-grid">
        <label>
          Slug
          <input
            required
            name="mcpName"
            defaultValue={values.mcpName}
            pattern="[a-z](?:[a-z0-9]|-){0,62}"
          />
        </label>
        <label>
          Display name
          <input
            required
            name="displayName"
            defaultValue={values.displayName}
          />
        </label>
        <label className="field-wide">
          Description
          <textarea name="description" defaultValue={values.description} />
        </label>
        <label>
          Upstream authentication
          <select
            value={authMode}
            onChange={(event) =>
              setAuthMode(event.target.value as RouteWrite["upstreamAuthMode"])
            }
          >
            <option value="none">None</option>
            <option value="static_bearer">Static bearer</option>
            <option value="static_headers">Static headers</option>
          </select>
        </label>
        <label className="field-wide">
          Upstream URL
          <input
            required
            name="upstreamUrl"
            type="url"
            defaultValue={values.upstreamUrl}
          />
        </label>
        <label>
          Timeout (ms)
          <input
            required
            name="requestTimeoutMs"
            type="number"
            min="100"
            max="300000"
            defaultValue={values.requestTimeoutMs}
          />
        </label>
        <label className="check">
          <input
            name="enabled"
            type="checkbox"
            defaultChecked={route?.enabled ?? true}
          />{" "}
          Enabled
        </label>
        <fieldset className="field-wide">
          <legend>
            {route?.secretConfigured
              ? "Secret configured"
              : "Secret not configured"}
          </legend>
          <label>
            <input
              type="radio"
              checked={secretAction === "keep"}
              onChange={() => setSecretAction("keep")}
            />{" "}
            Keep current secret
          </label>
          <label>
            <input
              type="radio"
              checked={secretAction === "replace"}
              onChange={() => setSecretAction("replace")}
            />{" "}
            Replace secret
          </label>
          <label>
            <input
              type="radio"
              checked={secretAction === "remove"}
              onChange={() => setSecretAction("remove")}
            />{" "}
            Remove secret
          </label>
          {secretAction !== "replace" ? null : (
            <label>
              Replacement secret
              <input
                name="secret"
                type="password"
                autoComplete="new-password"
                placeholder={
                  authMode === "static_headers"
                    ? '{"X-API-Key":"value"}'
                    : "Write-only bearer token"
                }
              />
              <span className="hint">
                This value is sent once and is never read back into the form.
              </span>
            </label>
          )}
        </fieldset>
        {errors.map((error) => (
          <p className="error" key={error} role="alert">
            {error}
          </p>
        ))}
        <div className="actions">
          <Button type="submit" kind="primary">
            Save route
          </Button>
          <Button type="button" onClick={onCancel}>
            Cancel
          </Button>
        </div>
      </form>
    </Panel>
  );
}

export function ConflictNotice({ error }: { readonly error: Error | null }) {
  if (error === null) return null;
  if (error instanceof ApiError && error.status === 409) {
    return (
      <p className="error" role="alert">
        This resource changed after you opened it. Reload the latest version and
        apply your changes again.
      </p>
    );
  }
  return <ErrorMessage error={error} />;
}
