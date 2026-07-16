# 로컬 개발

## 사전 요구 사항

- Go 1.26.5 이상
- Node 24 이상
- Compose가 포함된 Docker
- 고정된 pnpm 11.11.0에 대한 `npx` 접근 권한

## local stack 시작

```bash
make bootstrap
make dev
make seed
```

`make dev`는 먼저 `make init-local-env`를 실행합니다. 이 명령은 random local-only password와 32-byte Router encryption key가 있는 uncommitted `.env` 및 generated Keycloak import를 만듭니다. Generated `LOCAL_UID`를 통해 non-root Keycloak container는 native Linux에서 file permission을 넓히지 않고 owner-only realm import를 읽을 수 있습니다. 생성된 file은 절대 commit하지 마세요. 명령은 Compose에 연결된 상태로 유지되므로 아래 명령은 다른 terminal에서 실행하세요.

local endpoint:

- Router health: `http://localhost:8080/healthz`
- Router readiness: `http://localhost:8080/readyz`
- Admin Web dev server: `/admin/` 아래 Vite가 출력한 URL
- Mock MCP health: `http://localhost:3000/healthz`
- Mock MCP Streamable HTTP: `http://localhost:3000/mcp`

Router는 `http://localhost:8080/{mcp_name}/mcp`에서 public MCP endpoint를 받습니다. seed된 route는 `http://localhost:8080/mock/mcp`입니다. 등록된 route는 생성된 MCP method path 없이 저장된 upstream URL에 매핑됩니다. 이전 public 및 Admin API route shape은 404를 반환합니다.

## local lifecycle

```bash
make down
make clean
make clean-all
```

Compose는 local realm과 test identity를 포함해 PostgreSQL, Keycloak, Router, Admin Web, Mock MCP를 제공합니다. published port는 `127.0.0.1`에만 bind됩니다. `make down`은 service를 중지하고, `make clean`은 local runtime state도 제거하며, `make clean-all`은 이 project의 모든 local data를 제거합니다.

## Local rewrite E2E

격리된 local verification을 실행합니다.

```bash
make test-integration
```

이 local-only 명령은 격리된 stack을 시작한 뒤 container, network, volume, temporary environment, gateway configuration을 제거합니다. 이 명령은 token denial, typed allowlisted-claim rewrite 및 deletion, `replace_body`, Admin preview와 proxy parity, denied 및 missing claim rejection, Admin group denial, Mock MCP request 전에 인바운드 `Authorization` 제거를 검증합니다. evidence에는 status, hash, boolean, stable error label만 기록합니다. token, secret, cookie, session ID, full claim, header value 또는 full request argument를 출력하거나 보관하지 않습니다.

## Inspector acceptance 상태

helper 명령은 seed된 route를 대상으로 합니다.

```bash
make inspector-cli-list
make inspector-cli-call
```

명령은 local `dev-user` ID token을 얻은 뒤 고정된 MCP Inspector 0.22.0 CLI로 `http://127.0.0.1:8080/mock/mcp`를 호출합니다. 명시적인 IPv4 loopback은 Compose가 publish한 Router address와 일치하며 다른 IPv6 loopback listener를 피합니다. `make test-inspector`는 disposable stack을 시작하고 initialization, 정확한 tool schema, seed된 identity rewrite, invalid-tool 처리, missing-token 거부를 검증한 뒤 모든 resource를 정리합니다.

## 마이그레이션

PostgreSQL이 정상 상태일 때 다음을 실행합니다.

```bash
make migrate-up
make migrate-down
```

down migration은 destructive합니다. 폐기 가능한 local database에서만 사용하세요.
