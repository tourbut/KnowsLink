---
id: handover-web
title: RSI-85 — mcp 크레이트의 serde_json을 1.0.157로 올려 RUSTSEC 공지 3건 닫기
status: draft
updated: 2026-12-10
owner: web
summary: mcp 크레이트의 serde_json을 1.0.157로 올려 RUSTSEC 공지 3건 닫기
key: RSI-85
role: web
goal: mcp 크레이트의 serde_json을 1.0.157로 올려 RUSTSEC 공지 3건 닫기
base: 877db6fda332702a18ece06dd5de789638c79fbf
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-85 — mcp 크레이트의 serde_json을 1.0.157로 올려 RUSTSEC 공지 3건 닫기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `mcp/Cargo.toml`의 `serde_json` 요구 판(`1.0.154` → `1.0.157`, features 그대로)과 `mcp/Cargo.lock`의 serde_json 항목. 추가 승인이 필요한 행위: 다른 크레이트 판 변경(`cargo update` 전체 실행 금지 — `cargo update -p serde_json --precise 1.0.157`처럼 그 하나만), 코드·시험 변경, 운영 배포(하지 않는다).
- 원천: RSI 레저 RSI-85(RUSTSEC-2026-0650 스택 넘침, 0649 RawValue 검사 생략, 0659 오류 문구; 1.0.156~1.0.157 수정). 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/web` / `fullops/web`. 병합 책임자: coor / main.
- 배정 사유: 의존성 잠금 작업은 RSI-83을 한 web. ops는 RSI-84, dev 인박스는 보류 과제 점유.

## 해야 할 일

- [x] `mcp/Cargo.toml` serde_json 요구 판을 1.0.157로, `Cargo.lock`은 serde_json만 갱신. `git diff mcp/Cargo.lock`에 serde_json(과 그 판이 꼭 끌어오는 의존) 외 변경이 없는지 확인하고, 있으면 그 목록과 이유를 보고한다.
- [x] 전후 취약점 확인: `cargo audit`이 있으면 그것, 없으면 OSV querybatch(Cargo.lock 전체)로. 쓴 명령과 출력 요약을 보고에 남긴다.

## 완료 기준과 검증

- `mcp/Cargo.lock`의 serde_json 판 >= 1.0.157, serde_json 공지 0건.
- `mcp`에서 `cargo test`·`cargo clippy`(레포의 lint가 쓰는 플래그) 통과, `fullops lint --from 877db6fda332702a18ece06dd5de789638c79fbf` ERROR 0, `fullops rsi check RSI-85` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-85/qa/report.md --task RSI-85`로 시작하고 끝낼 때 `--status review`를 붙인다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

하지 않는다. 운영 MCP 서버 반영은 병합 뒤 lead가 결정 카드로 사람 승인에 올린다.

## 갱신할 산출물

없음.

## 기대 산출물

`mcp/Cargo.toml`, `mcp/Cargo.lock`, `.fullops/tasks/RSI-85/qa/report.md`.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 범위 없는 파괴적 정리는 하지 않는다. 빌드 산출물(`target/`)은 커밋하지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-85/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
lint DEP-001이 있으면 파일별 의존성 변경 여부·필요성·표준 라이브러리 대안을 적는다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

### RSI-85 완료 보고

- 브랜치 / SHA: `fullops/web` / 변경 `3d37af4a`, 보고 커밋 이후 HEAD.
- 변경 이유: serde_json 1.0.154의 RUSTSEC-2026-0649/0650/0659를 1.0.157로 닫음. Cargo.lock은 serde_json version·checksum 2줄만, 다른 의존 변화 없음.
- 검토 필요: 없음. DEP-001 해당 없음(새 의존 없음, 기존 판 상향만).
- 검증: OSV querybatch(84개) 전 1건 3공지 → 후 0건. `cargo test` 17 passed. `cargo clippy --all-targets` 통과(경고 7건은 base에도 같은 기존 경고, `-D warnings`면 실패). lint ERROR 0, `fullops rsi check` 위반 0.
- 못 한 것: `cargo audit` 미설치라 OSV로 대체. 운영 반영 안 함.
- 스스로 정한 선택: clippy 플래그가 레포에 없어 `--all-targets` 기본 경고 수준 사용. 로컬 toolchain에 clippy 구성 요소 설치(레포 무변경). 되돌리기: `git revert 3d37af4a`.
- 산출물: [tasks/RSI-85/qa/report.md](../tasks/RSI-85/qa/report.md).
- 남은 일: `src/shell.rs`·`src/json.rs` clippy 경고 7건 정리(후속 후보), 운영 MCP 반영은 lead 결정.
