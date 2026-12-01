---
title: SAR-WEB-ASTRYX-LOW-001-DEV 구현 보고
status: draft
updated: 2026-12-02
owner: web
summary: "Astryx 재검수 남은 low 3건(N-01, V-06, V-09)을 고쳤다. 빌드·시험 통과, 375px 랜딩 en·ko 측정으로 확인했다."
---

# SAR-WEB-ASTRYX-LOW-001-DEV 구현 보고

## 변경

| ID | 변경 | 파일 |
|---|---|---|
| N-01 | 600px 미만에서 머리말의 로그인 링크(`landing-start-link`)를 숨긴다(첫 화면 단추 `#start`가 같은 동작). 메뉴 글자 13px·간격 8px로 한 줄에 맞추고, 언어·화면 선택을 왼쪽 정렬한다(`shell-end`). | `web/src/pages/start.css`, `start.jsx`, `ui.jsx` |
| V-06 | 보내는·받는 에이전트가 4개 이상이면 Astryx `Selector`, 3개 이하는 라디오. `htmlName`이 `from`·`to`로 같아 서버로 가는 폼 값·이름은 그대로다. 빈 선택 문구 '선택하세요'/'Select'를 `app-text.js`에 추가. | `web/src/pages/agents.jsx`, `ui.jsx`(`agentLabelText`), `view.js`(`asSelector`) |
| V-09 | `firstLang`의 제어문자 0x08(`\b` 오타)을 없애고 `browserLang`으로 바꿨다. ko로 시작하면 ko, 아니면 en. | `web/src/app.jsx`, `view.js` |

시험 추가(`web/test/view.test.js`): `browserLang`(ko-KR·KO→ko, en-US·ja·없음→en), `asSelector`(0·3→false, 4·9→true).

## 검증

- `npm ci && npm run build && npm test`: 빌드 통과, 시험 19건 통과(실패 0).
- 375px 랜딩(모의 /web/api, headless Chrome, 캡처는 커밋하지 않음):
  - en: 브랜드 줄 아래 메뉴 한 줄(How to start · MCP connection · Conversation examples), 그 아래 언어·화면 선택 한 줄(왼쪽 16px부터). 로그인 링크 없음.
  - ko: 브랜드와 메뉴가 한 줄, 언어·화면 선택이 아래 한 줄. 모두 왼쪽 정렬.
  - 이전 en은 머리말이 네 줄·168px였다.
- 에이전트 4개: `from`·`to`가 Selector(숨은 입력 이름 `from`·`to`), 3개: 라디오 3+3. 모의 응답으로 확인했다.
- 못 한 것: 실제 relay·Docker로 폼 전송을 해 보지 않았다(모의 서버). V-09 첫 로드 문구는 느린 망으로 띄워 보지 않고 `browserLang` 시험과 `app.jsx` 연결만 봤다.

## 선택과 되돌리는 방법

- "두 줄 이하"는 브랜드 줄을 뺀 메뉴·선택 줄로 읽었다. en 메뉴가 한 줄에 들어가도록 600px 미만에서 메뉴 글자를 13px·간격 8px로 줄였다. 되돌리려면 `start.css`의 `.landing-nav` 두 규칙을 지운다.
- 한 줄에 안 들어가는 글꼴이면 메뉴는 두 줄로 접힐 뿐 넘치지 않는다.

## 정리

- AGENTS.md가 삭제·이동 정리를 막고 있어 `web/.devtools/fix001-base`(gitignored)는 지우지 않았다. 지울 사람이 정한다.
- 이번 임시 도구·로그·Chrome 프로필: `D:/workspace/KnowsLink/.devtools/sar-web-astryx-low001/`. 서버·Chrome 프로세스는 종료했다.
