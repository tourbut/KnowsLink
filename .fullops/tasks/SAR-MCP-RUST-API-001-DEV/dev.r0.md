---
id: handover-dev
title: SAR-MCP-RUST-API-001-DEV — rmcp 스파이크 + MCP 블랙박스 호환 시험 + Go 내부 API(/internal/mcp)
status: draft
updated: 2026-12-01
owner: dev
summary: rmcp 스파이크 + MCP 블랙박스 호환 시험 + Go 내부 API(/internal/mcp)
key: SAR-MCP-RUST-API-001-DEV
role: dev
goal: rmcp 스파이크 + MCP 블랙박스 호환 시험 + Go 내부 API(/internal/mcp)
base: a377884880fac569f66bca971140d7253fef0e0e
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-MCP-RUST-API-001-DEV — rmcp 스파이크 + MCP 블랙박스 호환 시험 + Go 내부 API(/internal/mcp)


현재 과제는 이 역할 인박스에서 관리한다. 끝나면 완료 보고를 채우고 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-01
- From / To: lead(coor) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: D100 "계획대로 착수"(쿠어 중계 msg_f62dcd193a8b). Go 코드·테스트, 스파이크용 Rust 코드(`.fullops/local/` 또는 커밋하지 않는 위치), 역할 브랜치 커밋.
- 추가 승인이 필요한 행위: 인가 서버·토큰 발급/검증 로직 변경, Rust에 토큰 검증 추가, Go `/mcp` 동작 변경, compose·Dockerfile·tunnel 변경(과제 2 몫), 운영 접근.
- 상위 의도: `docs/planning/intents/SAR-MCP-RUST-001.md` — 과제 표 0·1번, `호환 시험(합격 기준)`, `구조` 3·6·7·8·10·11

## 현재 상황과 확인 근거

- 원격 MCP: `internal/relay/remote_mcp.go`, `remote_era.go`(버전 목록 `:13`), `remote_tools.go`, `remote_events.go`, `remote_auth.go`(`POST /mcp` 등록 `:231`), admission `capacity.go:56`.
- 근거 보고서: `D:\workspace\KnowsLink\.devtools\go-sdk-review-2026-12-01\rust-report.md`(메인 체크아웃 `.devtools`, 커밋 안 됨).

## 적용 기준과 예외

- `.fullops/guide/rules/common/README.md`와 연결된 코딩·테스트·보안 규칙. 예외 없음. principal 재확인·Strict·본문 상한을 약하게 하지 않는다.

## 먼저 읽을 문서

- `.fullops/docs/planning/intents/SAR-MCP-RUST-001.md`(정본)
- `.fullops/guide/roles/dev.md`
- 위 보고서, 위 Go 파일과 그 테스트

## 해야 할 일과 파일 소유권

- [ ] **0. rmcp 스파이크(먼저, 짧게):** rmcp `=3.12.0`으로 stateless Streamable HTTP(`NeverSessionManager`, `legacy_session_mode=false`)에서 아래를 지금 Go `/mcp`와 바이트 단위로 같게 낼 수 있는지 확인한다: 구 버전 거절 `-32602 + data.reason`, modern 404 `-32601`, `-32020`·`-32022`, 지원 외 버전 거절, `events/*` `on_custom_request`, 본문 상한 초과 거절. rmcp 앞단 axum 레이어로 직접 만드는 것도 허용. **어느 하나라도 낼 수 없으면 1번으로 가지 말고 멈춰 `ask`로 lead에 보고**(무엇이 안 되는지, 대안). 스파이크 코드는 커밋하지 않고 결과만 `qa/spike.md`에.
- [ ] **1. 블랙박스 호환 시험:** 기존 `/mcp` 테스트의 MCP 수준 단언(응답 JSON 키·코드·`data.reason`, HTTP 상태, `WWW-Authenticate`)을 대상 base URL을 환경 변수로 받는 HTTP 시험으로 옮긴다. 기본은 테스트 안에서 띄운 Go relay. 지금 Go `/mcp`에서 전부 통과(기준선). 공개 리스너 `/internal/*` 404, 토큰 회수 직후 거절, 알 수 없는 필드 거절, 본문 상한 거절 포함.
- [ ] **2. Go 내부 API:** 두 번째 리스너(env로 주소·공유 비밀, 비밀 없으면 안 뜸). `POST /internal/mcp/tools/{name}`, `/internal/mcp/events/{op}`, `/internal/mcp/auth`. 공유 비밀 상수 시간 비교, Bearer는 그대로 받아 기존 `remotePrincipal`로 도구 실행과 같은 트랜잭션 안에서 검증, admission 유지, `CF-Connecting-IP`는 이 리스너에서만 신뢰. 응답 `{result}`/`{error:{code,message,data}}`. 기존 도구 로직 재사용(복사 금지). 내부 API 테스트.
- [ ] Go `/mcp`는 동작을 바꾸지 않는다(롤백 경로).
- 예상 규모: Go 400~600줄(테스트 포함). `internal/relay/` 안, 필요하면 `cmd/relay`의 리스너 기동.

## 완료 기준과 검증

- `go test ./internal/relay/` 통과, 새 블랙박스 시험·내부 API 시험 이름과 PASS 발췌(최대 5줄).
- `qa/spike.md`에 rmcp 스파이크 항목별 가능/불가와 방법.
- `fullops lint --from <base>` 통과.
- 다시 돌릴 인접 흐름: 원격 동의·토큰 갱신(`remote_test.go`), 이어 쓰기·키 교체(`reattach_test.go`, `rotate_test.go`).
- 병합 전 리뷰는 과제 2와 합쳐 보안 리뷰 1회(lead 배정). 크기 기준에 걸리면 판정대로 한다.

### UI 작업의 디자인 기준과 검증

해당 없음(서버 내부 API).

### 운영 배포 작업

해당 없음(배포는 과제 2 뒤 별도 승인).

#### 배포 뒤 확인

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay | 배포본 | 해당 없음(이 과제는 배포하지 않음) | - |

## 갱신할 산출물

- 원격 MCP 구조를 다루는 설계 문서(D05/D07 해당 절)가 있으면 내부 API를 짧게 더한다. 없으면 없음.

## 기대 산출물

- Go 코드·테스트, `tasks/SAR-MCP-RUST-API-001-DEV/qa/report.md`, `qa/spike.md`.

## 제약·협업·후속

- 범위 밖: Rust 서비스 본구현·Dockerfile·compose·ingress(과제 2), Go `/mcp` 삭제(후속), Tasks·Elicitation.
- 같은 시각 ops가 배포 스크립트를 쓰고 있다(다른 워크트리, 코드 수정 없음).

## 완료 보고

브랜치 / SHA / 변경 이유 / 스파이크 결론 / 검증한 것과 못 한 것 / 스스로 정한 선택 / 남은 일. `fullops done` 출력 한 줄을 worker_done 본문으로.

### 결과(dev, 2026-12-01)

- 브랜치 / SHA: `fullops/dev` / b21b00c6(코드), 0453721e·cb9a1400(시험 분리·QA). lint `--from a3778848` 통과.
- 변경 이유: Rust `/mcp` 껍질이 부를 Go 내부 API와, 같은 시험을 Go·Rust 양쪽에 돌릴 블랙박스 기준선.
- 스파이크 결론: 전 항목 가능, 단 rmcp 기본 응답이 Go와 많이 달라 axum 앞단이 오류 모양·재인코딩을 거의 다 맡는다([qa/spike.md](../tasks/SAR-MCP-RUST-API-001-DEV/qa/spike.md)). 과제 2 설계 때 "rmcp model만, transport 직접" 비교 권고.
- 검증: `TestMCPBlackboxLegacy/Modern/AuthAndBoundary`, `TestInternalMCPAPI`, `TestInternalServer` PASS. 인접 integration 35개 PASS. 전체 integration의 `TestConnectionResumeAndCodeTail`·`TestSharedMessageCapacityHTTP` 실패는 기준 커밋에서도 같음(무관). 못 한 것: Rust 대상 실행, DB 장애 503 블랙박스.
- 스스로 정한 선택: 비밀 헤더 `X-KnowsLink-Internal-Secret`, 틀리면 403 `internal_auth`(401은 껍질이 OAuth challenge로 전달하므로 피함), 비밀 32자 이상, 기본 주소 `:8081`, 내부 API는 modern 결과 장식을 붙이지 않음(껍질 몫). 되돌리기: `remote_internal.go`·`cmd/relay/main.go`의 상수.
- 남은 일: 과제 2(Rust 서비스·compose·ingress), 보안 리뷰 1회. 기준 커밋 비교용 워크트리 `D:/workspace/KnowsLink/.devtools/sar-mcp-rust-api-001/base`와 스파이크 코드는 삭제 금지 규칙에 따라 보존.
