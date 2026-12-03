---
id: handover-ops
title: SAR-RECV-SENDER-NAME-DEPLOY-001-OPS — 보낸 쪽 이름·이름으로 보내기 운영 배포 준비(relay+mcp)
status: draft
updated: 2026-12-03
owner: ops
summary: 보낸 쪽 이름·이름으로 보내기 운영 배포 준비(relay+mcp)
key: SAR-RECV-SENDER-NAME-DEPLOY-001-OPS
role: ops
goal: 보낸 쪽 이름·이름으로 보내기 운영 배포 준비(relay+mcp)
base: a55cc2c739176754d0eb3163f1ac69156eb1ed26
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-RECV-SENDER-NAME-DEPLOY-001-OPS — 보낸 쪽 이름·이름으로 보내기 운영 배포 준비(relay+mcp)

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-03
- From / To: lead(coor) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 배포 **준비**만 한다. 스크립트, 운영 밖 검증(로컬 compose), sha256, qa 보고, 역할 브랜치 커밋.
- 추가 승인이 필요한 행위: 운영 서버 접속·실행(ssh·scp 포함, 실행은 주인), ingress·DB 변경.

## 현재 상황과 확인 근거

- 운영: `d54a1082`. relay는 `cb5ad3be` 이미지, mcp는 Skills 이미지다(D104 r3 성공).
- 대상: dispatch 때의 origin/main. 병합된 SAR-RECV-SENDER-NAME-001-DEV(`958c6480`, 보안 리뷰 accept)를 포함한다. 보고 `.fullops/tasks/SAR-RECV-SENDER-NAME-001-DEV/qa/report.md` 25~37행에 따르면 relay 이미지(원격 받기 `senders`, status `contacts`, `GET /v1/contacts?names=1`)와 mcp 이미지(tools/list 설명) 둘 다 바뀐다.
- relay를 로컬 adapter보다 먼저 배포해야 이름 보내기가 된다. 로컬 adapter 재설치는 주인 PC 작업이므로 방법만 보고한다.
- 본으로 쓸 스크립트:
  - `.fullops/tasks/SAR-MCP-SKILLS-DEPLOY-001-OPS/qa/deploy-d54a1082-r3.sh`(containerd 저장소의 이미지 이름·id 처리, 태그 없는 이름 정규화)
  - `.fullops/tasks/SAR-WEB-ASTRYX-DEPLOY-001-OPS/qa/deploy-cb5ad3be.sh`(relay 재빌드)
  - D104에서 r1·r2가 이미지 id 비교 때문에 실패한 교훈을 따른다.

## 해야 할 일과 파일 소유권

- [ ] `qa/deploy-<대상8자>.sh`:
  - 사전 점검: HEAD=d54a1082, 깨끗함, 변경 목록 정확 대조, 디스크.
  - 백업 → relay·mcp 롤백 태그 → 체크아웃 → relay·mcp 빌드·교체 → verify(local·mcp·public, webui on, skills on 유지).
  - 새 기능 확인은 인증 없이 확인할 수 있는 범위로 한다(예: `/v1/contacts?names=1` 401 경로).
  - 끝으로 상태 전후 비교와 롤백 명령을 낸다.
- [ ] 롤백: relay·mcp를 직전 이미지 태그로 되돌리고 체크아웃을 d54a1082로 되돌린다.
- [ ] 로컬 Docker(containerd 저장소)에서 새 이미지 기동 → 롤백 확인. 이번에 만든 자원만 지운다(범위 없는 `prune` 금지).
- [ ] `bash -n`, LF, sha256, qa 보고(40줄 안, 주인 실행 명령과 로컬 adapter 재설치 방법 포함), D12 한 줄.

## 완료 기준과 검증

- 스크립트·보고 커밋, `fullops lint --from <base>` 통과, 완료 보고에 스크립트 경로·sha256.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
