# Post-MVP

| Capability | Current decision | Why deferred | Reintroduction condition | Direction |
|---|---|---|---|---|
| MCP OAuth Authorization Server and dynamic registration | Not implemented | The MVP consumes external OIDC ID Tokens only. | MCP clients require Router-hosted authorization. | Separate authorization-server boundary and ADR. |
| Access Token mode | Not implemented | Token semantics and resource authorization differ from ID Token mode. | A resource-server contract is approved. | Add a distinct validator, never Router token issuance. |
| Response rewrite and policy expressions | Not implemented | It would break transparent streaming and add executable policy surface. | A concrete, safe product requirement exists. | Design a bounded declarative contract. |
| Redis, distributed cache, HA, and Kubernetes | Not implemented | Single PostgreSQL-backed local MVP has no demonstrated scale need. | Multi-instance operation is required. | Define ownership, consistency, and operational SLOs first. |
| OpenTelemetry exporter and metrics backend | Deferred | `/healthz` and `/readyz` meet current operational needs. | An operated metrics backend and alerting owner exist. | Add bounded, redacted metrics only. |
| Production-grade DNS rebinding defense | Deferred beyond baseline | Current shared policy validates URLs, redirects, and dial addresses. | Internet-facing untrusted route administration is enabled. | Pin validated addresses with a reviewed resolver design. |
| External secret manager and RBAC hierarchy | Not implemented | AES-256-GCM write-only secrets and one Admin group meet MVP. | Multiple operators, roles, or managed secrets are required. | Integrate provider-backed secrets and explicit roles. |
