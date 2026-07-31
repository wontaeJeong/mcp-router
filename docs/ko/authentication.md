# 인증

## MCP client 인증

현재 모드는 **OIDC ID Token Bearer Mode** 또는 **Pre-Authenticated MCP Mode**입니다. client는 Router 외부에서 `id_token`을 받아 다음과 같이 전송합니다.

```http
Authorization: Bearer <id_token>
```

`TokenValidator`는 요청 파이프라인을 token format과 분리합니다. 초기 `OIDCIDTokenValidator`는 다음을 검증합니다.

- configured issuer와의 정확한 issuer 일치;
- unknown key rotation 시 refresh하는 OIDC Discovery metadata 및 cached JWKS;
- signature 및 명시적 algorithm allowlist;
- `exp`, `nbf`, `iat`, configured clock skew 및 최대 token age;
- multi-audience semantics가 요구할 때 하나 이상의 configured audience 및 `azp`;
- 필수 `sub` 및 configurable login ID와 groups claim.

검증 실패는 `WWW-Authenticate: Bearer realm="mcp-router"`와 함께 401을 반환합니다. 응답은 protected resource metadata를 알리지 않습니다.

인바운드 `Authorization` header는 proxy 전에 삭제됩니다. Router는 subject, login ID, groups, issuer 및 request ID header도 삭제한 뒤 신뢰된 state에서 다시 생성합니다.

## 재작성을 위한 OIDC claim projection

rewrite rule은 검증된 identity alias와 검증된 ID token claim의 projection만 읽을 수 있습니다. projection은 token signature, issuer, audience, time, algorithm, subject 및 login ID 검증 뒤에 일어납니다. Router는 재작성에 raw token claim set을 보관하거나 노출하지 않습니다.

custom claim projection은 다음 comma-separated environment value로 설정합니다.

- `OIDC_REWRITE_ALLOWED_CLAIMS`는 명시적 allowlist입니다. 기본값은 custom claim 없음입니다.
- `OIDC_REWRITE_DENIED_CLAIMS`는 projection하면 안 되는 path를 추가합니다. deny path는 ancestor 또는 descendant 충돌을 포함해 allowed path보다 우선합니다.
- `OIDC_REWRITE_ALLOW_ALL_CLAIMS=true`는 `MCP_ROUTER_LOCAL_PROFILE=true`일 때만 deny되지 않은 모든 claim을 허용합니다. startup은 non-local profile에서 이를 거부합니다.

claim path는 dot syntax를 사용합니다. 각 segment는 문자 또는 `_`로 시작해야 하며 이후 문자에는 digit 또는 `-`도 사용할 수 있습니다. 예를 들어 `profile.department`는 유효합니다. empty segment와 JSON Pointer syntax는 유효한 claim path가 아닙니다. missing 및 `null` value는 사용할 수 없습니다. projection된 object와 array는 template expansion 전에 복사됩니다.

template은 `${...}`를 사용합니다. 정확히 하나의 template으로만 구성된 value는 source JSON type을 보존합니다. 더 긴 string 안에 포함된 template은 text로 변환됩니다. string, number, boolean은 text form을 사용하고 array와 object는 JSON text를 사용합니다. fixed key는 `${identity.sub}`, `${identity.issuer}`, `${identity.audience}`, `${identity.loginid}`, `${identity.username}`, `${identity.email}`, `${identity.groups}`, `${identity.roles}`, `${request.id}`, `${request.route}`, `${request.request_id}`입니다. custom claim은 `${claims.<dot.path>}`를 사용하며 configured projection에서 해석되어야 합니다.

unknown key, malformed template syntax, 사용할 수 없는 claim, missing 또는 `null` claim interpolation은 invalid template입니다. public proxy는 HTTP 400과 sanitized body `invalid request body`를 반환하며 요청을 업스트림으로 보내지 않습니다.

## Admin 인증

Admin login은 외부 Provider의 PKCE S256 Authorization Code Flow를 사용합니다. 다음이 필요합니다.

- cryptographically random state, nonce 및 PKCE verifier;
- 정확히 일치하는 configured callback URL;
- session 생성 전 state 및 nonce 검증;
- 일반적인 issuer, signature, audience 및 expiry 검증;
- configured Admin group 또는 role membership;
- 인증 성공 및 privilege 변경 후 session rotation.

production은 `Secure`, `HttpOnly`, `SameSite=Lax`, `Path=/`, no `Domain` 속성의 host-only cookie `__Host-mcp-router-admin`를 사용합니다. local HTTP는 `Secure=false`인 별도의 명시적 cookie name을 사용해야 하며 production startup은 해당 설정을 거부합니다.

Admin session은 서버 측에 있습니다. browser에는 opaque session ID만 저장하고 PostgreSQL에는 hash만 저장하며, mutation에는 synchronizer CSRF token 및 Origin/Referer 검사가 필요합니다. logout은 서버 측 session을 무효화하고 cookie를 만료시킵니다.

## 분리 규칙

- Admin session cookie는 `/{mcp_name}/mcp`를 인증하지 않습니다.
- MCP bearer token은 Admin session이 되지 않습니다.
- token, cookie, session ID, Authorization header, full claim 및 OIDC client secret은 log나 audit data에 절대 들어가지 않습니다.
- claim projection configuration과 rewrite-context schema는 metadata이며 claim-value API가 아닙니다. schema endpoint는 claim, token 또는 full policy value를 반환하지 않습니다.
- production에는 local username/password 경로가 없습니다. local development에서는 Keycloak test identity를 사용합니다.

## 향후 access token

향후 `OAuthAccessTokenValidator`가 같은 `TokenValidator` interface를 구현할 수 있습니다. 이 migration은 Router에 OAuth endpoint를 추가하는 것을 허용하지 않습니다. 향후 ADR이 product boundary를 명시적으로 변경하지 않는 한 discovery와 token issuance는 외부 관심사로 남습니다.
