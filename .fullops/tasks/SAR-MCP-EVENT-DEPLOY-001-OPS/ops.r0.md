---
id: handover-ops
title: "SAR-MCP-EVENT-DEPLOY-001-OPS — MCP Events 운영 배포 준비(relay+mcp, D106 뒤)"
status: draft
updated: 2026-12-03
owner: ops
summary: "MCP Events 운영 배포 준비(relay+mcp, D106 뒤)"
key: SAR-MCP-EVENT-DEPLOY-001-OPS
role: ops
goal: "MCP Events 운영 배포 준비(relay+mcp, D106 뒤)"
base: 3cdab72a84ec2540e54203951d4fda9481cfcb4b
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-MCP-EVENT-DEPLOY-001-OPS — MCP Events 운영 배포 준비(relay+mcp, D106 뒤)

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-03
- From / To: lead(coor) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 배포 **준비**만 한다. 스크립트, 운영 밖 검증(로컬 compose, containerd 저장소), sha256, qa 보고, 역할 브랜치 커밋.
- 추가 승인이 필요한 행위: 운영 서버 접속·실행(ssh·scp, 실행은 주인), ingress·DB 변경. 이번 변경에는 ingress·DB가 필요 없어야 한다(필요하면 먼저 ask).
- 근거: 주인 결정 D105(지금 구현, 배포는 주인 승인).

## 현재 상황과 확인 근거

- 이 배포의 전제 운영 상태는 `2e52e6bbaff8ad67adc7135eaa64bf51bdb053a4`다(D106 r2: 이름 주고받기 + ingress `/v1/contacts`). D106 실행은 아직 주인 쪽에서 기다리는 중이다. 그래서 스크립트 사전 점검이 HEAD=2e52e6bb를 요구하고, 아니면 중단해야 한다.
- 대상: dispatch 때의 origin/main. Events 병합 `7538edeb`와 low 수정 `ec84cba4`를 포함한다.
- 2e52e6bb..origin/main의 `.fullops/` 밖 변경 17개는 `adapters/` 5개, `internal/relay/` 11개, `mcp/src/` 2개다. 운영에 영향이 있는 것은 relay·mcp 이미지다. adapters는 로컬 설치 묶음으로 따로 나간다. 스크립트가 이 목록을 정확히 대조한다.
- 본으로 쓸 스크립트:
  - `.fullops/tasks/SAR-RECV-SENDER-NAME-DEPLOY-001-OPS/qa/deploy-a55cc2c7-r2.sh`(대상 SHA 인자, containerd 이미지 이름·id 처리, 롤백 태그)
  - `.fullops/tasks/SAR-MCP-SKILLS-DEPLOY-001-OPS/qa/deploy-d54a1082-r3.sh`
- D104·D106의 교훈을 따른다:
  - 이미지 이름은 태그 없는 이름을 `:latest`로 정규화한다.
  - id는 같은 종류끼리 비교한다.
  - 공개 경로는 ingress 정규식에 있는지 먼저 확인한다.
- 새 엔드포인트 `POST /internal/mcp/events/stream`은 내부망 전용이라 ingress에 넣지 않는다. 공개 `/mcp`로 들어오는 Events 요청은 Rust 셸이 내부로 넘긴다.

## 해야 할 일과 파일 소유권

- [ ] `qa/deploy-<대상8자>.sh`의 흐름:
  - 사전 점검(HEAD=2e52e6bb, 깨끗함, 변경 목록 대조, Config.Image 이름, 디스크)
  - 백업 → relay·migrate·mcp 롤백 태그 → 체크아웃 → 빌드·교체
  - 검사: local·mcp·public, webui on, skills on, `/v1/contacts` 무토큰 401 유지, Events 확인
  - 상태 전후 비교 → 롤백 명령 출력
  - Events 확인은 인증 없이 되는 범위로 한다. 예: `server/discover`에 events 확장 광고, 무토큰 `events/stream` 401. 기대값은 로컬에서 먼저 확인한다.
- [ ] 롤백: 이미지 태그를 되돌리고 체크아웃을 2e52e6bb로 되돌린다.
- [ ] 로컬 Docker에서 새 이미지 기동 → Events 검사 → 롤백 확인. 이번에 만든 자원만 이름으로 지운다(범위 없는 `prune` 금지).
- [ ] `bash -n`, LF, sha256, qa 보고(40줄 안, 주인 실행 명령 포함), D12 한 줄.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
