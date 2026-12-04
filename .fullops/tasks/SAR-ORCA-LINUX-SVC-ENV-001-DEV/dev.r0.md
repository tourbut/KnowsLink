---
id: handover-dev
title: SAR-ORCA-LINUX-SVC-ENV-001-DEV — systemd 서비스 watch가 orca 실행 파일을 찾아 도어벨을 보내게 한다(리뷰 medium·low 2)
status: draft
updated: 2026-12-04
owner: dev
summary: systemd 서비스 watch가 orca 실행 파일을 찾아 도어벨을 보내게 한다(리뷰 medium·low 2)
key: SAR-ORCA-LINUX-SVC-ENV-001-DEV
role: dev
goal: systemd 서비스 watch가 orca 실행 파일을 찾아 도어벨을 보내게 한다(리뷰 medium·low 2)
base: 49b1d7cc8666c539ef640a9ba97b4e99f997dc56
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-ORCA-LINUX-SVC-ENV-001-DEV — systemd 서비스 watch가 orca 실행 파일을 찾아 도어벨을 보내게 한다(리뷰 medium·low 2)

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-04
- From / To: lead(coor) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/src/orca-host.ts`의 Linux 서비스 부분, `knowslink-setup.sh`, 그 시험·문서.
- 추가 승인이 필요한 행위: 게시·운영 배포, Go 변경, 새 의존성.
- 근거: SAR-ORCA-LINUX-BUNDLE-001-DEV 보안 리뷰(`.fullops/tasks/SAR-ORCA-LINUX-BUNDLE-001-DEV/reviews/6d492f3d3e15/`) medium 1·low 3. 0.1.4 게시 전에 고친다.

## 해야 할 일

- [ ] medium: systemd unit에는 PATH만 들어 있어서, 서비스로 도는 watch에 `KNOWSLINK_ORCA_BIN`·`ORCA_HELM_BIN`이 전달되지 않는다.
  - install 시점에 orca 실행 파일의 절대 경로를 찾아 unit(`Environment=`) 또는 `defaults.json`에 고정한다.
  - 경로를 찾지 못하면 install이 분명한 메시지로 실패한다.
  - 시험으로 unit 내용과 경로 인용을 확인한다.
- [ ] low: detached fallback 뒤에 서비스 재시도가 반복되는 루프를 막는다.
- [ ] low: `curl|bash`로 받다가 끊겨도 일부만 실행되지 않게 `main()`으로 감싼다.
- [ ] low: `xdg-open`이 stdin 파이프를 물려받지 않게 `</dev/null`을 붙인다.
- [ ] 묶음을 다시 만든다(`--release` 두 번 같은 해시). 보고서에 새 해시를 적는다.
- [ ] Docker 설치 시험으로 unit에 orca 경로가 들어가는지 확인한다. 가짜 orca 실행 파일이어도 된다.

## 완료 기준과 검증

- adapters 시험과 묶음 `--verify` 통과.
- origin/main을 병합한 상태에서 `fullops lint --from <base>` 통과.
- qa 보고 20줄 안.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 제약·협업·후속

- Windows 동작 회귀 금지. 하위 에이전트는 쓰지 않는다.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
