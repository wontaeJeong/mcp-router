# Deployment

## Delivery contract

The Kustomize deployment package under `deploy/kustomize` contains one base and `dev`, `staging`, `production`, and disposable `e2e` overlays. Every rendered container image is pinned as `image@sha256:<digest>`. `make verify-deploy` renders all overlays, enforces policy, validates schemas, runs negative cases, and performs server-side dry-run validation in kind.

The production-like overlays use external PostgreSQL and External Secrets only. They require an External Secrets Operator compatible with `external-secrets.io/v1`, the referenced `ClusterSecretStore`, populated environment remote keys, ingress/TLS, and registry access. They never deploy PostgreSQL, Keycloak, or Mock MCP. The shared Ingress has no controller class or controller-specific annotations; each environment must add its own controller settings.

`MCP_ROUTER_TRUSTED_PROXY_CIDRS` limits which immediate peers may supply the forwarded HTTPS scheme used by the Admin OIDC callback. The base and disposable e2e overlay trust no proxy CIDRs. Each deployable environment contains the release-blocking `REPLACE_WITH_INGRESS_PROXY_CIDRS` sentinel; replace it with only the exact immediate ingress proxy CIDRs when adding that environment's controller settings. It does not authorize MCP upstream destinations.

The Router uses one replica with a `Recreate` strategy because Admin OIDC login state is process-local. This prevents callbacks from reaching a different Router process during steady state or rollout. Do not scale the Router above one replica or enable overlapping rollout pods until login state is shared. Admin Web remains independently scalable.

The e2e overlay is the sole in-cluster dependency exception. It creates a mode-0600 temporary secret input, PostgreSQL, Keycloak, and Mock MCP for disposable acceptance. Its Keycloak runtime remains non-root with a read-only root filesystem; writable first-start and database paths use `emptyDir` volumes.

All overlays default-deny ingress and allow only declared workload ports. Ingress to the Router is not coupled to an ingress-controller namespace. NetworkPolicy does not isolate egress: upstream SSRF enforcement remains in the Router's shared application-layer policy, so arbitrary external MCP and OIDC destinations remain reachable.

The disposable overlay uses namespace `mcp-router-e2e` and issuer `http://keycloak.mcp-router-e2e.svc.cluster.local:8080/realms/mcp-router-local`. Its realm import is generated from `infra/local/keycloak/mcp-router-local-realm.json`; only disposable Admin callback and secret/password placeholders are substituted.

## Images and migration

Router and Admin Web are release images. Mock MCP is test-only and is built into the disposable local registry by `scripts/verify-argocd.sh`. Environment overlays own the selected immutable digests. The Router migration uses the same Router digest and runs as an Argo CD PreSync hook before workload reconciliation.

Source manifests contain non-release digest and ingress proxy CIDR placeholders. `scripts/verify-release-workflow.sh --template` validates those source templates; `--release` rejects unresolved production repository, revision, digest, or ingress proxy CIDR placeholders.
