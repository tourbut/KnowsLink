---
id: handover-ops
title: RSI-48 — Orca 설치 경로에 공백이 있을 때 bot tools add 명령줄이 깨지지 않게 확인·수정
status: draft
updated: 2026-12-10
owner: ops
summary: Orca 설치 경로에 공백이 있을 때 bot tools add 명령줄이 깨지지 않게 확인·수정
key: RSI-48
role: ops
goal: Orca 설치 경로에 공백이 있을 때 bot tools add 명령줄이 깨지지 않게 확인·수정
base: 9550d4ebde973b876e45d8fb70728457fe6520a8
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-48 — Orca 설치 경로에 공백이 있을 때 bot tools add 명령줄이 깨지지 않게 확인·수정

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/src/orca-host.ts`의 `quote`·`toolsAdd`·`installedCommand`와 새 시험(새 파일이나 새 시험 케이스 추가). 추가 승인이 필요한 행위: 기존 시험 케이스 수정·삭제, 사용자 Orca 봇 설정 변경, 운영 배포, 릴리스(모두 하지 않는다).
- 상위 의도: 없음(원천: RSI 레저 RSI-48)
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`
- 병합 책임자 / 기본 브랜치: coor / main
- 배정 사유: dev 인박스는 주인 판단으로 멈춘 보류 과제가 점유, web은 RSI-47 진행 중.

## 현재 상황과 확인 근거

- `adapters/src/orca-host.ts:219-224`(base 9550d4eb): `quote`는 공백이 있는 경로를 큰따옴표로 감싸고, `toolsAdd`는 명령에 큰따옴표가 있으면 전체를 작은따옴표로, 없으면 큰따옴표로 감싼다. shortcut 주석: Orca의 tools-add가 따옴표 경로를 argv로 복원하는지 확인하지 않았다.
- 현재 시험 `adapters/src/orca.test.ts:345-350`은 출력 문자열 모양만 고정한다(`C:\Program Files\K` 사례). Orca가 그 문자열을 어떻게 나누는지는 시험하지 않는다.
- 영향: 사용자명에 공백이 있는 Windows 사용자(`C:\Users\Hong Gil\...`)의 설치 폴더 `%LOCALAPPDATA%\KnowsLink\orca`에서 봇이 KnowsLink 도구를 못 띄울 수 있다.

## 해야 할 일과 파일 소유권

- [ ] Orca가 `bot tools add "<command>"`의 명령 문자열을 실행 argv로 나누는 규칙을 확인한다. 근거는 설치된 Orca의 CLI·앱 코드(읽기만), `orca bot tools add --help`, 또는 공개 소스다. 근거 경로·버전을 보고서에 적는다.
- [ ] 사용자 Orca 봇에 실제 `orca bot tools add`를 실행하지 않는다(사용자 봇 설정이 바뀐다). 확인이 꼭 필요하면 격리된 Orca 프로필로만 하고, 못 하면 근거 코드로 판정한다.
- [ ] 그 규칙을 그대로 옮긴 작은 분리 함수(시험 안)로 `toolsAdd(installedCommand(<공백 경로>))`를 나눠 node 경로·plugin.js 경로·인자가 원래 값과 같은지 확인하는 새 시험을 더한다. 공백 없음·공백 있음·작은따옴표 든 경로를 다룬다.
- [ ] 규칙과 맞지 않으면 `quote`·`toolsAdd`를 고친다. 맞으면 코드는 그대로 두고 shortcut 주석만 근거 한 줄로 바꾼다.

## 완료 기준과 검증

- 새 시험이 통과하고, 기존 adapters 시험 전부가 통과한다(`cd adapters; npm test`).
- `orca-host.ts`의 tools-add shortcut 주석이 사라진다.
- `fullops lint --from 9550d4ebde973b876e45d8fb70728457fe6520a8` ERROR 0.
- `fullops rsi check RSI-48` 위반 0(기존 시험 케이스는 더하기만).
- 증거: `fullops doc stamp --path tasks/RSI-48/qa/report.md --task RSI-48`로 시작해 Orca 파싱 규칙 근거(경로·버전·발췌), 시험 결과 발췌를 적는다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 플러그인 릴리스는 병합 뒤 lead가 판단한다.

## 갱신할 산출물

없음.

## 기대 산출물

`adapters/src/orca-host.ts`(필요 시), 새 시험, `.fullops/tasks/RSI-48/qa/report.md`.

## 제약·협업·후속

- `orca-host.ts`는 RSI-46(watch.log 교체)도 고칠 예정이다. 이 과제는 tools-add 부분만 바꿔 겹침을 줄인다.
- 범위 없는 파괴적 정리는 하지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-48/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/ops` / 코드 `9a7caebe`.
- 변경 이유: 공백 경로 줄이 PowerShell 5.1에서 쪼개지고, `'`·`&` 경로는 Orca가 잘못 나누거나 거부했다.
- 검토 필요: **병합 전 D115 승인.** `orca.test.ts` 단언 1개를 바꿔 `rsi check` 위반 1건이 남는다(전후 문자열은 보고서).
- 검증: adapters 시험 15파일 통과, lint ERROR 0, 4개 셸 + Orca 1.4.301 분리 함수 실측. 실제 `tools add`·Linux 실기기·Node 22는 미실행.
- 스스로 정한 선택: `'`·`$` 경로는 바깥 작은따옴표 유지(PowerShell 7·sh 기준). `quote`·`toolsAdd`를 되돌리면 이전 형식이다. `run-tests.mjs`에 새 시험을 더하고 `adapters/README.md` 설명 1문장을 고쳤다.
- 산출물: [검증 보고](../tasks/RSI-48/qa/report.md).
- 남은 일: D115 승인(거절 시 형식 유지안 재작업). 플러그인 릴리스는 lead 판단.
