---
id: handover-dev
title: SAR-ORCA-LINUX-BUNDLE-001-DEV — Linux Orca 봇(코디)용 설치 묶음과 systemd 사용자 서비스 watch를 만든다
status: draft
updated: 2026-12-04
owner: dev
summary: Linux Orca 봇(코디)용 설치 묶음과 systemd 사용자 서비스 watch를 만든다
key: SAR-ORCA-LINUX-BUNDLE-001-DEV
role: dev
goal: Linux Orca 봇(코디)용 설치 묶음과 systemd 사용자 서비스 watch를 만든다
base: 878feebdb1b6b3bfe19e1a7cd90abe53470a9f80
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-ORCA-LINUX-BUNDLE-001-DEV — Linux Orca 봇(코디)용 설치 묶음과 systemd 사용자 서비스 watch를 만든다

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-04
- From / To: lead(coor) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위:
  - `adapters/src/orca-host.ts`·`orca.ts`의 Linux 경로: 설치 폴더, node 경로, systemd 사용자 서비스 등록·해제, 옛 watch 정리.
  - `scripts/package_plugin.py`에 Linux 묶음 추가: 설치 스크립트 `knowslink-setup.sh`와 필요한 파일.
  - 시험, 문서(`adapters/README.md`, `docs/hosts.md`, D05의 해당 절), 0.1.4 버전 파일 정합.
- 추가 승인이 필요한 행위: 설치 묶음 게시(운영), 새 런타임 의존성, root 권한이 필요한 설치 방식, 코디 PC 접속.
- 근거: 쿠어 msg_8ef7738910cf(주인 지시, 2026-12-04). 묶음 배포가 원칙이고 레포 클론은 쓰지 않는다.

## 현재 상황과 확인 근거

- 코디: Linux에서 도는 Orca 봇(주인의 업무용 PC, agent_5d23381205a8edaf2f2d85). Windows용 안내(%LOCALAPPDATA%, HKCU Run, node.exe)를 적용하지 못했다.
- `install/0.1.3`에는 `knowslink-setup.ps1`만 있고, `.sh`는 404다.
- 도어벨 수정(`SAR-ORCA-DOORBELL-FIX-001-DEV`, 7e733ec)이 방금 병합됐다. 그 도어벨 코드를 그대로 쓴다(`--from knowslink-watch`).
- Windows `orca install` 구조:
  - 설치 폴더에 `dist/plugin.js`, node, `defaults.json`을 둔다.
  - HKCU Run으로 로그온 때 watch를 시작한다.
  - 같은 agent의 옛 watch를 멈춘다.

## 해야 할 일

- [ ] Linux `orca install <폴더> --bot <이름>`: Windows와 같은 구조로 만든다.
  - 설치 폴더는 `${XDG_DATA_HOME:-~/.local/share}/knowslink/orca`다.
  - node는 시스템 node(22 이상)를 확인해서 쓰거나 설치 스크립트가 받은 node를 쓴다. 근거를 보고서에 적는다.
  - watch는 systemd 사용자 서비스(`~/.config/systemd/user/knowslink-orca.service`, `systemctl --user enable --now`)로 띄운다.
  - 옛 watch 정리와 `orca stop`·재설치 동작은 Windows와 같게 한다.
  - `loginctl enable-linger`는 하지 않는다. 필요하면 안내만 한다.
- [ ] `knowslink-setup.sh`(bash, `set -euo pipefail`, 비밀값 출력 금지):
  - 묶음을 받아 sha256을 확인한다.
  - 연결은 `setup-connect`로 하고 브라우저 URL을 안내한다. 헤드리스면 URL만 출력한다.
  - 이어서 `orca install --bot <이름>`을 한다.
  - 기존 agent 폴더가 있으면 갱신만 하고, 새 agent를 만들지 않는다.
- [ ] 봇 채팅에서 붙일 `orca bot tools add …` 한 줄을 문서와 설치 마지막 출력에 넣는다. Windows의 같은 안내와 형식을 맞춘다.
- [ ] `package_plugin.py --release`에 Linux 파일을 더한다. 두 번 만들어 해시가 같은지 확인한다.
- [ ] 시험: Linux 경로 단위 시험(서비스 파일 내용, 경로, 옛 watch 처리). 가능하면 Docker Linux 컨테이너에서 설치 스크립트를 실행해 서비스 파일 생성까지 확인한다(systemd 실행은 생략해도 된다).
  - Docker는 이 과제가 만든 자원만 지운다.
- [ ] 보고서는 40줄 안으로 쓴다. 내용: 코디에게 전할 적용 절차(게시 주소는 `install/0.1.4/` 예정), 한계, 만든 파일과 해시.

## 완료 기준과 검증

- adapters 시험 전체 통과, 묶음 `--verify` 통과, `fullops lint --from <base>` 통과(병합 뒤 lint까지 고려해 origin/main을 병합한 상태에서 돌린다).
- 병합 전 보안 리뷰 1회(lead가 배정).

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 0.1.4 게시는 ops의 별도 과제로, 주인 승인을 받아 한다.

## 제약·협업·후속

- `mcp/`(Rust)와 Go는 건드리지 않는다. Windows 동작은 회귀가 없어야 한다.
- 하위 에이전트는 쓰지 않는다(사용량).

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
