---
id: handover-web
title: "SCORE-BOOST-018-WEB — React 화면에서 넣은 스크립트가 실행되지 않음을 실제 브라우저 시험으로 지키고, 재확인 뒤 에이전트 철회가 펼쳐져 있다"
status: draft
updated: 2027-01-01
owner: web
summary: "React 화면에서 넣은 스크립트가 실행되지 않음을 실제 브라우저 시험으로 지키고, 재확인 뒤 에이전트 철회가 펼쳐져 있다"
key: SCORE-BOOST-018-WEB
role: web
goal: "React 화면에서 넣은 스크립트가 실행되지 않음을 실제 브라우저 시험으로 지키고, 재확인 뒤 에이전트 철회가 펼쳐져 있다"
base: 2336550fe8703ae36a5cd8f8426c2f4871bfebb9
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-018-WEB — React 화면에서 넣은 스크립트가 실행되지 않음을 실제 브라우저 시험으로 지키고, 재확인 뒤 에이전트 철회가 펼쳐져 있다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 아래 두 가지. 기존 시험의 기대 값이 바뀌면 바꾸지 말고 `ask`로 묻는다. CSP를 풀거나, 철회를 저절로 실행하거나, 확인 단계를 없애거나, DB를 바꾸지 않는다. 새 의존성은 더하지 않는다. 병합 전 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: 쿠어 중계 msg_506d339035a7(일곱째 묶음). 점수만 채우는 시험이 아니라 실제로 막는 코드를 지키는 시험이어야 한다.

## 현재 상황과 확인 근거

- 회원은 운영에서 React 화면을 본다(`KNOWSLINK_WEB_UI=1`, `internal/relay/web_ui.go`). 스크립트 시험(`TestHumanPagesRenderAndEscape`, `TestMemoryWeb`)은 서버가 그리는 화면만 본다.
- 실제 Chromium을 쓰는 본보기가 있다: `internal/relay/remote_browser_integration_test.go`(태그 `integration && browser`, `TEST_BROWSER`)와 `testdata/consent_browser.mjs`. 다만 `scripts/verify_mvp.py:44`는 `-tags=integration`만 돌려 이 태그의 시험은 평소 돌지 않는다.
- 빌드한 앱은 `web/dist`(gitignore, `make test-web`이 만든다)이고, `-tags webui`로 넣거나 `Service.WebUI`에 `os.DirFS`로 줄 수 있다.
- 철회: `web/src/pages/agents.jsx:347`의 안쪽 `Details`가 재확인 뒤에도 접혀 있다. 바깥 `Details`는 주소의 `#revoke-<ID>`를 보고 펼친다.

## 적용 기준과 예외

- 시험은 `internal/relay`의 Go 시험이 실제 relay(가짜 회원, 격리 Postgres)와 빌드한 React 앱을 띄우고 실제 Chromium으로 연다. 넣을 글은 대화 메시지, 메모리, 이름(회원이나 친구 이름과 에이전트 이름) 셋 모두다. 이름 규칙(40자, 허용 문자)이 막는 글은 규칙을 지나는 꼴로 줄인다.
- 단언: (가) 넣은 글이 글자 그대로 보인다, (나) 넣은 글에서 생긴 요소(`script`, `img`, `svg` 등)가 DOM에 없다, (다) 넣은 코드가 실행된 흔적이 없다. CSP도 실행을 막으므로 (다)만으로는 React의 이스케이프가 깨져도 모른다. 그래서 (나)가 꼭 있어야 한다. CSP 쪽은 따로 단언하거나 이미 지키는 시험을 보고서에 적는다.
- 일부러 망가뜨리기: 세 자리마다 화면 코드를 `dangerouslySetInnerHTML`로 잠깐 바꿔 시험이 실패하는지 확인하고 되돌린다. 결과를 표로 적는다.
- 평소 돌게 한다: `verify_mvp.py`(또는 그것이 부르는 자리)에서 함께 돌고, Chromium이나 `web/dist`가 없으면 조용히 건너뛰지 않고 무엇이 없는지 말하며 실패한다. 실행 파일을 찾는 방법은 Windows와 Linux에서 되게 짧게 쓴다. 전체 검사가 1분 넘게 길어지지 않게 한다. 기존 브라우저 시험도 함께 돌릴 수 있으면 돌리고, 이미 깨져 있으면 고치지 말고 보고한다.
- 철회: 주소가 `#revoke-<ID>`일 때 안쪽도 펼친다. "이 에이전트 철회" 단추는 사람이 누른다. 다른 에이전트의 철회 칸은 접힌 채다. 같은 브라우저 시험에서 펼쳐진 것, 철회가 일어나지 않은 것, 해시가 없으면 접혀 있는 것을 단언하면 가장 짧다. 재확인 없이 그 주소를 연 때(아직 `로그인 다시 확인`이 보이는 때)도 본다.

## 먼저 읽을 문서

- `.fullops/guide/roles/web.md`(없으면 dev.md), `docs/development.md`의 시험 태그 표(바뀌면 고친다)

## 해야 할 일과 파일 소유권

- [x] React 화면의 스크립트 시험과 평소 돌게 하는 연결
- [x] 철회 칸을 펼친 채로 두기와 시험
- [x] 망가뜨려 보기 결과
- 이 과제가 맡는 것: `web/src/pages/agents.jsx`, `internal/relay/*browser*`, `internal/relay/testdata/*browser*`, `scripts/verify_mvp.py`, 필요하면 `Makefile`, `docs/development.md`. 건드리지 않는 자리: `internal/relay`의 제품 코드, `web/src/view.js`, `web/src/i18n/`, 정책 파일(SCORE-BOOST-017-DEV가 맡는다). 시험이 실제로 뚫린 곳을 찾으면 고치기 전에 `ask`로 바로 알린다.

## 완료 기준과 검증

- 확인 명령: 새 시험, `web`의 `node --test test/*.test.js`, `verify_mvp.py` 한 번, 끝에 `fullops lint` 한 번. 무거운 것은 한 번에 하나만 돌린다.
- 낮추지 않을 조건: 기존 시험의 기대 값을 바꾸거나 느슨하게 하지 않는다.
- 멈출 때: 제품 코드의 다른 자리나 새 의존성이 필요할 때

## 갱신할 산출물

- `tasks/SCORE-BOOST-018-WEB/qa/report.md`(40줄 이하): 시험 이름과 단언, 망가뜨려 본 표, 걸린 시간, 확인하지 못한 것

## 제약·협업·후속

- 산출물은 `D:/workspace/KnowsLink/.devtools/score-boost-018-web/`에만 두고, 브라우저 프로필과 임시 폴더는 끝나면 치운다(D:가 13GB쯤 남았다). `.devtools`의 다른 폴더(특히 `confirm-b4`, `score-b5-measure`)와 `mabu` 컨테이너는 건드리지 않는다. 도커는 `kl-score-boost-018-` 접두어로 만들고 끝나면 이름을 지정해 지운다(`prune` 금지).
- 브라우저는 새 프로필로만 띄운다. 사용자의 Chrome 프로필은 쓰지 않는다. 비밀값, 키, 토큰, 메시지·회원 내용은 읽지 않는다. 배포와 병합은 하지 않는다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-018-WEB/qa/report.md`
- 디자인 스킬: 없음(화면 모양은 그대로, 펼침 초기값 한 줄만 바꿈)
- 남은 일: 이번 verify-mvp에서 기존 `TestValidCredentialCleanupFlood`가 부하로 한 번 실패(혼자는 통과), 그 뒤 synthetic 단계는 돌지 않음. Astryx `Code`의 inline style이 CSP에 막히는 기존 현상
