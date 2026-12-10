---
id: handover-web
title: RSI-78 — Windows knowslink_status의 ACL 검사 비용을 줄여 inbox.test 부하 실패 없애기(보안 경계 유지)
status: draft
updated: 2026-12-10
owner: web
summary: Windows knowslink_status의 ACL 검사 비용을 줄여 inbox.test 부하 실패 없애기(보안 경계 유지)
key: RSI-78
role: web
goal: Windows knowslink_status의 ACL 검사 비용을 줄여 inbox.test 부하 실패 없애기(보안 경계 유지)
base: 7c0833d28e772db5ac68f2305639cca3eeee51ce
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-78 — Windows knowslink_status의 ACL 검사 비용을 줄여 inbox.test 부하 실패 없애기(보안 경계 유지)

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/src/private-files.ts`(Windows ACL 검사 호출 방식), 필요하면 `text.ts`의 `memberTransport`가 세 경로를 넘기는 자리, 새 시험 파일 하나와 `adapters/run-tests.mjs` 한 줄. 추가 승인이 필요한 행위: 검사 기준(허용 SID·권한) 완화, 비Windows 동작 변경, 실패 오류(`PrivateFolderError`)·문구 변경, 기존 시험 수정(`inbox.test.ts` 포함), 릴리스(하지 않는다).
- 원천: RSI 레저 RSI-78. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/web` / `fullops/web`. 병합 책임자: coor / main.
- 배정 사유: 연결·상태 경로는 RSI-66·69를 한 web. ops는 0.1.10 릴리스 준비(이 과제는 0.1.10에 넣지 않는다), dev 인박스는 보류 과제 점유.

## 현재 상황과 확인 근거

- `knowslink_status` → `configuredMemberTransport()` → `memberTransport()`가 폴더·`agent.json`·`private.pem`마다 `privatePath()`를 불러 Windows에서 `powershell.exe` ACL 검사를 3번 띄운다(status 1회 약 1.1초, RSI 측정).
- 그 지연이 `inbox.test.ts` 약 227행 `nextPollAt - Date.now() > 10000` 여유를 먹어 부하 때 실패한다. 오늘 lead의 RSI-71 병합 lint에서도 한 번 실패했다(RSI는 20개 동시 실행 40/40 재현).

## 해야 할 일과 파일 소유권

- [ ] 먼저 세 경로를 powershell 한 번으로 검사하는 쪽(같은 검사 기준, 경로마다 같은 판정)을 택한다.
- [ ] 그것만으로 300ms 목표에 못 미치면, 같은 프로세스 안에서 이미 통과한 (경로, 크기·mtime·ctime) 재검사 생략을 더할 수 있다. 단 ACL만 바꾼(내용·크기 그대로) 파일이 다음 검사에서 다시 거절되는지 표적 시험으로 증명될 때만이다. 증명되지 않으면 캐시는 넣지 않고 측정값을 보고한다.
- [ ] 새 표적 시험(Windows): 통과한 사설 파일에 다른 사용자/Everyone 권한을 더하면 다음 status·`privatePath`가 `PrivateFolderError`로 거절한다. 비Windows에서는 건너뛴다고 출력한다.

## 완료 기준과 검증

- Windows에서 시험 고정 장치의 `knowslink_status` 1회 시간: 전후 측정 명령과 값을 보고에 남긴다(목표 300ms 미만, 못 미치면 값과 이유).
- 기존 `dist/inbox.test.js` 20개 동시 실행 2회 실패 수(이전 40/40)를 보고에 남긴다.
- `cd adapters; npm run check`·`npm test` 통과(Node 22.22.2), 기존 시험 무변경.
- `fullops lint --from 7c0833d28e772db5ac68f2305639cca3eeee51ce` ERROR 0, `fullops rsi check RSI-78` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-78/qa/report.md --task RSI-78`로 시작하고 끝낼 때 `--status review`를 붙인다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

없음.

## 기대 산출물

`adapters/src/private-files.ts`(와 필요하면 `text.ts`), 새 시험, `.fullops/tasks/RSI-78/qa/report.md`.

## 제약·협업·후속

- 보안 경계(사설 폴더 ACL 검사)는 약하게 하지 않는다. 시험은 임시 폴더만 쓰고 끝나면 지운다.
- fullops 실행본: 2.9.15 설치 알림 전까지 npx 설치·`fullops install`·`upgrade`를 부르지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-78/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.

- 브랜치 / SHA: `fullops/web` / 549ee5dc(코드·시험·QA 보고).
- 변경 이유: status 1회에 PowerShell ACL 검사 3회(약 1.5초)가 inbox.test의 10초 여유를 부하 때 먹었다. 세 경로를 1회로 묶고, 같은 프로세스에서 통과한 (dev, ino, 크기, mtime, ctime) 경로는 재검사를 생략한다.
- 검토 필요: 캐시 키의 안전성(ACL·소유자·상속 변경이 ctime을 바꾼다는 근거), `privatePaths`가 하나씩 검사할 때와 같은 경로·오류로 실패하는지.
- 검증한 것: 새 표적 시험(파일 Everyone·폴더 Users·상속 Everyone → 다음 status·`privatePath` 거절, 키에서 ctime을 빼면 실패하는 변이 확인), status ACL 시간 1558ms → 첫 호출 약 480ms·이후 약 1ms, inbox.test 20개 동시 2회 0/20·0/20, `npm run check`·`npm test` 27/27(Node 22.22.2). 못 한 것: 비Windows 실행.
- 스스로 정한 선택과 되돌리기: 캐시 상한 256(넘으면 비움), birthtime도 키에 넣음. 캐시만 빼려면 `passedACL.get(path) !== key` 조건 제거, 전체는 revert.
- 산출물·로그: [QA 보고](../tasks/RSI-78/qa/report.md), 측정 스크립트·로그 `D:/workspace/KnowsLink/.devtools/rsi78/`.
- 남은 일: 없음. `connect.ts`·`login.ts`의 연속 `privatePath` 호출도 `privatePaths`로 묶을 수 있으나 승인 범위 밖이라 두었다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.
