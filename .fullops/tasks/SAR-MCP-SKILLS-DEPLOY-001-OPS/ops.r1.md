---
id: handover-ops
title: "SAR-MCP-SKILLS-DEPLOY-001-OPS — D104 실행 실패 수정(롤백 태그·이미지 비교를 containerd 저장소에서 성립하게)"
status: draft
updated: 2026-12-03
owner: ops
summary: "D104 실행 실패 수정(롤백 태그·이미지 비교를 containerd 저장소에서 성립하게)"
key: SAR-MCP-SKILLS-DEPLOY-001-OPS
role: ops
goal: "D104 실행 실패 수정: 145행 docker tag \"$MCP_IMAGE\"가 No such image(서버는 containerd 이미지 저장소라 컨테이너 .Image id 359474eb와 docker images id a2d9eba6이 다름). 롤백 태그를 이미지 이름(knowslink-mcp:latest, 직전 스크립트 deploy-cb5ad3be.sh 187행 방식) 기준으로 잡고, 88행 '옛 이미지 그대로' 비교·롤백 모드의 이미지 일치 검사도 containerd에서 성립하는 방식(예: 태그 전후 같은 이름의 id끼리 비교, 또는 Config.Image+이미지 inspect id)으로 고친다. 운영은 바뀌지 않았다(HEAD cb5ad3be, 백업 cb5ad3be-20261203T021002Z.dump 생성됨). 실행 출력은 D:/workspace/KnowsLink/.devtools/d104-deploy-output.txt(값 출력 금지). 로컬 Docker는 containerd 저장소가 아닐 수 있으니 두 저장소 모두에서 성립하는 근거를 보고한다. 새 스크립트명·sha256·bash -n·qa 보고 갱신·lint 통과."
base: d10a55dc0bfc97529914da730eaa401b5f6019d2
route: direct
from: lead
round: 1
budget: 2
test_level: lite
parallel: on
---
# SAR-MCP-SKILLS-DEPLOY-001-OPS — D104 실행 실패 수정(롤백 태그·이미지 비교를 containerd 저장소에서 성립하게)

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-03
- From / To: lead(coor) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 배포 스크립트 수정, 로컬 Docker 검증, sha256, qa 보고 갱신, 역할 브랜치 커밋. 주인 실행 승인(D104)은 받았고 고친 스크립트는 쿠어가 다시 실행한다.
- 추가 승인이 필요한 행위: 운영 서버 접속·실행(ssh·scp 포함), ingress·DB 변경.

## 현재 상황과 확인 근거

- D104 실행(쿠어 msg_67363a769f4a): 점검과 백업(`cb5ad3be-20261203T021002Z.dump`)은 통과했다. 그 뒤 `deploy-d54a1082.sh` 145행 `docker tag "$MCP_IMAGE" "$TAG"`에서 `No such image: sha256:359474eb…`로 멈췄다. 운영은 바뀌지 않았다(HEAD cb5ad3be 깨끗함, mcp Up healthy, 공개 /mcp GET 405).
- 원인 추정: 서버는 containerd 이미지 저장소다. 그래서 `docker inspect -f '{{.Image}}' knowslink-mcp-1`(359474eb, config id)과 `docker images`의 `knowslink-mcp:latest` id(a2d9eba6)가 다르다.
- 전체 출력: `D:/workspace/KnowsLink/.devtools/d104-deploy-output.txt`. 값(비밀·URL)은 옮기지 않는다.
- 직전 스크립트 `.fullops/tasks/SAR-WEB-ASTRYX-DEPLOY-001-OPS/qa/deploy-cb5ad3be.sh` 187행은 이미지 이름(`knowslink-$name`)으로 태그했고 운영에서 성공했다.

## 해야 할 일과 파일 소유권

- [ ] 롤백 태그를 이미지 이름 기준(`knowslink-mcp:latest` → `$TAG`)으로 잡는다. 그 이름이 실행 중 컨테이너의 이미지와 같은지는 containerd·기존 저장소 모두에서 성립하는 방식으로 확인하거나, 확인할 수 없으면 근거를 보고한다.
- [ ] 88행 "옛 이미지 그대로" 비교, 롤백 모드의 이미지 일치 검사, 상태 전후 비교도 같은 기준으로 고친다(같은 종류의 id끼리 비교).
- [ ] 서버 상태 전제를 다시 확인한다. HEAD cb5ad3be와 이미 만든 백업은 재실행 때 문제가 없어야 한다(같은 이름 백업·태그가 이미 있으면 덮지 말고 처리 방식을 보고).
- [ ] 새 스크립트 `qa/deploy-d54a1082.sh`를 고치거나 새 이름으로 만든다. `bash -n`, LF, sha256, 로컬 Docker 새 mcp·롤백 재확인(가능하면 containerd 저장소 설정으로), 이번 자원만 정리, qa 보고 갱신(40줄 안).

## 완료 기준과 검증

- 스크립트·보고 커밋, `fullops lint --from <base>` 통과, 완료 보고에 스크립트 경로·sha256.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
