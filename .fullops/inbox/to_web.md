---
id: handover-web
title: SAR-WEB-ASTRYX-LOW-001-DEV — Astryx 재검수 남은 low 3건을 정리한다
status: draft
updated: 2026-12-02
owner: web
summary: Astryx 재검수 남은 low 3건을 정리한다
key: SAR-WEB-ASTRYX-LOW-001-DEV
role: web
goal: Astryx 재검수 남은 low 3건을 정리한다
base: b3f5b3d1ef30027d6acf8ff4ba967891dff5ce55
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-WEB-ASTRYX-LOW-001-DEV — Astryx 재검수 남은 low 3건을 정리한다


현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-02
- From / To: lead(coor) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `web/` 소스·시험. 역할 브랜치 커밋.
- 추가 승인이 필요한 행위: 서버 폼 값·동작 변경, CSP 완화, 운영 접근. 로컬 Docker 정리는 이번에 만든 자원만. 지난번 남긴 메인 체크아웃 `.devtools/fix001-base` 같은 비교 사본은 끝나면 지운다(못 지우면 보고).
- 상위 의도: `docs/planning/intents/SAR-WEB-ASTRYX-001.md`

## 현재 상황과 확인 근거

- 재검수 `.fullops/tasks/SAR-WEB-ASTRYX-ART-002/qa/report.md`: 수락(medium 0). 남은 low 3건(N-01, V-06, V-09 절반). 곧 Astryx 배포 준비가 이어지므로 그 전에 정리한다.

## 해야 할 일과 파일 소유권

- [ ] N-01: 600px 미만 랜딩 머리말에서 'Check sign-in status'를 빼고(첫 화면 단추로 대신) 남은 메뉴·언어·화면 선택을 왼쪽 정렬. 375 en·ko에서 두 줄 이하.
- [ ] V-06: 보내는·받는 에이전트가 4개 이상이면 선택 상자(Astryx Selector), 3개 이하는 지금 라디오. 서버로 가는 폼 값·이름은 같게. 시험 하나.
- [ ] V-09: 첫 로드 '불러오는 중'을 `navigator.language`(ko로 시작하면 ko, 아니면 en)로.
- 예상 규모: 50~150줄.

## 완료 기준과 검증

- `npm ci && npm run build && npm test` 통과 발췌, 375 en·ko 랜딩 확인(캡처 커밋 안 함), `fullops lint --from <base>` 통과.
- 보고 `.fullops/tasks/SAR-WEB-ASTRYX-LOW-001-DEV/qa/report.md`.

### UI 작업의 디자인 기준과 검증

- 정본: 시안 B. 대비 WCAG AA 유지.

### 운영 배포 작업

해당 없음.

#### 배포 뒤 확인

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay(새 UI) | 배포본 | 해당 없음(이 과제는 배포하지 않음) | - |

## 갱신할 산출물

없음.

## 기대 산출물

- 코드·시험, qa 보고.

## 제약·협업·후속

- 없음.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
