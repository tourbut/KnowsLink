---
id: handover-web
title: SAR-WEB-ASTRYX-WIRE-001-DEV — React 앱을 relay에 embed해 서빙하고 Dockerfile·CSP·API 오류 형식을 확정한다
status: draft
updated: 2026-12-02
owner: web
summary: React 앱을 relay에 embed해 서빙하고 Dockerfile·CSP·API 오류 형식을 확정한다
key: SAR-WEB-ASTRYX-WIRE-001-DEV
role: web
goal: React 앱을 relay에 embed해 서빙하고 Dockerfile·CSP·API 오류 형식을 확정한다
base: 855702d6894e0c5a38d638b2b4b9753008d59e7c
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-WEB-ASTRYX-WIRE-001-DEV — React 앱을 relay에 embed해 서빙하고 Dockerfile·CSP·API 오류 형식을 확정한다


현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-02
- From / To: lead(coor) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 주인 지시(쿠어 msg_26c0aa26b23a: 배포 구성 변경은 Rust 분리 병합 뒤). 루트 `Dockerfile`(Node 빌드 단계 추가), Go embed·서빙·CSP(`capacity.go:192`, `http.go:217` 근처), `/web/api` 오류 형식, `web/` 빌드 설정, 문서, 역할 브랜치 커밋.
- 추가 승인이 필요한 행위: `mcp/`·Rust 서비스·`deploy/`·compose·tunnel 변경, 인증·세션·CSRF 규칙 완화, CSP를 `script-src 'self'`보다 넓히는 일(`unsafe-inline`·`unsafe-eval`·외부 출처), 템플릿 경로 삭제(롤백 경로), 운영 접근·배포. 로컬 Docker 정리는 이번에 만든 자원만.
- 상위 의도: `docs/planning/intents/SAR-WEB-ASTRYX-001.md` — 구조 2·3·4·6, `변경(2026-12-01)`, WIRE 항목(API 리뷰 low)

## 현재 상황과 확인 근거

- 병합됨: `/web/api`(`e8773d9`, adapter `web_api.go`), React 앱 `web/`(`47c23cb`, 22화면, 리뷰 accept), Rust MCP 분리(`b552b05`, 내부 API 오류 객체 `{error:{code,message,data}}`, D05 `원격 MCP 내부 API`).
- Rust 배포(`20513fa5`)는 주인 실행 승인 대기(D102)다. 이 과제는 그 배포와 별개로 다음 배포에 실린다.
- 지금 CSP는 `default-src 'none'`(JS 0줄). Dockerfile은 Go 빌드 단계 + alpine 런타임, 둘 다 digest 고정.
- UI 보고의 남은 일: embed·CSP·Dockerfile·오류 코드 확정·번들 1.1MB 분할, POST 왕복·키보드·스크린리더 미확인, TextInput `maxlength` 미전달.
- API 리뷰 low: `/web/api`의 JSON 본문 파싱과 404 응답이 `boundedHTTP` 밖이라 admission 계수·공용 보안 헤더를 건너뜀.

## 적용 기준과 예외

- 공통 보안 규칙. Node 빌드 이미지 버전·digest 고정, `npm ci`(lock 그대로), 빌드 산출물은 커밋하지 않는다(Docker 빌드에서 만들고 Go embed). 로컬 `go build`가 `web/dist` 없이도 되게 할지(빈 embed 대체)는 정하고 이유를 보고에.

## 먼저 읽을 문서

- `.fullops/guide/roles/web.md`, intent 문서, D05 `/web/api` 절과 내부 API 절, `.fullops/tasks/SAR-WEB-ASTRYX-UI-001-DEV/qa/report.md`

## 해야 할 일과 파일 소유권

- [ ] 루트 `Dockerfile`: Node 빌드 단계(버전·digest 고정) → `web/dist` → Go 빌드 단계에서 embed. 런타임 이미지 크기 변화 보고.
- [ ] Go: 정적 파일 서빙(같은 출처, 해시 파일명 장기 캐시, `index.html`은 no-cache), SPA 경로 처리. **새 UI 켜기는 설정(env)으로**, 기본은 지금 템플릿. 켜면 새 UI가 기본 경로를 맡고 템플릿은 롤백 경로로 남는다.
- [ ] CSP: 새 UI 응답은 `script-src 'self'`, `style-src`는 빌드 CSS만 되게 최소(`'self'`, 필요하면 해시. `unsafe-inline` 금지), `font-src`·외부 출처 없음, `connect-src 'self'`, `frame-ancestors 'none'`. 템플릿 응답의 CSP는 그대로.
- [ ] `/web/api` 오류 객체를 내부 API 형식으로 확정하고 `web/` 호출 계층·시험을 맞춤.
- [ ] API 리뷰 low: 본문 파싱·404를 `boundedHTTP` 안으로.
- [ ] 번들 분할(라우트 단위 lazy 등)로 첫 화면 JS를 줄임. TextInput `maxlength` 전달.
- [ ] 로컬 Docker 빌드·기동(새 UI 켠 상태)으로 주요 화면 열림·POST 왕복 1개 이상·브라우저 콘솔 CSP 위반 0 확인. 끄면 템플릿으로 돌아오는지 확인.
- [ ] D05·D12(설정 키·롤백), intent 문서 짧게 갱신.
- 예상 규모: Go 200~400줄 + Dockerfile + web 설정. SIZE-002가 나면 이유를 보고에.

## 완료 기준과 검증

- `go test ./internal/relay/ ./cmd/relay/`, `npm ci && npm run build && npm test`(web/), `docker build` 통과 발췌.
- CSP 헤더 원문(새 UI·템플릿 각각)과 콘솔 위반 0, 설정 끄면 템플릿 복귀 결과.
- `fullops lint --from <base>` 통과.
- 이후 lead가 Astryx 묶음 보안 리뷰 1회와 designer 시각 검수를 배정한다.

### UI 작업의 디자인 기준과 검증

- 화면 디자인 변경 없음. 번들 분할 뒤 첫 화면 로딩 상태(빈 화면 깜빡임 없게)만 확인.

### 운영 배포 작업

해당 없음. 다음 배포 묶음에서 ops가 스크립트를 쓴다. 운영에서 새 UI를 켜는 설정 키 이름과 기본값, 롤백(끄기)을 보고에 적는다.

#### 배포 뒤 확인

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay(새 UI 포함) | 배포본 | 해당 없음(이 과제는 배포하지 않음) | - |

## 갱신할 산출물

- D05, D12.

## 기대 산출물

- Dockerfile·Go·web 설정·시험·문서, `.fullops/tasks/SAR-WEB-ASTRYX-WIRE-001-DEV/qa/report.md`(보고는 반드시 `.fullops/tasks/` 아래).

## 제약·협업·후속

- 다른 역할은 지금 작업이 없다. Rust 배포가 승인되면 ops가 `20513fa5` 고정 SHA로 실행하므로 이 과제와 겹치지 않는다.

## 완료 보고

브랜치 / SHA / 설정 키·기본값 / CSP 원문 / 검증한 것과 못 한 것 / 스스로 정한 선택 / 남은 일. `fullops done` 출력 한 줄을 worker_done 본문으로.
