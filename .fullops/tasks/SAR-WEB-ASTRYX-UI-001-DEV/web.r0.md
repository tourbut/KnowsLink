---
id: handover-web
title: SAR-WEB-ASTRYX-UI-001-DEV — 웹 화면 전부를 Astryx React 앱 소스(web/)로 옮긴다(배포 연결은 WIRE)
status: draft
updated: 2026-12-01
owner: web
summary: 웹 화면 전부를 Astryx React 앱 소스(web/)로 옮긴다(배포 연결은 WIRE)
key: SAR-WEB-ASTRYX-UI-001-DEV
role: web
goal: 웹 화면 전부를 Astryx React 앱 소스(web/)로 옮긴다(배포 연결은 WIRE)
base: cbeeae3fed6d4b393758b114b6c9c5aae6cf18a4
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-WEB-ASTRYX-UI-001-DEV — 웹 화면 전부를 Astryx React 앱 소스(web/)로 옮긴다(배포 연결은 WIRE)


현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-01
- From / To: lead(coor) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 주인 지시(쿠어 msg_26c0aa26b23a, msg_3cd1452bde00). `web/` 아래 React 앱 소스·`package.json`·`package-lock.json`, 필요한 만큼의 `/web/api` 보완(HTML 핸들러 쪽에 넣는 방식), 역할 브랜치 커밋.
- 추가 승인이 필요한 행위: Dockerfile·compose·Go embed·CSP 변경(WIRE), `astryx init` 실행(AGENTS.md·CLAUDE.md를 덮어씀, 금지), 웹 글꼴 파일·외부 CDN, 인증 규칙 변경, 운영 접근.
- 상위 의도: `docs/planning/intents/SAR-WEB-ASTRYX-001.md` — 구조 2·4·5, 과제 표 UI 행, `변경(2026-12-01)`

## 현재 상황과 확인 근거

- `/web/api` 병합 `e8773d9`(adapter `web_api.go`: 기존 HTML 핸들러를 그대로 돌림, 세션·5분 재확인·CrossOriginProtection·HMAC 동의 CSRF 재사용). 사유 코드는 view 키 `Reason`. 설계는 D05.
- Dots 안내 제거 병합 `72c5ade`. 웹 문구는 지금 Go 템플릿·ko/en 사전이 정본이다.
- 시안 소스(커밋 안 됨, 읽기·복사 가능): `C:/Users/shin/orca/workspaces/KnowsLink/shipworm/.devtools/kl-astryx/` — Vite 8.4.0, React 19.3.1, `@astryxdesign/core`·`theme-neutral` 0.7.17, `@stylexjs/stylex` 0.19.2, 테마 정의 `src/themes/knowslink.mjs`(빌드본 `src/themes/built/`), 변형 `src/variants/brand.jsx`·`brand-dark.jsx`, 컴포넌트 문서 `docs/`. 시안 페이지: https://claude.ai/artifact/LaNuxQfswgh7yS29zwhbWL (기준 B).
- `vite-plugin-singlefile`은 시안용이라 쓰지 않는다(CSP `script-src 'self'`라 인라인 금지).

## 적용 기준과 예외

- 공통 규칙. 의존성 버전 정확 고정(`^`·`~` 금지), lock 커밋. 인라인 스크립트·`eval`·외부 CDN·웹 글꼴 금지. 스타일은 빌드된 CSS 파일로(인라인 style 속성 최소, CSP `style-src`를 넓히지 않게).
- 상태를 바꾸는 요청은 `/web/api`의 기존 CSRF 방식을 그대로 따른다.

## 먼저 읽을 문서

- `.fullops/guide/roles/web.md`, `.fullops/docs/planning/intents/SAR-WEB-ASTRYX-001.md`
- D05 `/web/api` 절, 시안 `docs/index.md`·`theme.md`·`tokens.md`
- 지금 템플릿: `landing_pages.go`, `human_pages.go`, `member_pages.go`, `member_agents.go`, `connect_guide.go`, 사전 `i18n_en_*.go`

## 해야 할 일과 파일 소유권

- [ ] `web/` Vite+React 앱: 화면 — 랜딩, 로그인·재인증, 원격·로컬 동의(이어 쓰기 경고), 내 에이전트(연결 방식·마지막 사용·키 교체), 사전 승인(grant), Grok Bot 도착 알림, 친구·대화, 정책 링크.
- [ ] 테마: KnowsLink B 토큰, 라이트·다크(시스템 설정 따름 + 전환), 시스템 글꼴만.
- [ ] 쿠어 배포 뒤 확인(msg_3614fe0e5ea6) 반영: 내 에이전트 '사용할 곳' 목록에 Dots(원격)를 넣지 않는다. Claude Code 등 로컬 설치는 "이전 방식 설치 명령" PowerShell 블록을 보이지 않고 `docs/hosts.md#이전-방식` 링크 하나로 줄인다(주인 방향: 원격 MCP 중심). 지금 Go 템플릿 쪽 같은 수정은 별도 과제 SAR-WEB-NO-DOTS-002-DEV다.
- [ ] ko·en: 지금 사전의 문구를 그대로 옮긴다(새 문구를 만들지 않는다). 언어 전환은 지금 `/lang/(ko|en)` 쿠키와 맞춘다.
- [ ] `/web/api` 호출 계층 하나(오류 객체 `{error:{code,message,data}}` 처리 한곳; 코드 값 확정은 WIRE).
- [ ] 접근성: 키보드 이동·포커스 표시·레이블·대비(라이트·다크 모두).
- [ ] `npm run build`가 `web/dist/`(커밋 안 함, .gitignore)를 만든다. 개발 서버 프록시로 로컬 relay에 붙여 화면을 확인할 수 있게.
- [ ] 가벼운 시험: 빌드 통과, 타입/린트(쓰면), 호출 계층 단위 시험 몇 개.
- 예상 규모: TS/JSX 2,000~3,000줄. SIZE-002가 나면 이유를 보고에.

## 완료 기준과 검증

- `npm ci && npm run build` 통과(cwd `web/`), 결과물에 인라인 스크립트 없음(grep 결과).
- 로컬 relay + Vite 개발 서버로 주요 화면 열림 확인(라이트·다크·ko·en). 캡처는 커밋하지 않는다(lite). 확인 목록을 qa 보고에.
- `go test ./internal/relay/` 통과(API 보완을 했다면).
- `fullops lint --from <base>` 통과. DEP-001이 나면 의존성별 필요성을 보고에.
- 시각 검수(designer)와 보안 리뷰는 WIRE 뒤 묶음으로 lead가 배정한다.

### UI 작업의 디자인 기준과 검증

- 디자인 문서 / 테마·토큰 정본 경로: 시안 기준 B, `web/` 안으로 옮긴 `themes/knowslink.mjs`(정본은 이 레포 안 사본).
- 재사용할 공용 컴포넌트: `@astryxdesign/core` 컴포넌트(AppShell·TopNav·Card·Field·Button·Banner·Table 등). 자체 컴포넌트는 Astryx로 안 되는 것만.
- 디자인 lint: Astryx CLI에 검사 명령이 있으면 실행(`npm run astryx -- <검사>`), 없으면 없음으로 보고.
- 테마 전환 확인: 라이트·다크에서 주요 화면 4개(랜딩, 내 에이전트, 동의, 사전 승인) 토큰 전파.
- 피할 스타일: 크림 배경, 알약 모양 버튼 남발, 모노스페이스 라벨 장식, 그라디언트·글래스 효과. 시안 B를 넘는 장식은 넣지 않는다.

### 운영 배포 작업

해당 없음.

#### 배포 뒤 확인

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay | 배포본 | 해당 없음(이 과제는 배포하지 않음) | - |

## 갱신할 산출물

- 화면 설계 문서(`docs/design-docs/mockups/service-member-ui.md` 등)에 React 전환 사실과 화면 목록을 짧게.

## 기대 산출물

- `web/` 소스·lock, 문서, `tasks/SAR-WEB-ASTRYX-UI-001-DEV/qa/report.md`.

## 제약·협업·후속

- dev가 Rust MCP 서비스(`mcp/`, compose, ingress)를 만든다. 그 파일들은 건드리지 않는다.
- 하위 에이전트로 화면 묶음을 나눠도 된다(파일 소유권을 나눠 적는다).

## 완료 보고

브랜치 / SHA / 화면 목록 / 검증한 것과 못 한 것 / 의존성 / 스스로 정한 선택 / 남은 일(WIRE에 넘길 것). `fullops done` 출력 한 줄을 worker_done 본문으로.
