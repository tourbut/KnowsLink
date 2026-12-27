---
id: handover-dev
title: "CLAUDE-ROUTINE-WAKE-001 — 429 쉼 무시와 새 도착 놓침을 고치고, 멈춘 작업을 토큰 재입력 없이 다시 켜게 한다"
status: approved
updated: 2026-12-27
owner: dev
summary: "429 쉼 무시와 새 도착 놓침을 고치고, 멈춘 작업을 토큰 재입력 없이 다시 켜게 한다"
key: CLAUDE-ROUTINE-WAKE-001
role: dev
goal: "429 쉼 무시와 새 도착 놓침을 고치고, 멈춘 작업을 토큰 재입력 없이 다시 켜게 한다"
base: eaba053c695e027f4e0ed84c36afa45385fd0d4c
route: direct
from: lead
round: 1
budget: 2
test_level: lite
parallel: on
---
# CLAUDE-ROUTINE-WAKE-001 — 429 쉼 무시와 새 도착 놓침을 고치고, 멈춘 작업을 토큰 재입력 없이 다시 켜게 한다

같은 과제의 후속은 이 본문에 반영한다.

- 작성일: 2026-12-27
- From / To: lead(main 창) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위와 추가 승인이 필요한 행위: 1차 지시서(`.fullops/tasks/CLAUDE-ROUTINE-WAKE-001/dev.r0.md`)와 같다. 배포와 실제 Anthropic 호출은 하지 않는다.
- 병합 책임자 / 기본 브랜치: lead / main

## 현재 상황과 확인 근거

1차 구현 `580e1d6f129d45bb5f08d3c1a2d188110455a191`(`fullops/dev`) 위에서 고친다. lead가 diff를 읽고 찾은 것이다. 독립 리뷰는 이 수정 뒤 새 SHA로 한 번 한다.

1. **쉬는 시간이 무시된다.** `finishClaude`가 429에서 `w.Next`를 `Retry-After`로 잡는다. 쉬는 동안 기다리던 글이 읽히거나 만료되면(친구 글은 180초) `claimWake`가 `w.Pending`을 비운다. 그 뒤 새 글이 오면 `w.Next = w.Last.Add(routineSpacing)`이 쉼을 덮어써서 2분 뒤에 다시 부른다. 화면의 "쉬는 중"도 사라진다. 끄고 다시 켤 때도 쉼이 남아야 한다.
2. **새 도착을 놓친다.** 호출 중(최대 30초)에 기다리던 글이 모두 읽히고 새 글 B가 오면 `w.Pending`이 B가 된다. 이어 끝난 호출이 `w.Seen, w.Pending = w.Pending, ""`를 하므로 B를 이미 알린 것으로 적는다. B로는 영영 부르지 않는다. 끝낼 때는 그 호출이 알린 집합(`job.Wake.Pending`)만 알린 것으로 적어야 한다.
3. **멈춘 뒤 토큰을 다시 넣어야 한다.** 400(작업 일시 정지)이나 403은 주인이 claude.ai에서 고치면 같은 토큰이 다시 통한다. 토큰은 한 번만 보이므로 지금은 새로 만들어야 한다.

## 적용 기준과 예외

1차 지시서와 같다. 기존 시험의 기대 값은 바꾸지 않는다.

## 먼저 읽을 문서

- `internal/relay/routine_wake.go`의 `claimWake`·`finishRoutine`, `internal/relay/claude_wake.go`, 두 시험 파일

## 해야 할 일과 파일 소유권

소유 파일은 1차와 같다.

- [ ] 1번과 2번을 공용 엔진에서 한 번에 고친다. Grok도 같은 결함이 있으면 함께 고쳐지게 하고, Grok 시험의 기대 값은 그대로 둔다.
- [ ] 수정 전 코드에서 실패하는 시험을 결함마다 하나씩 둔다.
- [ ] 멈춘 작업에 "다시 켜기"를 보이고 5분 재인증 뒤 저장된 토큰으로 다시 시작하게 한다. 토큰을 열 수 없는 경우(`routineSealLost`)만 다시 등록하게 둔다. 멈춤 까닭 문구(ko/en)를 여기에 맞춘다.
- [ ] `claudeBuiltinDeny`에 `McpEvents`와 `ScheduleWakeup`을 더한다. 불려 온 대화가 스스로 계속 깨어나 사용량을 쓰는 것을 막는다(공식 tools-reference에 있는 이름).
- [ ] 문서와 `qa/report.md`에서 바뀐 사실만 고친다.

## 완료 기준과 검증

- 위 결함 시험이 통과하고, 기존 `Routine`·`Claude` 단위 시험과 격리 통합 시험이 기대 값 변경 없이 통과한다. 화면을 바꿨으면 `cd web && npm test && npm run build`도 통과한다.
- `fullops lint --from 1845716ca46b1fb979ccad10f9229ef580fb9bd3` 통과. 결과는 `qa/report.md`에 절을 덧붙인다.
- 시험용 Docker 자원은 `kl-claudewake-` 접두어로 만들고 보고 전에 그 이름만 지정해 지운다.

## 갱신할 산출물

1차에서 고친 문서 가운데 멈춤·다시 켜기를 적은 곳.

## 기대 산출물

코드, 시험, 문서, `qa/report.md`.

## 제약·협업·후속

작은 수정이라 나누지 않는다. 공유 전제: 없음(1차 수정).

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/<과제 키>/qa/report.md`(역할별로 나눈 키는 `<키>-DEV` 그대로) 링크로 대신한다. 브랜치와 완료 SHA는 여기에 적는다. worker_done 메시지에만 적지 않는다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다. 다른 역할의 후속(예: tester 독립 QA)은 `fullops done --followup "<역할>: <글>"`로 넘기면 병합할 때 PLANS.md `## 완료 보고 후속 요청`에 등재된다.
UI 파일을 바꿨으면 `디자인 스킬: <스킬>(<단계>), …`나 `디자인 스킬: 없음(<사유>)` 한 줄을 적는다(R-12).
결함을 고쳤으면 `같은 꼴: <찾은 명령> → <결과>` 한 줄로 같은 결함이 다른 자리에도 있는지 찾은 것을 적는다. 찾지 않았으면 `같은 꼴: 없음(<사유>)`이다.
lint DEP-001이 있으면 파일별 의존성 변경 여부·필요성·표준 라이브러리 대안을 적는다. 의존성 변경이 없으면 그 근거를 적는다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

### dev 보고 (2026-12-27, round 1)

- 브랜치 / SHA: `fullops/dev` / 수정 `097a37df`(1차 `580e1d6f` 위)
- 변경 이유: 429 쉼이 새 도착에 덮어써지던 것, 호출 중 온 글을 알린 것으로 적던 것(Grok도 같음), 멈춘 작업에 토큰을 다시 넣어야 하던 것을 고쳤다. deny에 `McpEvents`·`ScheduleWakeup`을 더했다
- 검토 필요: 공용 엔진 `claimWake`에서 호출 중(lease)에는 대기 집합이 비어도 `Pending`을 지우지 않게 바꿨다. `finishRoutine`·`finishClaude`는 `job.Wake.Pending`만 알린 것으로 적는다. 멈춘 작업의 다시 켜기는 401·404에도 버튼이 보인다(지시서대로 seal 분실만 제외)
- 검증: 결함마다 수정 전에 실패한 시험 3개가 이제 통과한다. 기존 단위·격리 통합 시험은 기대 값을 바꾸지 않고 통과했다. web test·build 통과, `fullops lint` 통과
- 못 한 것: 실제 claude.ai 호출과 deny 적용(1차와 같음), 화면 재확인(버튼 조건만 바뀜)
- 스스로 정한 선택과 되돌리기: 다시 켤 때 멈춰 있던 동안 온 글로는 부르지 않는다(꺼짐→켜짐과 같음). 다시 등록할 때는 쉼을 이어 받지 않는다. 되돌리려면 이 커밋을 revert한다
- 산출물: [report.md](../tasks/CLAUDE-ROUTINE-WAKE-001/qa/report.md) "1차 수정" 절, `docs/hosts.md`, D05
- 디자인 스킬: 없음(멈춘 카드에 기존 "다시 켜기" 버튼을 보이는 조건만 바꿨다)
- 같은 꼴: `grep -n 'w.Seen, w.Pending = w.Pending' internal/relay/*.go` → finish 두 곳은 고쳤고, lease 만료 갈래도 Pending을 지키게 해서 함께 고쳐졌다
- 남은 일: 새 SHA로 독립 리뷰, 운영 배포(lead 승인)
