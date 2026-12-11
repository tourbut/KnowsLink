---
id: handover-dev
title: SAR-MEMORY-001-DEV — 유저 메모리와 에이전트별 메모리를 서버 봉인 Postgres 테이블에 두고 원격 MCP 도구 다섯 개와 사용량 집계를 만든다
status: draft
updated: 2026-12-11
owner: dev
summary: 유저 메모리와 에이전트별 메모리를 서버 봉인 Postgres 테이블에 두고 원격 MCP 도구 다섯 개와 사용량 집계를 만든다
key: SAR-MEMORY-001-DEV
role: dev
goal: 유저 메모리와 에이전트별 메모리를 서버 봉인 Postgres 테이블에 두고 원격 MCP 도구 다섯 개와 사용량 집계를 만든다
base: f1fc7405d15c3f4548deeba61abd4bde51388663
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-MEMORY-001-DEV — 유저 메모리와 에이전트별 메모리

- 작성일: 2026-12-11
- From / To: coor → dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 의도 문서 SAR-MEMORY-001의 범위 1–4(저장·권한·MCP 도구·사용량). 새 Postgres migration 추가, 격리 DB·격리 relay+mcp에서만 실행.
- 추가 승인이 필요한 행위: 운영 배포, 운영 DB 변경, 유료 서비스 가입, 기존 시험 변경(기대 값을 바꾸는 것), 의도 문서와 다른 제품 규칙. 이런 일은 `ask`로 묻는다.
- 상위 의도: `.fullops/docs/planning/intents/SAR-MEMORY-001.md`(approved) — 성공 기준 S1·S2·S3·S4·S6
- 담당 / 워크트리 / 브랜치: KnowsLink / C:/Users/shin/orca/workspaces/KnowsLink/dev / fullops/dev (main f1fc7405에서 새로 시작, 옛 중단 과제 커밋은 archive 브랜치로 옮김)
- 병합 책임자 / 기본 브랜치: coor / main
- 복귀: coor 터미널 term_954533e4-87fb-4300-9ed4-37874fa37860

## 현재 상황과 확인 근거

- 주인 지시와 결정은 의도 문서 `## 배경`·`## 승인`에 있다. M1 서버 암호화(주인 결정), M2 상한 8 KB/메모리·유저당 합계 1 MB·1,000개(설정값), M3 에이전트 철회 시 메모리 남김(사용량에 계속 셈), M4 보관 기한 없음(계정 삭제 때 함께).
- 원격 MCP: Rust `mcp/`가 공개 `POST /mcp`를 받아 Go relay 내부 MCP API(`internal/relay/remote_internal.go`, `remote_mcp.go`)로 넘긴다. 도구 목록은 `mcp/src/catalog.rs`.
- 상태: relay는 `relay_state` JSON 한 행(`internal/relay/store.go`, `internal/database`)을 transaction으로 읽고 쓴다. 메시지는 Redis(D049–D052). 메모리는 이 JSON에 넣지 않는다(JSON 행 잠금·파싱이 처리량을 정한다는 2026-11-07 측정).
- 봉인: `internal/relay/seal.go`의 `Sealer`(AES-256-GCM, AAD). 기존 키 재사용 여부는 dev가 정한다(키 용도 분리 추천).
- migration: `db/migrations/0000N_*.sql`(goose). 쿼리는 `db/queries`.

## 적용 기준과 예외

- 공통 기준 `.fullops/guide/rules/common/README.md`와 코딩·테스트·보안 규칙.
- 설계 정본: `.fullops/docs/design-docs/{architecture,data-model,database-design,interface-design,module-design}.md`. 바꾼 만큼 갱신한다.
- 예외 없음. 기존 권한·인증·untrusted 표시 기준을 완화하지 않는다.

## 먼저 읽을 문서

- `.fullops/docs/planning/intents/SAR-MEMORY-001.md`
- `.fullops/guide/roles/dev.md`
- `.fullops/docs/design-docs/database-design.md`(Redis·relay_state 절), `interface-design.md`(MCP 도구 절)
- `internal/relay/remote_internal.go`, `remote_mcp.go`, `seal.go`, `mcp/src/catalog.rs`

## 해야 할 일과 파일 소유권

- [ ] 새 migration: 메모리 테이블(ID, owner, agent nullable, 봉인 본문, 바이트 수, 만든·고친 시각)과 유저별·에이전트별 사용량을 바로 셀 수 있는 방식(인덱스나 집계). Down은 안전하게.
- [ ] relay store: 저장·찾기·목록·수정·삭제와 사용량. 권한(유저 메모리=같은 owner의 활성 에이전트 모두, 에이전트별=그 에이전트만, 다른 owner·연락처 불가). 상한 초과는 정해진 오류 코드.
- [ ] 봉인: AAD에 owner·agent·메모리 ID. 평문은 DB·로그·receipt에 없다. 찾기는 서버가 그 유저 메모리를 열어 대조.
- [ ] 내부 MCP API와 `mcp/src/catalog.rs`에 `knowslink_memory_save`·`_search`·`_list`·`_update`·`_delete`(`scope: user|agent`). 읽은 본문은 untrusted 표시. read_only·destructive 주석을 맞게.
- [ ] 웹이 부를 relay 쪽 함수(유저 세션으로 두 메모리 목록·삭제·사용량)까지 만든다. `/web/api` 경로와 화면은 web 과제가 맡으므로 만들지 않는다(함수 이름·형태는 보고에 적는다).
- [ ] 설정값: 상한 세 개와 봉인 키 환경 변수. 운영 배포 절차 문서에 새 환경 변수와 migration을 적는다(실행은 안 함).
- [ ] 설계 문서 갱신.

예상 규모: Go 600–900줄(시험 포함), Rust 수십 줄, SQL 수십 줄. SIZE-002가 나면 이유를 보고에 적는다.

## 완료 기준과 검증

- S1–S4·S6(의도 문서). S6은 격리 Postgres·Redis·relay·mcp를 띄워 MCP 클라이언트로 다섯 도구 왕복 1회, 두 에이전트·다른 owner 하나로 권한 확인.
- 증명: `go test ./internal/...` 중 메모리 시험, `cd mcp && cargo test --locked`, `fullops lint --from origin/main` ERROR 0. 출력 합격 줄을 보고에 붙인다.
- 증거 문서: `fullops doc stamp --path tasks/SAR-MEMORY-001-DEV/qa/report.md --task SAR-MEMORY-001-DEV`로 시작.
- 로그·임시 산출물은 `.fullops/local/` 또는 `.devtools/`. Docker 컨테이너·볼륨은 끝나면 이름으로 지운다.

### UI 작업의 디자인 기준과 검증

해당 없음(웹 화면은 SAR-MEMORY-001-WEB).

### 운영 배포 작업

해당 없음. 운영 서버에 닿지 않는다. 배포 때 필요한 것(새 환경 변수, migration 순서, 되돌리기)은 보고서에 적는다.

## 갱신할 산출물

`database-design.md`, `data-model.md`, `interface-design.md`, `module-design.md`의 해당 절.

## 기대 산출물

migration, relay Go 코드·시험, mcp catalog, 설계 문서, `tasks/SAR-MEMORY-001-DEV/qa/report.md`.

## 제약·협업·후속

- 다음 과제 SAR-MEMORY-001-WEB(web)과 SAR-FILES-001-DEV(dev)가 이 store·MCP 목록·사용량 집계를 이어 쓴다. 사용량 집계는 파일도 같은 방식으로 셀 수 있게 이름을 일반적으로 둔다(예: 종류별).
- 새 LLM 리뷰·통합 시험·상시 eval을 더하지 않는다. 범위 없는 파괴적 정리 금지.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 웹 과제가 쓸 함수 / 배포에 필요한 것 / 남은 일. 항목당 1~2줄, 상세는 `tasks/SAR-MEMORY-001-DEV/qa/report.md`.
