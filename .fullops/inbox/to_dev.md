---
id: handover-dev
title: "SAR-MCP-EVENT-RECV-001-DEV — MCP Events push(events/stream) 수신: 원격 /mcp·로컬 stdio"
status: draft
updated: 2026-12-03
owner: dev
summary: "MCP Events push(events/stream) 수신: 원격 /mcp·로컬 stdio"
key: SAR-MCP-EVENT-RECV-001-DEV
role: dev
goal: "MCP Events push(events/stream) 수신: 원격 /mcp·로컬 stdio"
base: a55cc2c739176754d0eb3163f1ac69156eb1ed26
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-MCP-EVENT-RECV-001-DEV — MCP Events push(events/stream) 수신: 원격 /mcp·로컬 stdio

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-03
- From / To: lead(coor) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 원격 `/mcp`(Rust `mcp/`)와 로컬 stdio(`adapters/`)에 MCP Events 확장의 push 모드(`events/stream`) 추가. 그에 필요한 Go relay **내부** 도착 스트림 엔드포인트(기존 `/v1/text/events`와 같은 알림 경로) 추가. 시험과 D05.
- 추가 승인이 필요한 행위: 인가 서버·토큰 인증 변경, DB 스키마, 새 의존성(rmcp·SDK 업그레이드 포함), 운영 배포.
- 근거: 주인 결정 D105(쿠어 msg_f82a712007a8, 2026-12-03) "지금 구현, 검증은 fast-agent까지, Claude Code·Grok은 지원 시 확인, 보안 리뷰 1회".

## 현재 상황과 확인 근거

- 조사: `.fullops/tasks/SAR-MCP-EVENT-RECV-001-DEV/research.md`(출처 포함). 먼저 읽는다.
  - Events는 공식 확장 `io.modelcontextprotocol/events`(SEP-3415 Final, 확장 Beta, 2026-07-28 이상)다.
  - rmcp 3.12.x와 TS SDK 2.4.0에는 `events/*`가 없다. 모델 타입은 직접 정의한다.
- 이미 있는 것:
  - Go `internal/relay/remote_events.go`: `knowslink.text.arrived`를 webhook과 poll로 낸다.
  - Rust `mcp/src/shell.rs`: `events/*`를 Go 내부 API로 넘기는데, 10초 기한 단일 응답이다.
  - 로컬 `adapters/src/text.ts` `listen()`: relay SSE를 소비하고, 도착을 `notifications/message`(2026-07-28에서 deprecated)로 알린다.
- 빠진 것은 push 모드(`events/stream`) 하나다.

## 적용 기준과 예외

- 스펙 정본(ext-events `events.mdx`)대로 한다. 광고는 `server/discover` `capabilities.extensions`로 한다. 클라이언트가 선언하지 않았거나 legacy 클라이언트이면 응답이 지금과 같아야 한다.
- 이벤트 payload는 지금처럼 도착 신호만 담는다(본문·이름·id 없음). 본문은 기존 받기 도구로 가져온다.
- 인가는 Go가 기존 토큰으로 다시 검증한다. 스트림에 수명·동시 개수 제한을 둔다(기존 10초 기한·동시성 상한에서 이 경로만 예외로 두되, 상한은 따로 둔다). heartbeat와 종료(`terminated`)는 스펙대로 한다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`, D05 `interface-design.md`(dual-era·Rust MCP·Events 절)
- research.md, `mcp/src/shell.rs`, `internal/relay/remote_events.go`, `adapters/src/text.ts`·`mcp.ts`

## 해야 할 일과 파일 소유권

- [ ] 원격: `events/stream` SSE 응답(Rust)을 만든다. Go 내부 도착 스트림을 받아 `notifications/events/active`·`event`·`heartbeat`·`error`·`terminated`로 바꾼다. Go에는 내부 스트림 엔드포인트를 더한다.
- [ ] 로컬 stdio: 기존 `listen()` 신호를 `notifications/events/event`로 낸다. SDK 2.4.0에서 사용자 정의 메서드 핸들러를 등록할 수 있는지 먼저 확인한다. 안 되면 방법과 근거를 보고한다.
- [ ] 이전 과제 리뷰 low 2건(같은 파일): doorbell From 줄의 U+2028·U+2029를 제거한다. 메시지마다 하던 개별 contact 조회는 한 번으로 줄일 수 있으면 줄인다.
- [ ] 시험:
  - 단위·통합: 선언한 클라이언트의 스트림 왕복, 미선언·legacy 무변화, 인증 실패, 수명·동시 개수 상한.
  - SDK2 리뷰의 medium(modern 연결의 자동 수신 알림 시험 없음)도 여기서 채운다.
- [ ] fast-agent(Events poll·push 지원 참조 클라이언트)로 원격(로컬 compose)과 로컬 stdio에서 실제 도착 이벤트를 받는 확인 절차와 결과를 남긴다. 실행이 어렵다면 그 이유와 수동 절차를 남긴다.
- [ ] Claude Code·Grok 확인 계획을 보고서에 쓴다(요청 `_meta`에 Events 선언이 있는지 기록하는 방법, relay 로그의 `events/*` 호출 수).
- [ ] D05 갱신, qa 보고(40줄 안), 운영 배포 범위(relay·mcp 이미지, 로컬 adapter 재설치).

## 완료 기준과 검증

- adapters 시험·`cargo test`·관련 Go 시험 통과 발췌, `fullops lint --from <base>` 통과. Docker는 이 과제가 만든 자원만 지운다(범위 없는 `prune` 금지).
- 병합 전 보안 리뷰 1회(lead가 배정).

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
