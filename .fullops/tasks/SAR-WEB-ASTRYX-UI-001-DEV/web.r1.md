---
id: handover-web
title: "SAR-WEB-ASTRYX-UI-001-DEV — 리뷰 reject 수정: 같은 화면 응답마다 Page를 새로 그려 입력 상태를 비우고, 잘못된 hash 예외·web.md 깨짐을 고친다"
status: draft
updated: 2026-12-02
owner: web
summary: "리뷰 reject 수정: 같은 화면 응답마다 Page를 새로 그려 입력 상태를 비우고, 잘못된 hash 예외·web.md 깨짐을 고친다"
key: SAR-WEB-ASTRYX-UI-001-DEV
role: web
goal: "리뷰 reject 수정: 같은 화면 응답마다 Page를 새로 그려 입력 상태를 비우고, 잘못된 hash 예외·web.md 깨짐을 고친다"
base: 2508cc2471362466de3c661f8b4286599183c7d6
route: direct
from: lead
round: 1
budget: 2
test_level: lite
parallel: on
---
# SAR-WEB-ASTRYX-UI-001-DEV — 리뷰 reject 수정: 같은 화면 응답마다 Page를 새로 그려 입력 상태를 비우고, 잘못된 hash 예외·web.md 깨짐을 고친다


현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-02
- From / To: lead(coor) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 원 지시서(`.fullops/tasks/SAR-WEB-ASTRYX-UI-001-DEV/web.r0.md`)와 같다. 이번은 리뷰 지적 수정과 QA 보고 위치 정리.
- 추가 승인이 필요한 행위: 원 지시서와 같다. 로컬 Docker 정리는 이번에 만든 자원만(범위 없는 `docker volume prune`·`system prune` 금지).
- 상위 의도: `docs/planning/intents/SAR-WEB-ASTRYX-001.md`

## 현재 상황과 확인 근거

- 완료 SHA `51b8de8d`에 대한 독립 리뷰가 reject(high 1, low 2). 리뷰 기록: `.fullops/tasks/SAR-WEB-ASTRYX-UI-001-DEV/reviews/51b8de8d1079/`(report.md·result.json, 기본 브랜치에 들어간 뒤 읽을 수 있음. 없으면 리뷰 요약은 아래).
  - high: `web/src/app.jsx:128-133`이 Page를 key 없이 그려, 같은 화면 응답이 오면 입력 상태가 남는다. 보낸 메시지 본문이 남아 새 attempt로 재전송되거나 다른 대화로 옮겨 가고, 사전 승인·도착 알림·친구 요청 동의 체크가 성공 뒤에도 켜져 있다.
  - low: 잘못된 hash에서 `decodeURIComponent` 예외로 빈 화면(`app.jsx:122`). `.fullops/guide/roles/web.md` 18-19줄 깨짐.
- QA 보고가 레포 루트 `tasks/SAR-WEB-ASTRYX-UI-001-DEV/qa/report.md`에 있다. 정본 위치는 `.fullops/tasks/SAR-WEB-ASTRYX-UI-001-DEV/qa/report.md`다.

## 해야 할 일과 파일 소유권

- [ ] 응답마다 번호(또는 attempt 등 응답 고유값)를 매겨 Page에 `key`로 준다. 같은 화면 POST 뒤 입력·체크 상태가 비워지는지 화면별로 확인(메시지 보내기, 사전 승인, 도착 알림, 친구 요청 동의). 이 동작을 시험으로 남긴다(node 시험 또는 렌더 시험 하나 이상).
- [ ] 잘못된 hash에서 예외 대신 기본 화면 또는 오류 안내.
- [ ] `web.md` 깨진 줄 정리.
- [ ] `git mv tasks/SAR-WEB-ASTRYX-UI-001-DEV/qa/report.md .fullops/tasks/SAR-WEB-ASTRYX-UI-001-DEV/qa/report.md`, 빈 `tasks/` 폴더가 남지 않게. 보고에 `## 수정 1` 절을 덧붙인다.

## 완료 기준과 검증

- `npm ci && npm run build && npm test`(cwd `web/`) 통과, 인라인 스크립트 0, 새 시험 PASS 발췌.
- 로컬 relay + Vite로 위 네 화면의 POST 뒤 입력 비워짐 확인(캡처 커밋 안 함).
- `fullops lint --from <base>` 통과.
- 재리뷰는 lead가 배정(이전 리뷰 SHA의 후손이어야 함).

### UI 작업의 디자인 기준과 검증

원 지시서와 같다. 배치·스타일 변경 없음.

### 운영 배포 작업

해당 없음.

#### 배포 뒤 확인

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay | 배포본 | 해당 없음(이 과제는 배포하지 않음) | - |

## 갱신할 산출물

없음.

## 기대 산출물

- `web/` 수정·시험, 옮긴 qa 보고.

## 제약·협업·후속

- dev가 Go 화면 Dots 정리(SAR-WEB-NO-DOTS-002-DEV), ops가 Rust 배포 준비 중. `web/`·`web.md`·보고 외 파일은 건드리지 않는다.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
