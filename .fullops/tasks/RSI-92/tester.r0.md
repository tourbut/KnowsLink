---
id: handover-tester
title: RSI-92 — test-autosetup이 scripts/autosetup/test_*.py를 전부 돌려 빠진 설치기 시험 2개를 lint 게이트에 넣기
status: draft
updated: 2026-12-10
owner: tester
summary: test-autosetup이 scripts/autosetup/test_*.py를 전부 돌려 빠진 설치기 시험 2개를 lint 게이트에 넣기
key: RSI-92
role: tester
goal: test-autosetup이 scripts/autosetup/test_*.py를 전부 돌려 빠진 설치기 시험 2개를 lint 게이트에 넣기
base: 7e00044f68a3e233684e95fd52cd082aa2cd8007
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-92 — test-autosetup이 scripts/autosetup/test_*.py를 전부 돌려 빠진 설치기 시험 2개를 lint 게이트에 넣기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / tester
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `Makefile`의 `test-autosetup` 목표만. 보고서.
- 추가 승인이 필요한 행위: `scripts/autosetup`의 기존 시험·설치기 변경, 다른 test·lint 목표 변경, `.fullops/config/lint.json`(ops가 RSI-95로 바꾸는 중) 변경.
- 사람 승인: 시험(CI) 구성 변경이라 lead가 완료 SHA로 결정 카드를 열고 승인 뒤 병합한다.
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/tester-2` / `fullops/tester`(main 7e00044f를 먼저 병합한다). 병합 책임자: coor / main.

## 현재 상황과 확인 근거

- RSI 레저 RSI-92(`fullops rsi observe RSI-92`): `test-autosetup`은 지금 `python3 scripts/autosetup/test_get_registered.py` 한 파일만 돈다. 같은 폴더의 `test_console_encoding.py`(Windows 설치기 콘솔 인코딩, 손으로 약 11초)와 `test_linux_fresh.py`(Linux 설치기 `--fresh`, 약 16초)는 게이트에서 한 번도 돌지 않았다.
- 선행 RSI-90·RSI-91이 같은 `Makefile` `test` 묶음을 바꿨다(main에 병합됨).

## 해야 할 일

- [ ] `test-autosetup`이 `scripts/autosetup/test_*.py`를 전부 차례로 돌리고 하나라도 실패하면 실패하게 바꾼다(파일 이름 목록을 쓰지 않는다). Windows `scripts/make.py` 경유에서도 글롭이 풀리는지 확인한다.
- [ ] 걸린 시간: `make test` 전체 전·후.

## 완료 기준과 검증

- `python3 scripts/make.py test`: 세 시험(`test_get_registered`·`test_console_encoding`·`test_linux_fresh`)의 OK 또는 SKIP이 보이고 exit 0.
- `scripts/autosetup`에 실패하는 임시 `test_*.py`를 둔 상태(커밋하지 않음)에서는 같은 명령이 0이 아닌 코드로 끝난다. 되돌린 뒤 `git status` 깨끗함.
- 기존 시험 파일 무변경.
- `fullops lint --from 7e00044f68a3e233684e95fd52cd082aa2cd8007` ERROR 0, `fullops rsi check RSI-92` 결과. 판정 줄 위주 발췌 5줄 이내.
- 보고: `fullops doc stamp --path tasks/RSI-92/qa/report.md --task RSI-92`로 시작.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

없음.

## 기대 산출물

`Makefile`, `.fullops/tasks/RSI-92/qa/report.md`.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 범위 없는 파괴적 정리는 하지 않는다.
- 다음 RSI-94(Claude mod 시험)도 같은 `Makefile` 자리라 이 과제 병합 뒤 배정한다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
- 브랜치 / SHA: `fullops/tester` / `f2005730`.
- 변경 이유: 설치기 시험 2개(`test_console_encoding`·`test_linux_fresh`)가 게이트에서 한 번도 돌지 않았다.
- 검토 필요: 시험(CI) 구성 변경이므로 lead의 사람 승인 카드 뒤 병합한다.
- 검증한 것과 못 한 것: `make test` 전 87초·후 104초 모두 exit 0, 심은 실패는 exit 2, lint ERROR 0, rsi 위반 0. Linux·macOS 미실행.
- 스스로 정한 선택과 되돌리는 방법: 실패 경계는 삭제 금지 규칙 때문에 `.devtools/RSI-92/planted/` 사본에서 확인했다. 변경은 `git revert f2005730`.
- 산출물·로그 링크: [검증 보고](../tasks/RSI-92/qa/report.md).
- 남은 일: 병합 뒤 RSI-94 배정.

항목당 1~2줄로 쓰고 상세는 `tasks/RSI-92/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.
