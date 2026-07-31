# MCP Router

[English](README.md)

MCP Router는 MCP client를 인증하고 Streamable HTTP 요청을 route하며 Remote MCP server로 전달하기 전에 선언적 JSON-RPC 요청 재작성을 적용합니다.

## 빠른 시작

```bash
make bootstrap
make dev
make seed
make down
```

`make dev`는 random local-only secret이 있는 uncommitted `.env`를 만들고 Compose service를 build한 뒤 `make down`을 실행할 때까지 유지합니다. local stack의 published port는 모두 `127.0.0.1`에 bind됩니다. Router는 `http://localhost:8080`, Admin Web은 `http://localhost:8081/admin/`, Mock MCP는 `http://localhost:3000`, Keycloak은 `http://keycloak.localhost:8180`입니다.

container, network, volume, generated environment, temporary gateway를 자체 정리하는 격리된 verification은 다음과 같이 실행합니다.

```bash
make test-integration
```

고정된 MCP Inspector 0.22.0으로 `http://127.0.0.1:8080/mock/mcp`를 검증하려면 `make test-inspector`를 실행하세요. 이 disposable acceptance는 initialization, 정확한 tool schema, seed된 identity rewrite, invalid-tool 처리, missing-token 거부를 검증한 뒤 resource를 제거합니다.

## 공개 계약

```text
POST|GET|DELETE /{mcp_name}/mcp
GET              /healthz
GET              /readyz
GET              /admin/login
GET              /admin/oidc/callback
POST             /api/v1/logout
```

예를 들어 seed된 Mock MCP route는 `http://localhost:8080/mock/mcp`입니다. route는 MCP method path를 생성하지 않고 저장된 upstream URL에 매핑됩니다. 이전 public 및 Admin API route shape은 alias가 아니며 404를 반환합니다.

Admin API의 root는 `/api/v1`입니다. OpenAPI 계약은 [`contracts/openapi/admin.yaml`](contracts/openapi/admin.yaml)에 있습니다. 통합 애플리케이션에서는 Router가 same-origin `/admin/`에서 Admin UI를 제공합니다. Compose의 독립 Admin Web service는 local 내부 service입니다.

## 인증 및 재작성

릴리스는 **OIDC ID Token Bearer Mode**, 또는 **Pre-Authenticated MCP Mode**를 사용합니다. client는 외부 OIDC Provider에서 `id_token`을 받은 후 `Authorization: Bearer <id_token>`을 전송합니다. MCP OAuth discovery, authorization, registration, token endpoint는 제공하지 않습니다.

Administrator는 일치하는 JSON-RPC 요청에 `set`, `delete`, `replace_body` operation을 구성할 수 있습니다. template은 검증된 identity value와 명시적으로 projection된 OIDC claim을 사용할 수 있습니다. Router는 proxy 전에 인바운드 authorization과 identity header를 제거하고, Router가 신뢰하는 identity header와 route 소유 upstream credential만 추가합니다.

local 명령은 [`docs/ko/local-development.md`](docs/ko/local-development.md), token 및 claim 규칙은 [`docs/ko/authentication.md`](docs/ko/authentication.md), 요청 처리는 [`docs/ko/architecture.md`](docs/ko/architecture.md), 보안 경계는 [`docs/ko/security-model.md`](docs/ko/security-model.md)를 참조하세요.

## 배포 문서

[`docs/ko/deployment.md`](docs/ko/deployment.md), [`docs/ko/argocd-operations.md`](docs/ko/argocd-operations.md), [`docs/ko/supply-chain.md`](docs/ko/supply-chain.md)는 승인된 delivery contract를 설명합니다. 현재 executable revalidation 기록은 [`docs/review/prd-revalidation-2026-07-15.md`](docs/review/prd-revalidation-2026-07-15.md)에 있습니다.
