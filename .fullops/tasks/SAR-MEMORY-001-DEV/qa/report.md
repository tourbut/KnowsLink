---
title: SAR-MEMORY-001-DEV 검증 보고
status: draft
updated: 2026-12-11
owner: dev
tasks: [SAR-MEMORY-001-DEV]
summary: 유저 메모리와 에이전트별 메모리를 서버 봉인 Postgres 테이블에 두고 원격 MCP 도구 다섯 개와 사용량 집계를 만든다
---

# SAR-MEMORY-001-DEV 검증 보고

설계는 [DB](../../../docs/design-docs/database-design.md)·[인터페이스](../../../docs/design-docs/interface-design.md)·[모듈](../../../docs/design-docs/module-design.md), 배포·열쇠 절차는 [운영자 설명서](../../../docs/operations/ops-guide.md)의 `SAR-MEMORY-001-DEV` 절이다.

## 검증 결과

격리 Docker Postgres 17·Redis 8(운영 compose와 같은 digest)에 migration 00001–00005를 올려 시험했다.

| 기준 | 확인한 것 | 시험 | 결과 |
|---|---|---|---|
| S1 | 같은 owner 두 에이전트의 유저 메모리 공유. 에이전트별 메모리를 같은 owner의 다른 에이전트와 다른 owner가 다섯 도구·두 scope로 못 봄. 철회된 에이전트 401 | `TestMemoryToolsAndScopes` | 통과 |
| S2 | DB 행과 상태 JSON에 평문 없음. owner·agent·ID·종류가 다른 AAD로 안 열림. DB에서 옮긴 행 거절 | `TestMemorySealing` | 통과 |
| S2 로그 | Postgres `log_statement=all`·인자 전부 기록으로 켠 로그에서 시험 평문 검색(`INSERT INTO memories`는 66건) | 수동 | 0건 |
| S3 | 하나·합계·개수 상한 거부 뒤 사용량 그대로. 동시 저장도 상한에서 멈춤 | `TestMemoryLimitsAndUsage` | 통과 |
| S4 | 저장·수정·삭제·철회·에이전트 단위 삭제 뒤 사용량 | `TestMemoryLimitsAndUsage` | 통과 |
| S6 | Go `/mcp`와 실제 Rust `knowslink-mcp` 두 곳에서 JSON-RPC로 다섯 도구 왕복 | `TestMemory*` | 통과 |
| 열쇠 교체 | 옛 열쇠로 열기, 재봉인, 옛 열쇠 빼기, `sealed:v1:` 계속 열림, 열쇠 행 삭제 뒤 데이터 0 | `TestSealerKeyReplacement`·`TestMemorySealing`·`TestResealWebhookSecrets` | 통과 |

실제 Rust mcp를 붙인 실행:

```text
--- PASS: TestMemoryToolsAndScopes (1.00s)
--- PASS: TestMemorySealing (0.20s)
--- PASS: TestMemoryLimitsAndUsage (0.36s)
--- PASS: TestMemoryPages (0.26s)
ok  	github.com/tourbut/KnowsLink/internal/relay	1.864s
```

회귀: 통합 시험 전체(`go test -tags integration ./internal/relay ./cmd/...`) `ok internal/relay 123.009s`, `ok cmd/migrate`, `ok cmd/relay`. 이 실행 뒤에 더한 `TestResealWebhookSecrets`·`TestOwnerStorage`는 따로 돌려 통과했다. `cargo test --locked` `17 passed; 0 failed`. 기존 시험의 기대 값은 바꾸지 않았다(`mcp/testdata/catalog.json`은 도구 목록에서 생성한 파일).

## 못 한 것

- MCP SDK 클라이언트나 실제 호스트(Claude·ChatGPT·Grok)로는 부르지 않았다. 시험의 클라이언트는 HTTP JSON-RPC다.
- 운영 배포·운영 DB는 건드리지 않았다.

## 스스로 정한 선택

| 선택 | 이유 | 되돌리는 방법 |
|---|---|---|
| 유저별 데이터 열쇠(추천안) 채택 | 계정 삭제가 한 줄이고 주 열쇠 교체 때 본문을 다시 봉인하지 않는다. 코드는 표 하나와 함수 세 개다 | `lockOwnerKey`·`readOwnerKey`가 주 열쇠를 바로 돌려주게 바꾼다(저장된 값이 없을 때만) |
| 번호 없는 `KNOWSLINK_SEAL_KEY`는 계속 `sealed:v1:`을 쓴다 | 이 배포를 되돌려도 옛 relay가 webhook 비밀을 연다. `.env`에서 번호를 붙이면 `sealed:v2`가 된다 | `Sealer.prefix`의 분기를 지운다 |
| 메모리 일은 토큰 확인 commit 뒤 별도 transaction | relay 행 잠금을 잡지 않는다. 확인 직후 몇 ms 안의 철회는 다음 호출부터 막힌다 | `remoteToolCall`이 transaction 안에서 바로 부르게 바꾼다 |
| 집계 행 없이 인덱스로 센다 | 유저당 1,000행 이하라 빠르고 어긋나지 않는다 | `StorageUsage` 쿼리를 집계 표로 바꾼다 |
| 한 답 20개·32 KB | 에이전트 문맥과 답 크기를 줄인다 | `memoryPageItems`·`memoryPageBytes` |
| migration Down은 항상 실패 | 저장한 글을 지우지 않는다. 기존 migration과 같은 규칙이다 | — |

## 남은 위험

- save는 재시도하면 같은 글이 두 번 저장될 수 있다(멱등 키를 만들지 않았다).
- 유저 데이터 열쇠 자체의 교체는 없다(코드에 `shortcut:` 표시).
- 글 대부분이 `\uXXXX`로 이스케이프되는 8 KB 글은 요청 본문 상한 32 KB에 걸릴 수 있다.
- `beta.sh deploy`는 migration이 달라 멈춘다. 배포 과제가 순서를 정해야 한다.

## lint

`fullops lint --from origin/main`: `통과: head 54e03f85bd51 / ERROR 0 / WARNING 6 / 실행 불가 0`.

- SIZE-002(추가 1,520줄): 예상 600–900줄에 sqlc 생성 코드, 문서·보고서, 뒤에 더해진 암호화 요구(열쇠 목록·유저별 열쇠·재봉인과 그 시험)가 더해졌다.
- SEC-001 2건: 시험용 평문 표식과 시험에서 봉인한 값이며 실제 비밀이 아니다.
