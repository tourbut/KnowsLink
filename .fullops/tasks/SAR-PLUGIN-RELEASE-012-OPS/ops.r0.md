---
id: handover-ops
title: SAR-PLUGIN-RELEASE-012-OPS — 로컬 adapter 설치 묶음 0.1.2 게시 준비
status: draft
updated: 2026-12-03
owner: ops
summary: 로컬 adapter 설치 묶음 0.1.2 게시 준비
key: SAR-PLUGIN-RELEASE-012-OPS
role: ops
goal: 로컬 adapter 설치 묶음 0.1.2 게시 준비
base: 3077c2629d8ff09c25123b0aa3209ad4aedbcd4a
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-PLUGIN-RELEASE-012-OPS — 로컬 adapter 설치 묶음 0.1.2 게시 준비

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-03
- From / To: lead(coor) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 게시 **준비**까지 한다.
  - 플러그인 버전을 0.1.1에서 0.1.2로 올린다(`adapters/.claude-plugin/plugin.json` 등 버전이 적힌 곳 전부, 화면에 보이는 설치 명령의 버전 포함).
  - `scripts/package_plugin.py --release`로 새 버전 폴더를 만든다.
  - 서버 `install/`에 올리는 스크립트와 sha256을 만든다.
  - 로컬 검증, qa 보고, 역할 브랜치 커밋.
- 추가 승인이 필요한 행위: 운영 서버 접속·실행(ssh·scp, 실행은 주인), 이미 게시한 0.1.1 폴더 변경(하지 않는다), 새 의존성.
- 근거: ops 보고 `.fullops/tasks/SAR-RECV-SENDER-NAME-DEPLOY-001-OPS/qa/report.md` 34~35행. lead 추천 "Events 병합 뒤 한 번에"(쿠어에게 통지함). 게시 때 주인 승인을 따로 받는다.

## 현재 상황과 확인 근거

- 서버 설치 묶음 `knowslink-state/install/0.1.1`의 plugin.js는 옛 버전이다. main에는 그 뒤로 세 가지가 들어갔다: SDK 2.x(SAR-MCP-STDIO-SDK2-001), 이름 주고받기(SAR-RECV-SENDER-NAME-001), Events(SAR-MCP-EVENT-RECV-001/002).
- 공개 ingress에는 `/install/<semver>/knowslink-*.(ps1|zip)`가 이미 있다(버전이 바뀌어도 그대로 맞는다).
- 새 adapter의 이름 보내기는 relay D106이 배포돼야 동작한다. Events는 D107이 배포돼야 동작한다. 그래서 게시 순서는 D106 → D107 → 0.1.2다. 게시 스크립트는 서버 HEAD가 D107 대상(`3cdab72a`) 이후인지 확인하고, 아니면 중단한다.

## 해야 할 일과 파일 소유권

- [ ] 버전 0.1.2 갱신: plugin.json, 화면·문서의 설치 명령, 버전을 검사하는 시험. 바꾼 파일 목록을 보고한다.
- [ ] `scripts/package_plugin.py --verify`와 `--release`로 0.1.2 묶음을 만든다. 산출물은 커밋하지 않는다. 묶음 해시를 qa에 적는다.
- [ ] 게시 스크립트 `qa/publish-0.1.2.sh`:
  - 사전 점검(서버 HEAD, install/0.1.1 그대로, 0.1.2 없음)
  - 업로드 묶음 sha256 대조 → `install/0.1.2` 배치 → 공개 주소 응답 확인
  - 롤백(0.1.2 폴더 제거는 하지 않고 화면 버전만 되돌리는 방식 등)을 근거와 함께 보고
  - 화면 명령 버전이 relay 코드에 있으면 relay 재배포가 필요하다. 그 경우 D107 다음 배포에 묶는 방법을 제안한다.
- [ ] 로컬에서 새 묶음으로 Claude Code·Codex 설치 시험(가능한 범위)과 Orca 봇 설치 절차를 확인한다.
- [ ] `bash -n`, LF, sha256, qa 보고(40줄 안), lint 통과.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
