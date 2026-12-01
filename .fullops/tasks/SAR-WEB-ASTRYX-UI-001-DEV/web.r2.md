---
id: handover-web
title: "SAR-WEB-ASTRYX-UI-001-DEV — main 병합 뒤 TestWebDictionary 실패 수정: d444693이 지운 Go 사전 키에 맞춰 web 사전 동기화"
status: draft
updated: 2026-12-02
owner: web
summary: "main 병합 뒤 TestWebDictionary 실패 수정: d444693이 지운 Go 사전 키에 맞춰 web 사전 동기화"
key: SAR-WEB-ASTRYX-UI-001-DEV
role: web
goal: "main 병합 뒤 TestWebDictionary 실패 수정: d444693이 지운 Go 사전 키에 맞춰 web 사전 동기화"
base: 4b14c08b7803666bf4867e6d801a4c5a80a079ac
route: direct
from: lead
round: 2
budget: 2
test_level: lite
parallel: on
---
# SAR-WEB-ASTRYX-UI-001-DEV — main 병합 뒤 TestWebDictionary 실패 수정: d444693이 지운 Go 사전 키에 맞춰 web 사전 동기화


현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-02
- From / To: lead(coor) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 원 지시서와 같다. 이번은 main 반영과 사전 재동기화만.
- 추가 승인이 필요한 행위: 원 지시서와 같다.
- 상위 의도: `docs/planning/intents/SAR-WEB-ASTRYX-001.md`

## 현재 상황과 확인 근거

- 수정 1(`d0c7db98`) 재리뷰 accept. 그런데 lead의 `fullops merge` 뒤 lint에서 `TestWebDictionary`가 실패해 병합이 되돌려졌다: `web/src/i18n/dict.json differs from the Go dictionary; run KL_WEB_DICT=write go test ./internal/relay -run TestWebDictionary`.
- 원인: 그 사이 main에 들어간 SAR-WEB-NO-DOTS-002-DEV(`d444693`)가 Go 사전의 고아 키 6개(PowerShell 설치 블록 관련)와 hostNames `dots`를 지웠다.

## 해야 할 일과 파일 소유권

- [ ] 역할 브랜치에 origin/main을 병합한다(rebase 금지).
- [ ] `KL_WEB_DICT=write go test ./internal/relay -run TestWebDictionary`로 `dict.json` 재생성. 지워진 키를 `web/src`가 쓰고 있으면 함께 정리(이미 이전 방식 링크로 바꿨다면 남은 참조만).
- [ ] `npm ci && npm run build && npm test`(cwd `web/`), `go test ./internal/relay/` 통과.
- [ ] `.fullops/tasks/SAR-WEB-ASTRYX-UI-001-DEV/qa/report.md`에 `## 수정 2` 절을 짧게(보고서가 아직 레포 루트 `tasks/`에 있으면 `git mv`로 옮긴다. lead 확인 결과 main 기준 `.fullops/tasks/.../qa/report.md`가 없다).

## 완료 기준과 검증

- 위 명령 통과 발췌, `fullops lint --from <base>` 통과. 재작업 2/2라 이번이 마지막 수정 차수다. 막히면 멈추고 `ask`.

### UI 작업의 디자인 기준과 검증

변경 없음.

### 운영 배포 작업

해당 없음.

#### 배포 뒤 확인

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay | 배포본 | 해당 없음(이 과제는 배포하지 않음) | - |

## 갱신할 산출물

없음.

## 기대 산출물

- 사전 재생성, 병합 커밋, 보고 절.

## 제약·협업·후속

- 범위 밖 파일은 건드리지 않는다.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
