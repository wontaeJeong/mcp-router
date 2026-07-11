# `/mcp/{slug}` 실제 사용 예시

## 기본 구조

Router 주소:

```text
https://router.example.com
```

Admin 등록:

| Name | Slug | Upstream |
|---|---|---|
| Weather MCP | weather | http://weather-mcp:3000/mcp |
| GitHub MCP | github | http://github-mcp:3000/mcp |
| Database MCP | database | https://database-mcp.internal/mcp |

클라이언트가 사용하는 주소:

```text
https://router.example.com/mcp/weather
https://router.example.com/mcp/github
https://router.example.com/mcp/database
```

## 요청 흐름

```text
POST https://router.example.com/mcp/weather
→ slug=weather 조회
→ ID token 검증
→ JSON-RPC rewrite
→ POST http://weather-mcp:3000/mcp
```

## tools/list 예시

```http
POST /mcp/weather HTTP/1.1
Host: router.example.com
Authorization: Bearer eyJ...
Content-Type: application/json
Accept: application/json, text/event-stream
MCP-Protocol-Version: 2025-11-25

{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/list",
  "params": {}
}
```

## tools/call 예시

```http
POST /mcp/weather HTTP/1.1
Host: router.example.com
Authorization: Bearer eyJ...
Content-Type: application/json
Accept: application/json, text/event-stream

{
  "jsonrpc": "2.0",
  "id": 2,
  "method": "tools/call",
  "params": {
    "name": "get_weather",
    "arguments": {
      "city": "Seoul"
    }
  }
}
```

rewrite 후 upstream body 예:

```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "method": "tools/call",
  "params": {
    "name": "get_weather",
    "arguments": {
      "city": "Seoul",
      "requester_loginid": "dev-user",
      "router_source": "mcp-router"
    }
  }
}
```

## MCP Inspector

URL:

```text
http://localhost:8080/mcp/mock
```

Header:

```text
Authorization: Bearer <id_token>
```

## 세션 요청

Streamable HTTP 세션이 존재하면 같은 URL을 유지한다.

```text
POST   /mcp/weather
GET    /mcp/weather
DELETE /mcp/weather
```

`Mcp-Session-Id`는 Router가 upstream으로 전달한다.

## slug 규칙

권장 정규식:

```regex
^[a-z][a-z0-9-]{1,62}$
```

허용:

```text
weather
github
database-prod
team-a-search
```

금지:

```text
Weather MCP
../../admin
github/mcp
한글서버
```

`tools/list`, `tools/call`은 HTTP path가 아니라 JSON-RPC body의 `method`다.

다음과 같은 endpoint는 만들지 않는다.

```text
/mcp/weather/tools/list
/mcp/weather/call
```
