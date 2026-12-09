---
id: handover-ops
title: SAR-PLUGIN-RELEASE-DOC-001-OPS — 플러그인(로컬 adapter 설치 묶음) 릴리스 절차를 문서 하나로 정본화(운영 배포 제외)
status: draft
updated: 2026-12-10
owner: ops
summary: 플러그인(로컬 adapter 설치 묶음) 릴리스 절차를 문서 하나로 정본화(운영 배포 제외)
key: SAR-PLUGIN-RELEASE-DOC-001-OPS
role: ops
goal: 플러그인(로컬 adapter 설치 묶음) 릴리스 절차를 문서 하나로 정본화(운영 배포 제외)
base: fe183523c6b2ff14131c0ebf86a39124db4ea4fd
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-PLUGIN-RELEASE-DOC-001-OPS — 플러그인(로컬 adapter 설치 묶음) 릴리스 절차를 문서 하나로 정본화(운영 배포 제외)

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채우고 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: lead(coor) → ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 문서 작성(새 문서 하나 + 필요한 링크 한두 줄).
- 추가 승인이 필요한 행위: 실제 게시(publish) 실행, 운영 서버 접속·배포, 스크립트·CI·`.fullops/fullops.toml` 변경.
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`
- 병합 책임자 / 기본 브랜치: lead(coor) / main

## 목적

주인 결정(쿠어 `msg_a1ce4f9ecb91`, 선택 1): RSI 승인 모드에서 개선이 끝나면 병합과 플러그인 릴리스까지 자동으로 이어 가도록, 릴리스 절차의 정본 문서를 하나 만든다. 병합 뒤 lead가 `.fullops/fullops.toml` `[rsi] release = "<이 문서 경로>"`를 커밋한다. 그래서 문서는 사람 없이 에이전트가 그대로 따라 할 수 있어야 한다. KnowsLink의 릴리스는 플러그인 릴리스까지이고 운영 배포(서버)는 넣지 않는다.

## 현재 상황과 확인 근거

릴리스 절차가 과제마다 흩어져 있다.

- `.fullops/tasks/SAR-PLUGIN-RELEASE-012-OPS/qa/publish-0.1.2.sh`, `report.md`
- `.fullops/tasks/SAR-PEER-NAME-DEPLOY-001-OPS/qa/publish-0.1.3.sh`
- `.fullops/tasks/SAR-RELEASE-014-OPS/qa/publish-0.1.4.sh`, `report.md` (`deploy-fbce56ac.sh`는 운영 배포라 범위 밖)
- 묶음 생성: `scripts/package_plugin.py`
- 지난 게시는 매번 결정 카드(D108, D110, D111)로 사람이 승인하고 실행했다.

## 해야 할 일과 파일 소유권

- [ ] 위 세 publish 스크립트와 report를 비교해 공통 절차를 뽑는다: 버전 올리기 위치, 묶음 생성(`scripts/package_plugin.py`), 검증(sha256·내용 목록·설치 시험), 게시 대상과 명령, 태그·릴리스 기록, 되돌리기.
- [ ] `.fullops/docs/operations/plugin-release.md`를 `fullops doc stamp --path docs/operations/plugin-release.md --task SAR-PLUGIN-RELEASE-DOC-001-OPS --status approved --owner ops --summary "..."`로 시작해 본문을 쓴다.
  - 단계마다 실행할 명령과 기대 출력(합격 줄)을 적는다.
  - 사람 승인이 필요한 단계(외부 게시)를 분명히 표시하고, 자동 진행할 때 멈출 조건(검증 실패, 버전 충돌, 비밀값 필요)을 적는다.
  - 비밀값·토큰은 이름과 위치만 적고 값은 적지 않는다.
  - "운영 배포는 이 절차에 없다"를 첫 절에 적는다.
- [ ] `.fullops/docs/operations/ops-guide.md`의 알맞은 절에 이 문서 링크 한 줄을 더한다(ops-guide는 500줄 이하 유지).
- [ ] 게시는 실행하지 않는다. 묶음 생성·검증 단계는 로컬에서 한 번 따라 해 명령이 맞는지 확인한다(산출물은 `.fullops/local/` 아래, 끝나면 이 작업이 만든 파일만 이름으로 지운다).

## 완료 기준과 검증

- 새 문서 하나(`.fullops/docs/operations/plugin-release.md`), 500줄 이하, 운영 배포 단계 없음.
- 문서의 묶음 생성·검증 명령을 로컬에서 따라 한 출력 발췌(최대 5줄)를 `tasks/SAR-PLUGIN-RELEASE-DOC-001-OPS/qa/report.md`에 붙인다. 이 report는 이미 있으니 본문만 채운다.
- `fullops lint --from fe183523` 통과(cwd: ops 워크트리).

### UI 작업의 디자인 기준과 검증

해당 없음(UI 없음).

### 운영 배포 작업

해당 없음. 운영 배포는 이 과제와 이 문서의 범위 밖이다.

## 갱신할 산출물

없음(운영 문서 추가만).

## 기대 산출물

`.fullops/docs/operations/plugin-release.md`, `.fullops/docs/operations/ops-guide.md`(링크 한 줄), `.fullops/tasks/SAR-PLUGIN-RELEASE-DOC-001-OPS/qa/report.md`.

## 제약·협업·후속

범위 없는 파괴적 정리(`docker system prune`, 작업 폴더 밖의 `rm -rf`·`git clean`)는 하지 않는다. 기존 publish 스크립트는 옮기거나 지우지 않는다(문서에서 링크만).
문서의 판단이 애매하면(예: 게시 대상이 둘 이상) 추천안으로 정해 적고 완료 보고에 남긴다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검증한 것과 못 한 것 / 스스로 정한 선택 / 남은 일을 항목당 1~2줄로 쓰고, 상세는 `tasks/SAR-PLUGIN-RELEASE-DOC-001-OPS/qa/report.md`로 링크한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
