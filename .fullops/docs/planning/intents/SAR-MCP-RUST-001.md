---
title: SAR-MCP-RUST-001 — 원격 MCP 층을 Rust(rmcp) 서비스로 분리
status: draft
updated: 2026-12-01
owner: coor
tasks: [SAR-MCP-RUST-API-001-DEV, SAR-MCP-RUST-SVC-001-DEV, SAR-MCP-RUST-DEPLOY-001-OPS]
summary: "/mcp 프로토콜 껍질만 Rust(rmcp) 별도 서비스로 옮기고, 인가 서버·토큰 검증·도구·Events 로직은 Go relay에 두고 내부 API로 부른다."
---

# SAR-MCP-RUST-001 — 원격 MCP 층을 Rust(rmcp) 서비스로 분리

## 배경

- 주인 결정(쿠어 항목 28, msg_ddb69233a341): 안 (a) MCP만 Rust 별도 서비스 + Go 내부 API로 지금 진행.
- 주인 추가 지시(msg_85643e6a73da): 인가 서버와 토큰 인증은 지금 Go 구현을 그대로 쓴다. Rust에 인가 서버나 토큰 발급·검증 로직을 만들지 않는다.
- 근거 보고서: `D:\workspace\KnowsLink\.devtools\go-sdk-review-2026-12-01\rust-report.md`(rmcp v3.12.0, 2026-11-26).
- 현재 `/mcp`: Go 직접 구현, stateless Streamable HTTP `POST /mcp`만. 스펙 `2026-07-28` + `2025-11-25`·`2025-06-18`·`2025-03-26`(`internal/relay/remote_era.go:13`). 도구 4개, Events 확장 `events/list·poll·subscribe·unsubscribe`, admission(`capacity.go:56`)이 `/mcp` principal로 속도 제한.

## 구조(lead 결정)

```
cloudflared ──/mcp──────────────▶ mcp (Rust, rmcp)  ──내부망──▶ relay 내부 리스너 :8081 /internal/mcp/*
            ──그 밖 전부(OAuth·.well-known·웹·/v1)──▶ relay (Go) :8080
```

1. **Rust가 맡는 것:** HTTP·JSON-RPC 껍질만. 본문 상한, 버전 협상(`server/discover`·`initialize`), `Mcp-Method`/`Mcp-Name` 헤더 검사(-32020), 메서드 디스패치, 도구 목록·스키마, Events capability 광고, 오류 모양 만들기.
2. **Go에 남는 것:** 인가 서버 전부(PRM·AS metadata·DCR·authorize·token·revoke·동의 화면·Google 로그인), 토큰 검증, principal 확인, admission·속도 제한, 도구 실행, grant, Events 상태·webhook 서명·발송, DB·Redis 접근. Rust는 DB·Redis에 닿지 않는다.
3. **토큰 처리(주인 지시 반영):** Rust는 `Authorization: Bearer` 값을 해석하지 않고 그대로 내부 API에 넘긴다. Go 내부 API가 기존 `remotePrincipal`로 **도구 실행과 같은 트랜잭션 안에서** 검증한다. Rust에서 따로 검증하거나 캐시하지 않는다(경합 창을 만들지 않기 위해). 토큰이 없거나 틀리면 Go가 401과 지금과 같은 `WWW-Authenticate`를 돌려주고 Rust는 그대로 전달한다.
4. **rmcp 버전 고정:** `rmcp = "=3.12.0"`(정확 고정), 필요한 feature만(`server`, `transport-streamable-http-server`). `Cargo.lock` 커밋, `rust-toolchain.toml`로 툴체인 고정, Docker 빌드 이미지는 digest 고정. 올림은 별도 과제로만 한다(rmcp 메이저가 3~4개월마다 깨졌다).
5. **stateless:** `StreamableHttpService` + `NeverSessionManager`, `legacy_session_mode=false`. GET/DELETE는 지금처럼 405.
6. **엄격 디코딩:** Rust 도구·Events 파라미터 구조체에 `#[serde(deny_unknown_fields)]`. Go 내부 API는 지금의 `Strict` 디코딩과 `rawEnvelopeLimit`을 그대로 유지한다(이중 방어). rmcp 모델 타입이 관대한 부분은 Go가 막는다.
7. **거절 오류 모양 유지:** 구 버전의 `-32602 + data.reason`, modern의 404 `-32601`, `-32020`·`-32022`를 지금 바이트 모양 그대로 낸다. rmcp 기본 응답이 다르면 rmcp 앞단(axum 레이어)에서 직접 만든다. 판정 기준은 아래 호환 시험이다.
8. **구 스펙 3버전 호환:** 지원 목록은 지금과 같다(`2026-07-28`, `2025-11-25`, `2025-06-18`, `2025-03-26`). rmcp가 지원하는 `2024-11-05`는 열지 않는다. 그 밖 버전 거절 모양도 지금과 같다.
9. **Events 확장:** `ServerHandler::on_custom_request`로 `events/*` 네 메서드를 받아 내부 API로 넘긴다. 구독 상태·poll 커서·webhook 서명·발송은 Go에 남는다. capability 광고 내용은 지금과 같다.
10. **내부 API 보안 경계(외부 노출 금지):**
    - Go가 두 번째 리스너(`:8081`)를 연다. `/internal/mcp/*`는 이 리스너에만 있고, 공개 리스너 `:8080`에는 없다(404).
    - 이 리스너는 compose 내부망 `mcp-internal`(`internal: true`)에만 붙는다. cloudflared는 이 망에 없고, tunnel ingress에 `/internal` 규칙을 만들지 않는다. 호스트 포트를 열지 않는다.
    - 요청마다 공유 비밀 헤더를 상수 시간 비교한다(비밀은 env 파일, 로그 금지). 비밀이 없으면 Go는 내부 리스너를 띄우지 않는다.
    - 그래도 권한 판단은 Bearer 재검증으로만 한다. 공유 비밀은 "Rust가 보낸 요청"만 증명하고 principal을 대신하지 않는다.
    - 클라이언트 IP(익명 속도 제한용)는 Rust가 `CF-Connecting-IP`를 전달하고, Go는 내부 리스너에서 온 값만 믿는다.
11. **내부 API 모양:** `POST /internal/mcp/tools/{name}`, `POST /internal/mcp/events/{op}`, `POST /internal/mcp/auth`(도구 없는 메서드의 principal 확인용). 본문은 MCP params 원문, 응답은 `{result}` 또는 `{error:{code,message,data}}`. 오류 코드·`data.reason`은 Go가 정하고 Rust는 바꾸지 않는다. 관례는 Astryx `/web/api` JSON과 맞춘다(같은 오류 객체).

## 호환 시험(합격 기준)

- 지금 Go `/mcp` 테스트(테스트 함수 14개 안팎)의 MCP 수준 단언을 **언어 중립 블랙박스 HTTP 시험**으로 옮긴다(Go 테스트, 대상 URL을 환경 변수로 받음).
- 먼저 지금 Go `/mcp`에 돌려 전부 통과시키고(기준선), 같은 시험을 Rust 서비스 + Go 내부 API 조합에 돌려 **수정 없이** 통과해야 한다. 응답 JSON은 키·코드·`data.reason`까지 비교한다.
- 추가: 공개 리스너 `/internal/*` 404, 공유 비밀 없음·틀림 거절, 토큰 회수 직후 도구 호출 거절(트랜잭션 안 재검증), 알 수 없는 필드 거절, 본문 상한 초과 거절.
- 배포 뒤 실연결 왕복: Grok Bot·Claude·Orca(쿠어 확인).

## 과제와 순서

| 순서 | 키 | 역할 | 내용 | 예상 크기 |
|---|---|---|---|---|
| 0 | (위 과제 1 안의 첫 단계) | dev | rmcp 스파이크: stateless·구 버전 `-32602+data.reason`·`on_custom_request`·본문 상한을 실제로 낼 수 있는지 30분 단위 확인. 못 내면 멈추고 lead에 보고 | 버리는 코드 |
| 1 | SAR-MCP-RUST-API-001-DEV | dev | 블랙박스 호환 시험(기준선 통과) + Go 내부 리스너·`/internal/mcp/*`·공유 비밀. Go `/mcp`는 그대로 둠 | Go 400~600줄 |
| 2 | SAR-MCP-RUST-SVC-001-DEV | dev | Rust 서비스(`mcp/`), Dockerfile(별도 `mcp/Dockerfile`), compose 서비스·내부망, ingress 조각 `/mcp → mcp:8090`. 호환 시험 통과 | Rust 700~1,000줄 |
| 3 | (리뷰) | 독립 | 보안 1회: 내부 API 경계, Bearer 전달·재검증, 헤더 신뢰, 엄격 디코딩, 오류 모양 | — |
| 4 | SAR-MCP-RUST-DEPLOY-001-OPS | ops | 스크립트 + sha256, 주인 직접 실행. 배포 뒤 확인 표 | — |
| 5 | (후속) | dev | 안정 2주 뒤 Go `/mcp` 핸들러 삭제(~260줄) | — |

- 대기열: 원격 키 교체(SAR-REMOTE-ROTATE-001, 리뷰 중) 다음.
- **Astryx와의 순서(lead 판단): MCP Rust 분리를 먼저, Astryx API·UI를 그 뒤.** 이유: 주인이 원격 키 교체 바로 다음에 두라고 했고, 두 작업이 같은 Dockerfile·compose·dev 워크트리를 바꿔 동시에 하면 충돌한다. 내부 API의 오류 객체를 먼저 정하면 Astryx `/web/api`가 그 관례를 따를 수 있다. Astryx는 묶음 배포 승인과 무관해 늦어져도 만료 위험이 없다.

## 배포 구성 변화

- 이미지 2개: 기존 relay(Go, 변경: 내부 리스너) + 새 `mcp`(Rust, 정적 바이너리, 최소 런타임 이미지, 비 root).
- compose: `mcp` 서비스 추가, 망 `mcp-internal`(internal) 추가, relay를 그 망에 붙임, 공유 비밀 env 추가.
- tunnel ingress: `/mcp` 규칙을 relay 규칙 앞에 따로 두어 `http://mcp:8090`으로. OAuth·`.well-known` 경로는 relay 그대로. PRM의 `resource`(`…/mcp`)가 같으므로 **클라이언트 재연결·토큰 재발급 없음**.
- DB 마이그레이션 없음.

## 롤백

- Go `/mcp` 핸들러를 한 배포 주기 동안 남겨 둔다. 롤백은 ingress `/mcp` 규칙을 relay로 되돌리고 `mcp` 서비스를 내리는 것뿐이다. 토큰·grant·Events 상태는 Go DB에 그대로라 잃는 것이 없다.
- relay 이미지 문제면 직전 이미지 태그로 되돌린다(내부 리스너는 비밀이 없으면 안 뜨므로 옛 compose와도 맞음).

## 범위 밖

- 인가 서버·토큰 로직 변경, Rust 쪽 토큰 검증·캐시, Tasks·Elicitation 구현(Tasks 착수 때 rmcp task 저장소를 DB로 바꿀 수 있는지 따로 본다), 로컬 adapter(TS).

## 되돌릴 수 없는 것

- 없다. DB 변경 없음, 토큰 유지, ingress 되돌림으로 롤백.

## 승인

- 이 계획은 쿠어를 거쳐 주인 승인 뒤 과제 1을 배정한다. 운영 배포는 따로 승인받는다.
