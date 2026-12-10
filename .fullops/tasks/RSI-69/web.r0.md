---
id: handover-web
title: RSI-69 — 플러그인 README·SKILL의 status 네트워크·알림 필드·연결 폴더 문구를 코드와 맞추기
status: draft
updated: 2026-12-10
owner: web
summary: 플러그인 README·SKILL의 status 네트워크·알림 필드·연결 폴더 문구를 코드와 맞추기
key: RSI-69
role: web
goal: 플러그인 README·SKILL의 status 네트워크·알림 필드·연결 폴더 문구를 코드와 맞추기
base: dd5bae77875cc1d3b9a845241bcafba72f50ca35
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-69 — 플러그인 README·SKILL의 status 네트워크·알림 필드·연결 폴더 문구를 코드와 맞추기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/README.md`와 `adapters/skills/knowslink/SKILL.md`의 해당 문구, 새 시험 파일 하나와 `adapters/run-tests.mjs` 목록 한 줄. `mcp/skills/knowslink/SKILL.md`가 같은 문구의 사본이면 같은 뜻으로 맞춘다(아니면 손대지 않고 보고에 적는다). 추가 승인이 필요한 행위: 코드 동작·도구 응답 변경, 기존 시험 수정, 릴리스(하지 않는다).
- 원천: RSI 레저 RSI-69. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/web` / `fullops/web`. 병합 책임자: coor / main.
- 배정 사유: adapters 문서·대조 시험은 RSI-63·66을 한 web. ops는 RSI-73, dev 인박스는 보류 과제 점유.

## 현재 상황과 확인 근거 (RSI 레저, 회차 58 코드 재확인)

1. README 약 276행은 `knowslink_status`가 네트워크에 접속하지 않는다고 하지만 `mcp-connect.ts` 약 186~188행이 relay에 contacts를 조회한다. `trial_configured_unverified` 반환도 글에 없다. RSI-66 뒤 `version` 필드도 있다.
2. SKILL.md 약 48행·README 약 346행은 도착 알림 data가 `event,id,from,pending,next`뿐이라고 하지만 `mcp-events.ts` 약 181행은 보낸 쪽 표시 이름 `name`도 넣는다.
3. SKILL.md 약 12행은 새 `KNOWSLINK_AGENT_FOLDER`를 요구하지만 `defaults.ts` 약 38~40행은 생략 시 호스트별 기본 폴더를 쓴다.

## 해야 할 일과 파일 소유권

- [ ] 세 문구를 코드와 같은 뜻으로 고친다(줄 번호는 현재 파일에서 다시 확인).
- [ ] 새 시험: 알림 data 키 목록과 status 결과 키·relay 조회 여부, 기본 폴더 규칙을 코드에서 읽어 두 문서와 대조한다. 한 곳을 바꾼 메모리 사본에서는 실패하는지도 같은 시험에서 확인한다(RSI-60·63 방식).

## 완료 기준과 검증

- `cd adapters; npm test`·`npm run check` 통과(Node 22.22.2), 기존 시험 무변경.
- `fullops lint --from dd5bae77875cc1d3b9a845241bcafba72f50ca35` ERROR 0, `fullops rsi check RSI-69` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-69/qa/report.md --task RSI-69`로 시작하고 끝낼 때 `--status review`를 붙인다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. README·SKILL은 묶음 파일이라 다음 플러그인 판으로 나간다(lead).

## 갱신할 산출물

`adapters/README.md`, `adapters/skills/knowslink/SKILL.md`.

## 기대 산출물

위 두 문서, 새 시험, `.fullops/tasks/RSI-69/qa/report.md`.

## 제약·협업·후속

- 범위 없는 파괴적 정리는 하지 않는다.
- fullops 실행본: 2.9.15 설치 알림 전까지 npx 설치·`fullops install`·`upgrade`를 부르지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-69/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/web` / 49a271bc(구현), 뒤이은 보고 커밋.
- 변경 이유: README·SKILL이 status 무접속, 알림 키 `name` 누락, 연결 폴더 필수라고 적어 코드(`mcp-connect.ts` contacts 조회·`version`·`trial_configured_unverified`, `mcp-events.ts` `name`, `defaults.ts` 호스트별 기본 폴더)와 달랐다.
- 검토 필요: 같은 오해 문구 두 곳(README 기본 폴더 호스트 목록에 `orca`, Orca 절 "relay에 연결하지 않고")도 함께 고쳤다. `mcp/skills/knowslink/SKILL.md`는 사본이 아니어서 무변경.
- 검증: Node 22.22.2 `npm test` 26/26·`npm run check` 통과, 새 대조 시험은 메모리 변형 9개 실패 확인, `fullops lint` ERROR 0, `rsi check` 위반 0. 못 한 것: 없음(문서·시험만).
- 되돌리기: 커밋 revert. 산출물: [report](../tasks/RSI-69/qa/report.md).
- 남은 일: 다음 플러그인 판에 묶어 배포(lead).
