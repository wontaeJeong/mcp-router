import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { z } from "zod";

import {
  type AdminIdentity,
  adminApi,
  type RewritePreviewRequest,
  type RewritePreviewResult,
} from "./api";
import { Button, DataState, ErrorMessage, Panel } from "./ui";

const identitySchema = z.object({
  sub: z.string(),
  loginid: z.string(),
  issuer: z.string(),
  groups: z.array(z.string()),
  audience: z.string().default(""),
  username: z.string().default(""),
  email: z.string().default(""),
  roles: z.array(z.string()).default([]),
  claims: z.record(z.string(), z.unknown()).default({}),
});
const bodySchema = z.record(z.string(), z.unknown());

export function RewritePreview({
  identity,
  routeId,
}: {
  readonly identity: AdminIdentity;
  readonly routeId: string;
}) {
  const [identityText, setIdentityText] = useState(
    JSON.stringify(
      {
        sub: identity.subject,
        loginid: identity.loginId,
        issuer: "https://issuer.example",
        groups: identity.groups,
        roles: [],
        claims: {},
      },
      null,
      2,
    ),
  );
  const [bodyText, setBodyText] = useState(
    JSON.stringify(
      {
        jsonrpc: "2.0",
        id: 1,
        method: "tools/call",
        params: { name: "weather", arguments: {} },
      },
      null,
      2,
    ),
  );
  const [result, setResult] = useState<RewritePreviewResult | null>(null);
  const [validationError, setValidationError] = useState<string | null>(null);
  const preview = useMutation({
    mutationFn: (input: RewritePreviewRequest) =>
      adminApi.preview(routeId, input, identity.csrfToken),
    onSuccess: setResult,
  });
  const run = () => {
    try {
      const input = {
        identity: identitySchema.parse(JSON.parse(identityText)),
        body: bodySchema.parse(JSON.parse(bodyText)),
      };
      setValidationError(null);
      preview.mutate(input);
    } catch (error) {
      setValidationError(
        error instanceof Error ? error.message : "Preview JSON is invalid.",
      );
    }
  };
  return (
    <Panel title="Rewrite preview">
      <div className="preview-layout">
        <div className="preview-inputs">
          <p className="preview-notice">
            Sample identity only. It is not production identity data and no
            token is used.
          </p>
          <label>
            Identity sample
            <textarea
              rows={10}
              value={identityText}
              onChange={(event) => setIdentityText(event.target.value)}
            />
          </label>
          <label>
            Original JSON
            <textarea
              rows={14}
              value={bodyText}
              onChange={(event) => setBodyText(event.target.value)}
            />
          </label>
          <Button kind="primary" onClick={run} disabled={preview.isPending}>
            Run preview
          </Button>
          {validationError === null ? null : (
            <p className="error" role="alert">
              {validationError}
            </p>
          )}
          {preview.error instanceof Error ? (
            <ErrorMessage error={preview.error} />
          ) : null}
        </div>
        {result === null ? (
          <DataState title="Run a preview to inspect transformations" />
        ) : (
          <div className="preview-result">
            <section>
              <h3>After</h3>
              <pre>{JSON.stringify(result.after, null, 2)}</pre>
            </section>
            <section>
              <h3>Before</h3>
              <pre>{JSON.stringify(result.before, null, 2)}</pre>
            </section>
            <section>
              <h3>Matched rules</h3>
              <p>{result.matchedRules.join(", ") || "None"}</p>
            </section>
            <section>
              <h3>Operation trace</h3>
              <ol>
                {result.operations.map((operation) => (
                  <li key={JSON.stringify(operation)}>
                    {operation.op} <code>{operation.path}</code>
                  </li>
                ))}
              </ol>
            </section>
            <section>
              <h3>Warnings</h3>
              <p>{result.warnings.join(", ") || "None"}</p>
            </section>
            <section>
              <h3>Used claims</h3>
              <p>{result.usedClaims.join(", ") || "None"}</p>
            </section>
            <section>
              <h3>Errors</h3>
              <p
                className={result.errors.length > 0 ? "error" : undefined}
                role={result.errors.length > 0 ? "alert" : undefined}
              >
                {result.errors.join(", ") || "None"}
              </p>
            </section>
          </div>
        )}
      </div>
    </Panel>
  );
}
