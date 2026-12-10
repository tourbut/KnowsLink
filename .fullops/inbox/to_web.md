---
id: handover-web
title: RSI-71 — text.ts에서 이벤트 수신(listen·SSE)을 새 모듈로 떼어 내기(동작 무변경)
status: draft
updated: 2026-12-10
owner: web
summary: text.ts에서 이벤트 수신(listen·SSE)을 새 모듈로 떼어 내기(동작 무변경)
key: RSI-71
role: web
goal: text.ts에서 이벤트 수신(listen·SSE)을 새 모듈로 떼어 내기(동작 무변경)
base: afa25e33195ab223640c61f812e36939934a5ced
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-71 — text.ts에서 이벤트 수신(listen·SSE)을 새 모듈로 떼어 내기(동작 무변경)

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/src/text.ts`와 새 모듈 하나(예: `text-events.ts`). 기존 시험 파일은 손대지 않는다: `TextTransport.listen`은 같은 시그니처로 남아 새 모듈의 함수에 맡기고, 옮긴 공개 이름이 있으면 `text.ts`가 다시 내보낸다. 추가 승인이 필요한 행위: 동작·오류 문구·크기 상한 변경, 기존 시험 수정, 새 기능, 릴리스(하지 않는다).
- 원천: RSI 레저 RSI-71(533줄). RSI-47·RSI-70과 같은 방식. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/web` / `fullops/web`. 병합 책임자: coor / main.
- 배정 사유: `listen`의 오류 경로는 RSI-56에서 web이 고쳤다. ops는 RSI-70(`orca-host.ts`), dev 인박스는 보류 과제 점유. 두 과제의 파일은 겹치지 않는다.

## 현재 상황과 확인 근거

- `TextTransport.listen`(약 96~152행): `openEvents` 응답의 오류 처리(`relayHttpError`), content-type 확인, SSE frame 읽기(64KiB·4096자 상한, `\r\n` 정규화, `event: ready|arrival` + `data: {}`만 허용, `:` 주석 무시), abort 처리.
- `text.ts`를 import하는 파일이 20개가 넘는다(`mcp-*.ts`, `orca*.ts`, `inbox.ts`, 시험 다수). import 경로는 바꾸지 않는 쪽을 택한다.

## 해야 할 일과 파일 소유권

- [ ] SSE 응답 읽기(오류 응답 처리 포함)를 새 모듈의 함수로 옮기고 `listen`은 `openEvents` 뒤 그 함수를 부르는 얇은 메서드로 둔다. 줄 이동 외 코드 변경은 하지 않는다.
- [ ] 보고에 옮긴 이름 목록과 두 파일 줄 수를 적는다.

## 완료 기준과 검증

- `cd adapters; npm run check`·`npm test` 전부 통과(Node 22.22.2), `git diff --stat`에 시험 파일 없음.
- 새 모듈이 묶음에 들어가는지 plugin-release.md 4절의 `--verify`로 확인(exit 0).
- `fullops lint --from afa25e33195ab223640c61f812e36939934a5ced` ERROR 0, `fullops rsi check RSI-71` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-71/qa/report.md --task RSI-71`로 시작하고 끝낼 때 `--status review`를 붙인다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

없음.

## 기대 산출물

`adapters/src/text.ts`, 새 모듈, `.fullops/tasks/RSI-71/qa/report.md`.

## 제약·협업·후속

- 범위 없는 파괴적 정리는 하지 않는다.
- fullops 실행본: 2.9.15 설치 알림 전까지 npx 설치·`fullops install`·`upgrade`를 부르지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-71/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/web` / d455adec(구현), 이 기록 커밋이 HEAD.
- 변경 이유: `listen`의 SSE 읽기를 `adapters/src/text-events.ts`의 `readArrivalStream`으로 옮겼다. `text.ts` 533→478줄, 새 모듈 62줄.
- 검토 필요: 줄 이동 외 변경은 들여쓰기·prettier 줄바꿈 하나, 미사용 `relayHttpError` import 제거뿐.
- 검증: Node 22.22.2 `npm run check`·`npm test`(26/26), `package_plugin.py --verify` exit 0, lint ERROR 0, `rsi check` 위반 0. 못 한 것 없음.
- 선택과 되돌리기: 모듈 이름 `text-events.ts`, 함수 이름 `readArrivalStream`. 되돌리려면 이 커밋을 revert.
- 산출물: [tasks/RSI-71/qa/report.md](../tasks/RSI-71/qa/report.md). 남은 일 없음.
