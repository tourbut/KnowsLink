---
title: SAR-RECV-SENDER-NAME-001-DEV 검증 보고
status: draft
updated: 2026-12-03
owner: dev
summary: "받기 결과·doorbell의 보낸 쪽 이름, 상대 목록, 이름으로 보내기 검증"
---

# SAR-RECV-SENDER-NAME-001-DEV 검증 보고

## 변경
- adapter `text.ts`: contact 이름·client·friend를 `shownLabel`(제어·서식·보이지 않는 문자 제거, 80자)로 정리. `contacts()`(승인된 짝 이름+id), `resolvePeer()`(id 그대로, 유일한 이름 → id, 중복·없음 → `PeerChoice` 후보).
- `orca.ts`·`orca-mcp.ts`: Orca 받기 결과 `message.peer {agent,name}`(모르면 없음), doorbell 본문 `From: "<이름>" (<id>).` 한 줄(JSON 따옴표, 이름 모르는 쪽은 빠짐), `knowslink_send` `to` 이름 해석.
- `mcp.ts`: `knowslink_text_send` `peer` 이름 해석(Codex 승인·서명 전에 id로), `knowslink_status` `contacts`, 수신 알림 `name`.
- relay `remote_tools.go`·`remote_mcp.go`: 원격 `knowslink_receive` `senders` 맵, `knowslink_status` `contacts`, `knowslink_send` 이름 해석과 `peer_not_found`/`peer_ambiguous`(isError true, 후보). 도구 설명 3개 갱신 → `mcp/testdata/catalog.json`·`mcp/src/catalog.rs` 같이 갱신(golden 시험 요구, Skills 미선언 바이트 시험은 tools/list 설명 변경만큼 달라짐).
- 서명 봉투·DB 스키마·인증·의존성 변경 없음.

## 검증 (lite)
- `npm run check` 통과, `npm test` 14개 묶음 PASS. 새 단언(orca.test.ts 7): 이름 정리(BEL·RLO·개행 제거, 200자→80), 이름 있음/없음 `peer`, doorbell 따옴표·개행 escape·이름 모르는 쪽 제외·한 줄만 추가, 이름 유일/앞뒤 공백/중복/없음/미승인 id 그대로/승인 id 그대로.
- `go test ./internal/... -count=1` ok. 새 `TestRemoteSenderNamesAndSendByName`: 이름 있음·없음·철회, 서명 `from` 유지, status contacts(미승인 제외), 이름 보내기 유일·id·미승인 이름(후보에 없음)·중복·없는 id 거절.
- `cargo test`(mcp) 16 passed, catalog golden 일치.
- 기존 fake relay 3곳(inbox·codex-session·connect-simple 시험)에 `GET /v1/contacts` 목록 응답 추가.

## 운영 반영 범위
- relay 이미지 재배포(원격 받기 `senders`, status `contacts`, 이름 보내기), mcp(Rust) 이미지 재배포(tools/list 설명).
- 로컬 adapter 재설치(plugin.js 재빌드: Orca·Claude·Codex 커넥터).
- 운영 배포는 이 과제에서 하지 않음.

## 남은 위험
- 로컬 이름 해석은 매 발송마다 `GET /v1/contacts` 1회를 더 부르고, 이름일 때 짝 수만큼 조회(최대 100).
- 병합 전 보안 리뷰(untrusted 이름 표시) 필요.
