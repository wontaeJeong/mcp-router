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

Router는 `ANY /mcp/{slug}`를 마운트하고 resolver/forwarder 경로로 라우팅합니다.
로컬 시드 라우트(예: `mock`)는 유효한 MCP ID 토큰과 설정된 업스트림 라우트가 있을 때 동작합니다.

## Compose 셸

```bash
make local
make down
```

Compose는 PostgreSQL, Keycloak, Router, Admin Web 및 Mock MCP topology를 제공합니다. 저장소에 포함한 realm은 realm만 만듭니다. client, claim, test user, seed data 및 Inspector script는 Session D가 소유합니다.

## 마이그레이션

PostgreSQL이 정상 상태일 때 다음을 실행합니다.

```bash
make migrate-up
make migrate-down
```

down migration은 destructive합니다. 폐기 가능한 local database에서만 사용하세요. bootstrap 후 모든 migration 변경은 Session B가 소유합니다.
