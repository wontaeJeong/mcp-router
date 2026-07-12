# ADR 0003: 선언적 요청 재작성 규칙

- 상태: 채택됨
- 날짜: 2026-07-11

## 배경

관리자는 선택한 JSON-RPC call에 신뢰된 identity metadata를 주입해야 합니다. 실행 가능한 script는 attack surface를 넓히고 preview를 non-deterministic하게 만들며 resource isolation을 복잡하게 합니다.

## 결정

`/params` 아래 allowlist JSON Pointer path에서 선언적 `set` 및 `delete` operation만 지원합니다. route, 정확한 JSON-RPC method 및 정확한 `params.name`으로 match하며 null matcher는 wildcard입니다. 고정 template allowlist와 기본 2 MiB body limit을 사용합니다. `/jsonrpc`, `/id`, `/method`를 보호합니다. request만 재작성하고 response는 절대 재작성하지 않습니다.

## 결과

rule은 deterministic하고 static validation 및 audit이 가능하며 live engine으로 안전하게 preview할 수 있습니다. complex policy, external lookup, arbitrary script 및 response transformation은 계속 비목표입니다.
