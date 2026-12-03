---
id: handover-tester
title: SAR-MCP-EVENT-LIVE-001-TESTER — MCP Events 실제 수신 확인(LLM 없는 시험 클라이언트)
status: draft
updated: 2026-12-03
owner: tester
summary: MCP Events 실제 수신 확인(LLM 없는 시험 클라이언트)
key: SAR-MCP-EVENT-LIVE-001-TESTER
role: tester
goal: MCP Events 실제 수신 확인(LLM 없는 시험 클라이언트)
base: c5a53368e6f915f5ecaeba5e9e6a5c913bdef16e
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-MCP-EVENT-LIVE-001-TESTER — MCP Events 실제 수신 확인(LLM 없는 시험 클라이언트)

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-03
- From / To: lead(coor) / tester
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위:
  - LLM 없이 MCP SDK(adapters에 이미 있는 `@modelcontextprotocol/client` 2.4.0)로 짧은 시험 클라이언트를 만든다. 위치는 `.devtools/` 또는 과제 qa 폴더다.
  - 그 클라이언트로 로컬 stdio와 운영 원격 `/mcp`에서 Events 수신을 확인한다.
  - 시험용 agent 쌍을 만들고 시험 text를 몇 건 보낸다.
- 추가 승인이 필요한 행위: 운영 서버 접속(ssh), 운영 데이터 정리·삭제, 쿠어 운영 연결(`orca-agent-20261128`)의 받은편지함 사용, 제품 코드 수정(버그는 보고만), 새 의존성.
- 근거: 쿠어 msg_19749b0d6b51(2026-12-03, 주인 요청). D105의 검증 범위에서 fast-agent를 SDK 시험 클라이언트로 바꾼다.

## 현재 상황과 확인 근거

- 운영: D107(3cdab72a, Events)과 D108(install/0.1.2)이 배포·게시됐다.
- 이 PC에는 0.1.2 Orca 설치본이 있다: `C:\Users\shin\AppData\Local\KnowsLink\orca\dist\plugin.js`, node는 같은 폴더의 `node.exe` v22.
- 기능 정본:
  - `.fullops/tasks/SAR-MCP-EVENT-RECV-001-DEV/qa/report.md`(프레임 순서, 상한, 수동 절차)
  - `research.md`(스펙)
  - D05 Events 절
- 계정: 이 PC 주인 계정으로 relay에 로그인해 시험 agent를 연결할 수 있다. Google 로그인 같은 브라우저 단계가 필요하면 그 단계만 lead에게 `ask`로 요청한다. lead가 쿠어를 거쳐 주인에게 1회 요청한다.

## 적용 기준과 예외

- 쿠어 운영 받은편지함을 건드리지 않는다. 시험 agent 쌍은 새로 만든 연결 폴더(예: `%LOCALAPPDATA%\KnowsLink\events-test-a`, `-b`)로 쓴다.
- 비밀·토큰·URL·본문은 보고에 쓰지 않는다. 이름·수·불리언·시각만 쓴다. 시험 text 본문은 합성 문구로 한다.
- 시험이 끝나면 시험 agent 연결을 해제한다(웹 또는 도구의 revoke). 남긴 것이 있으면 경로를 보고한다. 로컬 폴더 삭제는 하지 않는다.

## 해야 할 일

- [ ] (1) 로컬 stdio를 확인한다.
  - 시험 agent A의 연결 폴더로 0.1.2 `plugin.js` MCP를 stdio로 띄운다.
  - 2026-07-28 modern으로 Events 확장을 선언하고 `events/list`를 부른다.
  - `knowslink.text.arrived`를 `events/stream`으로 구독한다.
  - 시험 agent B가 A에게 text 1건을 보낸다.
  - `notifications/events/active`·`event`(본문·발신자 없음)를 받는지, 시각을 함께 확인한다.
  - A의 receive로 본문과 보낸 쪽 이름이 나오는지 확인한다.
  - legacy·미선언 클라이언트에서는 Events가 보이지 않는 것도 확인한다.
- [ ] (2) 운영 원격 `/mcp`를 확인한다.
  - OAuth로 받은 토큰으로 `server/discover`에 `io.modelcontextprotocol/events`가 광고되는지 본다.
  - `events/stream`으로 active와 heartbeat, B에서 보낸 text의 event를 받는지 본다.
  - 브라우저 로그인이 필요하면 `ask`로 그 단계만 요청한다. 못 하면 이유를 적는다.
- [ ] 결과 보고(40줄 안): 단계별 확인·미확인, 받은 프레임 종류와 수, 지연(초), 실패 시 재현 절차. 정리한 것과 남긴 것도 적는다.

## 완료 기준과 검증

- qa 보고와 시험 클라이언트 커밋, `fullops lint --from <base>` 통과.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
