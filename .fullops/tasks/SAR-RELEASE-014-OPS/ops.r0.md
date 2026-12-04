---
id: handover-ops
title: SAR-RELEASE-014-OPS — relay 재배포(설치 파일 허용 목록)와 설치 묶음 0.1.4(Windows·Linux) 게시 스크립트를 준비한다
status: draft
updated: 2026-12-04
owner: ops
summary: relay 재배포(설치 파일 허용 목록)와 설치 묶음 0.1.4(Windows·Linux) 게시 스크립트를 준비한다
key: SAR-RELEASE-014-OPS
role: ops
goal: relay 재배포(설치 파일 허용 목록)와 설치 묶음 0.1.4(Windows·Linux) 게시 스크립트를 준비한다
base: fbce56aca0284eebabf0221ae8cd40366cd02c52
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-RELEASE-014-OPS — relay 재배포(설치 파일 허용 목록)와 설치 묶음 0.1.4(Windows·Linux) 게시 스크립트를 준비한다

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-04
- From / To: lead(coor) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 배포·게시 **준비**만. 스크립트를 쓰고, 운영 밖에서 검증(로컬 compose, 가짜 서버)하고, sha256을 적고, 묶음을 만들어 역할 브랜치에 커밋한다.
- 추가 승인이 필요한 행위: 운영 서버 접속·실행(ssh·scp 포함, 실행은 주인이 한다), ingress·DB 변경, 데이터 정리.
- 근거: 쿠어 msg_51d383236950·msg_8ef7738910cf(주인 지시, 2026-12-04). 0.1.4 게시는 주인 승인 뒤에 한다.

## 현재 상황과 확인 근거

- 운영은 relay `ea47db7c`(D110), 설치 묶음은 `install/0.1.3`이다.
- 직전 본: `.fullops/tasks/SAR-PEER-NAME-DEPLOY-001-OPS/qa/`의 `deploy-ea47db7c.sh`(relay만 교체, mcp 불변 확인)와 `publish-0.1.3.sh`(스테이징 뒤 `mv -T`, 이전 버전 불변 확인). 이 둘을 본으로 쓴다.
- 대상은 dispatch 때의 origin/main이다. ea47db7c 이후 변경:
  - 도어벨 수정 SAR-ORCA-DOORBELL-FIX-001-DEV
  - Linux 묶음 SAR-ORCA-LINUX-BUNDLE-001-DEV: relay `internal/relay/install_files.go`에 정확한 이름 2개(`knowslink-setup.sh`, `knowslink-orca-linux.tar.gz`)를 더했다.
  - SAR-ORCA-LINUX-SVC-ENV-001-DEV
- relay는 다시 빌드해야 한다(허용 목록). mcp에 변경이 없으면 mcp는 그대로 둔다. 변경 목록은 정확히 대조한다.

## 해야 할 일

- [ ] `qa/deploy-<대상8자>.sh`: deploy-ea47db7c.sh와 같은 구조(사전 점검, 백업, 롤백 태그, relay만 교체, 검사, 자동 롤백, `rollback` 모드).
  - 추가 검사: 배포 뒤 공개 `/install/0.1.3/knowslink-setup.sh`는 아직 없는 파일이라 404, 허용되지 않은 이름도 404인지 본다.
- [ ] `qa/publish-0.1.4.sh`: publish-0.1.3.sh와 같은 구조.
  - 파일은 Windows 3개(setup.ps1, claude zip, codex zip)와 Linux 2개(`knowslink-setup.sh`, `knowslink-orca-linux.tar.gz`)다.
  - 사전 점검에서 서버 HEAD가 배포 대상을 포함하는지 확인한다.
  - 0.1.3·0.1.2·0.1.1이 바뀌지 않았는지 확인한다.
  - 공개 주소에서 5개 파일의 sha256과 content-type을 확인한다.
- [ ] 묶음 0.1.4: `package_plugin.py --release`로 운영 relay URL `https://link.knowslog.com`을 넣어 만든다. 두 번 만들어 해시가 같은지 확인하고, `--verify`도 통과시킨다. 산출물은 `.devtools/SAR-RELEASE-014-OPS/`에 둔다(커밋 안 함).
- [ ] 로컬 compose로 새 relay를 띄워 `/install/<시험 버전>/knowslink-setup.sh`가 200이고 다른 이름은 404인지 확인한다. 이어서 롤백을 확인하고, 이번에 만든 Docker 자원만 지운다.
- [ ] 보고서는 40줄 안으로 쓴다. 넣을 것:
  - 대상 SHA, 변경 목록, 스크립트 경로·sha256, 묶음 해시 표.
  - 주인 실행 순서: 배포 → 게시 → 재설치(Windows 쿠어 봇, 코디 Linux).
  - 코디에게 전할 적용 절차: 설치 명령 1줄, systemd 확인, `orca bot tools add` 한 줄.
  - D12 한 줄.

## 완료 기준과 검증

- 스크립트·보고 커밋, `bash -n`, LF, 로컬 검증 발췌, `fullops lint --from <base>` 통과.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

스크립트를 쓰고 운영 밖 검증까지만 한다. lead가 병합 뒤 sha256을 대조하고, 쿠어를 거쳐 주인 승인·실행을 받는다.

#### 배포 뒤 확인

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay | 배포본 | 대상 SHA | 주인 실행 뒤 채움 |
| install/0.1.4 | 배포본 | 5개 파일 해시 | 주인 실행 뒤 채움 |
| 쿠어 봇(Windows)·코디(Linux) | 설치본 | 0.1.4 | 재설치 뒤 채움 |

## 갱신할 산출물

- D12(0.1.4 배포·게시 한 줄)

## 제약·협업·후속

- 제품 코드는 고치지 않는다. 하위 에이전트는 쓰지 않는다.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
