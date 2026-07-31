# Admin Web Integration Notes

## Delivered surface

- React 19, strict TypeScript, Vite, React Router, and TanStack Query Admin UI under `/admin`.
- OIDC login state, 401/403 handling, server-session logout, dashboard, route management, connection tests, declarative rewrite rules and preview, and audit log detail.
- OpenAPI-generated types in `apps/admin-web/src/api/generated.ts`; regenerate with `pnpm generate:api` from `apps/admin-web`.
- `src/api/generated.ts` is the generated-code exception to the 250-line handwritten-source limit; it is never edited manually and is reproducibly replaced by the generation command.
- Real API requests include credentials. Every mutation includes `X-CSRF-Token` from `/api/v1/me`.
- Development mock selection requires both `import.meta.env.DEV` and `VITE_USE_MOCK_API=true`; the mock module and fixtures are absent from the production bundle.

## Environment

- `VITE_API_BASE_URL`: optional Admin API origin or base path. The default is the current origin.
- `VITE_USE_MOCK_API`: enables the in-browser adapter only in Vite development mode.

## Resolved shared contract

`RouteWrite.upstreamSecret` encodes these write-only variants explicitly:

```text
upstreamAuthMode=static_bearer  -> upstreamSecret: { bearerToken: string }
upstreamAuthMode=static_headers -> upstreamSecret: { headers: { [name: string]: string } }
```

The generated client models the static-bearer and static-header shapes from OpenAPI. Responses reject `upstreamSecret` and expose only `secretConfigured`. `removeUpstreamSecret=true` remains the independent removal operation; no migration is required.

## Integration limitations

- The OpenAPI contract has no connection-test history endpoint. Dashboard shows the most recent result from the current browser session and labels an empty state otherwise. If persisted history is required, add a redacted list endpoint and matching audit tests.
- Route totals are computed by exhausting enabled and disabled cursor pages because the list response has no aggregate counts. A future summary endpoint could reduce dashboard requests without changing the UI.

## Verification

- `npm run typecheck`
- `npm run lint`
- `npm run test`
- `npm run build`
- Browser QA covers dashboard, routes, route detail/rewrite, and audit at 375, 768, and 1280 CSS pixels, including connection test, edit/cancel, preview, drawer focus, and Escape dismissal.
