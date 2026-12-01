---
title: SAR-MCP-RUST-API-001-DEV QA
status: draft
updated: 2026-12-01
owner: dev
summary: "rmcp 스파이크 결과, /mcp 블랙박스 호환 시험 기준선, Go 내부 API(/internal/mcp) 시험"
---

# SAR-MCP-RUST-API-001-DEV QA

테스트 레벨 lite. 격리 Postgres(`kl-mcprustapi-pg`)·Redis(`kl-mcprustapi-redis`)로 integration 시험을 돌렸다.

## 0. rmcp 스파이크

[spike.md](spike.md). 결론: 모든 항목을 낼 수 있다. 단 rmcp 기본 응답은 Go와 많이 달라(406 Accept 요구, 413, text/plain 400, 오류 message 문구, legacy `-32601`, 헤더 `2024-11-05` 수용, modern ping 404, 키 순서·끝 `\n`) axum 앞단이 응답 모양을 거의 다 만든다. rmcp가 덜어 주는 몫은 디스패치·`on_custom_request`·`Parts` 주입 정도다. 과제 2 설계 때 "rmcp model 타입만 쓰고 transport는 직접"도 비교할 것.

## 1. 블랙박스 호환 시험(`mcp_blackbox_integration_test.go`)

실제 HTTP로 상태·JSON 키·코드·`message`·`data.reason`·`WWW-Authenticate` 원문을 비교한다. `KNOWSLINK_MCP_URL`을 주면 그 `/mcp`가 대상이고, 시험이 relay 내부 리스너를 `KNOWSLINK_MCP_INTERNAL_ADDR`·`KNOWSLINK_MCP_INTERNAL_SECRET`로 띄운다. 토큰 발급·회수는 공유 DB와 Go 공개 리스너로 한다.

- `TestMCPBlackboxLegacy`: initialize 3버전·`2024-11-05`→`2025-11-25`, 알림 202, ping, tools/list, legacy 미지원 메서드 200 `-32602 unsupported_method`, 도구 호출·모르는 도구, 알 수 없는 필드(arguments·params·envelope), jsonrpc≠2.0·파싱 실패 400 `invalid_request`, 8 KiB 초과 긴 본문 통과, 32768 초과 422 `invalid_json`, 콜백 검증 실패 `-32015`, events/list.
- `TestMCPBlackboxModern`: discover·ping·tools/list·tools/call 결과 필드, Base64 `Mcp-Name`, 404 `-32601` 3건, `-32020` 6건(인증보다 먼저), `-32022`의 `data` 원문 3건, clientCapabilities 없음 `-32602`, Events Beta list·poll·poll 엄격 디코딩, Beta `-32027`, unsubscribe.
- `TestMCPBlackboxAuthAndBoundary`: 토큰 없음·틀림·형식만 맞음 401 + 정확한 `WWW-Authenticate`, GET·DELETE 405, 토큰 회수 직후 401, 공개 리스너 `/internal/mcp/*` 404.

기존 `/mcp` 시험(`TestRemoteOAuthHTTP`의 `remoteEraChecks`, `TestRemoteModernHeaderChecks`)의 MCP 수준 단언을 옮겼다. 옮기지 않은 것: DB 장애 503(`TestRemoteUnavailableIsNotAuthRefusal`, 살아 있는 대상에 만들 수 없음), 구독 비밀 재봉인(DB 내부 상태 검사).

## 2. Go 내부 API(`remote_internal.go`)

설계는 D05 `원격 MCP 내부 API` 절. `TestInternalMCPAPI`: 비밀 없음·틀림·더 긴 값 403, 빈 비밀 핸들러는 전부 403, auth `{result}`, 틀린 토큰 401 + 같은 challenge, 도구 `{result}`, 경로·`params.name` 불일치·알 수 없는 필드·뒤 꼬리·빈 본문 `invalid_schema`, 모르는 도구, events list(Beta/legacy)·poll·subscribe `-32027`·unsubscribe, 모르는 op, 회수 직후 401, `CF-Connecting-IP`는 내부 요청에서만 신뢰. `TestInternalServer`(cmd/relay): 비밀 없으면 리스너 없음, 32자 미만 거절(값을 오류에 담지 않음), 포트 없는 주소 거절, 기본 `:8081`.

## 검증

```text
go test -tags integration ./internal/relay -run 'TestMCPBlackbox|TestInternalMCPAPI' -v
--- PASS: TestMCPBlackboxLegacy (0.91s)
--- PASS: TestMCPBlackboxModern (0.67s)
--- PASS: TestMCPBlackboxAuthAndBoundary (0.24s)
--- PASS: TestInternalMCPAPI (0.39s)
```

- 인접 흐름: `-run 'TestRemote|Reattach|Rotate|TestMCPBlackbox|TestInternalMCPAPI|Admission|Remote|Key'` integration 35개 PASS(원격 동의·토큰 갱신, 이어 쓰기, 키 교체 포함). `go test ./internal/relay/ ./cmd/relay/` 통과.
- 전체 integration(`./internal/relay ./cmd/relay`): `TestConnectionResumeAndCodeTail`(connect guide 문구)·`TestSharedMessageCapacityHTTP`(seed capacity) 2건 실패. 기준 커밋 a3778848에서도 같은 2건이 실패해 이번 변경과 무관하다(로그 `D:/workspace/KnowsLink/.devtools/sar-mcp-rust-api-001/integration-all.log`).
- `fullops lint --from a3778848` 통과. 남은 WARNING: SIZE-002 추가 약 690줄(예상 400~600줄보다 큰 몫은 블랙박스 시험 300줄; 과제 2가 그대로 재사용하므로 나누지 않음), LINT-002 product-test 실행 시간. SIZE-001은 내부 API 시험 파일 분리로 해소.

## 못 한 것

- Rust 서비스 대상 실행(과제 2). DB 장애 503 블랙박스. 부하.
