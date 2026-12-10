---
id: handover-ops
title: "SAR-PLUGIN-RELEASE-0111-OPS — 플러그인 0.1.11 릴리스 준비(버전 올림·묶음·해시 기록, 게시 전까지)"
status: draft
updated: 2026-12-10
owner: ops
summary: "플러그인 0.1.11 릴리스 준비(버전 올림·묶음·해시 기록, 게시 전까지)"
key: SAR-PLUGIN-RELEASE-0111-OPS
role: ops
goal: "플러그인 0.1.11 릴리스 준비(버전 올림·묶음·해시 기록, 게시 전까지)"
base: 5694057aef44a67de007ea0f1680ee50b8b0d45a
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-PLUGIN-RELEASE-0111-OPS — 플러그인 0.1.11 릴리스 준비(버전 올림·묶음·해시 기록, 게시 전까지)

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: [plugin-release.md](../docs/operations/plugin-release.md)의 새 절차(SAR-FASTSHIP-001-OPS 반영본) 1~4절과 5.1(커밋까지). `OLD=0.1.10`, `NEW=0.1.11`. 2절 문서 갱신에 더해 RSI-88이 짚은 Node 판 표기를 고친다: 설치기가 내려받는 런타임을 말하는 줄만 22.24.0으로(RSI-88 보고의 `docs/hosts.md` 89·117·200·230행, `adapters/README.md` 58·198·205·513행 근처). 빌드 호스트·engines 하한(`.nvmrc`·`>=22.22.2`)을 말하는 줄은 그대로 둔다.
- 하지 않는 것(lead가 병합 뒤 한다): 5.2(담긴 항목·노트·태그·`gh release create`), 5.3, 6절. 서버 접속·운영 배포 없음.
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`. 병합 책임자: coor / main.
- 원천: RSI-78(Windows 사설 경로 ACL 검사 묶음·캐시), RSI-88(설치기 Node 22.24.0). 0.1.10 뒤 묶음 대상 변경에는 RSI-83·86(adapters 의존성 잠금, 배포 묶음 무관)도 있다.

## 현재 상황과 확인 근거

- 지난 판 0.1.10: 태그 `plugin-v0.1.10`, PUBLIC-OK. `BASE`는 태그 `plugin-v0.1.10`.
- 이번이 새 절차(준비 중 시험 1회, 5.1 뒤 `fullops lint`)의 첫 실제 사용이다. 단계별 걸린 시간(분)을 보고에 표로 남긴다.

## 해야 할 일과 파일 소유권

- [ ] 새 절차 1~4절·5.1. `OUT=.fullops/local/plugin-release/0.1.11-r1`.
- [ ] 2절: 0.1.10 → 0.1.11 일괄 변경과 위 Node 판 표기.
- [ ] 멈출 조건(0절 표)에 걸리면 그 자리에서 멈추고 출력 그대로 `ask`로 보고한다.

## 완료 기준과 검증

- 보고에: 완료 SHA, `BUILT`, `$OUT` 절대 경로, `sha256.txt` 5줄, REPRODUCIBLE, 설치기 고정값 검사, `--verify` `exit=0` 5줄·`PASS` 3줄, validate 결과, Node 판 표기 전후 줄, 단계별 시간 표.
- `fullops lint --from 5694057aef44a67de007ea0f1680ee50b8b0d45a` ERROR 0. 증거 문서는 끝낼 때 `fullops doc stamp … --status review`.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음(서버 접속 금지).

## 갱신할 산출물

`docs/hosts.md`·`adapters/README.md`의 판 표기.

## 기대 산출물

버전 올림 커밋, `adapters/releases/0.1.11.sha256`, 보고, `$OUT` 아래 로그·묶음(커밋 안 함).

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 범위 없는 파괴적 정리는 하지 않는다. `$OUT`은 지우지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/SAR-PLUGIN-RELEASE-0111-OPS/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/ops`, `BUILT=f7d7957426030dc858a00f5cbd0135d76c0290b3`, 해시 기록 `99bf93bfdc8b753ceb90faaf78c3c68e04ebfc26`.
- 변경 이유: 0.1.11 릴리스 준비(버전 올림, 해시 기록, 설치기 Node 22.24.0 표기).
- 검토 필요: `docs/hosts.md` 89·117행은 지시와 달리 `22.22.2`로 두었다(98행이 고정한 `c6dfc39a`의 설치 스크립트가 22.22.2를 받는다).
- 검증: REPRODUCIBLE, `--verify` exit=0 5줄·PASS 3줄, validate 통과(경고), lint ERROR 0. 못 한 것은 설치기 실제 실행과 5.2 이후.
- 스스로 정한 선택과 되돌리는 방법: 위 2줄 유지. 바꾸려면 98행의 고정 SHA를 올린 뒤 89·117행을 함께 고친다. `docs/hosts.md:192`의 운영 판은 0.1.10으로 고쳤다.
- 산출물·로그: [보고](../tasks/SAR-PLUGIN-RELEASE-0111-OPS/qa/report.md), `.fullops/local/plugin-release/0.1.11-r1/`.
- 남은 일: lead의 병합 뒤 5.2·5.3·6절.
