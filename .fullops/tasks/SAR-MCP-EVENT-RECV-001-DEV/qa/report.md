---
title: SAR-MCP-EVENT-RECV-001-DEV QA 보고 (lite)
status: draft
updated: 2026-12-03
owner: dev
summary: MCP Events push 원격·로컬 stdio 구현 검증(lite)
---

# SAR-MCP-EVENT-RECV-001-DEV QA 보고 (lite)

## 변경
- 원격: Go `POST /internal/mcp/events/stream`(`remote_stream.go`). textEvents처럼 입장한 뒤 10초 기한 밖에서 SSE를 보낸다. Rust `/mcp`는 Events를 선언한 modern `events/stream`만 넘기고, 본문은 그대로 흘려보낸다(`shell.rs` `stream`).
- 프레임 순서: active, event(arrival만), heartbeat(5~30초), 수명(10분 또는 token 만료) 뒤 최종 result. 설치가 철회되면 terminated(-32024). 상한은 `Streams`(전체 16, agent당 2).
- 로컬 stdio: `mcp.ts`에 `events/list`·`events/stream`(SDK 2.4.0 `setRequestHandler`, `ctx.mcpReq.notify`, `signal`로 취소). 상한은 프로세스당 4.
- 리뷰 low 1: `shownLabel`이 U+2028·U+2029를 지운다.
- 리뷰 low 2: doorbell 이름 조회를 묶음당 `contacts()` 한 번으로 줄였다. 이름 없는 보낸 쪽은 From 줄에서 빠진다. MCP `announce`는 메시지 하나 단위라 그대로 둔다.
- 미선언·legacy 응답은 바뀌지 않는다. Go `/mcp`는 push를 광고하지 않는다.

## 시험 (통과)
- `go test ./internal/relay/` 통과. 통합(임시 Postgres·Redis 컨테이너, 끝난 뒤 삭제): `go test -tags=integration ./internal/relay -run 'TestInternalEventStream|TestInternalMCPAPI|TestMCPBlackbox|TestTextEvents|Remote'` → `ok 25.374s`.
  - `TestInternalEventStream`(5.24s)이 확인한 것:
    - 잘못된 token은 401 challenge, 미선언은 `unsupported_method`, 이름·인자 오류는 `invalid_schema`.
    - active(heartbeatMs 1000 요청은 5000으로 맞춤, subscriptionId 포함), 세 번째 스트림은 `capacity`.
    - 도착 event에는 본문·발신자·ID가 없다. heartbeat cursor가 event cursor와 같다.
    - 철회 뒤 terminated, 최종 result, 닫힘, 입장표 해제.
- Rust 셸 실행 상태의 blackbox(`KNOWSLINK_MCP_URL`) `TestMCPBlackbox*` 통과. 셸 경유 스트림의 첫 프레임이 active·subscriptionId 9다. Go 단독에서는 `events/stream`이 404 -32601이고 delivery에 push가 없다.
- `cargo test` 17건 통과. 새 시험: 스트림 통과, 거절 envelope, 미선언은 auth 경로.
- `adapters npm run check && npm test` 통과. 추가 시험(`inbox.test.ts` 8절):
  - legacy·미선언은 -32601.
  - modern 연결의 자동 수신 알림(SDK2 리뷰 medium).
  - 선언 왕복(active, event, heartbeat)과 취소 뒤 재개방, 5번째는 -32025.

## fast-agent 확인 (실행하지 않음)
- 이유: 원격은 로컬 compose relay의 Google OAuth 로그인(브라우저)과 fast-agent 모델 자격 증명이 필요하다. 자동 세션에서는 둘 다 준비할 수 없다.
- 수동 절차:
  1. `uvx fast-agent-mcp`의 MCP 설정에 원격 `https://<relay>/mcp`(OAuth)와 로컬 stdio(`node adapters/dist/mcp.js`)를 등록한다.
  2. `knowslink.text.arrived`를 push로 구독한다.
  3. 다른 agent로 text 1건을 보낸다.
  4. `notifications/events/event`에 `data:{arrival:true}`가 오는지 로그로 확인한다.
  5. 그 뒤 `knowslink_receive`로 본문을 받는다.

## Claude Code·Grok 확인 계획
- Claude Code: 최신판을 `claude --debug`로 원격 `/mcp`에 연결한다. relay·셸 로그에서 discover와 요청 `_meta["io.modelcontextprotocol/clientCapabilities"].extensions`에 events 선언이 있는지 기록하고, `events/*` 호출 수를 센다(현재 문서 근거로는 미지원).
- Grok Bot: 연결 뒤 relay 로그에서 `events/*` 호출 수와 `_meta` 선언 여부를 센다. 0건이면 xAI 'Not yet supported'와 일치하는 것으로 기록하고 routine webhook을 유지한다.

## 운영 배포 범위
- 다시 배포할 것: relay 이미지(내부 엔드포인트), mcp 이미지(셸), 로컬 adapter 재설치(`adapters/dist`).
- DB 스키마·인가 변경과 새 의존성은 없다. 병합 전 보안 리뷰 1회가 필요하다.
