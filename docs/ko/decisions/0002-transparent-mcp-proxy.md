# ADR 0002: MCP를 위한 투명한 HTTP 프록시

- 상태: 채택됨
- 날짜: 2026-07-11

## 배경

Streamable HTTP와 SSE는 이미 transport, session, cancellation, content negotiation 및 response semantics를 정의합니다. Router에서 MCP transport를 재구현하면 protocol drift와 buffering risk가 생깁니다.

## 결정

`net/http`, `chi`, `httputil.ReverseProxy`를 사용합니다. `/{mcp_name}/mcp`의 모든 method를 저장된 upstream URL로 직접 route합니다. request context, query, method, MCP/session header, status, response header, trailer, chunking 및 SSE flushing을 보존합니다. 인바운드 credential을 제거하고 Router가 신뢰하는 identity 및 configured upstream authentication만 주입합니다.

## 결과

Router에는 streaming, cancellation, GET/POST/DELETE, session header 및 upstream timeout에 대한 집중된 test가 필요합니다. per-tool HTTP path를 만들거나 MCP response를 해석하지 않습니다.
