---
title: SAR-FILES-001-DEV 검증 보고
status: draft
updated: 2026-12-11
owner: dev
tasks: [SAR-FILES-001-DEV]
summary: "연결된 상대와 원격 MCP·로컬 adapter로 파일을 주고받는 기능의 검증 결과, 호스트별 지원 표, 쓰는 방법, 남은 일"
---

# SAR-FILES-001-DEV 검증 보고

설계는 [인터페이스](../../../docs/design-docs/interface-design.md)·[DB](../../../docs/design-docs/database-design.md)·[데이터](../../../docs/design-docs/data-model.md)·[모듈](../../../docs/design-docs/module-design.md), 배포는 [운영자 설명서](../../../docs/operations/ops-guide.md)의 `SAR-FILES-001-DEV` 절이다.

## 쓰는 방법

**원격 MCP(Claude 커넥터·Codex·Grok Bot):** 사용자가 에이전트에게 말로 시킨다.

1. 보내기: `knowslink_file_send{to, file{name, mimeType, size, digest?}}`. 작은 파일(256 KB까지)은 `file.data`에 base64를 넣으면 끝이다. 큰 파일(10 MB까지)은 답의 `upload.url`에 10분 안에 한 번 올린다: `curl -T <파일> '<url>'`.
2. 받기: 상대에게 파일 ID가 든 메시지가 간다. 메시지가 사라져도 1시간 안에는 `knowslink_file_list`에 있다. `knowslink_file_receive{id}`가 주는 주소를 한 번 내려받는다: `curl -o <경로> '<url>'`. 주소를 못 쓰는 호스트는 `inline:true`(256 KB까지).
3. 끝: `knowslink_file_ack{id}`. 서버에서 바로 지워진다.

**로컬 plugin(Claude Code·Codex, `public-node`):** `knowslink_local_file_send{peer, path, confirmed}`, `_list`, `_receive{id}`. 올리기·내려받기·sha256 확인·ack를 도구가 한다. 받은 파일은 `<연결 폴더>/files/<id>-<이름>`에만 저장하고 열지 않는다.

## 호스트별 지원(F7)

2026-12-11에 로컬 stdio 시험 서버로 쟀다. [측]=실측, [문]=공식 문서·포럼, [모름]=확인 못 함.

| | Claude Code 2.1.341 | Codex CLI 0.169.0 | Grok CLI 2.0.15 | Grok Bot |
|---|---|---|---|---|
| 프로토콜 | [측] 2026-07-28 | [측] 2025-06-18 | [모름] | [모름] |
| files 초안 선언 | [측] 없음. [문] 대화형 + Anthropic Directory 커넥터만 | [측] 없음 | [모름] | [모름] |
| `x-mcp-file`·`upload_required` | [측] 안 됨. 모델이 base64를 직접 씀 | [측] 안 됨. 파일 정보만 보냄 | [모름] | [모름] |
| `resource_link` | [측] 이름·주소만 모델에 보임 | [측] JSON 전체가 보임 | [모름] | [모름] |
| 내장 blob 1 KB | [측] 디스크에 저장, 경로를 봄 | [측] base64가 모델에 그대로 | [모름] | [모름] |
| 내장 blob 256 KB | [측] 디스크에 온전히 저장 | [측] 잘림. 입력 약 2.7만 토큰 낭비 | [문] 20,000바이트에서 자르고 전체는 세션 폴더에 저장 | [모름] |
| `resources/read` 자동 호출 | [측] 없음 | [측] 없음 | [모름] | [모름] |
| **우리 방식** | 작은 파일·주소 둘 다 됨 | 주소로 됨(blob은 쓰지 말 것) | 주소로 될 것(미확인) | 미확인 |

- **files 초안은 만들지 않았다.** 선언하는 호스트가 하나도 없어 시험할 수 없다(의도 문서 범위 1의 조건). 파일 정보 모양만 초안과 같게 했다.
- 그래서 받기 기본은 모든 호스트가 다루는 주소이고 blob은 `inline:true`일 때만이다.
- 못 잰 것: Grok CLI는 로그인이 안 돼 있었고, Grok Bot은 공개 HTTPS 서버가 필요하다. 실제 KnowsLink 서버에 이 호스트들을 붙이는 것은 배포 뒤다.
- Codex는 tool 호출 `_meta`에 git 원격 주소·커밋을 넣어 보낸다. relay는 이를 기록하지 않는다.
- 원자료: `D:/workspace/KnowsLink/.devtools/sar-files-001/hosts/`.

## 검증 결과

격리 Docker Postgres 17·Redis 8(운영 compose와 같은 digest), Go relay, 실제 Rust `knowslink-mcp`(debug 빌드).

| 기준 | 확인한 것 | 시험 | 결과 |
|---|---|---|---|
| F1 | 연결 없는 상대·모르는 이름·차단된 친구·철회된 에이전트로 보내기가 `knowslink_send`와 같은 오류 | `TestFileAccess` | 통과 |
| F2 | 보낸 쪽·같은 owner의 다른 에이전트·다른 owner가 못 받음. 주소의 위조·기한·두 번째 사용·교체·HEAD·연결 끝난 뒤 모두 404 | `TestFileAccess`·`TestFileAddresses`·`TestFileRoundTrips` | 통과 |
| F3 | 두 상한, 나쁜 이름(`../x`·`a/b`·제어·서식 문자·예약 이름), 틀린 크기·sha256, 개수 상한 | `TestFileLimitsAndExpiry`·`TestFileNames` | 통과 |
| F4 | ack·만료·철회·Redis 초기화 뒤 디스크에 남지 않음. 디스크 내용은 `sealed:v2`이고 평문 없음 | 위 시험들 | 통과 |
| F5 | 보내기 전·뒤, ack·만료·철회 뒤 사용량 | `TestFileRoundTrips`·`TestFileLimitsAndExpiry` | 통과 |
| F6 | 256 KB 인자 왕복, 5 MB 주소 왕복 | `TestFileRoundTrips` | 통과 |
| F7 | 위 표 | 실측 | 일부 미확인 |

실제 Rust mcp를 붙인 실행(`qa/rust-mcp.log`). 받은 바이트의 sha256을 보낸 것과 비교했다.

```text
small file by argument: 262144 bytes, sha256 934713f8dde0c7c5d1e77c74f32c0021f652a0f4bfda12d731a0580f5fd6715d
large file by address: 5242883 bytes, sha256 159384de36bd2eca6fdf0f62a725c14effc7a8228ccaf1d7d9b417e46341cc95
--- PASS: TestFileRoundTrips (0.93s)
--- PASS: TestFileAccess (0.66s)
--- PASS: TestFileLimitsAndExpiry (0.64s)
--- PASS: TestFileRoutes (0.25s)
ok  	github.com/tourbut/KnowsLink/internal/relay	5.709s
```

회귀:

```text
go test -tags integration ./internal/relay ./cmd/... (빈 DB에서 단독 실행)
ok  	github.com/tourbut/KnowsLink/internal/relay	114.205s
ok  	github.com/tourbut/KnowsLink/cmd/migrate	0.068s
ok  	github.com/tourbut/KnowsLink/cmd/relay	4.799s
cargo test --locked: test result: ok. 18 passed; 0 failed
adapters npm test:   all 29 test files passed
check_public_ingress.py, check_compose.py: 통과
```

앞서 시험용 relay 컨테이너와 다른 시험을 같은 Postgres·Redis에 겹쳐 돌린 두 번은 실패했다(`TestRemoteOAuthHTTP` 등 401, `TestHumanNamesAndFriendCodePostgres` panic). 겹치지 않게 돌린 전체 실행 두 번과 실패한 시험 3회 반복은 모두 통과했다. 겹친 실행을 원인으로 보지만 따로 증명하지는 않았다.

기존 시험의 기대 값은 바꾸지 않았다(`mcp/testdata/catalog.json`은 도구 목록에서 생성한다).

이미지: 운영 Dockerfile로 만든 relay를 uid 65532·읽기 전용·새 볼륨으로 띄워 `files=true`와 `/data/files`(0700, 65532)를 봤다.

로그는 `D:/workspace/KnowsLink/.devtools/sar-files-001/qa/`에 있다.

## 못 한 것

- 실제 KnowsLink 서버에 실제 호스트를 붙인 왕복(배포 뒤 확인). 로컬 adapter는 가짜 relay로, relay의 `/v1/files`는 Go 시험으로 따로 확인했다.
- Claude Code·Codex 승인 창의 실제 화면.
- 운영 배포·운영 DB는 건드리지 않았다.

## 스스로 정한 선택

| 선택 | 이유 | 되돌리는 방법 |
|---|---|---|
| 받기 기본은 주소, blob은 `inline:true` | 위 실측. Codex가 blob을 자른다 | `fileReceive`의 `in.Inline` 조건을 크기 조건으로 바꾼다 |
| 기다리는 파일 유저당 20개·전체 100개 | 메시지 큐와 같은 몫. 디스크 상한이 된다 | `ownerFileLimit`·`fileLimit` |
| 주소 10분·1회, 전송 2분·유저당 동시 1개 | 짧은 주소, 자원 보호 | `files.go`의 상수 |
| 나쁜 이름은 바꾸지 않고 거절 | 바꾼 이름이 사용자를 속이지 않게 | `fileNameOK` 호출부 |
| 알림 text는 영어 한 문장 | 한국어 문구는 번역 사전을 거쳐 `web/src`까지 바꿔야 하는데 이 과제에서 금지된 파일이다 | `fileReady`의 문구와 사전 |
| 보낸 쪽은 자기가 보낸 파일을 다시 받지 못함 | 필요한 흐름이 없다 | `fileReceive` 조건 |
| 로컬 도구 이름은 `knowslink_local_file_*` | 원격 커넥터 도구와 이름이 같으면 Claude 승인 hook이 커넥터 호출까지 막는다 | adapter의 이름만 바꾼다 |
| `KNOWSLINK_FILE_TTL_SECONDS` 최대 3600 | 정보가 Redis 메시지 기록(1시간)과 함께 산다 | `messageRetention` |

## 배포에 필요한 것

새 볼륨 `relay-files`, 선택 환경 변수 4개, ingress 규칙 두 줄, relay·mcp 이미지. `KNOWSLINK_DATA_KEYS`(SAR-MEMORY-001)가 먼저다. migration은 없다. 순서·되돌리기는 ops-guide에 있다.

## 남은 일과 위험

- 개인정보 문구에 파일 보관(최대 1시간)이 없다. `policy_pages.go`는 web 담당이라 바꾸지 않았다.
- 웹 사용량 화면이 kind `file`을 보이게 하는 것은 web 과제다.
- 로컬 plugin 도구는 다음 plugin 릴리스부터다. 버전은 올리지 않았다.
- Claude Code의 로컬 승인 창은 경로만 보이고 크기·sha256은 안 보인다. 승인 직후 파일이 바뀌면 바뀐 내용이 간다. Codex는 sha256에 승인이 묶인다.
- `knowslink_file_send`는 재시도하면 파일이 두 번 갈 수 있다(멱등 키 없음).
- 악성 파일 검사는 없다. 받은 쪽에 "신뢰하지 않는 데이터" 표시만 한다(Q4 결정).
- 작업 중 `shell_guard.py`가 소스 heredoc을 두 번 막았다(소스 속 삭제 단어). 실행된 것은 없고 전용 편집 도구로 썼다. 빈 파일 `D:/workspace/KnowsLink/.devtools/x`가 실수로 생겨 남아 있다.

## lint

`fullops lint --from origin/main`: `통과: ERROR 0 / WARNING 14 / 실행 불가 0`(제품 lint·test 포함).

- SIZE-002(추가 2,260줄): 시험·문서·보고서가 절반이 넘는다. relay·mcp·adapter 세 곳이 같은 계약을 쓰므로 나누지 않았다.
- SIZE-001 `files.go` 540줄: 기록·규칙·주소·봉인이 한 흐름이라 한 파일에 두었다. 나머지는 앞서 상한을 넘은 파일이거나 시험이다.
- SLOP-004 `files.test.ts:299`: 다른 adapter 시험과 같은 통과 줄이다.
