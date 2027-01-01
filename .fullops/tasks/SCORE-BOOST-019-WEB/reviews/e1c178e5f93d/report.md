# SCORE-BOOST-019-WEB 리뷰 보고

- base: 97c9146dad9ab5fd88c9dcabc93bf0c3b3a362e0
- head: e1c178e5f93dbd9d7dfd8602a421e93f40d61881
- snapshot: D:/workspace/.fullops-review-23490ca4
- 검토자: 구현자 세션 df346f26…와 다른 Orca worker 세션

## 요약

에이전트 카드의 철회 칸을 "이름·연결 관리" 밖으로 꺼내 언제나 닫힌 채로 두고, `#revoke-<ID>`를 카드를 감싼 `tabIndex=-1` div로 옮겨 재확인 뒤 돌아오면 그 카드로 스크롤·초점을 옮기며(`app.jsx`에서 해시가 있으면 첫 화면에도 초점), 재확인한 채 돌아왔을 때 한 문장 안내(`app-text.js`)를 더한 변경이다. 시험은 허락된 두 단언을 "닫혀 있다"로 뒤집고 초점·보임·한 번 펼치기 단언을 더했다. 적용 규칙: 지시서 `web.r0.md`의 적용 기준과 완료 기준, `targets.json`.

직접 확인: diff와 연결 코드(`Details`/Collapsible, `ReauthForm`, `Advanced`, `Grants`, 계정 `#security`, `human_http.go` `reauthScreens`, `member_agents.go` `memberScreen`, `member.go` 로그인 뒤 리디렉트)를 읽었다. 검토 사본은 건드리지 않고 `D:/workspace/KnowsLink/.devtools/review-score-boost-019-web/src`(e1c178e5의 git archive)에서 `web`을 새로 빌드해 격리 Postgres 17·Redis 컨테이너(`kl-review-score-boost-019-*`, 끝나고 지움)와 Chrome으로 돌렸다. 로그: 같은 폴더의 `run-*.log`.

- 원본 `TestWebUIBrowserKeepsTextAsText`: PASS(6.7초).
- 변형 M1(철회 칸 `open={returned}`): FAIL "re-checked return must keep every revoke section closed".
- 변형 M2(`app.jsx`의 `|| location.hash` 제거): FAIL page 4·5 "return must focus and show agent A's card, focus \"\"".
- 검토용 시험 두 개(작업 사본에만 둔 `zz_review_*_integration_test.go`): 해시 20개 첫 화면 초점·스크롤, 돌아온 화면에서 Enter·Space·카드 가운데 클릭.

## 발견 사항

- low [버그] `web/src/app.jsx:155` 첫 화면 해시 초점이 입력 칸 해시에도 걸린다: 새로 연 `/home/friends#friend-code`, `/home/receipts#receipt-id`는 입력 칸에 초점. 서버 리디렉트로는 이 해시에 오지 않고 앱 안 이동은 전부터 같았다.
- low [시험] `webui_browser_integration_test.go:111` 글자 검사(injected·ran·csp)가 철회 칸을 펼친 뒤 상태에는 다시 걸리지 않는다(018 판은 펼친 채로 봤다). 펼친 칸의 새 이름은 aria 속성뿐이라 위험은 작다.
- low [nit] `qa/report.md:13` 누름 셈에 자동 리디렉트 "돌아옴"을 넣어 6→6으로 적었다. 사람의 누름은 5→5다.
- 기존 경고 SIZE-001(`agents.jsx` 814줄, 전 813)은 이 변경의 책임이 아니다. critical·high·medium 없음.

## 결론

accept. 미해결은 low 3건(nit 1 포함)이고 병합을 막지 않는다. 처분: 앞의 둘은 PLANS.md 후속 후보(입력 해시의 첫 화면 초점 건너뛰기, 드라이버가 open 뒤에도 injected·ran 모으기), 셋째는 기록 정정만.

## lead가 꼭 보라고 한 것

이 절은 지우지 말고 번호마다 답을 적는다.

1. 철회: 실제 Chromium에서 `#revoke-<ID>`로 새로 열면(재확인 뒤 세션, 재확인 전 세션 모두) 어느 카드에도 철회 단추가 없다. 닫힌 Collapsible은 내용을 그리지 않아 `form[action="/home/agent-revoke"]`가 DOM에 아예 없다(잼). 초점은 role 없는 div라 Enter·Space는 아무 일도 하지 않고(Space는 스크롤만), 카드 가운데 한 번 클릭 뒤에도 주소·화면이 그대로이고 A·B 모두 `Revoked=false`였다. 철회까지는 칸을 여는 누름과 단추 누름 둘이 꼭 필요하다.
2. 누름(사람의 누름, 자동 리디렉트 제외): 195b9583은 이름·연결 관리, 에이전트 철회, 로그인 다시 확인, Google에서 고르기, (돌아오면 두 칸 모두 펼쳐짐) 이 에이전트 철회 = 5번. 이 판은 에이전트 철회, 로그인 다시 확인, Google, (돌아옴, 닫힘) 에이전트 철회, 이 에이전트 철회 = 5번. 늘지 않았고 6번 이하다. 이미 재확인한 세션은 3번→2번으로 준다. 구현자 보고의 6→6은 "돌아옴"을 센 것이다(low nit).
3. 돌아온 자리: 구현자의 390px 사진(한국어 `ko-390-1-return.png`, 영어 긴 이름 `en-390-1-return.png`, `D:/workspace/KnowsLink/.devtools/score-boost-019-web/`)을 직접 보았다. 카드가 창 맨 위에 오고 이름·"이름·연결 관리"·안내 한 문장·"에이전트 철회"가 한 화면에 함께 보인다. 시험에서도 초점 `revoke-A`, A 카드 위끝이 창 안이었다. 키보드: 초점 div → Tab 두 번에 "에이전트 철회: <이름> / <짧은 ID>"(sr-only label로 어느 에이전트인지 말함) → Enter 펼침 → Tab 단추(구현자 기록 `log.txt`, 내 시험의 초점 값과 맞음). 초점 div에 보이는 표시가 없는 것은 문제로 보지 않는다. 조작 요소가 아니라 읽기 시작점이고(`main`·`.landing-section`도 같은 방식으로 outline을 끔), 다음 Tab이 닿는 단추들은 보이는 초점 표시를 가진다. 화면 읽기 프로그램에서 div 전체 글이 읽히는지는 보지 않았다.
4. 해시 초점: 새 첫 화면 20개를 Chromium으로 열어 잼(`run-hash-probe.log`). `#grants`·`#routines`·`#claude-routines`·`#add-agent`·`#resume`(Section), `/home/account#security`·`#language`, `/home/receipts#receipt-form`(폼)은 초점을 받지 못해 BODY에 머물고 스크롤은 해시 자리 그대로다. `#use-guide`(use= 없이는 없음), `#nope`, `#%E0`, `#revoke-nope`, `/home/friends#requests-h`(그려지지 않음)는 `main`으로 가고 깨지지 않는다. 랜딩 `/#how`·`/#install`·`/#start`는 section에 초점이 가고 outline이 꺼져 있으며 스크롤은 preventScroll로 그대로다. `/home/friends#my-code`는 의도된 div. 입력 칸에 초점이 가는 것은 `/home/friends#friend-code`와 `/home/receipts#receipt-id` 둘이다(low finding). 정책 화면(`/privacy`, `/terms`)은 앱 밖(브라우저 이동)이라 영향이 없다.
5. 시험: 뒤집은 두 단언 말고 느슨해진 기대 값은 없다. 기다림 글이 `nameB`(`<script data-xss>…`)로 바뀐 뒤에도 같은 반복문이 `p.Text`에 그 글이 글자로 들어 있는지와 injected 0·ran false·csp 비어 있음을 본다. 오히려 돌아온 두 화면에서도 스크립트 이름이 글자로 보이는지를 보게 되었다. 다만 펼친 뒤 상태에는 injected·ran을 다시 보지 않는다(low finding). 망가뜨리기: 새로 빌드한 dist로 M1(돌아오면 철회 칸 펼침)과 M2(첫 화면 초점 제거) 모두 실패했다. 끝의 "A·B 철회되지 않음" 단언도 그대로다.
6. 조사 표: 코드를 다시 보았다. 돌아올 수 있는 해시는 `reauthScreens`의 `#add-agent|#grants|#routines|#claude-routines|#revoke-*`, `memory?agent=`, `account#security`다. 돌아온 화면에서 저절로 펼쳐지는 것은 고급 설정뿐이고, 그 안에서 한 번에 눌리는 것은 "사전 승인 끄기"(다시 만들 수 있음), 예약 작업 "끄기"(다시 켜기)다. "도착 알림 해제"·"예약 작업 부르기 지우기"는 닫힌 칸 안이다. 표에 없는 "이 시도 정리"(`/home/attempt-remove`)는 잃는 것이 없다고 화면이 말하는 것이라 빠져도 된다. "모든 브라우저에서 로그아웃"은 `data.Recent`면 해시와 무관하게 늘 보이는 단추이고 다시 로그인으로 되돌릴 수 있다. 두 가지를 그대로 둔 판단이 맞다.
7. 안내 문장: "로그인을 다시 확인했습니다. 철회하려면 에이전트 철회를 펼치세요." / "Sign-in re-checked. To revoke, open Revoke agent." 는 `#revoke-<ID>` + `data.Recent`일 때만 나온다. 이 해시로 오는 길은 재확인 돌아옴(`ReauthForm next`, `memberScreen`)뿐이고, 5분 안 로그인도 재확인으로 치므로 사실이다. 두 언어 모두 자연스럽다(영어는 칸 이름을 따옴표로 묶으면 더 읽기 쉽겠지만 nit도 아니다). `app-text.js` 머리말이 "서버 화면이 한 번도 말하지 않은 글만 여기 둔다"이고 이 문장은 React 화면에만 있으니 레포 방식에 맞다.
