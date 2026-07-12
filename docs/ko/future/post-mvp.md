# Post-MVP

| 기능 | 현재 결정 | 미룬 이유 | 재도입 조건 | 방향 |
|---|---|---|---|---|
| MCP OAuth Authorization Server와 dynamic registration | 구현하지 않음 | MVP는 external OIDC ID Token만 소비함 | MCP client가 Router-hosted authorization을 요구함 | 별도 authorization-server boundary와 ADR |
| Access Token mode | 구현하지 않음 | Token semantics와 resource authorization이 ID Token mode와 다름 | resource-server contract 승인 | 별도 validator 추가, Router token issuance 금지 |
| Response rewrite와 policy expression | 구현하지 않음 | transparent streaming을 깨고 executable policy surface를 추가함 | 구체적이고 안전한 product requirement | bounded declarative contract 설계 |
| Redis, distributed cache, HA, Kubernetes | 구현하지 않음 | PostgreSQL 기반 단일 local MVP에 규모 요구가 없음 | multi-instance operation 필요 | ownership, consistency, operational SLO를 먼저 정의 |
| OpenTelemetry exporter와 metrics backend | DEFER | `/healthz`, `/readyz`로 현재 운영 요구를 충족함 | 운영 metrics backend와 alerting owner 존재 | redacted bounded metric만 추가 |
| Production-grade DNS rebinding defense | baseline 이후 DEFER | 현재 shared policy는 URL, redirect, dial address를 검증함 | internet-facing untrusted route admin 활성화 | reviewed resolver design으로 validated address pinning |
| External secret manager와 RBAC hierarchy | 구현하지 않음 | AES-256-GCM write-only secret과 하나의 Admin group으로 MVP 충족 | 여러 operator, role, managed secret 필요 | provider-backed secret과 명시적 role 통합 |
