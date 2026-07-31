# Argo CD 운영

## Application과 repository access

`deploy/argocd`는 AppProject `mcp-router`와 Application `mcp-router-dev`, `mcp-router-staging`, `mcp-router-production`, local-only `mcp-router-e2e`를 정의합니다. Production source template은 `https://github.com/OWNER/mcp-router.git`를 사용합니다. Release validation은 operator가 production repository, immutable Git SHA, exact ingress proxy CIDR을 제공할 때까지 `OWNER`, `RELEASE_GIT_SHA`, `REPLACE_WITH_INGRESS_PROXY_CIDRS`를 거부합니다.

Private repository credential은 Application과 분리됩니다. `repository-externalsecret.yaml`은 ClusterSecretStore `platform-secret-store`에서 `mcp-router/argocd-repository/{url,username,password}`를 읽고 Argo repository Secret `argocd-repo-mcp-router`를 생성합니다. Application에는 credential이 없습니다.

## Promotion과 rollback

Promotion은 두 immutable commit으로 구성됩니다.

1. P1은 대상 overlay의 Router와 Admin Web digest를 변경합니다.
2. P2는 해당 Application의 `repoURL`과 `targetRevision`을 P1 SHA로 변경합니다.
3. P1과 P2를 push하고 `project.yaml`과 대상 Application을 다시 적용한 뒤 P1 revision이 Synced 및 Healthy 상태가 될 때까지 기다립니다.

`scripts/promote-argocd.sh ENVIRONMENT REPOSITORY_URL ROUTER_DIGEST ADMIN_DIGEST RELEASE_TAG`가 이 순서를 수행합니다. Manifest를 변경하기 전에 두 digest를 정확한 repository, release workflow, tag, GitHub OIDC issuer에 대해 검증합니다. Clean branch가 필요하며 선택된 overlay, Application, AppProject만 stage합니다. 설정된 `PROMOTION_REMOTE`(기본값 `origin`)를 non-force dry run으로 검증하고, AppProject repository allowlist를 갱신하고, P1과 P2를 생성하여 branch를 push하고, P1의 remote 도달 가능성을 증명한 뒤 성공적인 Argo CD reconciliation을 최대 10분간 기다립니다. 의도한 promotion branch에서만 실행하세요.

Migration Job과 전용 ServiceAccount는 PreSync hook입니다. ServiceAccount는 Job을 위해 유지되며 다음 sync 전에 wave `-1`에서 교체됩니다. Job은 wave `0`에서 실행되고 `BeforeHookCreation,HookSucceeded`, `backoffLimit: 2`, `activeDeadlineSeconds: 300`을 사용합니다. Migration 실패 시 workload 변경이 차단됩니다.

## 실행 가능한 acceptance

`make verify-argocd`는 kind v0.30.0, Kubernetes v1.34.0, Argo CD v3.1.8을 설치합니다. Temporary bare Git, local registry mirror, in-cluster Git daemon, random e2e secret, digest-pinned image를 생성합니다. Image pull, PostgreSQL 및 Keycloak readiness, in-cluster ID-token 발급, PreSync migration, workload health, drift self-heal, migration-failure rollout blocking, rollback을 검증합니다. Resource 생성 전에 cleanup을 등록합니다.
