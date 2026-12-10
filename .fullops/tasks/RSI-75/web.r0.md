---
id: handover-web
title: RSI-75 — Orca 플러그인이 대기 집합이 줄 때 새 도착으로 세지 않게
status: draft
updated: 2026-12-10
owner: web
summary: Orca 플러그인이 대기 집합이 줄 때 새 도착으로 세지 않게
key: RSI-75
role: web
goal: Orca 플러그인이 대기 집합이 줄 때 새 도착으로 세지 않게
base: ed48934f38938d3efe45d2d7029d664c3bd8d016
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-75 — Orca 플러그인이 대기 집합이 줄 때 새 도착으로 세지 않게

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `internal/relay/text_events.go`의 `arrivalFrame`(frame에 필드 더하기, 기존 `queue` 필드 유지), `orca-plugin/src/worker.ts`의 arrival 처리, 새 시험(Go 새 시험 함수, `orca-plugin` 새 시험 케이스는 새 파일 또는 새 최상위 시험으로만). 추가 승인이 필요한 행위: 기존 시험 함수 본문 수정, relay의 arrival 전송 조건 변경, 운영 배포(하지 않는다 — relay 변경의 배포는 병합 뒤 사람 승인), 릴리스.
- 원천: RSI 레저 RSI-75. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/web` / `fullops/web`. 병합 책임자: coor / main.
- 배정 사유: dev 인박스는 주인 판단으로 멈춘 보류 과제가 점유, ops는 0.1.9 릴리스. relay·plugin 양쪽 작은 변경이라 한 역할이 맞춘다.

## 현재 상황과 확인 근거

- relay `arrivalFrame`은 queued 집합 전체의 sha256 앞 8바이트(`queue`) 하나만 보낸다. 집합이 직전과 다르고 비어 있지 않으면 보낸다(약 190행). 하나를 lease해 집합이 줄어도 digest가 바뀐다.
- worker(`orca-plugin/src/worker.ts` 약 145~152행)는 저장한 digest와 다르면 `arrived()`로 센다. digest 하나로는 늘어남과 줄어듦을 구분할 수 없어 worker만 고쳐서는 풀리지 않는다(같은 개수로 하나 빠지고 하나 들어온 경우도 있다).

## 해야 할 일과 파일 소유권

- [ ] relay: frame에 queued 메시지 ID별 짧은 해시 목록(예: 각 ID sha256 앞 4바이트 hex, 정렬)을 더한다. ID 자체는 싣지 않는다. 기존 `queue` 필드는 그대로 둔다(옛 worker 호환).
- [ ] worker: 해시 목록이 있으면 저장한 목록에 없는 해시가 하나라도 있을 때만 `arrived()`로 세고, 목록은 늘 새 값으로 저장한다. 목록이 없으면(옛 relay) 지금의 digest 규칙을 그대로 쓴다. shortcut 주석은 새 규칙에 맞게 고친다.
- [ ] 새 시험: worker — {a,b} 뒤 {b}는 세지 않음, {b} 뒤 {b,c}는 셈, 같은 목록 반복은 세지 않음, 목록 없는 frame은 옛 규칙. relay — frame에 정렬된 해시 목록과 기존 `queue`가 함께 있음.

## 완료 기준과 검증

- relay Go 시험(`go test ./internal/relay/...` 범위의 관련 패키지), orca-plugin 시험 전부 통과. 기존 worker 시험 무변경.
- `fullops lint --from ed48934f38938d3efe45d2d7029d664c3bd8d016` ERROR 0, `fullops rsi check RSI-75` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-75/qa/report.md --task RSI-75`로 시작하고 끝낼 때 `--status review`를 붙인다. 보고에 "relay 변경은 운영 배포 전까지 효과 없음, 옛 relay와 함께 돌아도 지금과 같음"을 확인한 근거를 적는다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

하지 않는다. 병합 뒤 lead가 relay 배포를 결정 카드로 사람 승인에 올린다.

## 갱신할 산출물

없음.

## 기대 산출물

`internal/relay/text_events.go`, `orca-plugin/src/worker.ts`, 새 시험, `.fullops/tasks/RSI-75/qa/report.md`.

## 제약·협업·후속

- 범위 없는 파괴적 정리는 하지 않는다. 운영 서버·DB에 닿지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-75/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.

- 브랜치 / SHA: `fullops/web` / 0ffa67af(구현), 뒤이은 보고 커밋.
- 변경 이유: digest 하나로는 대기 집합 축소와 새 도착을 구분할 수 없어, opt-in 헤더 `X-Knowslink-Arrival-Marks: 1`에 대기 ID별 sha256 앞 4바이트 mark를 정렬해 SSE 필드 줄 `queued:`로 싣고 worker는 새 mark가 있을 때만 센다.
- 검토 필요: data JSON 필드 대신 별도 SSE 줄과 별도 헤더를 썼다(배포된 플러그인 0.2.1의 엄격 regex와 기존 시험 길이 단언 보존). 새 시험은 새 파일 `text_events_marks_test.go`, `worker.marks.test.ts`에만 있다.
- 검증: `go test ./internal/relay/...` ok, `orca plugin test` 10/10, `fullops lint` ERROR 0. 못 한 것: Postgres 통합 경로·실제 Orca 수동 확인.
- 되돌리기: 커밋 revert. 산출물: [report](../tasks/RSI-75/qa/report.md).
- 남은 일: relay 운영 배포(병합 뒤 사람 승인), 플러그인 릴리스.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.
