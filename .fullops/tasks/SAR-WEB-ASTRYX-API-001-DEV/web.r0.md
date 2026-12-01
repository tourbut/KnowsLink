---
id: handover-web
title: "SAR-WEB-ASTRYX-API-001-DEV — 웹 화면 폼 처리를 /web/api JSON API로 연다(기존 핸들러·보안 재사용, 배포 구성 변경 없음)"
status: draft
updated: 2026-12-01
owner: web
summary: "웹 화면 폼 처리를 /web/api JSON API로 연다(기존 핸들러·보안 재사용, 배포 구성 변경 없음)"
key: SAR-WEB-ASTRYX-API-001-DEV
role: web
goal: "웹 화면 폼 처리를 /web/api JSON API로 연다(기존 핸들러·보안 재사용, 배포 구성 변경 없음)"
base: e14724f3e4daec674c127b32de85b2528e31eeca
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-WEB-ASTRYX-API-001-DEV — 웹 화면 폼 처리를 /web/api JSON API로 연다(기존 핸들러·보안 재사용, 배포 구성 변경 없음)


현재 과제는 이 역할 인박스에서 관리한다. 끝나면 완료 보고를 채우고 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-01
- From / To: lead(coor) / web(새 역할, 이번이 첫 과제)
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 주인 지시(쿠어 msg_26c0aa26b23a) "Astryx를 Rust 분리와 병렬로, 코드만". Go `/web/api` 핸들러·테스트, 역할 브랜치 커밋.
- 추가 승인이 필요한 행위: Dockerfile·compose·Go embed·CSP 변경(WIRE 과제 몫), 인증·세션·CSRF 규칙 완화, DB 스키마, 운영 접근.
- 상위 의도: `docs/planning/intents/SAR-WEB-ASTRYX-001.md` — 구조 1, 과제 표 API 행, `변경(2026-12-01)`

## 현재 상황과 확인 근거

- 웹은 Go `html/template`, JS 0줄, CSP `default-src 'none'`. 화면 핸들러: `internal/relay/human_http.go`, `human_pages.go`, `member_pages.go`, `member_agents.go`, `connections.go`(웹 폼 부분), `landing_pages.go`, `identity.go`(로그인·재인증).
- 같은 시각 dev가 원격 MCP 분리(SAR-MCP-RUST-API-001-DEV)로 `remote_*.go`, `capacity.go`, 내부 리스너를 고친다. 이 파일들은 건드리지 않는다. 공용 파일을 꼭 고쳐야 하면 작게 하고 보고에 적는다(병합은 lead가 한다).
- 시안 소스: `C:/Users/shin/orca/workspaces/KnowsLink/shipworm/.devtools/kl-astryx/`(커밋 안 됨, 읽기만). 화면 목록과 필요한 데이터를 거기서 확인한다.

## 적용 기준과 예외

- `.fullops/guide/rules/common/README.md`와 연결된 보안 규칙. 세션 쿠키·CSRF·5분 재인증·OAuth 동의 파라미터 검증을 지금 코드 그대로 재사용한다(새로 만들지 않는다). 상태를 바꾸는 API는 모두 CSRF 검사.

## 먼저 읽을 문서

- `.fullops/guide/roles/web.md`, `.fullops/guide/roles/dev.md`
- `.fullops/docs/planning/intents/SAR-WEB-ASTRYX-001.md`
- 위 핸들러 파일과 테스트

## 해야 할 일과 파일 소유권

- [ ] 시안 화면별로 필요한 읽기·쓰기 목록을 정리한다(랜딩, 로그인·재인증, 원격·로컬 동의와 이어 쓰기 경고, 내 에이전트(키 교체 포함), 사전 승인, Grok Bot 도착 알림, 친구·대화). `qa/report.md`에 표로.
- [ ] `/web/api/...` JSON 핸들러를 기존 폼 핸들러의 로직을 함수로 나눠 재사용해 만든다(복사 금지). 기존 템플릿 경로 동작은 그대로.
- [ ] Strict JSON 디코딩, 본문 상한, 상태 변경 CSRF, 세션 없으면 401, 재인증 필요 시 지금과 같은 사유 코드.
- [ ] 오류 객체는 `{error:{code,message,data}}` 꼴로 두되 코드 값 확정은 WIRE 과제로 미룬다(TODO 한 줄 주석, `shortcut:` 형식).
- [ ] 표적 테스트: 화면당 대표 API 1개 이상, CSRF 없는 쓰기 거절, 세션 없음 401, 재인증 경계.
- 예상 규모: Go 600~900줄(테스트 포함). `internal/relay/` 안 새 파일(`web_api*.go`) 중심.

## 완료 기준과 검증

- `go test ./internal/relay/` 통과, 새 테스트 PASS 발췌(최대 5줄).
- 기존 템플릿 화면 테스트 회귀 없음.
- `fullops lint --from <base>` 통과.
- 증거: `.fullops/tasks/SAR-WEB-ASTRYX-API-001-DEV/qa/report.md`(front matter 필수).
- 병합 전 리뷰: 크기 판정을 따른다. 보안 리뷰 1회는 Astryx 묶음 전체(UI·WIRE 뒤)에서 한다.

### UI 작업의 디자인 기준과 검증

해당 없음(이번은 API만. React 화면은 다음 과제 SAR-WEB-ASTRYX-UI-001-DEV).

### 운영 배포 작업

해당 없음.

#### 배포 뒤 확인

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay | 배포본 | 해당 없음(이 과제는 배포하지 않음) | - |

## 갱신할 산출물

- 웹 API 설계: `.fullops/docs/design-docs/interface-design.md`(또는 crud-design.md)에 `/web/api` 절을 짧게 더한다.

## 기대 산출물

- Go 코드·테스트, qa 보고, 설계 문서 절.

## 제약·협업·후속

- 범위 밖: React 소스, Dockerfile·compose·embed·CSP, 원격 MCP 파일.
- 다음 과제(UI)도 web 역할이 이어 맡는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검증한 것과 못 한 것 / 공용 파일을 건드렸으면 목록 / 스스로 정한 선택 / 남은 일. `fullops done` 출력 한 줄을 worker_done 본문으로.
