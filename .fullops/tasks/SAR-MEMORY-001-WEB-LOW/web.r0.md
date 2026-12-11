---
id: handover-web
title: "SAR-MEMORY-001-WEB-LOW — 메모리 웹 리뷰 low 3건(문서 오류 코드, 영어 화면 시험 자료, 옛 백업 14일 문장) 정리"
status: draft
updated: 2026-12-11
owner: web
summary: "메모리 웹 리뷰 low 3건(문서 오류 코드, 영어 화면 시험 자료, 옛 백업 14일 문장) 정리"
key: SAR-MEMORY-001-WEB-LOW
role: web
goal: "메모리 웹 리뷰 low 3건(문서 오류 코드, 영어 화면 시험 자료, 옛 백업 14일 문장) 정리"
base: e3d314c69feeaad74d388369d5a0739e7165a06c
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-MEMORY-001-WEB-LOW — 메모리 웹 리뷰 low 정리

- 작성일: 2026-12-11
- From / To: coor → web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on(작은 수정, 하위 에이전트 없음)
- 승인된 범위: 아래 세 파일과 시험 자료 추가. 동작 변경 없음.
- 추가 승인이 필요한 행위: 기존 시험 기대 값 변경, 동작 변경.
- 담당 / 워크트리 / 브랜치: KnowsLink / C:/Users/shin/orca/workspaces/KnowsLink/web / fullops/web
- 복귀: coor 터미널 term_954533e4-87fb-4300-9ed4-37874fa37860
- 동시 진행: dev가 SAR-FILES-001-DEV를 한다. `.fullops/docs/design-docs/*`가 겹칠 수 있으니 해당 줄만 고친다.

## 현재 상황과 확인 근거

리뷰 보고 `.fullops/tasks/SAR-MEMORY-001-WEB/reviews/47f8c48a553d/report.md`(accept, low 3):

1. `.fullops/docs/design-docs/interface-design.md:43` — 남의 메모리 삭제의 코드를 `memory_not_found`로 적었지만 `/web/api`는 `invalid_input`을 준다.
2. `internal/relay/i18n_test.go:247` — 영어 화면 시험 자료에 메모리 행이 없어 지우기·철회·못 여는 행의 문구를 확인하지 못한다.
3. `.fullops/docs/design-docs/database-design.md:26` — 옛 "14일까지" 문장이 새 백업 문구(가장 최근 백업 1개는 다음 백업까지 남음)와 어긋난다.

## 해야 할 일과 파일 소유권

- [ ] 1: 문서를 실제 동작(`invalid_input`)에 맞춘다.
- [ ] 2: 영어 화면 시험 자료에 유저 메모리·에이전트 메모리·철회된 에이전트 메모리·못 여는 행을 더해 그 문구에 한국어가 없는지 보게 한다(새 자료만 더하고 기존 단언은 그대로).
- [ ] 3: 문장을 개인정보처리방침의 새 백업 문구와 같은 뜻으로 고친다.

## 완료 기준과 검증

- 증명: `go test ./internal/relay -run TestEnglishScreensHaveNoKorean`, `fullops lint --from origin/main` ERROR 0.

### UI 작업의 디자인 기준과 검증

해당 없음(화면 변경 없음).

### 운영 배포 작업

해당 없음.

## 완료 보고

브랜치 / SHA / 고친 것 / 검증. 보고서는 짧게 `tasks/SAR-MEMORY-001-WEB-LOW/qa/report.md`.
