---
id: handover-web
title: "SCORE-BOOST-019-WEB — 로그인을 다시 확인하고 돌아온 화면에서 철회 칸을 닫아 두고, 누름은 늘리지 않는다"
status: draft
updated: 2027-01-01
owner: web
summary: "로그인을 다시 확인하고 돌아온 화면에서 철회 칸을 닫아 두고, 누름은 늘리지 않는다"
key: SCORE-BOOST-019-WEB
role: web
goal: "로그인을 다시 확인하고 돌아온 화면에서 철회 칸을 닫아 두고, 누름은 늘리지 않는다"
base: bfe673d03ca38b9848f1a13f68191f2efe563d26
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-019-WEB — 로그인을 다시 확인하고 돌아온 화면에서 철회 칸을 닫아 두고, 누름은 늘리지 않는다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 아래 한 가지. 돌아온 화면에서 철회 칸이 펼쳐져 있다고 단언하는 `TestWebUIBrowserKeepsTextAsText`의 두 자리(`webui_browser_integration_test.go:129`, `:132`)는 쿠어의 지시로 "닫혀 있다"로 바꾼다. 그 밖의 기존 기대 값이 바뀌면 바꾸지 말고 `ask`로 묻는다(거절·안내 문구만 바뀌는 것은 묻지 않고 맞춘다). 확인 단계를 없애거나 철회를 저절로 실행하지 않는다. 새 의존성과 DB 변경은 없다. 병합 전 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: 쿠어 중계 msg_550052e93cf0(여덟째 묶음). 잘못 누른 한 번으로 에이전트가 철회되지 않으면서, 철회하려는 사람의 누름은 늘지 않는다.

## 현재 상황과 확인 근거

- `web/src/pages/agents.jsx:288-361`: 철회 칸이 "이름·연결 관리" `Details` 안의 `Details`다. 주소가 `#revoke-<ID>`면 둘 다 펼쳐진다(SCORE-BOOST-018-WEB이 만든 부작용, 커밋 f72c0e49). 재확인 뒤 `data.Recent`가 참이라 철회 단추가 바로 보인다.
- 서버는 `#revoke-<ID>`로 돌아오는 것을 이미 허락한다(`human_http.go:438` `reauthScreens`). 이 규칙은 바꿀 일이 없어 보인다.
- 화면이 뜨면 `web/src/app.jsx:152`가 해시의 자리로 스크롤하고 초점을 옮긴다. 초점을 받을 수 없는 요소면 초점은 옮겨지지 않는다.
- 누름의 셈: 철회 칸 펼치기, 로그인 다시 확인, Google에서 고르기, 철회 칸 다시 펼치기, 철회. 바깥 칸을 여는 누름이 없어져 닫아 두어도 늘지 않아야 한다.

## 적용 기준과 예외

- 철회 칸을 "이름·연결 관리"와 나란히 카드 안에 두고 언제나 닫힌 채로 시작한다. 돌아왔을 때 "이름·연결 관리"도 저절로 펼치지 않는다(이름 오류로 다시 여는 `editing`은 그대로). 철회 칸의 이름에 어느 에이전트인지가 들어 있어야 한다(같은 이름의 단추가 카드마다 생긴다). 지금 있는 `label` 꼴을 쓴다.
- 돌아왔을 때 그 에이전트의 이름과 철회 칸이 함께 화면에 보이고, 키보드 초점이 그 카드나 철회 칸에 놓인다. 어느 에이전트인지 모르는 채 철회 단추만 보이면 안 된다.
- 재확인하고 돌아온 사람이 다음에 무엇을 할지 모르게 되면 안 된다. 닫힌 칸의 이름만으로 충분한지 실제 화면을 보고 정하고, 글을 더하면 한 문장만, 한국어와 영어로 쓴다.
- 나머지 저절로 펼쳐지는 자리를 모두 본다: `agents.jsx:716`의 고급 설정(`#grants`, `#routines`, `#claude-routines`)과 그 안의 "사전 승인 끄기"(`:393`, 누르면 바로 꺼진다)·"도착 알림 해제"·"예약 작업 부르기 지우기", `memory.jsx`의 지우기, `talk.jsx`의 키 철회와 코드 교체, `connect.jsx`. 돌아온 화면에서 되돌리기 어려운 일이 한 번의 누름으로 되면 같은 방법으로 고친다. 다시 만들 수 있는 것(사전 승인 끄기)은 고치지 말고 사실만 적는다. 표로 보고한다.
- 서버가 그리는 옛 화면(`internal/relay/human_pages.go:35`)에도 같은 일이 생기는지 본다. 지금 닫혀 있으면 그대로 둔다.

## 먼저 읽을 문서

- `.fullops/guide/roles/web.md`(없으면 dev.md), `.fullops/docs/evaluations/RSI-SCORE-2027-01-01-B7/confirm.md`의 8a와 8e

## 해야 할 일과 파일 소유권

- [x] 철회 칸을 밖으로 꺼내고 닫아 두기, 돌아온 자리와 초점
- [x] 다른 저절로 펼쳐지는 칸 조사
- [x] 시험: 돌아온 화면에서 어느 에이전트의 철회 단추도 보이지 않는다, 그 에이전트 자리로 간다(초점이나 스크롤), 그 칸을 한 번 펼치면 단추가 나온다, 여는 것만으로 철회되지 않는다. 고치기 전 코드에서 실패하는지 확인한다.
- [x] 실제 브라우저로 보기: 390px과 넓은 화면, 키보드만으로 끝까지, 한국어와 영어, 긴 이름. 화면 사진을 남긴다.
- 이 과제가 맡는 것: `web/src/pages/agents.jsx`(조사에서 나오면 다른 `web/src/pages/`), `web/src/app.jsx`(꼭 필요할 때만), `web/src/i18n/`, `web/test/`, `internal/relay/*browser*`, `internal/relay/testdata/*browser*`, 화면을 설명하는 문서. 건드리지 않는 자리: `internal/relay`의 그 밖의 코드와 시험, `adapters/`(SCORE-BOOST-020-DEV가 맡는다)

## 완료 기준과 검증

- 확인 명령: `web`의 `node --test test/*.test.js`, `TestWebUIBrowserKeepsTextAsText`(먼저 `web`을 새로 빌드한다. 낡은 `web/dist`로는 통과할 수 있다), 끝에 `fullops lint` 한 번. 서로 기대지 않는 검사는 나란히 돌린다.
- 에이전트 철회의 누름을 재확인과 돌아오는 것까지 세어 앞뒤를 보고서에 적는다. 6번 이하이고 앞보다 늘지 않아야 한다.
- 멈출 때: 누름이 늘지 않고는 못 고칠 때, 서버 코드를 바꿔야 할 때

## 갱신할 산출물

- `tasks/SCORE-BOOST-019-WEB/qa/report.md`(40줄 이하): 앞뒤의 누름, 조사 표, 시험과 고치기 전의 실패, 브라우저에서 본 것, 확인하지 못한 것

## 제약·협업·후속

- 산출물은 `D:/workspace/KnowsLink/.devtools/score-boost-019-web/`에만 두고, 브라우저 프로필과 임시 폴더는 끝나면 치운다(D:가 14GB쯤 남았다). `.devtools`의 다른 폴더와 `mabu` 컨테이너는 건드리지 않는다. 도커는 `kl-score-boost-019-` 접두어로 만들고 끝나면 이름을 지정해 지운다(`prune` 금지).
- 브라우저는 새 프로필과 가짜 회원으로만 띄운다. 비밀값, 키, 토큰, 메시지·회원 내용은 읽지 않는다. 배포와 병합은 하지 않는다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-019-WEB/qa/report.md`
- 화면 견주기: 못 잼(돌아온 화면의 전후 사진을 같은 조건으로 재지 않았다. 뒤 화면 사진만 `D:/workspace/KnowsLink/.devtools/score-boost-019-web/`에 있다)
- 디자인 스킬: 없음(기존 카드·`Details` 꼴을 그대로 옮긴 배치 변경이라 새 디자인 판단이 없다)
- 남은 일: 실제 Google 재확인 왕복과 화면 읽기 프로그램은 보지 않았다. 브라우저 프로필 `D:/workspace/KnowsLink/.devtools/score-boost-019-web/profile`(75MB)은 AGENTS.md에 따라 지우지 않았다
