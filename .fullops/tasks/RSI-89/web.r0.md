---
id: handover-web
title: RSI-89 — inbox.test 백오프 단언의 기준 시각을 status.lastErrorAt으로 바꿔 부하 플레이크 없애기
status: draft
updated: 2026-12-10
owner: web
summary: inbox.test 백오프 단언의 기준 시각을 status.lastErrorAt으로 바꿔 부하 플레이크 없애기
key: RSI-89
role: web
goal: inbox.test 백오프 단언의 기준 시각을 status.lastErrorAt으로 바꿔 부하 플레이크 없애기
base: 476489ebb40395f073c6c8031fafe8f9f4c084f0
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-89 — inbox.test 백오프 단언의 기준 시각을 status.lastErrorAt으로 바꿔 부하 플레이크 없애기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/src/inbox.test.ts` 264행의 비교 기준만 `Date.now()` → `Date.parse(status.lastErrorAt)`(임계 10000과 다른 단언 무변경, `lastErrorAt` 존재 단언 한 줄 추가 허용). 추가 승인이 필요한 행위: 제품 코드 변경, 다른 시험 변경.
- 사람 승인: 기존 시험 변경이라 lead가 완료 SHA로 결정 카드를 열고 승인 뒤 병합한다. worker는 보고까지 한다.
- 원천: RSI 레저 RSI-89(12-10 lint 실패 head 696ac101의 264행). 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/web` / `fullops/web`. 병합 책임자: coor / main.

## 해야 할 일

- [ ] 264행 기준 시각 변경. 제품 코드에서 `nextPollAt`이 `lastErrorAt` 뒤 delay로 잡히는지 코드 위치를 보고에 한 줄로 적는다(단언이 결정적으로 성립하는 근거).
- [ ] `dist/inbox.test.js` 20개 동시 실행 결과(통과 수)를 보고에 남긴다.

## 완료 기준과 검증

- `npm test` 통과, 20/20 동시 실행 통과, `fullops lint --from 476489ebb40395f073c6c8031fafe8f9f4c084f0` ERROR 0, `fullops rsi check RSI-89` 결과(기존 시험 변경 위반은 예상됨 — 그대로 보고).
- 증거: `fullops doc stamp --path tasks/RSI-89/qa/report.md --task RSI-89`로 시작하고 끝낼 때 `--status review`를 붙인다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

없음.

## 기대 산출물

`adapters/src/inbox.test.ts`, `.fullops/tasks/RSI-89/qa/report.md`.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 범위 없는 파괴적 정리는 하지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-89/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.
