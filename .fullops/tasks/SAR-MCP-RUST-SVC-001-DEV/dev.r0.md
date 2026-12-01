---
id: handover-dev
title: SAR-MCP-RUST-SVC-001-DEV — Rust rmcp MCP 서비스와 배포 구성을 만들어 블랙박스 호환 시험을 수정 없이 통과시킨다
status: draft
updated: 2026-12-01
owner: dev
summary: Rust rmcp MCP 서비스와 배포 구성을 만들어 블랙박스 호환 시험을 수정 없이 통과시킨다
key: SAR-MCP-RUST-SVC-001-DEV
role: dev
goal: Rust rmcp MCP 서비스와 배포 구성을 만들어 블랙박스 호환 시험을 수정 없이 통과시킨다
base: 503db15cfa846cb51e7c0fb744aa1f3c9c4cf1fd
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-MCP-RUST-SVC-001-DEV — Rust rmcp MCP 서비스와 배포 구성을 만들어 블랙박스 호환 시험을 수정 없이 통과시킨다


현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-01
- From / To: lead(coor) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: D100 "계획대로 착수". `mcp/`(Rust 새 서비스), `mcp/Dockerfile`, `compose.yaml`·`deploy/knowslink/compose.ops.yaml`의 mcp 서비스·내부망·env 키 이름, `deploy/knowslink/tunnel/public-ingress.yml` `/mcp` 규칙 분리, Go 쪽 리뷰 low 수정, 문서, 역할 브랜치 커밋.
- 추가 승인이 필요한 행위: Go `/mcp`·인가 서버·토큰 로직 변경, Rust 쪽 토큰 검증·캐시, 루트 `Dockerfile`(relay) 변경, DB 마이그레이션, 운영 접근·배포.
- 상위 의도: `docs/planning/intents/SAR-MCP-RUST-001.md` — 과제 표 2번, `구조` 1~11, `배포 구성 변화`, `롤백`

## 현재 상황과 확인 근거

- 과제 1 병합 `dfad277`: Go 내부 리스너(`remote_internal.go`, env `KNOWSLINK_MCP_INTERNAL_ADDR`·`KNOWSLINK_MCP_INTERNAL_SECRET`, 기본 `:8081`, 비밀 32자 미만 거절), 블랙박스 시험 `mcp_blackbox_integration_test.go`(`KNOWSLINK_MCP_URL`로 대상 지정), 설계 D05 `원격 MCP 내부 API` 절.
- 스파이크 `tasks/SAR-MCP-RUST-API-001-DEV/qa/spike.md`: rmcp 기본 응답은 Go와 많이 달라 axum 앞단이 응답 모양을 거의 다 만든다(Accept 덮어쓰기, modern ping 직접 응답, `2024-11-05` 차단, 32768 상한·422, Go json.Encoder식 이스케이프·키 정렬·끝 `\n`, Go struct 결과는 `RawValue`로 바이트 그대로 전달, `allowed_hosts` 설정, `json_response=true`).
- 리뷰(accept) low: F-01 껍질이 `CF-Connecting-IP`를 빼면 익명 버킷 공유 → Rust가 반드시 전달. F-02 기본 `:8081`이 ingress 망에도 열림 → compose에서 내부 리스너는 `mcp-internal` 망에서만 닿게(리스너 주소를 그 망 IP로 묶거나 relay를 두 망에 붙이되 cloudflared가 8081에 닿지 못하게; 방법을 고르고 시험으로 보임). F-03 D05 87행 CF-Connecting-IP 문장 바로잡기.

## 적용 기준과 예외

- `.fullops/guide/rules/common/README.md`와 보안 규칙. rmcp `=3.12.0` 정확 고정, `Cargo.lock` 커밋, `rust-toolchain.toml`, Docker 이미지 digest 고정, 비 root·최소 런타임 이미지. 의존성은 필요한 것만(DEP-001 근거를 보고에).
- 주인 결정은 rmcp 사용이다. "rmcp 모델 타입만 쓰고 transport는 직접"처럼 rmcp 안에서 쓰는 범위를 줄이는 것은 허용(이유를 보고에). rmcp를 아예 빼는 것은 lead에 먼저 `ask`.

## 먼저 읽을 문서

- `.fullops/docs/planning/intents/SAR-MCP-RUST-001.md`
- `tasks/SAR-MCP-RUST-API-001-DEV/qa/report.md`, `qa/spike.md`, 리뷰 `reviews/dfad2770c4c6/report.md`
- D05 `원격 MCP 내부 API` 절, `remote_internal.go`, `mcp_blackbox_integration_test.go`
- `.fullops/guide/roles/dev.md`

## 해야 할 일과 파일 소유권

- [ ] `mcp/` Rust 서비스: axum 앞단 + rmcp, stateless, Bearer는 해석하지 않고 내부 API에 그대로, `CF-Connecting-IP` 전달, 공유 비밀 헤더, 내부 API 오류·401·`WWW-Authenticate`를 그대로 전달, 본문 상한. Rust 단위 시험(골든 바이트 포함, serde_json `preserve_order`가 켜지면 깨지는 시험).
- [ ] 블랙박스 시험을 Rust 대상(`KNOWSLINK_MCP_URL`)으로 **수정 없이** 통과. 같은 시험을 Go `/mcp`에도 다시 돌려 둘 다 통과.
- [ ] `mcp/Dockerfile`, compose(로컬·ops) `mcp` 서비스·`mcp-internal` 망(internal)·공유 비밀 env 키 이름(값 없음), healthcheck. F-02 해결.
- [ ] ingress `/mcp` 규칙을 relay 규칙 앞에 `http://mcp:<포트>`로 분리하는 조각(`test_public_config.sh`가 있으면 맞춤). OAuth·`.well-known`은 relay 그대로.
- [ ] 로컬 Docker compose로 전체 기동해 블랙박스 시험 통과를 보인다(가능하면). 끝나면 Docker 자원 정리.
- [ ] D05·D12(배포 구성) 짧게 갱신, F-03.
- 예상 규모: Rust 700~1,000줄 + 배포 구성. SIZE-002가 나면 이유를 보고에.

## 완료 기준과 검증

- `cargo test`(mcp/) 통과, `go test ./internal/relay/ ./cmd/relay/` 통과, 블랙박스 시험 Rust·Go 두 대상 PASS 발췌(최대 5줄).
- compose 기동 시 cloudflared 망에서 `:8081` 닿지 않음을 보인 결과.
- `fullops lint --from <base>` 통과(cwd dev 워크트리). Windows에 cargo가 없으면 실행 위치를 보고에.
- 병합 전 보안 독립 리뷰 1회(lead 배정).

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 배포는 리뷰 뒤 ops 과제(SAR-MCP-RUST-DEPLOY-001-OPS)로 따로 하고 주인 승인을 받는다. 다만 ops가 쓸 수 있게 운영 env에 더할 키 이름·생성 방법(예: `openssl rand -hex 32`)과 롤백(ingress `/mcp` 되돌림)을 보고에 적는다.

#### 배포 뒤 확인

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay·mcp | 배포본 | 해당 없음(이 과제는 배포하지 않음) | - |

## 갱신할 산출물

- D05(내부 API·Rust 서비스), D12(배포 구성).

## 기대 산출물

- `mcp/` 코드·시험, 배포 구성 파일, 문서, `tasks/SAR-MCP-RUST-SVC-001-DEV/qa/report.md`.

## 제약·협업·후속

- 같은 시각 web(Dots 문구 제거)·tester(DB 통합 테스트 수정)가 돈다. web은 `landing_pages.go` 등 화면 문구, tester는 `*_integration_test.go` 일부를 고친다. 겹치면 보고에.
- 범위 밖: Go `/mcp` 삭제(안정 2주 뒤 후속), Astryx Dockerfile 변경(WIRE 과제).

## 완료 보고

브랜치 / SHA / 변경 이유 / rmcp 사용 범위 결정 / 검증한 것과 못 한 것 / 운영 env 키·롤백 / 남은 일. `fullops done` 출력 한 줄을 worker_done 본문으로.
