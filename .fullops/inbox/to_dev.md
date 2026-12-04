---
id: handover-dev
title: SAR-ORCA-LINUX-WATCH-RECV-001-DEV — Linux systemd watch가 relay 메시지를 받아 도어벨을 울리게 한다
status: draft
updated: 2026-12-04
owner: dev
summary: Linux systemd watch가 relay 메시지를 받아 도어벨을 울리게 한다
key: SAR-ORCA-LINUX-WATCH-RECV-001-DEV
role: dev
goal: Linux systemd watch가 relay 메시지를 받아 도어벨을 울리게 한다
base: e569a76da3c644b63bbe96a6fbba63970e8a3226
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-ORCA-LINUX-WATCH-RECV-001-DEV — Linux systemd watch가 relay 메시지를 받아 도어벨을 울리게 한다

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-04
- From / To: lead(coor) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위:
  - `adapters/`의 Linux watch·서비스 진단과 수정, 시험.
  - 코디에게 보낼 진단 명령 작성. 명령은 lead에게 질문으로 보내면 쿠어를 거쳐 코디에게 전달된다.
  - Docker Linux에서 재현.
- 추가 승인이 필요한 행위: 게시·운영 배포, Go 변경, 코디 PC 직접 접속, 쿠어·코디 받은편지함 소비.
- 근거: 쿠어 msg_c948cc52acaa(코디 보고, 2026-12-04).

## 현재 상황과 확인 근거

- 코디(Linux, 0.1.4)의 상태:
  - `knowslink-orca.service`는 13:37:22부터 active·enabled다.
  - ExecStart는 `plugin.js orca watch ~/.local/share/knowslink/orca-agent --bot 코디`다.
  - `journalctl --user -u knowslink-orca`에는 기동 메시지와 MODULE_TYPELESS 경고만 있다. received·doorbell 기록이 없다.
- 쿠어가 보낸 시험 메시지는 13:38~13:45에 relay에 남아 있었다. watch는 가져가지 않았고, 코디가 MCP `knowslink_text_receive`로 직접 받았다.
- `defaults.json`은 `KNOWSLINK_AUTO_RECEIVE=off`다. 이 값은 MCP stdio에만 쓰이고 watch와는 관계없을 것이다. 확인한다.
- `KNOWSLINK_ORCA_BIN`은 `~/.local/bin/orca-ide`(Orca 1.4.287)다. linger는 꺼져 있지만 로그인 상태였다.
- 비교: 같은 0.1.4 코드의 Windows 쿠어 watch는 받기와 도어벨 모두 성공한다(watch.log).
- 의심 지점(확인할 것):
  - watch가 받기 루프를 시작하는 조건: `inbox.ts`의 AutoReceiver와 receiveMode poll/sse.
  - 폴더 잠금·세션 claim 때문에 대기하는지.
  - Linux에서 stdout이 버퍼링되는지.
  - systemd 환경(HOME 등)에서 relay 주소나 키 읽기가 실패해 조용히 멈추는지.
  - MCP stdio(코디의 bot tools)가 같은 폴더를 잡고 있는지.

## 해야 할 일

- [ ] 코드를 읽고 Docker Linux에서 재현해 원인을 정한다. 재현이 어려우면 코디 PC에서 돌릴 읽기 전용 진단 명령(비밀값 출력 금지)을 lead에게 질문으로 보낸다.
- [ ] 수정, 시험, 버전 0.1.5. 묶음을 두 번 만들어 해시가 같은지 확인한다.
- [ ] 코디에게 줄 지금 당장의 조치가 있으면 보고서에 적는다(재설치 없이 할 수 있는 것부터).
- [ ] qa 보고 30줄 안.

## 완료 기준과 검증

- adapters 시험 통과, `fullops lint --from <base>` 통과(origin/main 병합 상태).
- 병합 전 보안 리뷰 1회.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 0.1.5 게시는 ops의 별도 과제로, 주인 승인을 받아 한다.

## 제약·협업·후속

- Windows 동작은 회귀가 없어야 한다. 하위 에이전트는 쓰지 않는다.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
