# ADR 0003: 선언적 요청 재작성 규칙

- 상태: 채택됨, 개정됨
- 날짜: 2026-07-11

## 배경

관리자는 선택한 JSON-RPC call에 신뢰된 identity metadata를 주입해야 합니다. 실행 가능한 script는 attack surface를 넓히고 preview를 non-deterministic하게 만들며 resource isolation을 복잡하게 합니다.

## 결정

선언적 `set`, `delete`, `replace_body` operation을 지원합니다. `set`과 `delete`는 JSON request body 전체에서 non-root RFC 6901 JSON Pointer path를 사용합니다. `replace_body`는 root path `""`를 사용하며 object literal 또는 object로 해석되는 exact template만 허용합니다. route, 정확한 JSON-RPC method 및 정확한 `params.name`으로 match하며 null matcher는 wildcard입니다. fixed identity/request template과 configured projected custom-claim template, 기본 2 MiB body limit, atomic failure behavior를 사용합니다. request만 재작성하고 response는 절대 재작성하지 않습니다.

## 결정 이력

최초 채택된 text는 mutation을 `/params`로 제한하고 JSON-RPC envelope field를 보호했습니다. 전달된 implementation은 full-body RFC 6901 mutation과 object-only root replacement로 확장되었으며 해당 validation과 E2E coverage가 추가되었습니다. 이 개정은 stale restriction을 유지하지 않고 전달된 contract를 기록합니다.

## 결과

rule은 deterministic하고 static validation 및 audit이 가능하며 live engine으로 안전하게 preview할 수 있습니다. complex policy, external lookup, arbitrary script 및 response transformation은 계속 비목표입니다. 현재 path, template, type, error behavior는 `docs/ko/rewrite-engine.md`를 참조하세요.
