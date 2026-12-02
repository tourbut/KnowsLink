---
id: handover-ops
title: SAR-MCP-SKILLS-DEPLOY-001-OPS — MCP Skills 운영 배포 스크립트·sha256·롤백을 준비한다(실행은 주인)
status: draft
updated: 2026-12-02
owner: ops
summary: MCP Skills 운영 배포 스크립트·sha256·롤백을 준비한다(실행은 주인)
key: SAR-MCP-SKILLS-DEPLOY-001-OPS
role: ops
goal: MCP Skills 운영 배포 스크립트·sha256·롤백을 준비한다(실행은 주인)
base: 011db38eabae7cf2500946c28af2cf8caaeb5e38
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-MCP-SKILLS-DEPLOY-001-OPS — MCP Skills 운영 배포 스크립트·sha256·롤백을 준비한다(실행은 주인)

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-02
- From / To: lead(coor) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 배포 **준비**만. 스크립트 작성, 필요하면 `deploy/knowslink/` 배포 도구 수정, 운영 밖 검증(문법·로컬 compose), sha256, 역할 브랜치 커밋.
- 추가 승인이 필요한 행위: 운영 서버 접속·실행(ssh·scp 포함, 실행은 주인), ingress·Tunnel·DNS 변경, DB 마이그레이션, 데이터 정리.
- 근거: 쿠어 msg_e8349a2ba080(2026-12-02) "Skills만 먼저 따로 배포". 상위 의도 `.fullops/docs/planning/intents/SAR-MCP-SKILLS-SDK-001.md`

## 현재 상황과 확인 근거

- 운영: `knowslink-relay-01`, `cb5ad3be`(Astryx 웹 UI, D103 2026-12-02). 직전 기록·스크립트: `.fullops/tasks/SAR-WEB-ASTRYX-DEPLOY-001-OPS/qa/`(`deploy-cb5ad3be.sh`), `.fullops/tasks/SAR-MCP-RUST-DEPLOY-001-OPS/qa/`(`deploy-20513fa5.sh`). 이 둘을 본으로 쓴다.
- 대상: dispatch 때 origin/main. Skills 병합 `c8a9edd0`(SAR-MCP-SKILLS-001-DEV, 보안 리뷰 accept). cb5ad3be 이후 변경은 `mcp/` 트리(Skills, `mcp/skills/knowslink/SKILL.md`, `mcp/Dockerfile` 1줄, Cargo 의존 `sha2`)와 Go 블랙박스 시험 파일뿐이다. relay 코드·compose·ingress는 바뀌지 않는다. 스크립트가 변경 목록을 정확히 대조한다(그 사이 다른 병합이 있으면 목록에 맞게 반영하고 보고).
- 그러므로 relay는 다시 빌드하지 않거나, 하더라도 같은 동작이어야 한다. mcp 이미지만 바꾸는 쪽을 추천한다(relay 재시작 없이). 판단 근거를 보고한다.
- D102·D103에서 배운 것: 서버에 cloudflared 실행 파일 없음(컨테이너만), `LC_ALL=C sort`, 실패 지점마다 `ERROR:` 문구(ERR trap + errtrace, 의도된 0건 `grep -c`는 `|| true`), 서버 Rust 빌드는 캐시가 있으면 빠르다.

## 적용 기준과 예외

- D12 운영 절차, 공통 보안 규칙. 비밀값·URL·key·본문은 출력하지 않는다(이름·수·시각·불리언만).

## 먼저 읽을 문서

- `.fullops/guide/roles/ops.md`, D12
- 위 두 스크립트·보고, `deploy/knowslink/beta.sh`, `verify.py`, `.fullops/tasks/SAR-MCP-SKILLS-001-DEV/qa/report.md`

## 해야 할 일과 파일 소유권

- [ ] 배포 스크립트 `qa/deploy-<대상8자>.sh`: 사전 점검(HEAD=cb5ad3be, 깨끗함, 변경 목록 대조, 디스크) → 백업 → mcp rollback 태그(현재 mcp 이미지) → 체크아웃 → mcp 빌드·교체(relay 영향 최소) → verify(local·mcp·public, webui on 유지) + Skills 확인(Skills를 선언한 modern 요청에서 `skills/list`가 knowslink 스킬을 주고, 선언하지 않은 요청은 이전과 같음 — 인증 없이 확인할 수 있는 범위로, 안 되면 401 경로까지만) → 상태 전후 비교 → 롤백 명령 출력.
- [ ] 롤백: mcp를 직전 이미지 태그로 되돌리기(필요하면 체크아웃도 cb5ad3be로). ingress는 바꾸지 않는다.
- [ ] `verify.py`에 Skills 검사 추가가 필요하면 한다.
- [ ] 로컬 Docker로 새 mcp 기동 → Skills 확인 → 롤백 뒤 이전 동작 확인. 끝나면 **이번에 만든 Docker 자원만** 지운다(범위 없는 `prune` 금지).
- [ ] `bash -n`, sha256(LF), qa 보고(40줄 안): 대상 SHA, 로컬 검증 발췌, 롤백 확인, 스크립트 경로·sha256, 주인 실행 명령.

## 완료 기준과 검증

- 스크립트·보고 커밋, 로컬 새 mcp·롤백 두 결과 발췌(최대 5줄), `fullops lint --from <base>` 통과.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

스크립트를 쓰고 운영 밖 검증까지만 한다. 스크립트 경로와 sha256을 완료 보고에 적는다. lead가 병합 뒤 대조하고 쿠어를 거쳐 주인 승인·실행을 받는다.

#### 배포 뒤 확인

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| mcp(Rust, Skills) | 배포본 | 대상 SHA, 새 이미지 digest | 주인 실행 뒤 채움 |
| relay·웹 UI | 배포본 | cb5ad3be 동작 그대로 | 재시작·오류 0, webui on 유지 |
| Claude Code의 Skills 선언·수신 | 설치본(원격 연결) | 변경 없음 | 배포 뒤 쿠어 확인 |

## 갱신할 산출물

- D12(Skills 배포·롤백 한 줄)

## 기대 산출물

- 배포 스크립트, qa 보고, D12, 필요하면 verify.py.

## 제약·협업·후속

- 범위 밖: 제품 코드 수정, 운영 접속. dev가 `adapters/`(로컬 SDK 2.x)를 동시에 작업 중이다. 이번 배포 대상에 adapters 변경이 섞이면 목록에 넣되 운영 영향 없음을 확인해 보고한다.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
