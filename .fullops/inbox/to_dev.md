---
id: handover-dev
title: "SAR-FILES-001-FIX-DEV — 파일 리뷰 medium 3건(전송 잠금 기준, 쓴 주소의 무제한 잠금 호출, Rust 큰 본문 칸 선점)과 low 3건 수정"
status: draft
updated: 2026-12-11
owner: dev
summary: "파일 리뷰 medium 3건(전송 잠금 기준, 쓴 주소의 무제한 잠금 호출, Rust 큰 본문 칸 선점)과 low 3건 수정"
key: SAR-FILES-001-FIX-DEV
role: dev
goal: "파일 리뷰 medium 3건(전송 잠금 기준, 쓴 주소의 무제한 잠금 호출, Rust 큰 본문 칸 선점)과 low 3건 수정"
base: 668ca873427fedba12d7029ea8ef61f33797996d
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-FILES-001-FIX-DEV — 파일 리뷰 수정

- 작성일: 2026-12-11
- From / To: coor → dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 아래 리뷰 발견 6건의 수정과 그 시험, ops-guide 파일 절. 공개 동작·MCP 도구 모양은 바꾸지 않는다.
- 추가 승인이 필요한 행위: 운영 배포, 기존 시험 기대 값 변경, 상한 값(결정된 10 MB·256 KB·1시간·유저당 20·전체 100) 변경.
- 상위 의도: `.fullops/docs/planning/intents/SAR-FILES-001.md`
- 담당 / 워크트리 / 브랜치: KnowsLink / C:/Users/shin/orca/workspaces/KnowsLink/dev / fullops/dev
- 복귀: coor 터미널 term_954533e4-87fb-4300-9ed4-37874fa37860
- 동시 진행: web이 SAR-FILES-001-WEB(정책 문구·사용량 화면·알림 번역)를 한다. web은 `files.go` 알림 문구 줄만 고친다. 그 줄은 건드리지 않는다.

## 현재 상황과 확인 근거

독립 리뷰 `.fullops/tasks/SAR-FILES-001-DEV/reviews/fb291e8f7bc3/report.md`와 `result.json`(설명·수정안). accept, medium 3·low 3, "medium 3건은 운영 배포 전에 고치기를 권한다":

| 심각도 | 위치 | 내용 |
|---|---|---|
| medium | `internal/relay/files.go:368` | 전송 잠금이 늘 보낸 유저 기준이라, 느린 받는 사람이 보낸 유저의 모든 전송을 막는다 |
| medium | `internal/relay/files.go:385` | 이미 쓴 주소로도 relay 행 잠금 트랜잭션을 횟수 제한 없이 부를 수 있다 |
| medium | `mcp/src/shell.rs:248` | 토큰 확인 전에 큰 본문 칸을 잡아, 익명 요청이 작은 파일 인자 보내기를 막는다 |
| low | `internal/relay/files.go:126` | 올리지 않은 예약도 12분간 개수 상한을 쓴다 |
| low | `ops-guide.md` 파일 절 | 파일을 끄거나 롤백하면 봉인 파일이 볼륨에 남는다 |
| low | `internal/relay/owner_storage.go:120` | 사용량 조회가 relay 행 잠금을 잡는다 |

## 해야 할 일과 파일 소유권

- [ ] medium 3건: 리뷰 수정안을 참고해 고치고, 각각 실패를 먼저 보이는 시험을 더한다.
- [ ] low 3건: 고치거나, 고치지 않으면 이유를 보고에 적는다(ops-guide는 남은 봉인 파일 정리 절차를 적는다).
- [ ] 설계 문서·ops-guide 해당 줄.

## 완료 기준과 검증

- 증명: 파일 관련 `go test -tags integration ./internal/relay -run 'File|OwnerStorage'`, `cd mcp && cargo test --locked`, `fullops lint --from origin/main` ERROR 0. 합격 줄을 보고에 붙인다.
- 다른 시험과 같은 Postgres·Redis를 겹쳐 돌리지 않는다(지난 보고의 겹침 실패).
- 증거 문서: `fullops doc stamp --path tasks/SAR-FILES-001-FIX-DEV/qa/report.md --task SAR-FILES-001-FIX-DEV`.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 완료 보고

브랜치 / SHA / 고친 것(발견별) / 고치지 않은 것과 이유 / 검증. 상세는 `tasks/SAR-FILES-001-FIX-DEV/qa/report.md`.
