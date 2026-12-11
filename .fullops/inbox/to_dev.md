---
id: handover-dev
title: "SAR-FILES-001-DEV — 연결된 상대와 MCP로 파일 주고받기(인자·짧은 주소, 받지 않은 파일 1시간, 봉인 디스크 저장, 사용량)"
status: draft
updated: 2026-12-11
owner: dev
summary: "연결된 상대와 MCP로 파일 주고받기(인자·짧은 주소, 받지 않은 파일 1시간, 봉인 디스크 저장, 사용량)"
key: SAR-FILES-001-DEV
role: dev
goal: "연결된 상대와 MCP로 파일 주고받기(인자·짧은 주소, 받지 않은 파일 1시간, 봉인 디스크 저장, 사용량)"
base: 076fd9ec87eab1057fa1a8486f747502fc285aa5
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-FILES-001-DEV — MCP로 파일 주고받기

- 작성일: 2026-12-11
- From / To: coor → dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 의도 문서 SAR-FILES-001 범위 1–6과 암호화 추가 요구. 새 migration이 필요하면 추가(격리 DB에서만 실행).
- 추가 승인이 필요한 행위: 운영 배포·운영 DB 변경·유료 서비스(오브젝트 저장소 등) 가입, 메시지 본문 원칙(평문 오래 두지 않음·저장 중 봉인)을 지킬 수 없는 선택, 기존 시험 기대 값 변경, 의도 문서와 다른 제품 규칙. `ask`로 묻는다.
- 상위 의도: `.fullops/docs/planning/intents/SAR-FILES-001.md`(approved) — F1–F7
- 담당 / 워크트리 / 브랜치: KnowsLink / C:/Users/shin/orca/workspaces/KnowsLink/dev / fullops/dev
- 병합 책임자 / 기본 브랜치: coor / main
- 복귀: coor 터미널 term_954533e4-87fb-4300-9ed4-37874fa37860
- 동시 진행: web이 SAR-MEMORY-001-WEB를 같은 때 한다(`memory.go`·`web_api.go`·`web/src`·`policy_pages.go`). 이 과제는 그 파일들을 바꾸지 않는다. `owner_storage.go` 사용량에 파일 종류를 더하는 것은 된다.

## 현재 상황과 확인 근거

- 결정(의도 문서 `## 승인`·열린 질문): Q1 서버 디스크(기존 볼륨)에 봉인해 두고 정보만 Redis, Q2 파일 하나 10 MB·도구 인자 256 KB(설정값), Q3(주인 결정) owner가 같든 다르든 받지 않은 파일은 모두 1시간, ack하면 바로 삭제, 메시지 180초 규칙은 그대로, 알림 메시지가 사라진 뒤에도 1시간 안에는 남은 파일을 찾아 받을 수 있어야 한다. Q4 형식은 막지 않고 표시만, 이름·경로 검사, 자동 열기·실행 안 함.
- 암호화(의도 문서 `## 암호화 추가 요구`): SAR-MEMORY-001-DEV가 만든 열쇠 번호 있는 봉인 계층(`internal/relay/seal.go`, `owner_storage.go`의 유저별 데이터 열쇠)을 재사용한다. `KNOWSLINK_SEAL_KEY`와 다른 열쇠.
- 메시지 흐름: 연결(pair)·사전 승인(grant)·서명 봉투, Redis 임시 저장(`ephemeral.go`), 원격 MCP 도구(`remote_mcp.go`, `remote_tools.go`, `mcp/src/catalog.rs`), 로컬 adapter MCP(`adapters/src/mcp-*.ts`).
- 표준: files 초안(`io.modelcontextprotocol/files`, `x-mcp-file`, `upload_required`)과 확정 표준(`resource_link`, 내장 blob, `resources/read`). 구현 전에 최신 상태를 다시 확인한다(참고: https://github.com/modelcontextprotocol/experimental-ext-file-uploads).

## 적용 기준과 예외

- 공통 기준·보안 규칙. 설계 정본은 `.fullops/docs/design-docs/*`. 바꾼 만큼 갱신.
- 예외 없음.

## 먼저 읽을 문서

- `.fullops/docs/planning/intents/SAR-FILES-001.md`
- `.fullops/tasks/SAR-MEMORY-001-DEV/qa/report.md`, `reviews/226a485ec81c/report.md`
- `.fullops/docs/operations/ops-guide.md`의 메모리 배포·열쇠 관리 절
- `internal/relay/seal.go`, `owner_storage.go`, `remote_mcp.go`, `ephemeral.go`, `mcp/src/catalog.rs`

## 해야 할 일과 파일 소유권

- [ ] 호스트 확인: Claude Code·Codex·Grok Bot의 files 초안·`resource_link`·blob 지원을 실제로 확인해 표로(F7). 시험할 호스트가 없으면 초안 경로는 만들지 않고 이유를 적는다. 초안 경로를 만들면 설정으로 켜고 끈다.
- [ ] 보내기: 작은 파일은 도구 인자(base64, 256 KB까지), 큰 파일은 한 번만·크기 고정·서명된 짧은 올리기 주소. 파일 정보(이름·형식·크기·sha256)는 초안과 같은 모양.
- [ ] 받기: 파일 정보와 내장 blob(작은 파일) 또는 짧은 받기 주소(`resource_link`). 알림 메시지가 없어도 1시간 안에는 남은 파일 목록을 찾아 받는 도구·경로. ack 즉시 삭제, 1시간 만료 삭제.
- [ ] 규칙: 메시지와 같은 연결·grant 규칙, 보낸 사람·받는 사람만. 이름·경로 검사(구분자·`..`·제어 문자·예약 이름), adapter가 파일을 쓸 때 정해진 받은 파일 폴더에만, 자동 열기·실행 없음.
- [ ] 저장: 서버 디스크 봉인(유저별 데이터 열쇠), 정보는 Redis. 사용량(바이트·개수)을 유저별·에이전트별로 메모리와 같은 방식으로.
- [ ] 설정값: 크기 상한 두 개, 보관 기한(1시간), 받은 뒤 삭제, 저장 폴더. compose 볼륨이 필요하면 추가.
- [ ] 배포 자료(ops-guide): 새 볼륨·환경 변수·순서·되돌리기. 실행은 안 함.
- [ ] 설계 문서 갱신.

## 완료 기준과 검증

- F1–F7(의도 문서). F6은 격리 Postgres·Redis·relay·Rust mcp에서 작은 파일(인자)·큰 파일(주소) 왕복 각 1회, sha256 일치.
- 증명: 관련 `go test`(통합 포함), `cd mcp && cargo test --locked`, adapter를 바꿨으면 `npm test`(adapters), `fullops lint --from origin/main` ERROR 0. 합격 줄을 보고에 붙인다.
- 증거 문서: `fullops doc stamp --path tasks/SAR-FILES-001-DEV/qa/report.md --task SAR-FILES-001-DEV`.
- Docker 컨테이너·볼륨은 끝나면 이름으로 지운다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 배포에 필요한 것은 보고서와 ops-guide에 적는다.

## 갱신할 산출물

`database-design.md`, `data-model.md`, `interface-design.md`, `module-design.md`, `ops-guide.md`의 해당 절.

## 기대 산출물

relay Go 코드·시험, mcp catalog, (필요하면) adapter, 설계·운영 문서, `tasks/SAR-FILES-001-DEV/qa/report.md`(호스트별 표·쓰는 방법 포함).

## 제약·협업·후속

- 다음 dev 과제 SAR-REMOTE-KEY-SEAL-001-DEV가 같은 봉인 계층을 쓴다. 봉인 계층을 바꾸면 보고에 적는다.
- 새 LLM 리뷰·통합 시험·상시 eval 없음. 범위 없는 파괴적 정리 금지.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 쓰는 방법 / 호스트별 되는 것·안 되는 것 / 배포에 필요한 것 / 남은 일. 상세는 `tasks/SAR-FILES-001-DEV/qa/report.md`.
