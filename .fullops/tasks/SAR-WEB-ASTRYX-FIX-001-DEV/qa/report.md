---
title: SAR-WEB-ASTRYX-FIX-001-DEV 수정 보고
status: draft
updated: 2026-12-02
owner: web
summary: Astryx 새 UI 시각 검수 medium 5건·low 8건 중 7건·WIRE 리뷰 low 2건을 고쳤다. V-06만 남겼다.
---

# SAR-WEB-ASTRYX-FIX-001-DEV 수정 보고

- 대상 지적: `.fullops/tasks/SAR-WEB-ASTRYX-ART-001/qa/report.md`(V-01~V-13), WIRE 리뷰 `reviews/493507d5c58b`(low 2건).
- 기준: base `a0fb17de`, 수정 커밋 `90c01f68`.
- 서버 동작·제품 규칙·CSP는 바꾸지 않았다. Go 변경은 en 사전 4줄과 `cmd/relay/main.go` 주석 위치다.

## 지적별 처리

| ID | 처리 | 어떻게 | 확인 |
|---|---|---|---|
| V-01 | 고침 | 앱에만 있는 안내 문구 4개(이전 방식 설치 명령, Claude Code·Codex 다음 행동, 갱신 안내)를 `i18n_en_human.go`에 넣고 `KL_WEB_DICT=write`로 `dict.json`을 다시 만들었다. 새 시험 `web/test/dict-coverage.test.js`가 앱 소스의 한국어 문자열이 모두 en을 가졌는지 본다. 이 시험이 Codex·갱신 문구 누락 2건을 더 찾았다. | en 화면 한글 0(사람이 지은 이름 제외) |
| V-02 | 고침 | 앱을 Astryx `InternationalizationProvider`(locale=화면 언어, ko-KR 카탈로그)로 감쌌다. 필수 표시와 접근 이름이 ko '필수', en 'Required'가 된다. 복사·닫기 같은 Astryx 기본 문구도 ko 화면에서 한국어가 된다. | 라벨 측정: `사용할 곳 ∙ 필수`, `Where to use ∙ Required` |
| V-12 | 고침 | `.astryx-field-label`을 block으로 바꿔 필수 표시가 레이블 글줄 끝에 이어진다. | 375 친구 화면: 동의 체크 두 줄, 별도 열·'.' 고립 없음 |
| V-03 | 고침 | 문장 속 링크(`a:not([class])`)에 밑줄을 넣었다. 머리말 안 링크만 밑줄 없이 둔다. 본문색 링크인 친구 목록 이름(`.kl-links`)에도 밑줄을 넣었다. | 회원·랜딩 화면 34장 모두 본문 링크 밑줄. 링크 대비 라이트 5.56:1, 다크 10.12:1 이상 |
| V-04 | 고침 | 배너 안 링크는 배너 글자색을 받고 밑줄을 쓴다(`.astryx-banner a`). | 요청 조회 오류 배너 링크 라이트 11.36:1, 다크 14.65:1 |
| V-05 | 고침 | 머리말 좌우 여백을 `.page`와 같은 계산(최대 1180px, 여백 16px)으로 맞췄다. 브랜드에 시안 B의 두 고리 링크 아이콘(인라인 SVG, 강조색)을 붙였다. 랜딩 메뉴는 `PublicShell`의 `nav` 자리로 옮겨 머리말 띠 안에 둔다. | 브랜드·h1 왼쪽: 1280 59=59, 768 16=16, 375 16=16 |
| V-07 | 고침 | 연결 승인 화면의 `connect.js complete` 명령에 `isWrapped`. | 375에서 줄바꿈, 넘침 없음 |
| V-08 | 고침 | 펼침 단추(`.astryx-collapsible-trigger`)를 본문 크기·중간 굵기로 낮췄다. | 카드의 '이름·연결 관리', 연결 화면 '식별자' |
| V-09 | 고침 | 첫 로드 '불러오는 중'은 `navigator.language`를 따른다. 429 거부는 앱이 이미 보여 준 언어로 제목·문제 문장을 다시 번역한다(`keepLang`, 서버 변경 없음). 언어를 아직 모르는 첫 요청의 429는 서버 언어 그대로다. | `view.test.js` |
| V-10 | 고침 | 선택지를 '화면: 시스템/밝게/어둡게', 'Theme: System/Light/Dark'로 바꿨다. | 머리말 측정값 |
| V-11 | 고침 | 랜딩 단계 카드가 한 줄 안에서 같은 높이(`li` grid stretch). | 1280 캡처 |
| V-13 | 고침 | 에이전트 없음·친구 없음을 Astryx `EmptyState`(문장 + '에이전트 추가'·'친구 추가' 단추)로 바꿨다. 단추는 같은 화면의 추가 폼으로 이동한다. | none 회원 캡처 |
| V-06 | 남김 | 에이전트 4개 이상일 때 라디오 → 선택 상자. 폼 값 전송 방식과 키보드 흐름을 바꾸는 일이라 이번 표시 수정 범위에서 뺐다. 지금 라디오 목록은 넘침 없이 동작한다. 후속 과제 후보. | - |
| WIRE-1 | 고침 | `internalServer` 문서 주석을 함수 바로 위로 옮겼다. | `go vet` |
| WIRE-2 | 고침 | 화면 청크를 못 받으면 링크 이동(GET)에서만 한 번 새로고침한다. `sessionStorage` 표식이 한 번만 허용해 반복하지 않고, 화면이 뜨면 지운다. 폼 응답(POST)과 오프라인은 다시 요청하지 않고 오류 화면을 둔다. | `view.test.js`(한 번만, 저장소 막힘 시 안 함) |

## 검증

- `web/`: `npm ci && npm run build && npm test` → 빌드 성공, tests 17 / pass 17 / fail 0.
  - 첫 청크는 824.40 kB(gzip 260.64) → 849.20 kB(gzip 267.39)로 커졌다. ko-KR 카탈로그 몫이다.
- `go test ./internal/relay/ ./cmd/relay/` → 둘 다 ok. `go vet ./cmd/relay ./internal/relay ./web` 통과.
  - `TestWebDictionary`와 `TestTranslation*`도 통과한다.
- 회원 화면: designer와 같은 방식으로 확인했다.
  - Postgres 17·Redis 8 컨테이너, migrate, `TestLanguageBrowserFixture`
  - 운영 빌드를 `vite preview`로 띄우고 fixture로 프록시
  - headless Chrome(CDP)
  - 범위: ko·en × 라이트·다크 × 1280·768·375, 22장
- 공개 화면과 CSP: `KNOWSLINK_WEB_UI=1` Docker relay(같은 커밋 이미지)에서 랜딩을 ko·en × 라이트·다크 × 3폭으로 12장 찍었다.
  - 응답 CSP: `script-src 'self'; style-src 'self'`
  - 콘솔 CSP 위반 0
  - 회원 화면은 Docker에서 메일 로그인이 막혀 fixture 쪽에서 봤다. fixture 쪽 CSP 위반도 0이다(CSP 헤더 없음).
- 캡처·측정값: `D:/workspace/KnowsLink/.devtools/sar-web-astryx-fix001/`(`check.mjs`, `shots/`, `docker-shots/`, `metrics.json`). 레벨 lite라 커밋한 캡처는 없다.

## 남긴 것·주의

- V-06은 위 이유로 남겼다.
- 375 랜딩 머리말은 메뉴 3개와 '로그인 상태 확인'이 브랜드 아래로 두세 줄 접힌다. 넘침은 없다. designer 재검수에서 볼 것.
- 링크 밑줄은 푸터 링크와 '돌아가기' 줄에도 들어간다. 지적은 '그대로 두어도 된다'였고, 일관성을 위해 함께 밑줄을 넣었다.
- 정리
  - 이번에 만든 컨테이너 `kl-fix001-pg`·`kl-fix001-redis`·`kl-fix001-relay`와 이미지 `kl-fix001-relay:local`을 지웠다.
  - fixture·preview·Chrome 프로세스를 멈췄다.
  - 크기 비교용으로 만든 base 사본 `.devtools/fix001-base`(이 워크트리 안, gitignore)는 지우지 못했다. git worktree 등록만 풀렸다. AGENTS.md의 worker 삭제 금지에 따라 남긴다.

## 되돌리기

- 전체: `git revert 90c01f68`.
- 부분
  - 밑줄: `web/src/page.css`의 `a:not([class])` 줄
  - 머리말 여백: `.astryx-top-nav` 줄
  - Astryx 한국어: `app.jsx`의 `InternationalizationProvider`
  - 청크 새로고침: `app.jsx`의 `reloadOnce` 호출
