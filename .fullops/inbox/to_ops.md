---
id: handover-ops
title: "SAR-PLUGIN-RELEASE-0110-OPS — 플러그인 0.1.10 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)"
status: draft
updated: 2026-12-10
owner: ops
summary: "플러그인 0.1.10 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)"
key: SAR-PLUGIN-RELEASE-0110-OPS
role: ops
goal: "플러그인 0.1.10 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)"
base: 6cbdd9205ecd81fc8dfdec73e2163bcdaf0da547
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-PLUGIN-RELEASE-0110-OPS — 플러그인 0.1.10 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: [plugin-release.md](../docs/operations/plugin-release.md) 1~4절과 5.1(커밋까지). `OLD=0.1.9`, `NEW=0.1.10`. 2절 문서 갱신에 더해 `adapters/README.md` `orca install` 절 끝 "한계" 문장(약 503행)의 "생존 판정은 명령줄의 폴더 인자까지는 맞추지 않는다(…)"를 RSI-64 동작에 맞게 고친다: 잠금의 pid가 다른 폴더의 watch면 살아 있다고 보지 않는다. 같은 줄의 다른 한계(macOS 자동 시작 없음, `watch.log` 비순환)는 그대로.
- 하지 않는 것(lead가 병합 뒤 한다): 5.2(담긴 항목·노트·태그·`gh release create`), 5.3, 6절. 서버 접속·운영 배포 없음.
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`. 병합 책임자: coor / main.
- 원천: RSI-73(Linux 설치기 `--fresh`), RSI-69(README·SKILL 문구), RSI-70(`orca-host.ts` 분할, `orca-watch.ts` 새 모듈), RSI-71(`text.ts` 분할, `text-events.ts` 새 모듈).

## 현재 상황과 확인 근거

- 지난 판 0.1.9: 태그 `plugin-v0.1.9`(main 02885ddf), PUBLIC-OK. `BASE`는 태그 `plugin-v0.1.9`. lead 확인: 묶음 대상 diff 10개 파일, 서버 diff 없음.
- `docs/hosts.md`의 `--fresh`는 "다음 플러그인 판부터"라고 적혀 있다(RSI-73). 0.1.10이 그 판이므로 2절에서 이 괄호를 지운다.
- 두 새 모듈이 `dist/plugin.js`에 들어가는지 4절 `--verify`가 확인한다.
- 시험 시간 주의: lead 병합 lint에서 `inbox.test.js`의 `nextPollAt - now > 10000` 단언이 PC 부하(시험 89초) 때 한 번 실패했고 재실행에서 통과했다. 3절에서 같은 실패가 나면 한 번 다시 돌리고, 두 번째도 실패하면 멈춰 보고한다(시험은 고치지 않는다).
- 이 PC fullops 실행본: 2.9.15 설치 알림 전까지 npx 설치·`fullops install`·`upgrade`를 부르지 않는다.

## 해야 할 일과 파일 소유권

- [x] 1절 준비: `OUT=.fullops/local/plugin-release/0.1.10-r1`, node v22.22.2, 깨끗한 작업 트리, 두 `git diff --stat` 확인.
- [x] 2절: 0.1.9 → 0.1.10 일괄 변경, `docs/hosts.md` 괄호 판(공개 판은 0.1.9), `--fresh` 괄호 삭제, README 한계 문장. 3·4절 통과 뒤 커밋.
- [x] 3절 시험(+ `test_console_encoding.py`·`test_linux_fresh.py`), 4절 `--verify`·REPRODUCIBLE·설치기 고정값·`claude plugin validate`.
- [x] 5.1: `SHA256SUMS`, `adapters/releases/0.1.10.sha256` 커밋. `BUILT` SHA를 보고에 적는다.
- [x] 멈출 조건(0절 표)에 걸리면 그 자리에서 멈추고 출력 그대로 `ask`로 보고한다.

## 완료 기준과 검증

- 보고에: 완료 SHA, `BUILT`, `$OUT` 절대 경로, `sha256.txt` 5줄, REPRODUCIBLE, `test files passed` 줄, 설치기 시험 두 개 결과, `--verify` `exit=0` 5줄·`PASS` 3줄, validate 두 결과, README 한계 문장 전후.
- `fullops lint --from 6cbdd9205ecd81fc8dfdec73e2163bcdaf0da547` ERROR 0. 증거 문서는 끝낼 때 `fullops doc stamp … --status review`.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음(서버 접속 금지).

## 갱신할 산출물

`docs/hosts.md`·`adapters/README.md`의 판 표기와 위 두 문장.

## 기대 산출물

버전 올림 커밋, `adapters/releases/0.1.10.sha256`, 보고, `$OUT` 아래 로그·묶음(커밋 안 함).

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 범위 없는 파괴적 정리는 하지 않는다. `$OUT`은 지우지 않는다.

## 완료 보고

- 브랜치 / SHA: `fullops/ops`, `BUILT` 53d8acf4(버전 올림), 해시 기록 e98aa075.
- 변경 이유: 플러그인 0.1.10 릴리스 준비(RSI-69·70·71·73), README 한계 문장을 RSI-64 동작에 맞춤.
- 검토 필요: 게시 전. 5.2~6절은 lead.
- 검증한 것과 못 한 것: 1~4절·5.1 통과(`all 26 test files passed`, 설치기 시험 3개, `--verify` 5+3줄, `REPRODUCIBLE`, validate 2건). 게시·공개 확인·실제 설치는 안 함.
- 스스로 정한 선택과 되돌리는 방법: `docs/hosts.md` 조사 교정, README에 상대 경로·읽기 실패 예외를 괄호로 적음(해당 문장 수정).
- 산출물·로그: [보고](../tasks/SAR-PLUGIN-RELEASE-0110-OPS/qa/report.md), `.fullops/local/plugin-release/0.1.10-r1`.
- 남은 일: 병합·push 뒤 5.2·5.3·6절. `$OUT`은 지우지 않는다.
