---
id: handover-ops
title: RSI-81 — 툴체인 gofmt로 맞추는 make fmt 추가와 lint-go 실패 안내
status: draft
updated: 2026-12-10
owner: ops
summary: 툴체인 gofmt로 맞추는 make fmt 추가와 lint-go 실패 안내
key: RSI-81
role: ops
goal: 툴체인 gofmt로 맞추는 make fmt 추가와 lint-go 실패 안내
base: 95df3a57ecf9fe9b03205120d39e044a61db85c4
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-81 — 툴체인 gofmt로 맞추는 make fmt 추가와 lint-go 실패 안내

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `Makefile`(새 `fmt` 대상과 `.PHONY` 한 단어, `lint-go`의 위반 출력 문구 한 줄), `.fullops/guide/roles/dev.md` 68행 끝의 gofmt 문장을 `make fmt` 안내로 바꾸기(지침 순증 0). 추가 승인이 필요한 행위: `lint-go`의 검사 명령·판정 변경, 다른 lint·test 대상 변경, Go 소스 재포맷 커밋(지금 main은 툴체인 gofmt로 통과한다, 재포맷하지 않는다), 릴리스·운영 배포.
- 사람 승인: Makefile(CI) 변경이라 lead가 완료 보고 SHA로 결정 카드를 열고 쿠어 승인 뒤 병합한다. worker는 보고까지 한다.
- 원천: RSI 레저 RSI-81. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`. 병합 책임자: coor / main.
- 배정 사유: Makefile lint는 RSI-79를 한 ops 소관.

## 현재 상황과 확인 근거

- `lint-go`는 `$(go env GOROOT)/bin/gofmt -l cmd internal`(go.mod 툴체인)로 검사하고 위반이면 `Go formatting violations:`와 파일 목록만 찍는다.
- PATH의 gofmt(이 PC는 Go 1.26.0)는 넓은 한글 키가 든 i18n 사전 정렬이 달라, 에이전트가 PATH gofmt로 고치면 lint가 다시 실패한다(RSI 측정: 최근 21일 gofmt 정렬 수정 커밋 18건).
- `scripts/make.py`는 인자를 그대로 `make`에 넘긴다(Windows에서 `python3 scripts/make.py fmt`가 그대로 동작해야 한다).

## 해야 할 일과 파일 소유권

- [ ] `fmt:` 대상: `$$(go env GOROOT)/bin/gofmt -w cmd internal`.
- [ ] `lint-go` 위반 출력에 고치는 명령 한 줄을 더한다: `make fmt`(Windows는 `python3 scripts/make.py fmt`). 실패 판정·종료 코드는 그대로.
- [ ] dev.md 68행의 "Makefile의 gofmt는 … 다를 수 있다." 문장을 "Go 포맷은 `make fmt`(Windows `python3 scripts/make.py fmt`)로 맞춘다. PATH의 gofmt는 정렬이 다를 수 있다." 정도로 바꾼다(같은 길이 안팎).
- [ ] 확인(커밋하지 않음): PATH gofmt로 `internal/relay/i18n_en_human.go`를 다시 써 `make lint-go`가 실패하고 출력에 `make fmt` 안내가 찍힘 → `python3 scripts/make.py fmt` 한 번 → `lint-go` 통과 → `git status`에 그 파일 변경 없음(되돌려짐).

## 완료 기준과 검증

- 위 확인 출력과 명령을 보고에 남긴다. `fullops lint --from 95df3a57ecf9fe9b03205120d39e044a61db85c4` ERROR 0, `fullops rsi check RSI-81` 결과를 보고에 적는다.
- 증거: `fullops doc stamp --path tasks/RSI-81/qa/report.md --task RSI-81`로 시작하고 끝낼 때 `--status review`를 붙인다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

`.fullops/guide/roles/dev.md` 한 문장.

## 기대 산출물

`Makefile`, `dev.md`, `.fullops/tasks/RSI-81/qa/report.md`.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 확인 중 바꾼 Go 파일은 `git checkout --`로 되돌린다(새 파일을 만들지 않는다).

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-81/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/ops` / 205602b2.
- 변경 이유: PATH gofmt와 툴체인 gofmt의 정렬 차이로 lint가 반복 실패.
- 검토 필요: Makefile(CI) 변경이라 결정 카드와 쿠어 승인 뒤 병합.
- 검증: PATH gofmt 위반 → 안내 출력 → `make fmt` → `lint-go` 통과. lint ERROR 0, rsi check 위반 0건. Linux·macOS 실행은 못 함.
- 선택과 되돌리기: 안내는 영어 `Fix:` 한 줄. `git revert 205602b2`.
- 산출물: [QA 보고](../tasks/RSI-81/qa/report.md).
- 남은 일: 승인·병합.
