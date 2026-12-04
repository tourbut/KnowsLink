---
id: handover-dev
title: SAR-ORCA-DOORBELL-FIX-001-DEV — Orca 봇 도어벨을 현재 Orca CLI에서 다시 동작하게 하고 옛 watch 중복을 막는다
status: draft
updated: 2026-12-04
owner: dev
summary: Orca 봇 도어벨을 현재 Orca CLI에서 다시 동작하게 하고 옛 watch 중복을 막는다
key: SAR-ORCA-DOORBELL-FIX-001-DEV
role: dev
goal: Orca 봇 도어벨을 현재 Orca CLI에서 다시 동작하게 하고 옛 watch 중복을 막는다
base: fb45ab4b3c6e6949055931e0035a7b1853f1701f
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-ORCA-DOORBELL-FIX-001-DEV — Orca 봇 도어벨을 현재 Orca CLI에서 다시 동작하게 하고 옛 watch 중복을 막는다

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-04
- From / To: lead(coor) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위:
  - `adapters/src/orca.ts`·`orca-host.ts`와 그 시험의 도어벨 수정, 그리고 install·start가 같은 agent의 옛 watch를 정리하도록 하는 수정.
  - 이 PC에서 Orca CLI를 확인하는 일(`orca orchestration send --help`, `orca skills get orca-cli`).
  - 이 PC 쿠어 봇에 시험 도어벨 1건을 보내는 일.
- 추가 승인이 필요한 행위: 설치 묶음 게시(운영), 쿠어 받은편지함 읽기·소비, 승인 규칙 완화.
- 근거: 쿠어 msg_51d383236950(주인 지시, 2026-12-04).

## 현재 상황과 확인 근거

- 이 PC의 자동 시작 watch는 설치본 `%LOCALAPPDATA%\KnowsLink\orca`, 폴더 `orca-agent-20261203`, `--bot 쿠어`, 0.1.3으로 돈다.
  - 메시지는 받아 inbox에 넣는다.
  - 그러나 poll마다 `knowslink_orca_doorbell_failed`가 찍힌다. 예전에는 성공 기록이 있었다.
- 원인(쿠어가 재현):
  - ORCA_* 환경 변수가 없는 상태(자동 시작 watch와 같은 조건)에서 `orca orchestration send --to bot:쿠어 --type status …`를 실행하면 `no_active_sender_terminal`로 거절된다. 지금의 Orca CLI는 보내는 쪽(`--from` 또는 ORCA_TERMINAL_HANDLE)을 요구한다.
  - 쿠어 세션 안에서 봇 자신에게 status를 보내도 "waiting on your answer to its handoff"로 막힌다.
- 같은 agent의 옛 폴더 `orca-agent-20261128`로 도는 두 번째 watch가 남아 있었다. 쿠어가 그 PID만 멈췄다.
- 도어벨 코드는 `adapters/src/orca.ts` 140~210행 근처에 있다.

## 해야 할 일

- [ ] 현재 Orca CLI가 터미널 없는 프로세스에서 봇을 깨우는 정식 방법을 확인하고 보고서에 근거를 남긴다. 확인할 것: `--from` 값, `--type`, 봇 메일이 봇 턴을 실제로 여는지.
- [ ] 도어벨을 그 방법으로 고친다.
  - 본문 없는 도어벨이라는 성질과 중복 억제는 그대로 둔다.
  - 실패하면 지금처럼 failed로 기록하고, inbox는 손대지 않는다.
- [ ] `orca install`(또는 start)이 같은 agent ID로 도는 다른 폴더의 watch를 찾아 멈추거나, 최소한 경고한다. 다른 agent의 watch는 건드리지 않는다.
- [ ] 시험: 도어벨 명령 인자, 실패 처리, 옛 watch 처리. `npm run check` 통과.
- [ ] 실기 확인: 수정본을 0.1.3 설치본 위에 `orca install`로 덮어 쓴다(설치본 node 사용, 폴더 `orca-agent-20261203`, `--bot 쿠어`). 그다음 시험 도어벨 1건이 쿠어 채팅에 도착하는지 본다.
  - 도착 여부는 `watch.log`의 `knowslink_orca_doorbell` 성공 기록으로 본다.
  - 쿠어가 받았는지는 lead에게 질문하면 lead가 쿠어에게 확인한다.
- [ ] 다음 과제가 이 도어벨 코드를 그대로 쓴다: Linux 설치 묶음, systemd 사용자 서비스. 그러니 플랫폼에 따라 갈리는 부분(orca 실행 파일 경로 등)을 한곳에 모은다. Linux 작업 자체는 하지 않는다.
- [ ] 버전은 0.1.4로 올린다(0.1.3 때 버전 상향한 파일 목록과 같게). qa 보고는 40줄 안으로 쓴다.

## 완료 기준과 검증

- adapters 시험 전체 통과 발췌, 실기 도어벨 성공 기록 1건, `fullops lint --from <base>` 통과.
- 병합 전 보안 리뷰 1회(lead가 배정).

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 0.1.4 게시는 ops의 별도 과제로, 주인 승인을 받아 한다.

## 제약·협업·후속

- `mcp/`(Rust)와 Go는 건드리지 않는다.
- 주의: 계정 주간 사용량이 높다. 탐색은 꼭 필요한 만큼만 하고, 하위 에이전트는 쓰지 않는다.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
