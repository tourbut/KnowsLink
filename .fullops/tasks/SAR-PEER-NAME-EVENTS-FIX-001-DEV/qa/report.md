---
title: SAR-PEER-NAME-EVENTS-FIX-001-DEV 검증 보고
status: draft
updated: 2026-12-03
owner: dev
summary: "ID 모양 이름 발송(D-LV-01)과 자동 수신 off에서 Events 도착 신호 수정 검증"
---

# SAR-PEER-NAME-EVENTS-FIX-001-DEV 검증 보고 (lite)

## 변경
- `adapters/src/text.ts` `resolvePeer`, Go `internal/relay/remote_tools.go` `remotePeer`: 같은 세 단계. 승인된 짝의 정확한 id → 유일한 표시 이름 → 이름이 없을 때 id 모양 입력은 그대로(relay가 판단). 원격 `knowslink_send`는 이제 모든 `to`를 `remotePeer`로 푼다.
  - contacts에 없는 id 모양 입력을 그대로 보내는 이유: 승인 정본은 relay 인가다. 로컬 contacts 조회와 인가가 잠깐 어긋나도 기존 id 발송을 막지 않는다. 승인되지 않은 상대는 지금처럼 403 `sender_not_allowed`다.
- `adapters/src/mcp.ts`: 자동 수신이 없을 때(off, Orca 설치본 기본값) Events 구독이 열려 있으면 프로세스당 relay `GET /v1/text/events` 하나를 열고 `arrival`마다 `notifications/events/event`를 보낸다. pull·저장·announce는 없다. 마지막 구독이 닫히거나 자동 수신이 시작되면 닫는다. `text.ts` `listen`은 `ready`와 `arrival`을 구분해 넘긴다(AutoReceiver는 둘 다 pull 신호로 그대로 쓴다).
- D05(`interface-design.md`) 이름 해석·로컬 Events·`AUTO_RECEIVE` 항목 갱신.

## 시험
| 항목 | 위치 | 결과 |
|---|---|---|
| `events-test-a` 같은 소문자 ASCII 이름 → 그 짝 id | `orca.test.ts`, `remote_test.go` | 통과 |
| 짝 id 입력 → 그 id, 승인 안 된 id 모양 → 그대로 | `orca.test.ts`(`agent_b`, `agent_unpaired`), Go `agent_zz` 인가 거절 | 통과 |
| 이름이 다른 짝의 id와 같을 때 그 id로 감(`agent_e`="agent_a" → `agent_a`) | `orca.test.ts`, `remote_test.go` | 통과 |
| 자동 수신 off + 선언·구독 → relay `arrival` 1건에 event 1건, `ready`는 event 아님, pull·ACK·notice 0 | `inbox.test.ts` 9절 | 통과 |
| 구독 전 relay 스트림 0, 구독 취소 뒤 relay 스트림 닫힘 | `inbox.test.ts` 9절 | 통과 |
| 미선언·legacy 클라이언트 무변화(-32601), 자동 수신 on 기존 push | `inbox.test.ts` 8절(기존) | 통과 |
- 명령: `cd adapters && npm test`(14개 PASS), `npm run lint`, `npm run format:check`; `go test ./internal/relay/ -count=1`(ok), `go vet ./internal/relay/`.

## 스트림 한도(agent당 2)
- Orca watch는 `KNOWSLINK_RECEIVE_MODE` 기본 poll이라 relay 스트림을 열지 않는다. MCP가 여는 하나만 쓰므로 한도 안이다.
- watch를 sse로 바꾸면 둘이 한도를 채운다. 같은 agent의 MCP 프로세스가 둘 이상이면 셋째가 `capacity`로 거절되고 1~60초 backoff로 다시 시도한다(신호만 늦고 text 손실은 없다. watch poll이 계속 받는다).
- 가져가지 않은 text가 남아 있으면 relay 스트림을 다시 열 때(55초마다) `arrival`이 한 번 더 온다.

## 운영 반영 범위(이 과제에서 하지 않음)
- relay(Go) 재배포: 원격 `/mcp` 이름 해석.
- 로컬 adapter: 묶음 0.1.3 재게시 뒤 Orca·로컬 설치본 재설치.
- 병합 전 보안 리뷰 1회(이름 해석 규칙 변경).
