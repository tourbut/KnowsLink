---
id: handover-ops
title: RSI-57 — docs/hosts.md 연결 실패 사유 표를 reasons.ts와 맞추고 대조 시험 더하기
status: draft
updated: 2026-12-10
owner: ops
summary: docs/hosts.md 연결 실패 사유 표를 reasons.ts와 맞추고 대조 시험 더하기
key: RSI-57
role: ops
goal: docs/hosts.md 연결 실패 사유 표를 reasons.ts와 맞추고 대조 시험 더하기
base: 59b17d58f409314302a9824977441299be65fade
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-57 — docs/hosts.md 연결 실패 사유 표를 reasons.ts와 맞추고 대조 시험 더하기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `docs/hosts.md`의 "연결 실패와 다시 연결" 사유 표(약 149~157행), 새 시험 파일 하나와 `adapters/run-tests.mjs` 목록 한 줄. `reasons.ts`의 사유 목록을 시험이 읽을 수 있게 하는 최소 export(문구·판정 무변경)는 허용. 추가 승인이 필요한 행위: 기존 시험 수정, 사유 문구·판정 변경, 릴리스·운영 배포(모두 하지 않는다).
- 원천: RSI 레저 RSI-57. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`. 병합 책임자: coor / main.
- 배정 사유: dev 인박스는 주인 판단으로 멈춘 보류 과제가 점유. 사유를 만든 RSI-53을 ops가 했다.

## 현재 상황과 확인 근거

- `adapters/src/reasons.ts`의 `Reason`에는 RSI-53이 더한 `server_unavailable`(relay HTTP 5xx), `unexpected`(그 밖의 응답, 문구에 HTTP 상태)가 있다. `docs/hosts.md` 표에는 이 둘이 없다.
- 다음 행동의 정본은 `adapters/src/mcp-connect.ts`의 `NEXT` 표다. 문서는 그 뜻을 한국어로 옮긴다.

## 해야 할 일과 파일 소유권

- [ ] 표에 `server_unavailable`(서버에 일시적인 문제가 있다 → 잠시 뒤 다시 연결한다)과 `unexpected`(서버가 예상하지 못한 응답을 보냈다(HTTP 상태 표시) → 다시 연결해도 같으면 알린다) 두 행을 `unreachable` 아래에 더한다. 문구는 `reasons.ts` ko 문구·`NEXT`와 같은 뜻.
- [ ] 새 시험: `reasons.ts`의 사유 전부가 hosts.md 표의 `reason` 칸(백틱 코드, `·`로 묶인 행 포함)에 나오는지 확인한다. 사유 목록은 하드코딩하지 않고 코드에서 읽는다.
- [ ] 다른 문서 표기는 바꾸지 않는다.

## 완료 기준과 검증

- 새 시험이 통과하고, 두 행을 빼면 실패함을 한 번 확인해 보고에 적는다.
- `cd adapters; npm test` 전부, `npm run check` 통과(Node 22.22.2).
- `fullops lint --from 59b17d58f409314302a9824977441299be65fade` ERROR 0, `fullops rsi check RSI-57` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-57/qa/report.md --task RSI-57`로 시작해 시험 발췌를 적는다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 플러그인 릴리스는 병합 뒤 lead가 판단한다.

## 갱신할 산출물

`docs/hosts.md`.

## 기대 산출물

`docs/hosts.md`, 새 시험, `.fullops/tasks/RSI-57/qa/report.md`.

## 제약·협업·후속

- 범위 없는 파괴적 정리는 하지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-57/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/ops` / 이 보고를 담은 커밋.
- 변경 이유: hosts.md 표에 `server_unavailable`·`unexpected`가 없었다. 두 행과 대조 시험을 더했다.
- 검토 필요: 없음.
- 검증한 것과 못 한 것: Node 22.22.2 `npm test` 19개·`npm run check` 통과, 두 행을 뺐을 때 시험 실패 확인. 표의 뜻 문구는 시험이 대조하지 않는다.
- 스스로 정한 선택과 되돌리는 방법: 사유 목록은 `TEXT.ko` 키를 `REASONS`로 export. 되돌리려면 이 커밋 revert.
- 산출물·로그 링크: [검증 보고](../tasks/RSI-57/qa/report.md).
- 남은 일: 없음. 플러그인 릴리스 판단은 lead.
