---
title: SAR-PEER-NAME-LIVE-001-TESTER QA 보고 (lite)
status: draft
updated: 2026-12-04
owner: tester
summary: "0.1.3 운영 실수신 확인: 이름 발송·Events 도착·본문·peer.name 정상, 시험 agent 철회 완료"
---

# SAR-PEER-NAME-LIVE-001-TESTER QA 보고 (lite)

## 도구와 대상
- 설치 묶음 0.1.3 claude zip(sha256 `6fdc5910…c2c8` 일치)의 `dist/plugin.js`, 설치본 node v22.22.2, 운영 relay `link.knowslog.com`.
- 시험 agent: A `peername-test-a`(scshin88), B `peer-name-test-b`(knowslog01). 연결은 `setup-connect`와 ego-browser로 직접 했고 지문 대조는 둘 다 일치했다.
- 시험기 [`peername-probe.mjs`](peername-probe.mjs): 앞 시험의 `events-probe.mjs`에서 만들었다(LLM 없음). 출력은 이름·수·불리언·초뿐이다. 로그는 `.devtools/peername-live-001-tester/`(gitignore)에 둔다.

## 결과
| 단계 | 결과 |
|---|---|
| A 선언 `events/list` | `knowslink.text.arrived` 1개 |
| 이름 발송(B→A, to=`peername-test-a`) | 성공(메시지 ID 반환). 이전 0.1.2의 403 `sender_not_allowed`가 사라졌다 |
| 이름 발송 Events | `knowslink.text.arrived` 1건, 발송 반환 1.55초 뒤. 키 `_meta,cursor,data,eventId,name,timestamp`, `data={arrival:true}`, 본문·보낸 쪽 ID 없음 |
| 이름 발송 `receive` | 본문 일치 true, `peer.name`·`sender.name`=`peer-name-test-b`, authorship `agent`, receipt `recorded` |
| ID 발송(B→A) | 성공. Events 1건(2.01초 뒤), 본문 일치 true, `peer.name`=`peer-name-test-b`, authorship `agent`, receipt `recorded` |
| 거절: 없는 이름 `no-such-peer-zzz` | 실패(isError). `relay HTTP 403 sender_not_allowed`, 전달 없음 |
| 거절: ID 형식 `agent_`+22자리 0(없는 ID) | 실패(isError). 같은 `relay HTTP 403 sender_not_allowed`, 전달 없음 |
- 발송 시도 4건(성공 2·거절 2)으로 6건 이하다. 쿠어·다른 운영 agent로는 보내지 않았고 받은편지함도 읽지 않았다. 친구 맺기·해제는 하지 않았다.

## 발견
1. D-LV-01 해소: 이름 발송이 0.1.3에서 정상이다. Events 도착·본문·`peer.name`이 ID 발송과 같다.
2. 낮음(D-LP-01, 제품 쪽·참고): 없는 이름과 없는 ID는 모두 `403 sender_not_allowed`로 거절되어 둘을 구분할 수 없다. 전달되지 않으므로 안전하지만, 이름을 잘못 쓴 사용자에게는 원인을 알려 주지 않는다. 고치지 않았다.

## 정리(2026-12-04)
- 철회: B(knowslog01) 먼저, 이어서 A(scshin88). 회원 화면에서 `peer-name-test-b`, `peername-test-a` 모두 `철회 / 키 0개 활성`이다.
- 쿠어·쿠오홈·노우·코디(scshin88 쪽)와 Grok 노우·Grok Bot·링크·이름 없는 에이전트 494d3879(knowslog01 쪽)는 철회 뒤 `키 1개 활성`이다. 시험 전 값은 앞 시험 보고와 같은 1개로 알고 있으나 이번 시험 직전에는 따로 캡처하지 않았다.
- 남긴 것: 로컬 폴더 `%LOCALAPPDATA%\KnowsLink\peername-live-a`, `-b`(철회된 키, 삭제 안 함), `events-test-*` 폴더, `.devtools/peername-live-001-tester/`(압축 해제본·로그).
