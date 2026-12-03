---
id: handover-ops
title: SAR-PEER-NAME-DEPLOY-001-OPS — relay 배포 준비 + 설치 묶음 0.1.3 게시 준비
status: draft
updated: 2026-12-03
owner: ops
summary: relay 배포 준비 + 설치 묶음 0.1.3 게시 준비
key: SAR-PEER-NAME-DEPLOY-001-OPS
role: ops
goal: relay 배포 준비 + 설치 묶음 0.1.3 게시 준비
base: ea47db7c4ec802485f0df46f73d22ca61bc5c08c
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-PEER-NAME-DEPLOY-001-OPS — relay 배포 준비 + 설치 묶음 0.1.3 게시 준비

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-03
- From / To: lead(coor) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위:
  - 배포·게시 **준비**만 한다: 스크립트 두 개, 운영 밖 검증, sha256, qa 보고, 역할 브랜치 커밋.
  - 플러그인 버전을 0.1.3으로 올리는 것까지 포함한다(0.1.2 때와 같은 파일들).
- 추가 승인이 필요한 행위: 운영 서버 접속·실행(실행은 주인), ingress·DB 변경. 이번에는 둘 다 필요 없어야 한다. 필요하면 먼저 ask로 묻는다.

## 현재 상황과 확인 근거

- 운영 relay·mcp는 `3cdab72a`(D107), 설치 묶음은 `install/0.1.2`(D108)다.
- 대상은 dispatch 때의 origin/main이다. 3cdab72a 이후 바뀐 것은 다음과 같다.
  - relay(Go) 6개: 이름 해석 규칙, 생성 ID 형식 이름 거절, 문구
  - `web/src/i18n` 1개: relay 이미지에 들어가는 웹 UI면 함께 다시 빌드한다
  - adapters 다수: SAR-ORCA-INSTALL-ERR-001, SAR-PEER-NAME-EVENTS-FIX-001/002
  - docs 1개
  - mcp(Rust)는 바뀌지 않았다. mcp 이미지는 그대로 두는지 확인한다.
- 관련 qa 보고:
  - `.fullops/tasks/SAR-PEER-NAME-EVENTS-FIX-001-DEV/qa/report.md`
  - `.fullops/tasks/SAR-PEER-NAME-EVENTS-FIX-002-DEV/qa/report.md`
  - `.fullops/tasks/SAR-ORCA-INSTALL-ERR-001-DEV/qa/report.md`
- 본으로 쓸 스크립트:
  - `.fullops/tasks/SAR-MCP-EVENT-DEPLOY-001-OPS/qa/deploy-3cdab72a.sh`
  - `.fullops/tasks/SAR-PLUGIN-RELEASE-012-OPS/qa/publish-0.1.2.sh`
  - D104·D106의 교훈을 따른다: 이미지 이름 정규화, 같은 종류 id 비교, 공개 경로는 ingress 정규식 확인.

## 해야 할 일

- [ ] `qa/deploy-<대상8자>.sh`를 만든다(relay만 교체, mcp 무변화를 확인).
  - 사전 점검: HEAD=3cdab72a, 변경 목록 정확 대조
  - 백업 → 롤백 태그 → 교체
  - 검사: local·public, webui·skills·contacts 401·events 401 유지
  - 상태 전후 비교 → rollback 모드
- [ ] 버전을 0.1.3으로 올리고 묶음을 만든다(`--verify`·`--release`, 두 번 같은 해시). `qa/publish-0.1.3.sh`의 사전 점검은 서버 HEAD가 이번 대상의 조상인지 확인한다. 0.1.2·0.1.1은 건드리지 않는다.
- [ ] 로컬 compose(containerd)로 새 relay 기동 → 롤백을 확인한다. 이번에 만든 자원만 지운다.
- [ ] qa 보고(40줄 안)에 쓸 것: 두 스크립트 경로·sha256, 묶음 3파일 해시, 주인 실행 순서(배포 → 게시 → 각 PC 재설치: Orca 봇은 설치본 node로 `orca install`, Claude Code·Codex는 0.1.3 설치기), D12 한 줄.
- [ ] `bash -n`, LF, lint 통과.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
