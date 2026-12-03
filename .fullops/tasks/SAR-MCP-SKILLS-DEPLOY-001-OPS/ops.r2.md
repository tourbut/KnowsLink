---
id: handover-ops
title: "SAR-MCP-SKILLS-DEPLOY-001-OPS — D104 r2 실패 수정(r3): 컨테이너 Config.Image가 태그 없는 knowslink-mcp"
status: draft
updated: 2026-12-03
owner: ops
summary: "D104 r2 실패 수정(r3): 컨테이너 Config.Image가 태그 없는 knowslink-mcp"
key: SAR-MCP-SKILLS-DEPLOY-001-OPS
role: ops
goal: "D104 r2 실패 수정(r3): 컨테이너 Config.Image가 태그 없는 knowslink-mcp"
base: f098ed26822f29ecefe4ed6e3ce171d95ca84b81
route: direct
from: lead
round: 2
budget: 2
test_level: lite
parallel: on
---
# SAR-MCP-SKILLS-DEPLOY-001-OPS — D104 r2 실패 수정(r3): 컨테이너 Config.Image가 태그 없는 knowslink-mcp

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-03
- From / To: lead(coor) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `deploy-d54a1082-r2.sh`를 고친 r3 작성, 로컬 검증, sha256, qa 보고 갱신, 역할 브랜치 커밋. 주인 실행 승인(D104)은 유효하다.
- 추가 승인이 필요한 행위: 운영 서버 접속·실행(ssh·scp 포함).

## 현재 상황과 확인 근거

- r2 실행(쿠어 msg_994210009e8d): 서버 sha256 일치, "change list matches (11 files…)" 다음에 `ERROR: mcp container is not from knowslink-mcp:latest`. 운영 변경 없음(HEAD cb5ad3be).
- 서버 값(이름만): `docker inspect knowslink-mcp-1`의 `Config.Image`=`knowslink-mcp`(태그 없음, compose가 기록). `.Image`=config digest 359474eb, `docker image inspect knowslink-mcp:latest` Id=a2d9eba6. 저장소 드라이버 overlayfs, driver-type `io.containerd.snapshotter.v1`.
- 출력 전문: `D:/workspace/KnowsLink/.devtools/d104r2-deploy-output.txt`(값 출력 금지).

## 해야 할 일과 파일 소유권

- [ ] `Config.Image` 비교에서 `knowslink-mcp`와 `knowslink-mcp:latest`를 같은 이름으로 받는다(태그 없는 이름은 `:latest`로 정규화). 다른 이름이면 지금처럼 중단한다.
- [ ] r2 스크립트의 다른 이름 비교·롤백 경로에도 같은 정규화를 적용한다. 서버의 다음 단계(태그, id 비교, 이미 있는 r2 작업 폴더·백업·롤백 태그)에서 또 막힐 곳이 있는지 r2 출력 전문을 근거로 끝까지 점검한다. 이번 실패는 이름 비교 한 줄에서 났다.
- [ ] 로컬 compose로 컨테이너 `Config.Image`가 태그 없이 기록되는지 재현해서 확인한다.
- [ ] 새 파일 `qa/deploy-d54a1082-r3.sh`를 만든다. `bash -n`, LF, sha256, qa 보고 갱신(40줄 안), lint 통과.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
