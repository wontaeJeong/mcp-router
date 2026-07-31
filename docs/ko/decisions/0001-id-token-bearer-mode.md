# ADR 0001: OIDC ID Token Bearer Mode

- 상태: 채택됨
- 날짜: 2026-07-11

## 배경

client는 이미 외부 OIDC Provider로 인증하고 ID token을 얻을 수 있습니다. 완전한 MCP OAuth Authorization Server를 구축하면 초기 product goal 밖의 discovery, registration, consent, authorization, token, refresh 및 lifecycle 책임이 추가됩니다.

## 결정

`/{mcp_name}/mcp`에서 `Authorization: Bearer <id_token>`을 수락하고 정확한 issuer OIDC Discovery/JWKS policy로 검증합니다. 검증은 `TokenValidator` 뒤로 격리합니다. 모드 이름은 OIDC ID Token Bearer Mode 또는 Pre-Authenticated MCP Mode입니다.

OAuth protected-resource metadata, authorization-server metadata, registration, authorization 또는 token endpoint를 노출하지 않습니다.

## 결과

client는 out-of-band로 token을 획득하고 Router endpoint를 수동으로 구성합니다. Router는 standards-compliant MCP OAuth negotiation을 암시하지 않도록 명확히 해야 합니다. 향후 access-token validator는 proxy semantics를 바꾸지 않고 같은 interface 뒤의 구현을 교체할 수 있습니다.
