---
id: handover-web
title: RSI-58 — Mac/Linux에서 PATH 밖 사용자 설치 위치의 orca CLI 찾기
status: draft
updated: 2026-12-10
owner: web
summary: Mac/Linux에서 PATH 밖 사용자 설치 위치의 orca CLI 찾기
key: RSI-58
role: web
goal: Mac/Linux에서 PATH 밖 사용자 설치 위치의 orca CLI 찾기
base: 607098e94cfd85cba27111534cfd752aa777a2ec
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-58 — Mac/Linux에서 PATH 밖 사용자 설치 위치의 orca CLI 찾기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/src/orca.ts`의 `orcaBin`(Unix 분기만), 새 시험 파일 하나와 `adapters/run-tests.mjs` 목록 한 줄. 추가 승인이 필요한 행위: 기존 시험 수정, Windows 분기 변경, `KNOWSLINK_ORCA_BIN`·`ORCA_HELM_BIN` 우선순위 변경, 릴리스·운영 배포(모두 하지 않는다).
- 원천: RSI 레저 RSI-58. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/web` / `fullops/web`. 병합 책임자: coor / main.
- 배정 사유: dev 인박스는 주인 판단으로 멈춘 보류 과제가 점유, ops는 RSI-57(문서·시험) 진행 중. 이 과제는 `orca.ts`만 바꿔 겹치지 않는다.

## 현재 상황과 확인 근거

- `adapters/src/orca.ts` 92~94행 shortcut: Unix는 PATH 이름만 쓴다(`linux`는 `orca-ide`, 그 밖은 `orca`. `/usr/bin/orca`는 GNOME 화면 낭독기라 Linux에서 `orca`를 쓰지 않는다). 호출처는 같은 파일 184행(doorbell exec)·389행(install).
- Windows 분기는 PATH의 `orca.exe`를 찾아 절대 경로를 돌려준다. 같은 꼴을 Unix에 쓴다.

## 해야 할 일과 파일 소유권

- [ ] 환경 변수 지정이 없을 때 Unix에서: PATH의 각 폴더에서 그 이름을 먼저 찾고, 없으면 `$HOME/.local/bin/<이름>`을 확인해 있으면 절대 경로를 돌려준다. 둘 다 없으면 지금처럼 이름을 돌려준다(오류 문구 유지). 실행 가능 여부는 `existsSync`면 충분하다.
- [ ] 그 밖의 위치(예: `/opt`, 앱 번들)는 Orca 설치기가 그 자리에 CLI를 둔다는 근거가 레포·Orca 문서에 있을 때만 더하고, 근거를 보고에 적는다. 없으면 더하지 않는다.
- [ ] `HOME`은 `env` 인자에서 읽어 시험이 주입할 수 있게 한다. shortcut 주석을 지운다.
- [ ] 새 시험: 가짜 HOME·PATH 임시 폴더로 (1) PATH에 있으면 PATH 쪽, (2) PATH에 없고 `~/.local/bin`에 있으면 그 절대 경로, (3) 둘 다 없으면 이름, (4) `KNOWSLINK_ORCA_BIN`이 있으면 그대로. Unix 분기는 Windows에서도 돌 수 있게 플랫폼을 주입하거나, 플랫폼이 아니면 건너뛰는 이유를 시험에 적는다.

## 완료 기준과 검증

- `cd adapters; npm test` 전부, `npm run check` 통과(Node 22.22.2).
- `fullops lint --from 607098e94cfd85cba27111534cfd752aa777a2ec` ERROR 0, `fullops rsi check RSI-58` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-58/qa/report.md --task RSI-58`로 시작해 시험 발췌를 적는다. 실제 Mac/Linux에서 확인하지 못했으면 그렇다고 적는다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 플러그인 릴리스는 병합 뒤 lead가 한다.

## 갱신할 산출물

없음.

## 기대 산출물

`adapters/src/orca.ts`, 새 시험, `.fullops/tasks/RSI-58/qa/report.md`.

## 제약·협업·후속

- 범위 없는 파괴적 정리는 하지 않는다. 시험이 만든 임시 폴더만 지운다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-58/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/web` / e858ca3a
- 변경 이유: Unix `orcaBin`이 PATH 이름만 써서 PATH가 짧은 서비스·자동 시작에서 `~/.local/bin`의 CLI를 못 찾았다. 이제 PATH → `$HOME/.local/bin` → 이름 순.
- 검토 필요: `orcaBin`에 `platform` 두 번째 인자(기본 `process.platform`) 추가. 기존 호출처 2곳은 인자 없이 그대로.
- 검증한 것과 못 한 것: `npm test` 19개 통과, `npm run check` 0, lint ERROR 0, `rsi check` 위반 0. 실제 Mac/Linux 미확인, Node v24.13.0으로 실행(22.22.2 아님).
- 스스로 정한 선택: `/opt`·앱 번들 위치는 레포 근거가 없어 더하지 않았다. 되돌리기는 e858ca3a revert.
- 산출물: [qa/report.md](../tasks/RSI-58/qa/report.md)
- 남은 일: 없음. lint WARNING 3(시험의 console.log는 기존 시험과 같은 통과 출력, orca.ts 396줄 상한 초과는 기존 상태).
