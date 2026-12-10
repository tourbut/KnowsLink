---
title: SAR-PLUGIN-GH-RELEASE-001-OPS 검증 보고
status: draft
updated: 2026-12-10
owner: ops
tasks: [SAR-PLUGIN-GH-RELEASE-001-OPS]
summary: 플러그인 게시를 GitHub 릴리스로 옮기고 relay 서버가 해시 검증 뒤 install/<판>/을 가져가게 하기
---

# SAR-PLUGIN-GH-RELEASE-001-OPS 검증 보고

## 고른 설계와 이유

- **주기 확인(10분)**: 웹훅은 공개 수신 경로와 검증 비밀이 새로 필요하다. 주기 확인은 나가는 요청만 있고 비밀값이 없다. 판이 이미 있거나 거부된 상태면 API 호출은 주기당 1회(미인증 한도 60/시간)다.
- **relay 밖 puller**: [pull_plugin.py](../../../../deploy/knowslink/pull_plugin.py), 표준 라이브러리만. relay Go 코드와 `/install:ro`는 그대로다. compose 서비스 `plugin-puller`는 쓰기 마운트 `install/` 하나, 포트·env·비밀 없음, 전용 network, read-only.
- **이미지**: `python:3.12-slim@sha256:5b5fe805…`. 레포 시험(`test_public_config.sh`)이 이미 쓰는 이미지지만 **운영 서버에는 새 이미지**다. 배포 승인 카드에 적을 것.
- **해시 검증**: ① 자산 5개 = `SHA256SUMS` ② `SHA256SUMS` = `main`의 `adapters/releases/<판>.sha256` ③ 태그 커밋이 `main`의 조상(compare API `identical`/`behind`) ④ 설치기 2개의 판·주소·묶음 해시 고정 줄.
- **실패 처리**: 검증 실패(자산 누락 포함)는 `.<판>.failed-<시각>`을 남기고 다시 받지 않는다. 네트워크·HTTP 오류·잘린 다운로드는 `.<판>.pull`을 재사용해 다음 주기에 다시 받는다(일시 장애로 판이 영구히 막히지 않게 지시서보다 좁게 잡았다). 삭제하는 코드는 없다.
- **배포 분리**: [deploy-puller.sh](deploy-puller.sh)는 relay 체크아웃을 옮기지 않고 별도 worktree `/home/shin/deploy/knowslink-puller`에서 puller만 띄운다. 지난 배포 뒤 `main`에 웹 변경이 쌓여 있어, 체크아웃을 옮기면 "HEAD = 실행 중 코드"가 깨진다. 그래서 `beta.sh up`은 puller를 갱신하지 않고, puller 코드 갱신은 이 스크립트를 다시 실행해야 한다(승인 관문).

## 검증

| 항목 | 명령·방법 | 결과 |
|---|---|---|
| puller 시험 12개: 정상, 해시 불일치, main 기록 불일치·없음, 태그 비조상, 이미 있는 판, 자산 누락, 다른 판·서버 고정, 네트워크 실패·잘림, GitHub 미접속, 초안·다른 태그 | `python deploy/knowslink/test_pull_plugin.py` (Windows, `python:3.12-slim`에서 POSIX 권한 0755/0644 포함) | `Ran 12 tests` `OK` 두 곳 |
| compose | `python scripts/check_compose.py` (puller 경계 assert 추가) | `OPS override merges` |
| 한 흐름(로컬 컨테이너) | `package_plugin.py --release` 실제 산출물 → 가짜 GitHub → puller → relay `/install/0.1.4/` | 5파일 sha256 일치(게시된 0.1.4 해시와도 같음), `SHA256SUMS` 404, 기존 `0.1.3` 불변 |
| `deploy-puller.sh` | `bash -n`, CR 0, 로컬 스택 리허설(실제 GitHub API) | check·deploy·갱신·깨진 puller 자동 제거·rollback·잘못된 SHA 거부 모두 기대대로 |
| 실제 자산 다운로드 | 컨테이너에서 공개 레포(`cli/cli`) 자산을 `get()`으로 받음 | 리다이렉트·TLS 정상 |
| 인접 흐름 | `python scripts/package_plugin.py --verify`; `go test ./internal/relay/ -run Install` | exit 0; `ok` |

`deploy-puller.sh` sha256: `181990ff39c5c249777d93b4d07b5a70234f24fe2ef11ecdac3e03acebbafa57` (리허설 뒤 `check` 출력 한 줄만 고침, `bash -n` 재확인)

**못 한 것**: 이 레포의 실제 태그·릴리스 생성과 `gh release create` 실행(승인 밖), 실제 Linux 서버의 폴더 소유권(로컬은 Docker Desktop 바인드 마운트, 배포 스크립트가 `/install` 쓰기를 확인).

## 남은 운영 배포 단계

1. lead가 병합 → `sha256` 대조 → 결정 카드(첫 puller 배포).
2. 승인 뒤 승인된 PC에서 `deploy-puller.sh`를 서버에 올려 `check <main SHA>` → `deploy <main SHA>`. 릴리스가 아직 없으므로 첫 배포는 아무 판도 받지 않는다(`pulled=[]`).
3. 다음 판부터 [plugin-release.md](../../../docs/operations/plugin-release.md) 5절. 배포 전에는 부록 A.

## 승인 카드에 적을 위험

배포 뒤에는 `main` push 권한과 릴리스 생성 권한이 있는 쪽(에이전트 토큰 포함)이 사람 확인 없이 사용자 설치 파일을 게시할 수 있다. 해시 기록 대조는 릴리스 권한만 새는 경우를 막고, 두 권한이 함께 새는 경우는 막지 않는다.

## 산출물

D10·D12·D03: `route.json`의 `deliverables`가 비어 있어 갱신하지 않았다. 운영 절차 정본은 `plugin-release.md`다. 운영자설명서는 실제 배포 때 적는다.

## fullops 쪽 확인 필요

`[rsi] release` 규칙의 "외부 공개 채널 게시 = 사람 승인" 문구(fullops 바이너리 안)는 이번 주인 결정(`autonomy = "agent"`에서 GitHub 릴리스 게시 자동)과 어긋난다. 레포 문서에는 주인 결정을 적었다.
