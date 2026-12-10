---
id: handover-ops
title: SAR-PLUGIN-GH-RELEASE-001-OPS — 플러그인 게시를 GitHub 릴리스로 옮기고 relay 서버가 해시 검증 뒤 install/<판>/을 가져가게 하기
status: draft
updated: 2026-12-10
owner: ops
summary: 플러그인 게시를 GitHub 릴리스로 옮기고 relay 서버가 해시 검증 뒤 install/<판>/을 가져가게 하기
key: SAR-PLUGIN-GH-RELEASE-001-OPS
role: ops
goal: 플러그인 게시를 GitHub 릴리스로 옮기고 relay 서버가 해시 검증 뒤 install/<판>/을 가져가게 하기
base: 43c8149ff425e114087a1035d9da4900465d11c5
route: direct
from: lead
round: 0
budget: 2
test_level: standard
parallel: on
---
# SAR-PLUGIN-GH-RELEASE-001-OPS — 플러그인 게시를 GitHub 릴리스로 옮기고 relay 서버가 해시 검증 뒤 install/<판>/을 가져가게 하기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채우고 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: lead(coor) → ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: standard / on
- 승인된 범위: 레포 안 스크립트·compose·문서·시험 추가와 수정, 로컬·컨테이너 시험, GitHub 공개 API 읽기(토큰 없이).
- 추가 승인이 필요한 행위: 운영 서버 접속(ssh·scp)과 운영 배포, 실제 GitHub 태그·릴리스 생성(이번 과제에서는 만들지 않는다), relay Go 코드 변경(필요하면 착수 전에 `ask`), 새 외부 의존성.
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`
- 병합 책임자 / 기본 브랜치: lead(coor) / main

## 목적 (주인 결정)

쿠어 `msg_e8735b1d5fc5`(성철 님 결정): 플러그인 게시를 GitHub 릴리스로 바꾸고, 운영 relay 서버가 그 릴리스에서 `install/<판>/` 묶음을 가져가게 한다. 목표는 RSI 승인 모드(`[rsi] autonomy = "agent"`)에서 게시까지 자동이 되는 것이다. 에이전트는 태그와 GitHub 릴리스 생성까지 하고, 서버는 사람 손 없이 새 판을 받는다. relay 서버 쪽 변경을 운영에 처음 올리는 배포는 성철 님 승인(결정 카드)으로 남는다.

## 현재 상황과 확인 근거

- 레포 `tourbut/KnowsLink`는 PUBLIC이다. 릴리스 자산은 토큰 없이 받을 수 있다.
- relay는 `internal/relay/install_files.go`에서 `InstallDir/<판>/<파일>`을 읽어 `/install/<판>/<파일>`로 서빙한다. 파일 이름은 허용 목록 5개, 판은 `^\d+\.\d+\.\d+$`.
- 운영 compose `deploy/knowslink/compose.ops.yaml`: relay가 `${KNOWSLINK_STATE_DIR}/install`을 `/install:ro`로 마운트한다(`:33-35`).
- 현재 게시는 `.fullops/docs/operations/plugin-release.md` 5절: 사람이 ssh/scp로 publish-<판>.sh를 서버에서 실행. 판은 한 번 게시하면 바꾸지 않고, 확인 실패 시 폴더를 `.<판>.failed-<시각>`으로 개명(삭제 없음).
- 설치기(`knowslink-setup.ps1`·`.sh`)는 판과 묶음 해시를 고정한다(문서 4절).

## 설계 방향 (lead 추천, 더 나은 안이 있으면 근거와 함께 바꿔도 된다)

- 가져가는 쪽은 relay Go 코드가 아니라 서버의 별도 가져오기(puller)로 한다. 예: `deploy/knowslink/` 아래 스크립트 + compose 서비스(또는 컨테이너 안 주기 루프). relay의 `/install` 마운트는 `:ro` 그대로 둔다.
- 방식: 주기 확인(예: 10분)으로 GitHub API의 `plugin-v*` 릴리스를 보고, 서버에 없는 판만 받는다. 릴리스 이벤트(웹훅)는 공개 수신 경로가 새로 생기므로 쓰지 않는 쪽을 추천한다. 고른 방식과 이유를 report에 적는다.
- 해시 검증:
  - 릴리스 자산 5개 + `SHA256SUMS`를 받는다. SUMS와 맞지 않으면 그 판을 들이지 않는다.
  - 같은 릴리스의 SUMS만으로는 독립 검증이 아니므로, SUMS를 레포 main에 커밋된 기록(예: `adapters/releases/<판>.sha256` 또는 태그 커밋의 파일)과도 대조한다. 태그가 가리키는 커밋이 main의 조상인지도 확인한다(GitHub API로).
  - 설치기의 고정 판·묶음 해시가 받은 묶음과 맞는지 확인한다(문서 4절과 같은 검사).
- 원자성: 임시 폴더에 받고 모두 통과하면 `install/<판>/`으로 rename. 실패하면 임시 폴더를 `.<판>.failed-<시각>`으로 남기고 다음 주기에 다시 시도하지 않는다(같은 판 무한 재시도 방지). 이미 있는 판은 건드리지 않는다.
- 이전 판 폴더는 절대 쓰거나 지우지 않는다.

## 해야 할 일과 파일 소유권

- [ ] 가져오기 스크립트와 그 시험. 시험은 가짜 릴리스(로컬 HTTP 서버나 파일 fixture)로 정상, 해시 불일치, main 기록 불일치, 이미 있는 판, 일부 자산 누락, 네트워크 실패를 덮는다.
- [ ] `deploy/knowslink/compose.ops.yaml`에 가져오기 서비스 추가(쓰기 마운트는 install 폴더 하나, 비밀값 없음, 자원 제한). `deploy/knowslink/test_public_config.sh`·`verify.py` 등 기존 검사가 있으면 같이 통과시킨다.
- [ ] 릴리스를 만드는 쪽: 묶음 생성 결과로 `SHA256SUMS`와 레포에 커밋할 해시 기록을 만드는 단계, `gh release create plugin-v<판> <자산 6개> --notes …` 명령. 스크립트로 만들면 `scripts/` 아래, 아니면 문서 명령으로.
- [ ] `.fullops/docs/operations/plugin-release.md` 개정:
  - 0절: 운영 배포는 여전히 없음. 게시 = GitHub 릴리스 생성이며 `[rsi] autonomy = "agent"`에서는 에이전트가 진행. 서버 쪽 가져오기의 첫 배포만 사람 승인.
  - 5절: ssh/scp 게시를 GitHub 릴리스 생성 + 서버가 가져갔는지 공개 URL로 확인(5.4)으로 바꾼다. 가져오기가 운영에 배포되기 전까지 쓸 옛 절차는 부록으로 남긴다.
  - 멈출 조건(해시 불일치, 태그 충돌, 서버가 N분 안에 안 가져감)을 갱신한다.
- [ ] 운영 배포 스크립트: 가져오기 서비스를 운영에 처음 올리는 스크립트를 `.fullops/tasks/SAR-PLUGIN-GH-RELEASE-001-OPS/qa/deploy-puller.sh`로 쓰고 문법 검사·dry-run까지만 한다. 실행은 하지 않는다(lead가 결정 카드로 올린다).

## 완료 기준과 검증

- 가져오기 시험 전부 통과(명령과 합격 줄을 report에).
- compose 설정 검사 통과(`docker compose -f deploy/knowslink/compose.ops.yaml config` 등 기존 방식).
- 로컬에서 가짜 릴리스 → 가져오기 → relay가 `/install/<판>/<파일>`을 서빙하는 한 흐름을 컨테이너로 확인(가능하면). 못 하면 이유를 적는다.
- `deploy-puller.sh`: `bash -n` OK, CR 0, sha256을 완료 보고에 적는다.
- `fullops lint --from 43c8149f` 통과(cwd: ops 워크트리). report는 `fullops doc stamp --path tasks/SAR-PLUGIN-GH-RELEASE-001-OPS/qa/report.md --task SAR-PLUGIN-GH-RELEASE-001-OPS`로 시작(이미 있으면 본문만 채운다).
- 함께 다시 돌릴 인접 흐름: `python scripts/package_plugin.py --verify`, relay install 서빙 시험(`go test ./internal/relay/ -run Install` 등 기존 것).

### UI 작업의 디자인 기준과 검증

해당 없음(UI 없음).

### 운영 배포 작업

worker는 운영 서버에 직접 닿지 않는다. 배포 스크립트를 쓰고 운영 밖 검증(문법 검사·dry-run)까지 한 뒤 스크립트 경로와 `sha256`을 완료 보고에 적는다. lead가 병합 뒤 `sha256`을 대조하고 결정 기록으로 사람에게 실행을 맡긴다.

## 갱신할 산출물

route가 고른 D10·D12·D03 중 해당하는 원천 문서가 있으면 `fullops-deliverables` 규칙대로 갱신하고, 해당 없으면 report에 이유를 적는다.

## 기대 산출물

가져오기 스크립트와 시험, compose 변경, 릴리스 생성 단계, 개정한 `plugin-release.md`, `qa/deploy-puller.sh`, `qa/report.md`.

## 제약·협업·후속

범위 없는 파괴적 정리(`docker system prune`·`docker volume prune`·`docker image prune -a`, 작업 폴더 밖의 `rm -rf`·`git clean`)는 하지 않는다. 시험용 컨테이너·볼륨은 이 작업이 만든 것만 이름이나 `--filter label=`로 지운다.
기존 publish 스크립트와 게시된 판 폴더는 바꾸지 않는다. relay Go 코드를 바꿔야 한다고 판단되면 착수 전에 `ask`로 묻는다.
fullops 하네스 문구(`[rsi] release`에서 "외부 공개 채널 게시"는 사람 승인)와 충돌하는 표현이 생기면 report의 "fullops 쪽 확인 필요"에 적는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 고른 설계(가져오기 방식·해시 검증 기준)와 이유 / 검증한 것과 못 한 것 / `deploy-puller.sh` sha256 / 남은 운영 배포 단계 / 남은 일을 항목당 1~2줄로 쓰고, 상세는 `tasks/SAR-PLUGIN-GH-RELEASE-001-OPS/qa/report.md`로 링크한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.

### 완료 내용 (2026-12-10)

- 브랜치 / SHA: `fullops/ops` / `88b9f9a2`(lint 통과 head).
- 변경 이유: 게시를 GitHub 릴리스로 옮기고 서버가 사람 손 없이 새 판을 받게 함(주인 결정 msg_e8735b1d5fc5).
- 설계: 10분 주기 `plugin-puller`(relay 밖, relay Go 변경 없음). 웹훅은 공개 수신 경로가 생겨 쓰지 않음.
- 해시 검증: 자산=SUMS=`main`의 `adapters/releases/<판>.sha256`, 태그가 main 조상, 설치기 고정 줄.
- 검증: 시험 12개·compose 검사·컨테이너 한 흐름·배포 스크립트 리허설·`fullops lint --from 43c8149f` 통과(경고 SLOP-004는 의도한 로그, SIZE-002는 시험·스크립트 포함 470줄). 실제 태그·릴리스 생성과 실서버는 확인 못 함.
- `deploy-puller.sh` sha256: `181990ff39c5c249777d93b4d07b5a70234f24fe2ef11ecdac3e03acebbafa57`.
- 남은 운영 배포: 병합 → 결정 카드 → `deploy-puller.sh check|deploy <main SHA>`. 운영 서버에 새 이미지 `python:3.12-slim`(digest 고정)이 들어감.
- 남은 일: fullops의 `[rsi] release` "외부 공개 채널 게시" 문구 확인.
- 상세: [report.md](../tasks/SAR-PLUGIN-GH-RELEASE-001-OPS/qa/report.md)
