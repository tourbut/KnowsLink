---
id: handover-tester
title: SAR-KURO-401-DIAG-001-TESTER — 쿠어 로컬 커넥터 401 invalid_auth 원인 진단
status: draft
updated: 2026-12-03
owner: tester
summary: 쿠어 로컬 커넥터 401 invalid_auth 원인 진단
key: SAR-KURO-401-DIAG-001-TESTER
role: tester
goal: 쿠어 로컬 커넥터 401 invalid_auth 원인 진단
base: e02f5c010724a0ee2e7b6bf204a8ca265a41d490
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-KURO-401-DIAG-001-TESTER — 쿠어 로컬 커넥터 401 invalid_auth 원인 진단

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-03
- From / To: lead(coor) / tester
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: **읽기 전용 진단**. 쿠어 연결 폴더로 보내는 요청은 상태 확인류만 허용한다(contacts, status, `/v1/text/events` 연결 시도 같은 것).
- 추가 승인이 필요한 행위(하지 않는다):
  - 메시지 받기·ack(받은편지함 소비)
  - 키 재발급·재연결·setup-connect
  - 연결 폴더 파일 수정·삭제
  - 철회·친구 변경
  - 운영 서버 접속
  - 제품 코드 수정
- 근거: 쿠어 msg_9b7567fc6af1(2026-12-03).

## 현재 상황과 확인 근거(lead 확인)

- 증상: 새 쿠어 채팅에서 로컬 knowslink 커넥터가 다음 증상을 보인다.
  - `knowslink_receive`가 `relay HTTP 401 invalid_auth`를 낸다.
  - `knowslink_status`에 contacts가 빠지고 autoReceive가 off다.
  - agent는 `agent_5513ec51367fed3748903d`다.
- 봇 도구 등록(`orca bot tools --bot 쿠어`): `knowslink` = `%LOCALAPPDATA%\KnowsLink\orca\node.exe ...\orca\dist\plugin.js`(env 없음, `defaults.json` 사용).
  - `defaults.json`: 폴더 `orca-agent-20261128`, AUTO_RECEIVE off(이 off는 의도된 값이다).
- 연결 폴더 `orca-agent-20261128`:
  - `private.pem`·`agent.json`·`login.json`은 11-28 이후 바뀌지 않았다. `inbox`는 12-03 11:13에 바뀌었다.
  - `watch.log`의 마지막 수신도 12-03 11:13이다.
- 그 사이에 있었던 일:
  - 13:4x에 0.1.2를 재설치했다(`orca install`, 15:42에 plugin.js 교체, 15:43에 watch 시작).
  - 운영 배포 D106 r2(2e52e6bb), D107(3cdab72a)이 있었다.
  - 20:38~20:39 KST에 tester가 시험 agent 4개를 철회했다. 쿠어 agent는 "키 1개 활성 그대로"로 보고됐다.

## 해야 할 일

- [ ] 원인을 확정한다. 후보:
  - (a) 쿠어 agent·키가 철회됐다. 웹 화면(scshin88 로그인, ego-browser)에서 agent `5513ec51…`의 상태와 활성 키 수를 본다.
  - (b) 새 relay(D106/D107)가 이 키의 서명이나 요청 형식을 거절한다(서명 규약 변경, 헤더 등).
  - (c) 0.1.2 plugin.js가 다른 폴더나 다른 키를 읽는다.
  - (d) 그 밖의 원인.
- [ ] 같은 폴더로 읽기 전용 요청을 하나 보내 401을 재현한다. 시험용 연결 폴더(`events-test-*`, 철회됨)와 비교할 수 있으면 비교한다.
- [ ] watch가 지금 실제로 연결돼 있는지 확인한다. watch 프로세스 상태와 SSE 응답 코드를 본다.
- [ ] 보고(25줄 안): 원인, 근거, 이 PC에서 할 조치를 정확한 명령으로 쓴다. 조치는 실행하지 않는다. 제품 버그면 재현 절차를 쓴다. 비밀·URL·본문은 출력하지 않는다.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
