---
id: handover-ops
title: SAR-MCP-RUST-DEPLOY-001-OPS — Rust MCP 분리 운영 배포 스크립트·sha256·롤백을 준비한다(실행은 주인)
status: draft
updated: 2026-12-02
owner: ops
summary: Rust MCP 분리 운영 배포 스크립트·sha256·롤백을 준비한다(실행은 주인)
key: SAR-MCP-RUST-DEPLOY-001-OPS
role: ops
goal: Rust MCP 분리 운영 배포 스크립트·sha256·롤백을 준비한다(실행은 주인)
base: dff969ef0299770efba064a53fe660e69e0a5098
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-MCP-RUST-DEPLOY-001-OPS — Rust MCP 분리 운영 배포 스크립트·sha256·롤백을 준비한다(실행은 주인)


현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-02
- From / To: lead(coor) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 배포 **준비**만(D100 계획의 과제 4). 스크립트 작성, `deploy/knowslink/` 아래 배포 도구 수정(beta.sh의 mcp 기동 등), 운영 밖 검증(문법·dry-run·로컬 compose), sha256, 역할 브랜치 커밋.
- 추가 승인이 필요한 행위: 운영 서버 접속·실행(ssh·scp 포함, 실행은 주인), Tunnel·DNS·방화벽 설정을 운영에서 바꾸는 일, DB 마이그레이션, 데이터 정리. 운영 `.env` 변경은 스크립트가 하되 주인이 실행한다.
- 상위 의도: `docs/planning/intents/SAR-MCP-RUST-001.md` — `배포 구성 변화`, `롤백`

## 현재 상황과 확인 근거

- 운영: `knowslink-relay-01`, `a3778848`(SAR-GRANT-UX-DEPLOY-001-OPS, 2026-12-01). 직전 배포 기록·스크립트: `.fullops/tasks/SAR-GRANT-UX-DEPLOY-001-OPS/qa/report.md`, `deploy-a3778848.sh`.
- 대상: dispatch 때 origin/main. 제품 변경: Rust MCP 분리(과제 1 `dfad277`, 과제 2 `b552b05`, 둘 다 보안 리뷰 accept), Dots 안내 제거 `72c5ade`, 통합 테스트 수정 `8a64fe2`, `/web/api` `e8773d9`. `web/` React 소스는 아직 이미지에 들어가지 않는다(WIRE 전).
- 과제 2 보고(`.fullops/tasks/SAR-MCP-RUST-SVC-001-DEV/qa/report.md`): `mcp/Dockerfile`(distroless nonroot), compose `mcp` 서비스·`mcp-internal` 망·relay 별칭 `relay-internal`, ingress 첫 규칙 `/mcp → mcp:8090`, 운영 env `KNOWSLINK_MCP_INTERNAL_SECRET`(`openssl rand -hex 32`, relay·mcp 같은 값), **`beta.sh up`이 relay만 올리므로 mcp 기동 추가 필요**, 롤백 = ingress 첫 `/mcp` 규칙 삭제 + `docker compose stop mcp`.
- 이번엔 `Dockerfile`·compose·deploy·tunnel이 바뀐다. 지난 스크립트의 "infra 무변경" 사전 점검은 이번 변경 목록과 대조하는 점검으로 바꾼다.

## 적용 기준과 예외

- D12 운영 절차, 공통 보안 규칙. 비밀값·URL·key·본문은 출력하지 않는다(이름·수·시각·불리언만). 새 비밀은 서버에서 만들어 `.env`에 0600으로 더하고, 이미 있으면 그대로 둔다.

## 먼저 읽을 문서

- `.fullops/guide/roles/ops.md`, D12
- 위 두 보고서와 스크립트, `deploy/knowslink/beta.sh`, `compose.ops.yaml`, `tunnel/public-ingress.yml`, `verify.py`, `test_public_config.sh`

## 해야 할 일과 파일 소유권

- [ ] 운영 ingress가 어떻게 적용되는지(D12, 서버 로컬 설정 vs 원격 관리) 확인하고 `/mcp` 규칙 반영 방법을 정한다. 원격 관리(대시보드)라 스크립트로 못 하면 주인이 할 단계로 적는다.
- [ ] `beta.sh`가 `mcp` 서비스를 빌드·기동·중지하도록 고친다(relay만 올리던 경로). `verify.py`에 mcp 확인(헬스, `/mcp` 블랙박스 몇 개: 토큰 없음 401 + `WWW-Authenticate`, 지원 외 버전 `-32022`, 내부 리스너가 ingress 망에서 안 닿음)을 더한다.
- [ ] 배포 스크립트 `qa/deploy-<대상8자>.sh`: 사전 점검(HEAD=a3778848, 깨끗함, 변경 목록 대조) → 비밀 준비(없을 때만 생성·추가) → 백업 → rollback 태그(relay·migrate) → 배포(relay+mcp) → ingress 반영 → verify(local·public·redis·mcp) → 상태 확인(지난번과 같은 읽기 전용) → 롤백 한 줄(두 단계: ingress `/mcp` 되돌림+mcp stop, 필요 시 `beta.sh deploy a3778848`).
- [ ] 로컬 Docker로 compose 전체 기동 → 블랙박스 시험을 Rust 대상으로 통과 → 롤백 절차(ingress 되돌림 뒤 Go `/mcp`로 같은 시험 통과) 확인. 끝나면 Docker 자원을 **이번에 만든 것만** 지운다(`docker volume prune` 같은 범위 없는 정리 금지).
- [ ] `bash -n`, sha256, qa 보고(40줄 안): 대상 SHA, 로컬 검증 발췌, 롤백 확인, 스크립트 경로·sha256, 주인 실행 명령(서버 업로드 포함), 주인이 손으로 할 단계(있으면).

## 완료 기준과 검증

- 스크립트·보고 커밋, 로컬 블랙박스 Rust·롤백 두 결과 발췌(최대 5줄), `fullops lint --from <base>` 통과.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

스크립트를 쓰고 운영 밖 검증까지만 한다. 스크립트 경로와 sha256을 완료 보고에 적는다. lead가 병합 뒤 대조하고 쿠어를 거쳐 주인 승인·실행을 받는다.

#### 배포 뒤 확인

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay | 배포본 | 대상 SHA(스크립트 출력) | 주인 실행 뒤 채움 |
| mcp(Rust) | 배포본 | 대상 SHA, 이미지 digest | 주인 실행 뒤 채움 |
| Grok Bot·Claude·Orca 원격 MCP | 설치본(원격 연결) | 변경 없음(같은 `/mcp`, 재연결 불필요) | 배포 뒤 쿠어 실왕복 |

## 갱신할 산출물

- D12(Rust mcp 서비스 운영 절)

## 기대 산출물

- 배포 도구 수정, 배포 스크립트, qa 보고, D12.

## 제약·협업·후속

- 범위 밖: 제품 코드 수정, 운영 접속.
- web이 Astryx UI 리뷰를 받는 중이고 이후 WIRE에서 Dockerfile을 바꾼다. 이번 배포에는 들어가지 않는다.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
