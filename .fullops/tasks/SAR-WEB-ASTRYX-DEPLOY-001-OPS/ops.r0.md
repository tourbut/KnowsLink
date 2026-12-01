---
id: handover-ops
title: SAR-WEB-ASTRYX-DEPLOY-001-OPS — Astryx 웹 UI 운영 배포 스크립트·sha256·롤백을 준비한다(실행은 주인)
status: draft
updated: 2026-12-02
owner: ops
summary: Astryx 웹 UI 운영 배포 스크립트·sha256·롤백을 준비한다(실행은 주인)
key: SAR-WEB-ASTRYX-DEPLOY-001-OPS
role: ops
goal: Astryx 웹 UI 운영 배포 스크립트·sha256·롤백을 준비한다(실행은 주인)
base: 3f9b9ceadb6c22f193544b04764d42619069f59c
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-WEB-ASTRYX-DEPLOY-001-OPS — Astryx 웹 UI 운영 배포 스크립트·sha256·롤백을 준비한다(실행은 주인)

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-02
- From / To: lead(coor) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 배포 **준비**만. 스크립트 작성, `deploy/knowslink/` 아래 배포 도구 수정(필요하면), 운영 밖 검증(문법·로컬 compose), sha256, 역할 브랜치 커밋.
- 추가 승인이 필요한 행위: 운영 서버 접속·실행(ssh·scp 포함, 실행은 주인), Tunnel·DNS 변경, DB 마이그레이션, 데이터 정리. 운영 `.env` 변경은 스크립트가 하되 주인이 실행한다.
- 상위 의도: `.fullops/docs/planning/intents/SAR-WEB-ASTRYX-001.md` — 구조 3·6, 2026-12-01 변경 절(`KNOWSLINK_WEB_UI=1`일 때만 새 UI, 끄는 것이 롤백)

## 현재 상황과 확인 근거

- 운영: `knowslink-relay-01`, `20513fa5`(Rust MCP 분리, 2026-12-02). 직전 기록·스크립트: `.fullops/tasks/SAR-MCP-RUST-DEPLOY-001-OPS/qa/report.md`, `deploy-20513fa5.sh`. 이 스크립트를 본으로 쓴다.
- 대상: dispatch 때 origin/main. 20513fa5 이후 infra 변경은 `Dockerfile`(Node 빌드 단계, `-tags webui`)뿐이다. 제품 변경: Astryx API·UI·WIRE·FIX·LOW(모두 병합, 보안 리뷰 accept).
- 새 UI는 relay env `KNOWSLINK_WEB_UI=1`일 때만 켜진다(비어 있거나 0이면 기존 템플릿). compose가 이 env를 relay에 넘기는지 확인하고, 안 넘기면 넘기도록 고친다.
- D102 실행에서 배운 것(꼭 반영): 서버에 cloudflared 실행 파일이 없다(컨테이너만). `sort`는 `LC_ALL=C`로 고정. 실패 지점마다 `ERROR:` 문구(ERR trap + errtrace, 의도된 0건 `grep -c`는 `|| true`). 서버의 첫 Rust 빌드는 약 2분 걸렸다.

## 적용 기준과 예외

- D12 운영 절차, 공통 보안 규칙. 비밀값·URL·key·본문은 출력하지 않는다(이름·수·시각·불리언만).

## 먼저 읽을 문서

- `.fullops/guide/roles/ops.md`, D12
- 위 보고서·스크립트, `Dockerfile`, `compose.yaml`, `deploy/knowslink/beta.sh`, `compose.ops.yaml`, `verify.py`, `internal/relay`에서 `KNOWSLINK_WEB_UI`를 읽는 곳

## 해야 할 일과 파일 소유권

- [ ] 배포 스크립트 `qa/deploy-<대상8자>.sh`: 사전 점검(HEAD=20513fa5, 깨끗함, infra 변경 목록 대조, 디스크) → 백업 → rollback 태그 → relay 배포(Node 단계 포함 빌드) → `.env`를 백업한 뒤 `KNOWSLINK_WEB_UI=1`을 0600으로 넣는다(없으면 추가, 있으면 교체) → relay 재기동 → verify(local·public·mcp) + 새 UI 확인(`/`가 새 앱 셸을 주는지, CSP 헤더 `script-src 'self'`, `/web/api` 하나가 기대 응답) → 상태 전후 비교 → 롤백 명령 출력.
- [ ] 롤백 두 단계: ① `KNOWSLINK_WEB_UI`를 끄고 relay 재기동(이미지 그대로, 템플릿 복귀) ② 필요할 때만 `beta.sh deploy 20513fa5`. ingress는 바꾸지 않는다.
- [ ] 로컬 Docker로 compose 기동 → 켠 상태 확인 → 끈 상태로 템플릿 복귀 확인. 끝나면 **이번에 만든 Docker 자원만** 지운다(범위 없는 `prune` 금지).
- [ ] `bash -n`, sha256(LF), qa 보고(40줄 안): 대상 SHA, 로컬 검증 발췌, 롤백 확인, 스크립트 경로·sha256, 주인 실행 명령.

## 완료 기준과 검증

- 스크립트·보고 커밋, 로컬 켬·끔 두 결과 발췌(최대 5줄), `fullops lint --from <base>` 통과.

### UI 작업의 디자인 기준과 검증

해당 없음(UI는 이미 designer 재확인 accept).

### 운영 배포 작업

스크립트를 쓰고 운영 밖 검증까지만 한다. 스크립트 경로와 sha256을 완료 보고에 적는다. lead가 병합 뒤 대조하고 쿠어를 거쳐 주인 승인·실행을 받는다.

#### 배포 뒤 확인

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay(새 웹 UI) | 배포본 | 대상 SHA | 주인 실행 뒤 채움 |
| mcp(Rust) | 배포본 | 20513fa5 그대로 | 재시작 0 확인 |
| 웹 화면(한·영, 라이트·다크, 로그인·연결·grant) | 배포본 | 대상 SHA | 배포 뒤 쿠어 확인 |

## 갱신할 산출물

- D12(웹 UI 전환·롤백 절)

## 기대 산출물

- 배포 스크립트, qa 보고, D12, 필요하면 compose env 한 줄.

## 제약·협업·후속

- 범위 밖: 제품 코드 수정, 운영 접속. 제품 코드에 문제가 보이면 고치지 말고 보고한다.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
