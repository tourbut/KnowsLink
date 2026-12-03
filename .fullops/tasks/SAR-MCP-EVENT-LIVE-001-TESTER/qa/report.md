---
title: SAR-MCP-EVENT-LIVE-001-TESTER QA 보고 (lite)
status: draft
updated: 2026-12-03
owner: tester
summary: "LLM 없는 SDK 시험 클라이언트로 MCP Events 로컬 stdio·운영 원격 실제 수신 확인, 시험 agent 철회 완료"
---

# SAR-MCP-EVENT-LIVE-001-TESTER QA 보고 (lite)

## 도구와 대상
- `events-probe.mjs`(`@modelcontextprotocol/client` 2.4.0, LLM 없음): `local`, `oauth`, `remote`. 출력은 이름·수·불리언·초뿐이다. 로그와 토큰 파일은 `.devtools/mcp-event-live-001-tester/`(gitignore)에 둔다.
- 대상: 0.1.2 설치본 `plugin.js`(node 22.22.2)와 `https://link.knowslog.com/mcp`. 시험 agent: A `events-test-a`·R `events-test-r`(scshin88), B `events-test-b`(knowslog01). 쿠어 연결·받은편지함과 운영 agent로는 아무것도 보내지 않았다.

## 결과
| 단계 | 결과(초는 스트림 시작 기준) |
|---|---|
| (1) 로컬 legacy·미선언 | legacy는 `extensions` 없음, 미선언 modern은 광고만 있고 `events/list`·`events/stream` 모두 -32601 확인 |
| (1) 로컬 선언 | `events/list`에 `knowslink.text.arrived`(delivery push, payload `arrival`). 25초 창에서 active 1·heartbeat 5(5.0초 간격)·event 1 확인 |
| (1) 로컬 지연 | B 발송 완료(9.62초) 뒤 6.61초에 event(16.23초). 자동 수신 폴링이 10초 주기라 0~10초가 정상이다 |
| (1) 로컬 event 내용 | 키는 `_meta,cursor,data,eventId,name,timestamp`, `data={arrival:true}`. 본문·보낸 쪽 ID 없음 |
| (1) 로컬 receive | 본문 일치, 보낸 쪽 이름 `events-test-b`, `authorship:agent`, 발신 receipt `recorded` 확인 |
| (2) 원격 discover | `io.modelcontextprotocol/events` 광고 확인 |
| (2) 원격 미선언 | `events/stream` 404 -32601 확인. `events/list`는 delivery `["webhook"]`만 보인다(push 숨김) |
| (2) 원격 선언 | list delivery `webhook·poll·push`. 30초 창에서 active 0.57초·heartbeat 7(5.0초 간격)·event 1. event는 5.73초로 발송 시작 2.54초 뒤, 발송 완료와 거의 동시다 |
- 원격 R의 `receive` 본문 확인은 범위 밖이라 하지 않았다(TTL 3분 뒤 만료).

## 발견
1. **D-LV-01 이름 발송 403(제품 쪽, 원인 미확인)**: `knowslink_text_send`에 peer를 표시 이름(`events-test-a`)으로 주면 새 키로 4회 모두 `relay HTTP 403 sender_not_allowed`다. 같은 B가 같은 본문을 agent ID로 보내면 성공한다. 재현: B 폴더 MCP에서 peer 이름과 ID를 번갈아 호출. 이름은 `knowslink_status` contacts에서 유일하게 풀린다. 제품 코드는 고치지 않았다.
2. **Orca 설치본은 Events가 안 뜬다**: 설치본 `defaults.json`의 `KNOWSLINK_AUTO_RECEIVE=off`가 기본값이라 stdio MCP가 자동 수신을 하지 않는다. 35초 창에서 heartbeat만 오고 event 0건, 같은 text는 `receive` 도구로만 보였다. 환경 변수로 `on`을 주면 event가 온다(프로브가 이렇게 실행).
3. 정정: 처음 403 원인을 SelfConnect 꺼짐·친구 아님으로 보고했으나 틀렸다. scshin88과 knowslog01은 이미 친구였고 ID 발송은 된다. 그래서 D109의 임시 친구 요청은 하지 않았다.

## 정리(2026-12-03 UTC)
- 철회: A·R·예전 B(scshin88) 11:38:57, B(knowslog01) 11:39:25. 화면의 해당 항목이 `철회 / 키 0개 활성`이다. 철회한 R의 OAuth 토큰으로 `/mcp` 호출 시 HTTP 401(11:39:32).
- 친구 관계는 만들거나 해제하지 않았다. 기존 knowslog01↔scshin88 친구는 그대로다. 쿠어·쿠오홈·노우·코디·Grok 쪽 agent는 철회 전후 `키 1개 활성`으로 같다.
- 남긴 것: 로컬 연결 폴더 `%LOCALAPPDATA%\KnowsLink\events-test-a`, `events-test-b`(scshin88 때 만든 것), `events-test-b2`(철회된 키 보관, 삭제 안 함). `.devtools/mcp-event-live-001-tester/`의 로그·`token.json`(철회됨). 회원 화면에는 철회 기록이 24시간 보인다.
