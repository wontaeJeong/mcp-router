# Argo CD Operations

## Applications and repository access

`deploy/argocd` defines AppProject `mcp-router` and Applications `mcp-router-dev`, `mcp-router-staging`, `mcp-router-production`, and local-only `mcp-router-e2e`. Production source templates use `https://github.com/OWNER/mcp-router.git`; release validation rejects `OWNER`, `RELEASE_GIT_SHA`, and `REPLACE_WITH_INGRESS_PROXY_CIDRS` until an operator supplies the production repository, immutable Git SHA, and exact ingress proxy CIDRs.

Private repository credentials are separate from Applications. `repository-externalsecret.yaml` reads `mcp-router/argocd-repository/{url,username,password}` from ClusterSecretStore `platform-secret-store` and creates the Argo repository Secret `argocd-repo-mcp-router`. Applications contain no credentials.

## Promotion and rollback

Promotion is two immutable commits:

1. P1 changes the target overlay's Router and Admin Web digests.
2. P2 changes that Application's `repoURL` and `targetRevision` to the P1 SHA.
3. Push P1 and P2, reapply `project.yaml` and the target Application, and wait for the P1 revision to become Synced and Healthy.

`scripts/promote-argocd.sh ENVIRONMENT REPOSITORY_URL ROUTER_DIGEST ADMIN_DIGEST RELEASE_TAG` performs this sequence. Before changing a manifest, it verifies both digests against the exact repository, release workflow, tag, and GitHub OIDC issuer. It requires a clean branch, stages only the selected overlay, Application, and AppProject, validates the configured `PROMOTION_REMOTE` (default `origin`) with a non-force dry run, updates the AppProject repository allowlist, creates P1 and P2, pushes the branch, proves P1 is remotely reachable, and waits up to ten minutes for successful Argo CD reconciliation. Run it only from the intended promotion branch.

The migration Job and its dedicated ServiceAccount are PreSync hooks. The ServiceAccount is retained for the Job and replaced before the next sync at wave `-1`; the Job runs at wave `0` and uses `BeforeHookCreation,HookSucceeded`, `backoffLimit: 2`, and `activeDeadlineSeconds: 300`. A failed migration prevents workload changes.

## Executable acceptance

`make verify-argocd` installs kind v0.30.0 with Kubernetes v1.34.0 and Argo CD v3.1.8. It creates temporary bare Git, a local registry mirror, an in-cluster Git daemon, random e2e secrets, and digest-pinned images. It verifies image pulls, PostgreSQL and Keycloak readiness, in-cluster ID-token issuance, PreSync migration, workload health, drift self-heal, migration-failure rollout blocking, and rollback. Cleanup is registered before resources are created.
