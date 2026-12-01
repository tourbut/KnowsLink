---
id: handover-web
title: SAR-WEB-ASTRYX-FIX-001-DEV — Astryx 새 UI의 시각 검수 medium 5건·작은 low·WIRE 리뷰 low 2건을 고친다
status: draft
updated: 2026-12-02
owner: web
summary: Astryx 새 UI의 시각 검수 medium 5건·작은 low·WIRE 리뷰 low 2건을 고친다
key: SAR-WEB-ASTRYX-FIX-001-DEV
role: web
goal: Astryx 새 UI의 시각 검수 medium 5건·작은 low·WIRE 리뷰 low 2건을 고친다
base: a0fb17de45ed02c97831b6296f5b92d78535e316
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-WEB-ASTRYX-FIX-001-DEV — Astryx 새 UI의 시각 검수 medium 5건·작은 low·WIRE 리뷰 low 2건을 고친다


현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-02
- From / To: lead(coor) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `web/` 소스·시험, Go 사전(`i18n_*.go`)에 en 문구 추가, `cmd/relay/main.go` 주석 위치, 문서. 역할 브랜치 커밋.
- 추가 승인이 필요한 행위: 서버 동작·제품 규칙 변경, CSP 완화, 운영 접근. 로컬 Docker 정리는 이번에 만든 자원만.
- 상위 의도: `docs/planning/intents/SAR-WEB-ASTRYX-001.md`

## 현재 상황과 확인 근거

- 시각 검수 보고 `.fullops/tasks/SAR-WEB-ASTRYX-ART-001/qa/report.md`(캡처 링크 포함): 수락 안 됨, critical 0·high 0·medium 5·low 8.
- WIRE 보안 리뷰 `.fullops/tasks/SAR-WEB-ASTRYX-WIRE-001-DEV/reviews/493507d5c58b/`: accept, low 2.

## 해야 할 일과 파일 소유권

- [ ] V-01: en 화면에 남은 한국어 두 문구('이전 방식 설치 명령', 설치 뒤 다음 행동 문장)를 Go 사전에 en으로 넣고 `KL_WEB_DICT=write`로 `dict.json` 재생성. **앱이 쓰는 키가 사전에 모두 있는지 보는 시험**을 더한다.
- [ ] V-02·V-12: 필수 표시를 현재 언어로(ko '필수', en 'Required'), 접근 이름도 같은 언어. 375에서 레이블 줄 안에.
- [ ] V-03: 문장 속 링크에 밑줄(머리말 메뉴·돌아가기 줄은 그대로), 본문색 링크도 구별되게.
- [ ] V-04: 배너 안 링크는 배너 글자색 + 밑줄(대비 4.5:1 이상).
- [ ] V-05: 머리말 안쪽을 본문과 같은 최대 폭·여백으로, 브랜드에 시안의 링크 아이콘, 랜딩 메뉴를 머리말 띠 안에.
- [ ] low 중 V-07(명령 줄바꿈), V-08(펼침 단추 크기), V-09(첫 로드·한도 화면 언어), V-10(테마 선택 문구), V-11(카드 높이). V-06·V-13은 하면 좋고, 안 하면 이유를 보고에.
- [ ] WIRE 리뷰 low: `cmd/relay/main.go` `internalServer` 주석을 제자리로, 재배포 뒤 없는 JS 조각을 만나면 오류 화면 대신 한 번 새로고침(무한 반복 방지).
- 예상 규모: 300~600줄.

## 완료 기준과 검증

- `npm ci && npm run build && npm test`(web/), `go test ./internal/relay/ ./cmd/relay/` 통과 발췌.
- 로컬 Docker(`KNOWSLINK_WEB_UI=1`)로 V-01~V-05 화면을 라이트·다크·ko·en에서 확인, CSP 위반 0.
- `.fullops/tasks/SAR-WEB-ASTRYX-FIX-001-DEV/qa/report.md`에 지적별 처리 표. `fullops lint --from <base>` 통과.
- 이후 lead가 designer 재검수(같은 지적 ID 확인)를 배정한다.

### UI 작업의 디자인 기준과 검증

- 정본: 시안 B, `web/src/themes/`. 대비는 WCAG AA(본문 4.5:1, 링크와 본문 구별 3:1 또는 밑줄).
- 피할 스타일: 크림 배경, 알약 버튼 남발, 모노스페이스 라벨 장식, 그라디언트·글래스.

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

- 다른 역할은 지금 작업이 없다.

## 완료 보고

지적별 처리 / 검증 / 남긴 low와 이유. `fullops done` 출력 한 줄을 worker_done 본문으로.
