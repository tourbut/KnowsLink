---
title: SAR-WEB-ASTRYX-UI-001-DEV 검증 보고
status: draft
updated: 2026-12-02
owner: web
summary: SAR-WEB-ASTRYX-UI-001-DEV 웹 화면 전환 검증과 리뷰 수정 1 확인
---

# SAR-WEB-ASTRYX-UI-001-DEV 검증 보고

- 변경: `web/`에 Vite+React 앱을 만들고, 웹 화면 22개를 Astryx 0.7.17과 KnowsLink B 테마로 옮겼다. 앱은 현재 주소로 `/web/api`를 부르고, 응답의 `page`(템플릿 이름)에 맞는 화면을 그린다. 화면 목록은 `.fullops/docs/design-docs/mockups/service-member-ui.md`의 'React 전환' 절에 있다.
- Go 변경
  - 새 `web_dict_test.go`는 Go 사전(`en`, `badges`)이 `web/src/i18n/dict.json`과 같은지 검사한다. `KL_WEB_DICT=write`를 주면 파일을 다시 만든다.
  - 언어 fixture(`lang_browser_fixture_test.go`)가 `/web/api` 아래의 같은 경로도 통과시키게 했다.
  - `/web/api` 본체는 바꾸지 않았다.
- lead 추가 요구(msg_fb20261f457c)
  - 내 에이전트 '사용할 곳'에서 Dots를 거른다. 지금 서버 선택지에는 없고, 앞으로 들어와도 보이지 않게 한 것이다.
  - Claude Code·Codex의 이전 방식 설치 명령 블록을 없애고 `docs/hosts.md#이전-방식` 링크 하나만 둔다.

## 검사

| 항목 | 결과 |
|---|---|
| `npm ci && npm run build` (cwd `web/`) | 통과. `dist/index.html`에 인라인 `<script>` 0개(module `src` 하나), 산출물에 `eval(`·`new Function` 0건 |
| `npm test` (`node --test`) | 8개 통과: 호출 계층(페이지·redirect·오류 객체·네트워크·비JSON·모양 이상·경로 목록), 사전(정확 키·패턴·대체·action 분리·배지) |
| `go test ./internal/relay/` | 통과(`TestWebDictionary` 포함) |
| `fullops lint --from cbeeae3` | 통과, ERROR 0. 경고 내용은 아래 |
| Astryx 디자인 검사 | CLI에 lint 명령이 없다. `doctor`는 프로젝트 진단용이라 실행하지 않았다 |

## 로컬 relay + Vite 화면 확인

- 환경
  - Docker로 Postgres 17과 Redis 8을 띄우고 migrate를 실행했다.
  - `TestLanguageBrowserFixture`(태그 `integration,langfixture`)를 띄웠다. 합성 회원은 en·ko·none이다.
  - Vite 개발 서버를 붙였다: `KL_RELAY=<fixture origin> KL_FIXTURE=1 npm run dev`. 로그인은 `/fixture/as/<name>`로 했다.
  - 화면은 ego-browser로 열었다. 캡처는 커밋하지 않았다(lite).
- 확인한 것
  - 랜딩(ko, 비로그인)을 라이트와 다크에서 열었다. 다크는 `prefers-color-scheme` 에뮬레이션으로 보았다.
  - 원격 동의(en)를 다크에서 열었다. `lang="en"`이었다.
  - 영어 회원으로 내 에이전트·친구·대화(다크)·legacy·승인·요청 조회·설정을 열었다. 화면 문구에 한글이 0이다. 남은 한글은 합성 에이전트 이름과 언어 선택지 '한국어'뿐이다.
  - 사용처 안내 폼을 왕복했다: Claude Code 선택 → `?use=claude&start=first#use-guide`. 설치 명령 블록이 없고 hosts 링크가 1개다.
  - 한국어 회원으로 내 에이전트(다크)·대화 홈·device 연결을 열었다. `lang="ko"`였다.
- 확인 중 고친 것: 공용 CSS의 `a{color}`가 Astryx 링크형 버튼의 글자색을 덮어 버튼 글자가 보이지 않았다. 규칙을 `a:not([class])`로 좁혔다.

## 못 한 것

- 상태를 바꾸는 POST 왕복은 확인하지 못했다(사전 승인 만들기, routine, 친구 요청, 메시지 보내기, 원격 동의 승인). fixture가 허용하는 POST가 일부뿐이다. CSRF 방식은 템플릿 hidden 필드를 그대로 보내는 것으로 소스에서만 맞췄다.
- 다음은 하지 않았다: 실제 키보드 순회, 스크린리더, 200% 확대, 320·390px 폭, 대비 수치 측정. designer 시각 검수와 보안 리뷰는 WIRE 뒤 lead가 배정한다.
- 원격 동의의 Own·이어 쓰기 경고 단계는 fixture 세션이 Google 재확인 단계여서 열지 못했다.

## 알려진 차이(WIRE·후속)

- Astryx `TextInput`은 `maxlength`·`pattern`을 넘기지 못한다. 그래서 이름·URL·코드 길이 제한은 서버 검사에만 맡긴다.
- 오류 문장 안의 다른 언어 이름에 붙이던 `lang` 표시(`langPart`)가 빠졌다.
- 서버가 지정한 autofocus는 화면 전환 때 앱이 `main`으로 포커스를 옮겨서 적용되지 않는다.
- 승인과 거절은 템플릿의 `formaction` 대신 폼 두 개로 나눴다.
- 번들 크기: JS 1.1MB(gzip 약 330KB), CSS 339KB. Astryx 전체가 들어간다. 코드 분할은 WIRE나 후속에서 한다.
- `vite.config.js`의 프록시 대상은 `/web/api`, `/auth/google/callback`, `/privacy`, `/terms`다. `/fixture`는 `KL_FIXTURE=1`일 때만 넣는다.

## 의존성(DEP-001)

새 `web/package.json`에 넣은 의존성은 모두 정확한 버전으로 고정했고 lock을 커밋했다. 시안과 같다.

- `react`·`react-dom` 19.3.1: 앱 런타임. 대안이 없다.
- `@astryxdesign/core`·`@astryxdesign/theme-neutral` 0.7.17, `@stylexjs/stylex` 0.19.2: 주인이 정한 디자인 시스템이다. stylex는 core가 쓰는 peer다.
- `vite` 8.4.0, `@vitejs/plugin-react` 6.3.0: 빌드와 개발 서버.
- `@astryxdesign/cli` 0.7.17: 테마 빌드(`npm run theme`)와 컴포넌트 문서.
- 시험 러너는 의존성 없이 Node 내장 `node:test`를 쓴다. 시안에 있던 `vite-plugin-singlefile`은 뺐다.

## 크기(SIZE-001·002)

- 손으로 쓴 JS/JSX/CSS는 3,334줄이다(예상 2,000~3,000줄).
- 나머지는 생성물이다: 사전 `dict.json` 817줄, 빌드된 테마 약 1,350줄, lock 3,412줄.
- `talk.jsx`(1,180줄)와 `agents.jsx`(710줄)는 화면 묶음별 소유를 나눈 결과라 300줄 상한을 넘는다. 화면 단위로 나누는 일은 후속으로 남긴다.
- 설계 문서는 원래 1,025줄이라 상한을 넘었고, 이번에 8줄을 더했다.

## 스스로 정한 선택(되돌리기)

- 문구: Go 사전을 JSON으로 옮겨 쓴다. 앱에만 필요한 문구 7개는 `web/src/app-text.js`에 두었다(화면 모드 4, 불러오는 중, 연결 실패, 화면 열기 실패). 되돌리려면 그 파일을 지우고 쓰는 곳을 고친다.
- 화면 모드: 머리말의 선택에서 시스템·밝게·어둡게를 고른다. 선택은 `localStorage`의 `kl-mode`에만 저장한다.
- 글꼴: 기존 사이트와 같은 순서의 시스템 글꼴이다(Malgun Gothic 먼저). 시안의 IBM Plex는 쓰지 않았다.
- 동의 체크박스: 체크했을 때만 hidden `consent=yes`를 보낸다.

## 수정 1 (리뷰 51b8de8d reject 수정)

- high: 응답마다 번호(`run`의 요청 번호 `n`)를 화면 상태에 넣고 `<Page key={view.n}>`로 그린다. 같은 화면을 다시 받아도 화면이 새로 그려져 입력과 체크가 서버 값에서 다시 시작한다. 상태 변환은 새 `web/src/view.js`(`answerView`·`errorView`)로 옮겼다.
- low: hash 해석을 `hashID`로 바꿨다. 잘못된 escape(`#%E0`)는 대상 없음으로 보고 `main`에 포커스한다.
- low: `.fullops/guide/roles/web.md` 18-19줄의 `newline='\n'`을 한 줄로 고쳤다.
- 이 보고를 레포 루트 `tasks/`에서 이 위치로 옮겼다.

| 항목 | 결과 |
|---|---|
| `npm ci && npm run build` (cwd `web/`) | 통과. `dist/index.html`의 `<script>`는 module `src` 1개, 인라인 0 |
| `npm test` | 11개 통과. 새 `test/view.test.js` 3개: 같은 화면의 두 응답이 다른 key를 받음, 거절·오류 응답도 번호를 가짐, `hashID('#%E0')`가 예외 없이 빈 값 |

### 로컬 relay + Vite 확인

- 환경: Docker Postgres 17·Redis 8(`kl-sar-web-astryx-ui-*`), migrate, 언어 fixture 사본(POST 허용에 `/home/grant-create`·`/home/routine-set`·`/home/conversation/send`·`/home/self-connect` 추가, 커밋 안 함, 확인 뒤 삭제), `KL_FIXTURE=1` Vite, ego-browser. 캡처는 남기지 않았다.
- 메시지 보내기(en, agent_b→agent_a): 본문 입력 → 보내기 → 목록 1→2개, 같은 대화 화면에서 본문 칸이 빈 값.
- 사전 승인(en): from·to·형식 선택과 동의 체크 → 만들기 → fixture에 키 있는 두 번째 에이전트가 없어 서버 거절. 같은 화면 응답 뒤 동의 체크가 꺼짐. 선택값은 서버가 돌려준 값으로 남는다(템플릿 재표시와 같음).
- 친구 요청(en→ko 코드): 코드 입력과 동의 체크 → 보내기 → `?n=requested` 안내, 코드 칸 빈 값, 동의 꺼짐.
- 도착 알림: fixture에 Grok 사용처 에이전트가 없어 폼이 보이지 않아 열지 못했다. 사전 승인과 같은 `ConsentForm`이고 key는 앱 최상위에 있어 같은 규칙을 따른다.
- 잘못된 hash: `/home/agents#%E0`에서 화면이 정상으로 그려졌다(제목 'My agents').
- Docker 자원과 fixture 사본은 확인 뒤 지웠다.

## 수정 2 (main 병합 뒤 TestWebDictionary 실패 수정)

- 역할 브랜치는 이미 origin/main(`d444693` 포함)을 병합한 상태였다(`git merge origin/main`: Already up to date).
- `KL_WEB_DICT=write go test ./internal/relay -run TestWebDictionary`로 `web/src/i18n/dict.json`을 다시 만들었다. PowerShell 설치 블록 키 6개가 빠졌다. `web/src`에 그 키를 쓰는 곳은 없다.
- 이 워크트리에 남아 있던 Vite 개발 서버(포트 5190)가 rolldown 바이너리를 잡아 `npm ci`가 EPERM으로 실패해서 그 프로세스를 멈췄다.

| 항목 | 결과 |
|---|---|
| `npm ci && npm run build` (cwd `web/`) | 통과 (`✓ built in 2.59s`) |
| `npm test` | 11개 통과, 실패 0 |
| `go test ./internal/relay/` | ok |
