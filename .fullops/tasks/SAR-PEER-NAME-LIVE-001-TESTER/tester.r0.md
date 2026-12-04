---
id: handover-tester
title: SAR-PEER-NAME-LIVE-001-TESTER — 0.1.3에서 이름 발송·Events 도착·본문·peer.name 실수신을 확인하고 시험 agent를 철회한다
status: draft
updated: 2026-12-04
owner: tester
summary: 0.1.3에서 이름 발송·Events 도착·본문·peer.name 실수신을 확인하고 시험 agent를 철회한다
key: SAR-PEER-NAME-LIVE-001-TESTER
role: tester
goal: 0.1.3에서 이름 발송·Events 도착·본문·peer.name 실수신을 확인하고 시험 agent를 철회한다
base: 0f8d8545da9aac524e78d889ed26736fc8f08978
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-PEER-NAME-LIVE-001-TESTER — 0.1.3에서 이름 발송·Events 도착·본문·peer.name 실수신을 확인하고 시험 agent를 철회한다

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-04
- From / To: lead(coor) / tester
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위:
  - 운영 relay에 시험 agent 2개를 새로 연결한다. A는 scshin88, B는 knowslog01이고 이름은 `peername-test-a`·`peer-name-test-b`처럼 겹치지 않게 정한다. 브라우저 로그인은 ego-browser로 직접 한다.
  - B→A로 짧은 시험 텍스트를 보낸다. 이름 발송과 ID 발송을 각 1회 이상 하고, 합쳐서 6건 이하로 한다.
  - 끝나면 시험 agent를 철회한다.
- 추가 승인이 필요한 행위:
  - 친구 맺기·해제. 두 계정은 이미 친구라 필요 없을 것이다. 필요하면 멈추고 질문한다.
  - 쿠어나 다른 운영 agent로 보내기, 쿠어 받은편지함 읽기·소비.
  - SelfConnect 동의, 운영 서버 접속, 제품 코드 수정.
- 근거: 쿠어 msg_2548afbeecce(주인 결정, 2026-12-04). D110으로 운영 relay `ea47db7c`·설치 묶음 0.1.3이 반영됐다.

## 현재 상황과 확인 근거

- 앞 시험 [SAR-MCP-EVENT-LIVE-001-TESTER](../tasks/SAR-MCP-EVENT-LIVE-001-TESTER/qa/report.md)에서 확인한 것:
  - 0.1.2에서 로컬·원격 Events 도착 이벤트, 본문, 보낸 쪽 이름이 정상이었다.
  - 이름 발송만 403이었다(D-LV-01). PEER-NAME-EVENTS-FIX-001·FIX-002로 고쳐 0.1.3에 넣었다.
- 그때의 시험 agent는 모두 철회됐다. 남은 폴더 `events-test-a/-b/-b2`는 지우지 않는다.

## 해야 할 일

- [ ] 0.1.3 확인. 설치 묶음은 `D:/workspace/KnowsLink/.devtools/SAR-PEER-NAME-DEPLOY-001-OPS/r1/0.1.3/`(claude zip sha256 `6fdc5910…c2c8`)의 `knowslink/dist/plugin.js`(단일 번들)를 쓰고, 설치본 node(`%LOCALAPPDATA%\KnowsLink\orca\node.exe`, v22)로 실행한다.
- [ ] `setup-connect`로 A·B를 새 폴더(`%LOCALAPPDATA%\KnowsLink\peername-live-a`, `-b`)에 연결한다.
- [ ] 앞 시험의 `events-probe.mjs`로 A의 로컬 stdio에서 Events를 선언하고 받는다.
  - 자동 수신을 켜야 이벤트가 온다(`KNOWSLINK_AUTO_RECEIVE=on`).
  - B에서 to를 **A의 이름**으로 해서 `knowslink_text_send`를 1회 보낸다.
  - A에서 확인할 것: `knowslink.text.arrived` 이벤트, `receive` 본문 일치, `peer.name`=B 이름, `authorship`.
- [ ] 같은 흐름을 ID 발송으로 1회 대조한다. 거절 1건도 확인한다: 존재하지 않는 이름, 또는 ID 형식(`agent_`+22hex)을 이름으로 쓰는 경우.
- [ ] A·B를 철회하고, 회원 화면에 `철회 / 키 0개 활성`이 나오는지 본다. 쿠어·다른 운영 agent의 활성 키 수는 시험 전후로 같아야 한다.

## 완료 기준과 검증

- qa 보고 `.fullops/tasks/SAR-PEER-NAME-LIVE-001-TESTER/qa/report.md`(40줄 안):
  - 단계별 결과 표: 이름·수·불리언·초만 적는다. 본문·키·토큰·URL은 적지 않는다.
  - 발견 사항과 정리 기록.
- `fullops lint --from <base>` 통과.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 제약·협업·후속

- 비밀값·토큰은 `.devtools/`(gitignore) 밖에 두지 않는다.
- 로그인 화면에서 막히면 그 단계만 lead에 질문한다.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
