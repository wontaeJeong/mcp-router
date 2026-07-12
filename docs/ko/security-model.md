# 보안 모델

## 신뢰 경계

인바운드 MCP 요청, Admin browser 요청, OIDC metadata/JWKS, PostgreSQL content, configured upstream URL, DNS answer, redirect 및 Remote MCP response는 서로 다른 신뢰 경계입니다. 한 경계에서의 검증은 다른 경계의 data를 인가하지 않습니다.

## Header 및 credential 격리

업스트림 forwarding 전에 인바운드 `Authorization` 및 `X-MCP-Router-Subject`, `X-MCP-Router-LoginID`, `X-MCP-Router-Groups`, `X-MCP-Router-Issuer`, `X-MCP-Router-Request-ID`라는 모든 identity header를 제거합니다. 신뢰된 대체 header는 token validation 후에만 생성합니다. groups는 문서화된 size limit을 갖는 injection-safe serialization을 사용해야 합니다.

Route authentication mode는 `none`, `static_bearer`, `static_headers`입니다. static secret은 Admin API에서 write-only이고 UI로 반환하지 않으며 `MCP_ROUTER_SECRET_KEY`를 사용해 AES-256-GCM으로 암호화합니다. ciphertext는 versioning과 random nonce를 사용해야 합니다. startup은 production에서 invalid key length와 알려진 development key를 거부합니다.

## SSRF 정책

Admin connection test를 포함한 모든 upstream HTTP path는 하나의 공유 policy와 transport를 사용합니다.

1. `http`와 `https`만 허용하고 URL userinfo와 fragment를 거부합니다.
2. dial 전에 configured domain 및 CIDR allowlist를 적용합니다.
3. 모든 address를 resolve하고 unspecified, loopback, link-local, multicast, cloud metadata 및 production-private range를 거부합니다.
4. DNS rebinding을 막기 위해 custom `DialContext` 내부에서 선택된 IP를 다시 검사합니다.
5. 기본적으로 redirect를 끄거나 횟수를 제한하고 모든 target에 완전한 policy를 다시 적용합니다.
6. connect, TLS, response-header, idle 및 route request timeout과 pool size를 제한합니다.

local profile은 `ALLOW_PRIVATE_UPSTREAMS=true`로 Docker private range를 허용할 수 있지만 cloud metadata는 모든 profile에서 차단됩니다.

## Admin browser 보안

Admin login은 PKCE, state, nonce, 정확한 callback matching 및 Provider signature validation을 사용하는 Authorization Code를 사용합니다. authorization에는 configured group membership이 필요합니다. 서버 측 session은 hashed ID, idle 및 absolute expiry, rotation 및 secure cookie attribute를 사용합니다. state-changing request에는 CSRF와 same-origin 검사가 필요합니다.

## Logging 및 audit

허용된 operational field에는 request ID, route slug, HTTP method, MCP method/name, status, duration, upstream status, matched rule count, stable error code 및 policy-approved subject hash가 포함됩니다. 금지 data에는 token, Authorization, cookie, session ID, upstream credential, encryption key, full claim 및 full JSON-RPC argument가 포함됩니다.

audit before/after document는 allowlist projection입니다. redaction은 display 시점뿐 아니라 persistence 전에 수행합니다.

## 재작성 data 경계

rewrite template은 raw token claim이 아니라 검증된 fixed identity value와 configured OIDC claim projection을 받습니다. custom claim은 deny-overrides-allow이며 `OIDC_REWRITE_ALLOW_ALL_CLAIMS=true`는 `MCP_ROUTER_LOCAL_PROFILE=true`로 제한됩니다. `GET /api/admin/rewrite-context-schema`는 Admin session이 필요하고 metadata만 공개합니다.

preview input은 인증된 MCP principal이 아니라 Administrator가 제공한 sample data입니다. Router는 preview 전에 동일한 custom-claim policy로 sample을 projection합니다. preview output과 audit record는 token, cookie, session, full claim 또는 full JSON-RPC argument 공개를 위한 source로 취급해서는 안 됩니다. live template expansion이 실패하면 forwarding이 중단되며 업스트림은 요청을 받지 않습니다.

## 거부된 endpoint surface

향후 ADR이 product를 변경하지 않는 한 Router는 다음 비목표에 404를 반환합니다.

```text
/.well-known/oauth-protected-resource
/.well-known/oauth-authorization-server
/register
/authorize
/token
```
