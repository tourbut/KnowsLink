---
id: handover-ops
title: SAR-FASTSHIP-001-OPS — 완료 보고에서 병합·플러그인 릴리스까지 걸리는 시간을 재고 중복·직렬 단계를 줄이기
status: draft
updated: 2026-12-10
owner: ops
summary: 완료 보고에서 병합·플러그인 릴리스까지 걸리는 시간을 재고 중복·직렬 단계를 줄이기
key: SAR-FASTSHIP-001-OPS
role: ops
goal: 완료 보고에서 병합·플러그인 릴리스까지 걸리는 시간을 재고 중복·직렬 단계를 줄이기
base: a4066bdf7a3d01c29690c74564474f53743a07e1
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-FASTSHIP-001-OPS — 완료 보고에서 병합·플러그인 릴리스까지 걸리는 시간을 재고 중복·직렬 단계를 줄이기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 원천: 주인 지시(쿠어 경유 `msg_ffbd4799021c`, 12-10 22:0x) "개발보다 PR→병합→릴리스(배포)까지가 너무 오래 걸린다. 간략 버전으로 바꿔라."
- 승인된 범위: 측정(읽기), `Makefile`의 lint·test 대상 구성, `.fullops/docs/operations/plugin-release.md`의 절차 순서·병렬화, `scripts/package_plugin.py`의 빌드 시간만 줄이는 변경(산출물 바이트 무변경). 추가 승인이 필요한 행위(lead가 결정 카드로 쿠어에게 올린다 — 변경을 커밋하되 병합 전 승인): 위 파일의 검사 생략·축소, `.fullops/fullops.toml` lint·병합 설정 변경, `.github/workflows` 변경. 금지: lint 통과 조건 완화, 바뀐 부분의 시험 생략, 릴리스 무결성(해시·버전·재현 빌드 대조) 제거, 운영 배포 자동화(주인 승인 유지), 새 LLM 리뷰·상시 eval 추가.
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`. 병합 책임자: coor / main.

## 현재 상황 (lead가 아는 흐름)

- 이 레포는 GitHub PR을 쓰지 않는다. 흐름: worker가 `fullops lint --from <base>`(make lint + make test)로 통과 기록 → `fullops done` → lead `fullops merge`(main에 병합하며 lint를 다시 돌린다) → push. CI 워크플로는 `.github/workflows/notify-link.yml` 하나다.
- 플러그인 릴리스: ops가 준비 과제(빌드·재현 빌드·시험, `.fullops/local/plugin-release/<v>-r1`) → lead 병합 → lead 5.2 확인(RECORD-OK·drift·BYTES-OK·TAG-FREE) → 태그·GitHub 릴리스 → 서버 plugin-puller가 가져가기까지 대기(5~10분) → PUBLIC-OK → 기록 커밋. 오늘 0.1.9·0.1.10에서 준비 과제가 따로 한 바퀴(배정→완료→병합) 돈다.

## 해야 할 일

- [ ] 측정: 오늘(12-10) 병합 3건 이상(예: RSI-81·83·84·86·88)과 릴리스 0.1.10 한 번에 대해, git 커밋 시각·`.git/fullops/lint/logs`·Orca 메시지 시각으로 단계별 분 단위 시간을 표로 만든다(worker lint, done, lead merge의 lint 재실행, push, 릴리스 준비 과제, 5.2 확인, 공개 대기). 가장 긴 단계를 짚는다.
- [ ] 줄일 안을 3개 이내로 고른다(효과 큰 순). 후보: 병합 때 같은 트리 lint 재실행 생략(worker 통과 기록의 트리와 병합 트리가 같을 때만), 바뀐 경로에 해당하는 lint·test 그룹만 실행(Makefile 대상 선택), 릴리스 준비를 별도 과제가 아니라 병합 직후 한 명령으로, plugin-puller 대기 단축 확인. 각 안의 지킬 것(lint·바뀐 부분 시험·무결성)이 어떻게 유지되는지 한 줄씩.
- [ ] 승인 범위 안의 안은 구현해 커밋한다. 범위 밖(검사 생략·fullops.toml)은 구현 커밋을 따로 두고 보고에 "결정 필요"로 표시한다.
- [ ] 바꾼 뒤 한 번 실제로 재서 전후 시간(분)을 표에 더한다.

## 완료 기준과 검증

- 전후 표와 바꾼 파일, 결정 필요 항목이 보고에 있다. `fullops lint --from a4066bdf7a3d01c29690c74564474f53743a07e1` ERROR 0.
- 증거: `fullops doc stamp --path tasks/SAR-FASTSHIP-001-OPS/qa/report.md --task SAR-FASTSHIP-001-OPS`로 시작하고 끝낼 때 `--status review`를 붙인다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 운영 서버에 닿지 않는다.

## 갱신할 산출물

바꾼 절차가 있으면 `plugin-release.md`.

## 기대 산출물

측정 표·바꾼 파일·`.fullops/tasks/SAR-FASTSHIP-001-OPS/qa/report.md`.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 범위 없는 파괴적 정리는 하지 않는다.
- fullops 실행본 자체의 동작(merge의 lint 재실행 등)을 바꿔야 하면 레포에서 고치지 말고, 바꿀 내용과 기대 효과를 보고에 "fullops 요청"으로 적는다(lead가 쿠어에게 넘긴다).

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/SAR-FASTSHIP-001-OPS/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.
