---
id: D03
title: KnowsLink 기술 스택
status: review
updated: 2026-11-12
owner: dev
tasks: [SAR-SETUP-001-DEV, SAR-MVP-001-DEV, SAR-MVP-002-DEV, SAR-PUBLIC-IDENTITY-001-DEV, SAR-PUBLIC-MESSAGES-001-DEV, SAR-PUBLIC-MESSAGES-001-DEV-FIX, SAR-GOOGLE-CONNECT-002-DEV, SAR-SSE-INSTALL-001-DEV, SAR-HUMAN-PEER-001-DEV, SAR-MSG-EPHEMERAL-001]
upstream: [D02]
summary: 고정 버전과 실제 SQL 및 JCS API 근거를 기록한다
---

# KnowsLink 기술 스택

## SAR-MSG-EPHEMERAL-001 Redis 의존성 (DEP-001)

- 추가: `github.com/redis/go-redis/v9` `v9.23.0`(2026-10-05 게시, go.mod 고정). 간접 의존성 `cespare/xxhash/v2`·`dgryski/go-rendezvous`·`go.uber.org/atomic`이 같이 들어왔다. 런타임 이미지는 `redis:8.10.2-alpine`(digest 고정)이다.
- 필요성: 메시지를 디스크 없는 Redis에만 두는 사용자 결정 D050·D051. Go 표준 라이브러리에는 Redis 클라이언트가 없다. RESP를 직접 구현하면 연결 풀·시간 제한·재연결을 다시 만들어야 하고 검토 부담이 크다.
- 사용 API: `redis.ParseURL`, `NewClient`, `Get(...).Bytes()`와 `redis.Nil`, `Set(key, value, ttl)`, `Del`, `Ping`, `Options.DisableIdentity`, `maintnotifications.ModeDisabled`. 근거는 Context7 `/redis/go-redis`(README: ParseURL, Get/redis.Nil, DisableIdentity, disable-maintnotifications 예제) 조회다.

## SAR-HUMAN-PEER-001 DEV 후보

기존 Go net/http·html/template, pgx singleton JSONB, TypeScript adapter를 유지했다. 새 의존성·브라우저 JS·외부 폰트가 없다. 공용 CSS와 서버 폼이 D04의 전체 화면을 구성한다. Context7 quota 초과와 공식 문서 fallback 근거는 [DEV 기록](../exec-plans/phases/SAR-HUMAN-PEER-001-DEV.md)에 남겼다.

`make lint`/`make test` 등록 명령은 유지한다. Windows make 부재는 정확한 committed SHA를 격리 Linux checkout에 전달하는 외부 bridge로 검증하며 실제 exit code를 FullOps 결과에 남긴다. Postgres tagged integration은 별도 고유 DB에서 실행한다. Go 문자열 CSS는 DESIGN 자동 검사가 판정하지 못하므로 실제 320/390/1440 화면을 별도로 확인한다.

## SAR-SSE-INSTALL-001 도착 신호 근거

새 제품 dependency는 없다. pgx/v5 `5.10.0`의 ConnectConfig/WaitForNotification과 PostgreSQL17 LISTEN/NOTIFY를 사용한다. 표준 Go net/http ResponseController로 stream의 handshake deadline과 write deadline을 분리한다. Node22 fetch·AbortController·TextDecoder가 빈 SSE를 읽고 기존 SDK1.32.0 stdio 도구가 같은 API·Inbox를 재사용한다. Context7 resolve의 월간 quota 오류는 [DEV 기록](../exec-plans/phases/SAR-SSE-INSTALL-001-DEV.md)에 보존하며 공식 docs와 설치 소스·실제 실행으로 보완한다. SDK1.32.0 stdio와 Dots MCP2.0 webhook Events 지원을 동일시하지 않는다.


### Remote OAuth·Cloud 설치

원격 MCP2 Events는 현재 설치된 TS SDK1.32.0의 stdio 기능과 별도 서버 경로다. 요청한 Cloud 지원을 위해 Go 표준 JSON/HTTP/crypto와 기존 pgx transaction/LISTEN으로 최소 stateless 프로토콜을 구현했다. 외부 SDK나 Standard Webhooks dependency를 추가하지 않고 HMAC-SHA256 경계를 테스트한다. 공식 OAuth·MCP Events URL과 실제 지원 범위는 INSTALL/REMOTE 보고서에 기록한다.

## 잠긴 선택과 실제 버전

[D02](../planning/product-specs/SAR-MVP.md)와 고정 원천의 Go·TypeScript·Postgres·Compose 선택을 따른다. Go UI는 `net/http` + `html/template`이며 별도 TypeScript frontend는 없다.

| 항목 | 구현 버전과 고정 방식 |
|---|---|
| Go | `go.mod`의 1.27.5, Docker build 이미지 1.27.5-alpine와 digest |
| pgx | `github.com/jackc/pgx/v5` 5.10.0, relay는 pgxpool, migrate는 stdlib driver |
| goose | `github.com/pressly/goose/v3` 3.28.0, Provider API, SQL-only |
| Node·npm | Node 22.22.2 (`.nvmrc`), npm 10.9.7, package engines |
| TypeScript | 5.9.3, strict·NodeNext, npm lock |
| ESLint | 10.12.0, `@eslint/js` 10.0.1, typescript-eslint 8.71.0, flat config |
| Prettier | 3.6.2, 명시된 TS·JSON·설정·YAML 대상만 검사 |
| Postgres | 검증 버전 17.11, Compose의 17-alpine와 multi-platform digest, 호스트 포트 없음 |
| cloudflared | 2026.9.1와 multi-platform digest, 선택 profile |
| 이미지 런타임 | Alpine 3.23와 digest, non-root UID/GID 65532 |
| sqlc | config version 2, `sql_package: pgx/v5`; CLI v1.30.0; LockRelay·SaveRelay 실제 생성 |
| 이메일 신원 | Go 표준 `net/smtp`·`crypto/tls`·`net/mail`·`mime/quotedprintable`, `http.CrossOriginProtection`(Go 1.25+). 새 의존성 없음 |
| 보조 도구 | Python 3 표준 라이브러리, GNU Make, Docker Compose |

의존성 검증과 생성물은 `go.sum`, `adapters/package-lock.json`으로 고정한다. goose 의존성 검사 과정에서 다운로드된 SQLite 테스트 의존성은 제품 저장소로 사용하지 않는다. 런타임은 pgx Postgres만 연결한다.

초기 조회한 ESLint 9.39.3은 npm의 지원 종료 경고 때문에 채택하지 않았다. 최종 ESLint 10.12.0은 Node 22.22.2와 typescript-eslint 8.71.0의 peer 범위를 만족한다. npm 설치·실행으로 호환성을 확인한다.

## 명령과 검사 대상

루트의 `make install`, `make lint`, `make test`, `make build`, `make verify`, `make verify-runtime`, `make verify-mvp`, `make generate`, `make schema`를 사용한다. 상세 절차는 [README](../../../README.md)에 있다.

Go 포맷은 현재 module 도구 체인의 gofmt를 사용한다. vet와 race test는 `./cmd/... ./internal/...`만 검사한다. `go mod verify`는 의존성 무결성을 검사한다. module 아래의 `node_modules`에 포함된 외부 Go 코드를 검사하지 않는다.

TypeScript는 `npm run check --prefix adapters`로 Prettier·ESLint·tsc를 순서대로 실행한다. 각 명령이 실패하면 통합 명령도 실패한다. build는 `noEmitOnError`를 유지한다. YAML은 설치된 Prettier로 검사한다. Compose 구조 검사는 더미 값을 명시적으로 덮어써 실제 로컬 비밀값을 출력하지 않는다.

sqlc v1.30.0으로 실제 singleton schema와 업무 transaction 쿼리를 생성한다. make generate 뒤 internal/database diff를 확인한다. make schema는 실제 migration에서 D08을 생성한다.

## 라이브러리 API 근거 — 2026-10-03

Context7 `resolve-library-id` 후 `query-docs`로 확인했다. 비공개 코드와 비밀값은 조회하지 않았다.

- `/jackc/pgx/v5.10.0`: pgxpool.New·Ping·Close와 stdlib의 `sql.Open("pgx", ...)`. [고정 버전 소스](https://github.com/jackc/pgx/tree/v5.10.0). 실제 설치 버전도 5.10.0이다.
- `/pressly/goose`: NewProvider·DialectPostgres·Up. Context7은 버전 없는 main 근거를 반환했다. 실제 3.28.0의 `provider.go`, `provider_options.go`, `provider_errors.go`를 로컬 module cache에서 대조했다. [3.28.0 공식 소스](https://github.com/pressly/goose/blob/v3.28.0/provider.go)와 `WithDisableGlobalRegistry(true)`의 실제 설치 API를 확인했다.
- `/typescript-eslint/typescript-eslint`: recommended flat config 배열. 버전별 Context7 근거가 없어 설치한 8.71.0의 peer 범위와 ESLint 10의 실제 lint 실행을 대조했다. [공식 flat config 문서](https://eslint.org/docs/latest/use/configure/configuration-files)도 확인했다.
- `/websites/sqlc_dev_en`: config version 2·Postgres·pgx/v5와 schema·query 필요 조건을 확인했다. [공식 configuration](https://docs.sqlc.dev/en/latest/reference/config.html)을 따른다. 이번 CLI는 v1.30.0이며 WithTx·:execrows·FOR UPDATE와 clock_timestamp timestamptz cast를 실제 생성·DB에서 검증한다.
- [Go 공식 배포 목록](https://go.dev/dl/?mode=json)에서 2026-12-10에 1.27.5를 확인했다. 실제 도구 체인과 Docker build 버전이 일치한다.
- [Compose profile 공식 문서](https://docs.docker.com/compose/how-tos/profiles/)에 따라 cloudflared를 선택 profile로 둔다. 실제 Compose config와 runtime을 별도로 검사한다.

Context7의 main 근거를 고정 버전 문서라고 해석하지 않는다. 필요한 API는 설치한 실제 버전의 컴파일·실행으로 대조한다.

## 검증 한계

운영 Tunnel은 연결하지 않는다. 현재 직접 검증은 개발 구성이며 기능 MVP의 수락을 뜻하지 않는다. 실제 도구 버전·종료코드·한계는 [실행 기록](../exec-plans/phases/SAR-SETUP-001-DEV.md)에 남긴다.

## SAR-MVP-001 추가 근거

Context7 `/cyberphone/json-canonicalization`의 Go Transform·RFC8785·duplicate key 근거를 확인했다.
실제 Go module은 v0.0.0-20241213102144-19d51d7fe467이다. 공개 공식 소스의 lone surrogate 거부를 테스트로 대조했다.
TypeScript는 Node 내장 crypto Ed25519와 UTF-16 key sort 및 JSON.stringify를 사용한다. 실제 Go signature와 TS 재검증이 HTTP 합성 검사에서 일치한다.
API 문서를 고정 버전 근거로 확대 해석하지 않는다. 설치 소스·컴파일·실행을 함께 사용한다.

## SAR-MVP-002 플러그인 스택 근거

`@modelcontextprotocol/server`·`@modelcontextprotocol/client` 2.4.0을 runtime dependency로 고정했다(SAR-MCP-STDIO-SDK2-001-DEV, 이전 `@modelcontextprotocol/sdk` 1.32.0). `esbuild` 0.28.2는 개발 packaging dependency다. Node·TypeScript의 기존 버전은 유지한다. SDK protocol을 직접 재구현하지 않는다. esbuild는 SDK와 Adapter를 standalone ESM에 포함해 설치 대상의 npm 다운로드를 없앤다.

Context7 `/modelcontextprotocol/typescript-sdk`의 registerTool·McpServer·stdio·Client 근거를 조회했다. 반환 자료는 main/v2도 섞여 있으므로 설치 1.32.0의 `dist/esm/server/mcp.d.ts`, `stdio.d.ts`와 실제 compile/handshake로 대조했다. `/websites/cursor`의 manifest·MCP 설치 경로 조회와 [공식 plugin reference](https://cursor.com/docs/reference/plugins)를 사용했다. 버전 없는 문서를 특정 Bot 앱 빌드 지원 증명으로 확대하지 않는다. Bot 앱 빌드·hosted Node는 미확인이다.

공식 제품·CLI 구분, 라이브러리 설치 결과, package hash와 [검증 기록](../exec-plans/phases/SAR-MVP-002-DEV.md)을 보존한다. Node SDK 설치·compile·로컬 MCP handshake는 실제 Grok Bot 계정 연결 증거가 아니다.

## SAR-PUBLIC-MESSAGES-001 근거 재사용

새 의존성·버전·lock·frontend를 추가하지 않았다. Node22 crypto/fs/child_process와 기존 MCP SDK1.32.0 registerTool·stdio Client 패턴을 재사용했다. public text JCS/서명은 실제 Go·Node 왕복으로 대조한다.
Context7 Go resolve가 `Monthly quota exceeded`로 실패했다. 공식 [net/http go1.27.1](https://pkg.go.dev/net/http@go1.27.1)·[context](https://pkg.go.dev/context@go1.27.1)와 설치 소스의 MaxBytesReader·ResponseController.SetReadDeadline·WithTimeout을 확인했다. TimeoutHandler가 handler goroutine 완료를 보장하지 않는 점을 고려해 handler 전체를 동기 처리하고 실제 socket body deadline을 건다. bounded 채널과 공유 DB 입장 record를 쓰며 숨은 무제한 요청 대기열을 만들지 않는다. 단일 상태 row lock의 처리량 한계는 OPS 실측 후속이다.
SAR-PUBLIC-MESSAGES-001-DEV-FIX에서 Context7 Go resolve는 다시 `Monthly quota exceeded`였다. 설치된 go1.27.1의 `go doc net/http.CrossOriginProtection.Check`와 [공식 문서](https://pkg.go.dev/net/http@go1.27.1#CrossOriginProtection.Check)로 `Check(*Request) error`를 확인했다. 같은 보호 인스턴스를 mux와 정리 분류에서 재사용한다. 새 의존성은 없다.
## Google 연결 비용 경계 — SAR-GOOGLE-CONNECT-002-DEV

기존 Cloudflare Tunnel·도메인·Google OIDC·Node MCP bundle을 재사용한다. Access 가입·청구 동의와 새 의존성은 추가하지 않는다. Node22.22.2의 fs.promises.mkdir recursive는 Google 연결의 상위폴더 준비에만 사용한다. 최종 비공개 폴더의 exclusive 생성·ACL 검사는 유지한다. 운영 경계와 복구는 [D12](../operations/ops-guide.md#비용-없는-tunnel-적용--sar-google-connect-002-dev)를 따른다.
