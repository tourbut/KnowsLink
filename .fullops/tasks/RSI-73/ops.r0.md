---
id: handover-ops
title: RSI-73 — Linux 설치기에서 확인 못 한 연결 뒤 --fresh로 새 연결을 시작할 길 주기
status: draft
updated: 2026-12-10
owner: ops
summary: Linux 설치기에서 확인 못 한 연결 뒤 --fresh로 새 연결을 시작할 길 주기
key: RSI-73
role: ops
goal: Linux 설치기에서 확인 못 한 연결 뒤 --fresh로 새 연결을 시작할 길 주기
base: 7255aa240421a617486dea1521db581e83769eb2
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-73 — Linux 설치기에서 확인 못 한 연결 뒤 --fresh로 새 연결을 시작할 길 주기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `scripts/autosetup/knowslink-setup.sh`(인자 해석, setup-connect 호출과 실패 안내), 새 시험 파일 하나(`scripts/autosetup/test_*.py`, 기존 시험처럼 가짜 node로). 추가 승인이 필요한 행위: 기존 설치기 시험 수정, `adapters/src/orca.ts`·`setup-connect.ts` 동작 변경, Windows 설치기 변경, 릴리스·운영 배포(하지 않는다).
- 원천: RSI 레저 RSI-73. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`. 병합 책임자: coor / main.
- 배정 사유: 설치기는 RSI-72를 한 ops 소관. dev 인박스는 보류 과제 점유.

## 현재 상황과 확인 근거

- sh는 `--bot`·`--folder`·`--lang`만 받는다(약 24~31행). `agent.json`이 없는 폴더에서 `orca setup-connect "$RELAY" "$FOLDER" --lang` 출력을 `while read`로 읽고, 실패하면 "같은 명령을 다시 실행하세요"로 끝낸다(약 94행).
- `orca setup-connect`는 `--fresh`를 이미 받고(orca.ts 369·387행), 확인 못 한 시도(`unconfirmed`)면 exit 3, 그 밖의 실패는 exit 2다(391행). 확인 못 한 시도가 폴더에 남으면 같은 명령은 그 시도만 다시 확인해 계속 exit 3이다.
- Windows 설치기는 `new` 입력으로 새 연결을 시작한다(ps1 312·410행).

## 해야 할 일과 파일 소유권

- [ ] sh에 `--fresh` 인자를 더해 setup-connect에 그대로 넘긴다. usage 줄에도 적는다.
- [ ] setup-connect 종료 코드를 잃지 않게 받는다(지금은 `| while` 파이프라 종료 코드가 루프 쪽일 수 있다. 확인하고 필요한 만큼만 고친다). exit 3이면 "웹에서 에이전트 연결 상태를 확인한 뒤 `--fresh`를 붙여 다시 실행하라"는 안내로 끝낸다(한국어, 지금 문구 말투). 그 밖의 실패 문구는 그대로.
- [ ] 새 시험: 가짜 node가 exit 3이면 안내에 `--fresh`가 있음, `--fresh`를 준 실행의 setup-connect argv에 `--fresh`가 있음, exit 2면 기존 문구, `--fresh` 없이는 argv에 없음.

## 완료 기준과 검증

- 새 시험과 기존 `test_get_registered.py`·`test_console_encoding.py` 통과, `sh -n`(또는 bash -n) 통과.
- `fullops lint --from 7255aa240421a617486dea1521db581e83769eb2` ERROR 0, `fullops rsi check RSI-73` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-73/qa/report.md --task RSI-73`로 시작하고 끝낼 때 `--status review`를 붙인다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 설치기는 다음 플러그인 판으로 나간다(lead).

## 갱신할 산출물

`docs/hosts.md`에 Linux 설치기 인자 설명이 있으면 `--fresh` 한 줄.

## 기대 산출물

`scripts/autosetup/knowslink-setup.sh`, 새 시험, `.fullops/tasks/RSI-73/qa/report.md`.

## 제약·협업·후속

- 범위 없는 파괴적 정리는 하지 않는다. 시험은 임시 폴더만 쓴다.
- fullops 실행본: 2.9.15 설치 알림 전까지 npx 설치·`fullops install`·`upgrade`를 부르지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-73/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/ops` / 코드 `b981916c`, 보고 `9e2359a2`.
- 변경 이유: 확인 못 한 시도가 남으면 같은 명령이 계속 exit 3이어서, 설치기에 `--fresh`와 exit 3 안내를 넣었다.
- 검토 필요: `knowslink-setup.sh`의 `|| { ... }` 블록과 안내 문구.
- 검증: 새 시험 5/5, 기존 시험 2개, `bash -n`, lint ERROR 0, rsi check 위반 0. 실제 Linux·relay 실행은 하지 않았다.
- 스스로 정한 선택: 파이프 구조 유지(pipefail이 종료 코드를 보존), 연결된 폴더의 `--fresh`는 무시(기존 동작). 되돌리기는 `b981916c` revert.
- 산출물·로그: [QA 보고](../tasks/RSI-73/qa/report.md). 첫 편집 명령 1건을 shell_guard가 heredoc 삭제 단어로 거부했고, 보고에 적었다.
- 남은 일: 다음 플러그인 판에 포함(lead).
