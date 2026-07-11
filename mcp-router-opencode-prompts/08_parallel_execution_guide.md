# OpenCode 병렬 실행 가이드

## git worktree 예시

bootstrap이 기본 branch에 반영된 후:

```bash
git worktree add ../mcp-router-router-core -b feat/router-core
git worktree add ../mcp-router-admin-api -b feat/admin-api
git worktree add ../mcp-router-admin-web -b feat/admin-web
git worktree add ../mcp-router-local-lab -b feat/local-lab
```

각 디렉터리에서 OpenCode를 실행하고 대응 프롬프트를 붙여 넣는다.

```text
../mcp-router-router-core  → 02_session_a_router_core.md
../mcp-router-admin-api    → 03_session_b_admin_api.md
../mcp-router-admin-web    → 04_session_c_admin_web.md
../mcp-router-local-lab    → 05_session_d_local_lab.md
```

## 병합 순서

```bash
git checkout main
git merge feat/router-core
git merge feat/admin-api
git merge feat/admin-web
git merge feat/local-lab

git checkout -b integration/mcp-router
```

그 다음 `06_integration.md`를 실행한다.

## 충돌 최소화 원칙

- Session A는 Router core만 수정
- Session B는 Admin/API/DB만 수정
- Session C는 Admin Web만 수정
- Session D는 local lab만 수정
- `apps/router/cmd/router` 전체 wiring은 Integration 세션만 수정
- 공용 계약 변경이 필요하면 integration note에 기록
- 기능 branch에서 README 전체를 다시 쓰지 않음
