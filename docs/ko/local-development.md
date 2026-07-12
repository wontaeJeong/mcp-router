# 로컬 개발

## 사전 요구 사항

- Go 1.24 이상
- Node 24 이상
- Compose가 포함된 Docker
- 고정된 pnpm 11.11.0에 대한 `npx` 접근 권한

## 부트스트랩

```bash
cp .env.example .env
```

비어 있는 모든 secret을 채우고 예시 password를 교체하세요. 최종 구현에서 `MCP_ROUTER_SECRET_KEY`는 32 random byte로 decode되어야 합니다. `.env`는 절대 commit하지 마세요.

```bash
make bootstrap
make check
```

## 애플리케이션 셸

```bash
go run ./apps/router/cmd/router
npx --yes pnpm@11.11.0 --filter @mcp-router/admin-web dev
npx --yes pnpm@11.11.0 --filter @mcp-router/mock-mcp dev
```

부트스트랩 endpoint:

- Router health: `http://localhost:8080/healthz`
- Router readiness: `http://localhost:8080/readyz`
- Admin Web dev server: `/admin/` 아래 Vite가 출력한 URL
- Mock MCP health: `http://localhost:3000/healthz`
- Mock MCP Streamable HTTP: `http://localhost:3000/mcp`

Router는 `http://localhost:8080/mcp/{slug}`에서 public MCP endpoint를 받습니다. 등록된 route는 생성된 MCP method path 없이 저장된 업스트림 URL에 매핑됩니다.

## Compose 셸

```bash
make local
make down
```

Compose는 local realm, test identity, seed data, verification script와 함께 PostgreSQL, Keycloak, Router, Admin Web, Mock MCP topology를 제공합니다.

## Local rewrite E2E

bootstrap 후 격리된 local verification을 실행합니다.

```bash
make test-integration
```

이 local-only 명령은 fresh Keycloak, Router, Mock MCP stack을 시작한 뒤 container, network, volume, temporary environment, gateway configuration을 제거합니다. 이 명령은 ID token denial, typed allowlisted-claim rewrite 및 deletion, `replace_body`, Admin preview와 proxy parity, denied 및 missing claim rejection, Admin group denial, Mock MCP request 전에 인바운드 `Authorization` 제거를 검증합니다. evidence에는 status, hash, boolean, stable error label만 기록합니다. token, secret, cookie, session ID, full claim, header value 또는 full request argument를 출력하거나 보관하지 않습니다.

## 마이그레이션

PostgreSQL이 정상 상태일 때 다음을 실행합니다.

```bash
make migrate-up
make migrate-down
```

down migration은 destructive합니다. 폐기 가능한 local database에서만 사용하세요. bootstrap 후 모든 migration 변경은 Session B가 소유합니다.
