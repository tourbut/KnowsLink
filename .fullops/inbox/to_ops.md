---
id: handover-ops
title: RSI-72 — Windows 설치기가 한글 경로 UTF-8 출력을 깨지 않고 읽게 하기
status: draft
updated: 2026-12-10
owner: ops
summary: Windows 설치기가 한글 경로 UTF-8 출력을 깨지 않고 읽게 하기
key: RSI-72
role: ops
goal: Windows 설치기가 한글 경로 UTF-8 출력을 깨지 않고 읽게 하기
base: 6e567a9ba34873bdd65b1267f0b3f4d155ca6d0b
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-72 — Windows 설치기가 한글 경로 UTF-8 출력을 깨지 않고 읽게 하기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `scripts/autosetup/knowslink-setup.ps1`의 `Invoke-Setup` 진입·종료(콘솔 출력 인코딩 설정과 복원), 새 시험 파일 하나(기존 `test-get-registered.ps1`·`test_get_registered.py`는 바꾸지 않는다; 새 시험을 기존 실행기에 묶어야 하면 이유와 함께 보고). 추가 승인이 필요한 행위: 기존 시험 수정, 설치기의 다른 단계·고정값 변경, `knowslink-setup.sh` 변경, 릴리스·운영 배포(모두 하지 않는다).
- 원천: RSI 레저 RSI-72. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`. 병합 책임자: coor / main.
- 배정 사유: 설치기·그 시험은 ops 담당(SAR-AUTOSETUP-001-OPS). web은 RSI-66 진행 중.

## 현재 상황과 확인 근거

- RSI 실측(이 PC, OEMCP 949): 콘솔 코드페이지 949에서 node가 낸 한글 경로 JSON을 PowerShell 5.1·7 모두 `ConvertFrom-Json`하지 못하고, 65001에서는 맞는다. 설치기는 호스트 CLI·node 출력을 인코딩 지정 없이 받는다(base 기준 약 231·236행 `Out-String`→`ConvertFrom-Json`, 474·505행 연결 이벤트, 450·456행 등록 확인 비교).
- 과거 QA 실행기는 명령 앞에 UTF-8 설정을 붙여 이 경우를 가렸다.

## 해야 할 일과 파일 소유권

- [x] `Invoke-Setup` 시작에서 `[Console]::OutputEncoding`(필요하면 `$OutputEncoding`도)을 UTF-8로 두고, 성공·실패·중단 어느 쪽이든 `finally`에서 원래 값으로 되돌린다.
- [x] 콘솔이 없는 실행(리다이렉트·서비스)에서 설정이 예외를 내지 않는지 확인한다. 낸다면 그 경우만 건너뛴다.
- [x] 새 시험: 코드페이지 949로 시작한 PowerShell 5.1과 7에서, UTF-8 한글 경로 JSON을 내는 가짜 호스트 CLI(시험 임시 폴더의 작은 스크립트)로 등록 확인 단계가 경로를 그대로 읽고, 스크립트가 끝난 뒤 콘솔 인코딩이 원래 값임을 확인한다. 실제 호스트 CLI·사용자 설정은 건드리지 않는다.

## 완료 기준과 검증

- 새 시험이 5.1·7에서 통과하고, 수정 전 설치기로는 같은 시험이 실패함을 한 번 확인해 보고에 적는다.
- 기존 `python scripts/autosetup/test_get_registered.py` 마지막 줄 `OK (Core …)`.
- `fullops lint --from 6e567a9ba34873bdd65b1267f0b3f4d155ca6d0b` ERROR 0, `fullops rsi check RSI-72` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-72/qa/report.md --task RSI-72`로 시작해 시험 발췌를 적는다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 설치기는 플러그인 묶음에 들어가므로 병합 뒤 lead가 릴리스한다.

## 갱신할 산출물

없음.

## 기대 산출물

`scripts/autosetup/knowslink-setup.ps1`, 새 시험, `.fullops/tasks/RSI-72/qa/report.md`.

## 제약·협업·후속

- 범위 없는 파괴적 정리는 하지 않는다. 시험은 임시 폴더만 만들고 지운다. 사용자의 실제 호스트 설정·등록에 손대지 않는다.

## 완료 보고

- 브랜치 / SHA: `fullops/ops` / b076e6d4.
- 변경 이유: CP949 콘솔에서 호스트 CLI의 UTF-8 한글 경로가 깨졌다. `Invoke-Setup` 앞에서 콘솔 출력 인코딩을 UTF-8로 두고 `finally`에서 복원한다.
- 검토 필요: 없음(제품 규칙·고정값 변경 없음).
- 검증: 새 시험 5.1·7 통과, 수정 전 설치기는 두 셸 모두 한글 경로 경우 실패, 기존 시험 OK, lint ERROR 0, rsi check 위반 0. 실제 CLI·전체 설치·Ctrl+C는 확인하지 않았다.
- 스스로 정한 선택: `$OutputEncoding`은 바꾸지 않았다(설치기가 네이티브 명령에 파이프하지 않는다). 콘솔 없는 5.1은 설정을 건너뛴다. 되돌리려면 b076e6d4를 revert한다.
- 산출물·로그: [qa/report.md](../tasks/RSI-72/qa/report.md).
- 남은 일: 새 시험을 `Makefile`의 `test-autosetup`에 묶기(승인 범위 밖이라 하지 않음). 콘솔 없는 5.1에서는 한글 경로가 여전히 깨진다.

항목당 1~2줄로 쓰고 상세는 `tasks/RSI-72/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.
