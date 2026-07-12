# 병렬 개발

## 부트스트랩 불변식

모든 feature branch는 이 문서를 포함하는 bootstrap commit에서 시작합니다. 편집하기 전에 `AGENTS.md`, architecture/security contract, 관련 ADR 및 `contracts/openapi/admin.yaml`을 읽으세요.

## 소유권

| Session | Branch | 독점 경로 |
|---|---|---|
| A Router Core | `feat/router-core` | `apps/router/internal/authn`, `identity`, `routing`, `proxy`, `rewrite`, `security` |
| B Admin API | `feat/admin-api` | `apps/router/internal/admin`, `session`, `store`, `audit`, `apps/router/migrations`, `contracts/openapi` |
| C Admin Web | `feat/admin-web` | `apps/admin-web` |
| D Local Lab | `feat/local-lab` | `apps/mock-mcp`, `infra/local`, `scripts`, `compose.yaml`, local Make target |
| Integration | `integration/mcp-router` | `apps/router/cmd/router`, cross-module wiring/test, 최종 README |

Feature session은 다른 session의 path를 편집하거나 composition-root wiring을 수행하지 않습니다. shared contract를 변경해야 하면 요청 signature, 이유, migration impact 및 영향을 받는 test를 `docs/integration-notes/<session>.md`에 작성합니다. Integration은 branch merge 후 이 note를 해결합니다.

## Worktree

```bash
git worktree add ../mcp-router-router-core -b feat/router-core
git worktree add ../mcp-router-admin-api -b feat/admin-api
git worktree add ../mcp-router-admin-web -b feat/admin-web
git worktree add ../mcp-router-local-lab -b feat/local-lab
```

각 worktree에서 `mcp-router-opencode-prompts/02_session_a_router_core.md`부터 `05_session_d_local_lab.md`까지 해당 prompt를 실행합니다.

## 병합 순서

Router Core, Admin API, Admin Web, Local Lab 순으로 `main`에 병합합니다. `integration/mcp-router`를 만들고 `mcp-router-opencode-prompts/06_integration.md`를 실행합니다. Integration만 cross-module adapter를 해결하고 `cmd/router`를 편집합니다.

## Contract 변경 규칙

- Public Go type, OpenAPI DTO, migration, rewrite semantics 및 security behavior는 같은 commit에서 대응하는 doc을 갱신해야 합니다.
- field name과 semantic unit을 보존하고 출하되지 않은 draft에 compatibility alias를 추가하지 않습니다.
- Session C가 typed client를 도입할 때는 OpenAPI에서 client를 생성하고 DTO를 직접 중복 작성하지 않습니다.
- 모든 branch는 handoff 전에 소유한 test와 `make check`를 실행합니다.
