# 배포

## Delivery contract

`deploy/kustomize` 아래의 Kustomize deployment package는 하나의 base와 `dev`, `staging`, `production`, disposable `e2e` overlay를 포함합니다. 렌더링된 모든 container image는 `image@sha256:<digest>`로 고정됩니다. `make verify-deploy`는 모든 overlay를 렌더링하고 policy, schema, negative case, kind server-side dry-run을 검증합니다.

Production-like overlay는 external PostgreSQL과 External Secrets만 사용합니다. `external-secrets.io/v1` 호환 External Secrets Operator, 참조된 `ClusterSecretStore`, environment remote key, ingress/TLS, registry access가 필요합니다. PostgreSQL, Keycloak, Mock MCP를 배포하지 않습니다. Shared Ingress에는 controller class 또는 controller-specific annotation이 없습니다. 각 environment가 자체 controller 설정을 추가해야 합니다.

`MCP_ROUTER_TRUSTED_PROXY_CIDRS`는 Admin OIDC callback에 사용되는 forwarded HTTPS scheme을 제공할 수 있는 immediate peer를 제한합니다. Base와 disposable e2e overlay는 어떤 proxy CIDR도 신뢰하지 않습니다. 배포 가능한 각 environment에는 release-blocking `REPLACE_WITH_INGRESS_PROXY_CIDRS` sentinel이 있습니다. 해당 environment의 controller 설정을 추가할 때 exact immediate ingress proxy CIDR만으로 교체해야 합니다. 이 설정은 MCP upstream destination을 허용하지 않습니다.

Admin OIDC login state가 process-local이므로 Router는 하나의 replica와 `Recreate` strategy를 사용합니다. 따라서 steady state 또는 rollout 중 callback이 다른 Router process에 도달하지 않습니다. Login state가 shared되기 전에는 Router를 두 개 이상의 replica로 scale하거나 rollout pod가 겹치도록 설정하지 마세요. Admin Web은 독립적으로 scale할 수 있습니다.

E2e overlay만 in-cluster dependency를 허용하는 예외입니다. Disposable acceptance를 위해 mode-0600 temporary secret input, PostgreSQL, Keycloak, Mock MCP를 생성합니다. Keycloak runtime은 non-root와 read-only root filesystem을 유지하고, writable first-start 및 database path에는 `emptyDir` volume을 사용합니다.

모든 overlay는 ingress를 default-deny하고 선언된 workload port만 허용합니다. Router ingress는 ingress-controller namespace에 결합되지 않습니다. NetworkPolicy는 egress를 격리하지 않습니다. Upstream SSRF enforcement는 Router의 shared application-layer policy에 유지되므로 임의의 external MCP 및 OIDC destination에 접근할 수 있습니다.

Disposable overlay는 namespace `mcp-router-e2e`와 issuer `http://keycloak.mcp-router-e2e.svc.cluster.local:8080/realms/mcp-router-local`을 사용합니다. Realm import는 `infra/local/keycloak/mcp-router-local-realm.json`에서 생성되며 disposable Admin callback과 secret/password placeholder만 치환됩니다.

## Image와 migration

Router와 Admin Web은 release image입니다. Mock MCP는 test-only이며 `scripts/verify-argocd.sh`가 disposable local registry에 build합니다. Environment overlay가 선택된 immutable digest를 소유합니다. Router migration은 동일한 Router digest를 사용하고 workload reconciliation 전에 Argo CD PreSync hook으로 실행됩니다.

Source manifest에는 release용이 아닌 digest 및 ingress proxy CIDR placeholder가 있습니다. `scripts/verify-release-workflow.sh --template`은 source template을 검증하고, `--release`는 해결되지 않은 production repository, revision, digest, ingress proxy CIDR placeholder를 거부합니다.
