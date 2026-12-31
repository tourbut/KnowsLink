---
title: SCORE-BOOST-005-WEB 검증 보고
status: draft
updated: 2026-12-31
owner: web
tasks: [SCORE-BOOST-005-WEB]
summary: "첫 메시지까지의 행동을 15개 이하로 줄이고, 첫 화면을 빠르게 하는 실험을 하고, README를 지금 화면에 맞춘다"
---

# SCORE-BOOST-005-WEB 검증 보고

같은 PC(Windows 11, Chrome 헤드리스)에서 쟀다. 측정과 로그는 `D:/workspace/KnowsLink/.devtools/score-boost-005-web/`에 있다. 재는 동안 이 과제의 것은 하나만 돌렸고, 남의 컨테이너 `mabu-fresh-bench`가 떠 있었다(건드리지 않음, CPU는 8f 측정에서 늦추지 않으므로 영향이 작다).

## A. 8f 첫 화면 실험

| 빌드 | 8f p75 | 랜딩 LCP(10회) | 홈 LCP(10회) | 8b | 8c |
|---|---|---|---|---|---|
| 기준 1d6bf18e | 2300ms | 2204~2240 | 2284~2328 | 24/24, low44 0 | 24/24 |
| 홈 분리 + 랜딩 이메일 칸 늦게 받기(넣지 않음) | 2140ms | 2104~2204 | 1936~2032 | 24/24 | 24/24 |
| 홈 분리만(c7ec91b0) | 2180ms | 2164~2204 | 1916~1964 | 24/24 | 24/24 |
| 최종(A+B+C, 8a3c1331 뒤) | 2208ms | 2200~2244 | 1936~1972 | 24/24, low44 0 | 24/24 |

- 원인: 처음 받는 양. 홈은 talk 묶음에 들어 있어 쓰지 않는 TextInput·Selector·RadioList까지 받았다(gzip 370KB). 홈을 `pages/home.jsx`로 떼면 289KB다. 랜딩은 332KB로 거의 그대로다.
- 넣은 것: 홈 분리. 새 줄 약 20줄(home.jsx 머리, index.js 묶음 한 줄과 주소 한 줄), 나머지는 talk.jsx에서 옮긴 HumanHome과 CSS 6줄이다. 기존 시험의 기대 값 `'/home': 'talk'`를 `'home'`으로 바꿨다(D199로 주인 답 대기, 거절되면 c7ec91b0을 revert).
- 넣지 않은 것: 랜딩 이메일 칸 TextInput을 늦게 받기(-80ms 더). 이메일 로그인이 켜진 서버에서 칸이 늦게 나타난다(lead 답: 하지 않음).
- 더 줄일 자리: 공용 묶음 gzip 101KB 가운데 Layer·motion·keyboard·gestures·Tooltip·MobileNav(최소화 약 100KB, gzip 약 30KB)는 Astryx Button이 `useTooltip`을, TopNav가 MobileNav를 정적으로 불러 딸려 온다. 라이브러리를 바꾸지 않고는 뗄 수 없다(lead 답: 하지 않음). 랜딩은 다운로드가 약 1.9초에 끝나고 LCP는 2.1~2.2초다. 남은 0.2초는 JS 실행이다. CSS(gzip 38KB 가운데 Astryx 약 29KB)를 첫 화면 몫만 남기려면 CSS를 묶음마다 나누는 큰 변경이 든다.
- 결론: 1800ms에 못 미친다. p75는 -92~-120ms(측정마다), 홈은 약 -350ms다.
- 화면 이동: 느린 회선·빈 캐시로 홈→친구(링크)→홈(뒤로)→에이전트(링크)→홈(링크)을 하며 프레임마다 제목(main h1)을 찍었다. 제목이 없는 프레임 0, 제목 순서 홈·친구·홈·에이전트·홈. 앞 화면이 새 화면 묶음이 올 때까지 남아 빈 화면이나 깜박임이 없다(`nav-final/result.json`).

## B. 1b 첫 메시지까지의 행동

전(18): 1 복사 단추, 2 터미널로, 3 붙여넣기, 4 Enter, 5 Google 계정 확인, 6 계정 고르기, 7 Google 계속, 8 친구 코드가 있는 앱으로, 9 코드 복사, 10 동의 화면으로, 11 내 이름, 12 친구 코드, 13 동의란, 14 이 설치 연결 승인, 15 터미널로, 16 보낼 말 넣기, 17 Enter, 18 knowslink_send 허용.

후(16): 16, 17이 없어진다. 명령 끝이 `claude "KnowsLink 첫 인사: …"`라 로그인이 끝나면 부탁이 이미 들어간 채로 Claude Code가 열린다. 15(터미널로)와 18(허용)은 안내의 첫 메시지 단계에 그대로 적혀 있다.

- 부탁 글(한국어 화면): `KnowsLink 첫 인사: knowslink_status로 내 연결을 확인해. 수락된 친구가 정확히 한 명이고 그 친구에게 보낸 글이 보이지 않을 때만 '안녕하세요, KnowsLink로 연결했어요.' 한 통을 보내. 둘 이상이면 보내지 말고 누구에게 보낼지 물어보고, 없거나 아직 수락 전이거나 이미 보낸 글이 있으면 보내지 말고 상태만 알려 줘.` 영어 화면은 같은 뜻의 영어 부탁이 든 명령을 보인다(dict로 확인).
- 친구 이름을 넣지 않는다. 친구가 없거나, 수락 전이거나(수락 전 요청은 status의 contacts에 없다), 둘 이상이면 보내지 않고 알리거나 묻는다.
- 다시 붙여 넣을 때: status의 sent는 최근 1시간만 보여 준다. 1시간 안에 그 친구에게 보낸 글이 있으면 보내지 않는다. 1시간이 지났고 수락된 친구가 정확히 한 명이면 같은 인사가 한 통 더 갈 수 있다. 엉뚱한 사람에게는 가지 않는다. 안내와 README에 이 조건을 적었다.
- 도구 허용을 묻지 않게 둔 사람은 허용 창 없이 위 조건대로 한 통이 간다. 명령 앞 글이 "끝의 따옴표 안 부탁대로 첫 인사를 보내게 합니다. 연결만 하려면 끝의 `claude` 뒤 따옴표 부분을 빼세요"라고 알린다.
- 친구가 바로 수락하지 않으면 에이전트가 수락 전이라고 알리고, 사람이 수락 뒤 다시 부탁한다(지금과 같은 2개). 나빠지는 길은 없다.
- 셸: 인자를 파일에 적는 가짜 `claude`로 Orca 실제 터미널에 한 줄을 붙여 넣었다. PowerShell 5.1과 7에서 exe·npm식 claude.cmd·npm식 claude.ps1, Git Bash에서 sh 스크립트·exe, 한국어와 영어 명령, 16가지 모두 세 번의 호출(mcp add, mcp login, 부탁 하나)이 원문과 같았다. 부탁 글에는 `"`, `$`, `%`, `!`, 백틱이 없다.
- `claude "query"`가 첫 부탁을 넣어 대화형으로 여는 것은 Claude Code CLI 문서(cli-reference, quickstart)로 확인했다. 실제 Claude Code로 실제 계정 연결은 하지 않았다(과제 제약).

### 물은 것과 답

| 질문 | 답 |
|---|---|
| A 홈 분리를 넣을지 | lead: 넣는 쪽. 기대 값 변경은 주인에게 D199로 물음(대기) |
| (a) 5번 Google 계정 확인 단추 없이 바로 Google로 | 주인에게 D198로 물음(대기). 만들지 않음 |
| (b) 11번 내 이름을 Google 이름으로 채우기 | 하지 않음 |
| (c) 8~10번 친구 코드를 주소·앱이 채우기 | 하지 않음 |

안전한 것만으로 16개, (a)가 허락되면 15개다. 8~10은 주소나 앱이 코드를 채우지 않는 한 없앨 길이 없다(클립보드는 명령 복사와 겹친다).

### (a) 설계만(D198 대기)

- 대상: 로그인하지 않은 사람이 원격 동의 주소(`/remote/consent/...`)를 처음 열 때만. 동의 화면의 "Google 계정 확인" 폼이 보내는 것과 같은 요청(`/auth/google`, next는 이 동의 화면)을 서버가 302로 바로 보낸다.
- 되풀이 방지: 이 동의 요청에서 한 번만 자동으로 보낸다. Google에서 취소·실패하고 돌아오면(callback의 error, 또는 이미 한 번 보낸 표시) 지금처럼 단추와 까닭을 보인다.
- 이미 로그인한 사람과 이어 쓰기·친구 코드 칸·두 동의·승인 단추는 그대로다.
- 바꿀 곳: 동의 화면 처리기(remote_auth.go)와 connect.jsx의 Remote. Google 시작 처리기(google.go googleStart)를 고치지 않고 쓰는 길을 먼저 보고, 고쳐야 하면 dev 과제의 파일이니 먼저 묻는다.

## C. README

- README.en.md, README.md의 사전 승인과 Grok Bot 도착 알림 절을 지금 화면 이름으로: 에이전트(Agents) → 고급 설정 보기(Show advanced settings) → 자동 승인 (Orca)(Auto-approval (Orca)) / 도착 알림 (Grok)(Arrival alerts (Grok)). 자동 승인은 내 에이전트끼리 연결(내 에이전트 연결 방식 바꾸기)했을 때만 보인다는 조건, 동의란 문구, 도착 알림 등록·해제 단추 이름, 영어의 Expires soon·Sending agent·Receiving agent·Form을 맞췄다. 화면은 고치지 않았다.
- 같은 두 README의 Claude Code 한 줄 명령과 그 앞뒤 문장을 B에 맞췄다.

## 바뀐 글

- 한국어 키가 바뀐 화면 글(영어 함께): Claude Code 첫 단계 설명, already exists 문장(다시 붙여 넣을 때의 조건 추가), 로그인 실패 문장(로그인 뒤 첫 인사를 다시 부탁), Claude Code 첫 메시지 단계. 새 키: 부탁 글, 부탁이 든 명령.
- RemoteReturn의 held·held-service 글은 그대로이고, 고르는 판단만 `view.js`의 `heldReason`으로 옮겼다.

## 시험 결과

- `node --test web/test/*.test.js`: 27 통과(새 시험: held와 held-service가 저마다의 까닭을 주고 영어가 있으며, 그 밖의 값은 빈 값이라 앱으로 바로 넘어간다).
- `go test ./internal/relay/`: 통과. `KL_WEB_DICT=write`로 dict.json을 다시 만든 뒤 TestWebDictionary 통과.
- `python3 scripts/make.py lint`: 통과. gofmt는 레포 툴체인(`go env GOROOT`)의 것을 써야 한다. PATH의 Go 1.27.5 gofmt는 정렬이 달라 lint와 어긋난다.
- 8b·8c: 24/24, low44 0(최종 빌드).
- `python3 scripts/make.py test`(전체, 한 번): 통과(go test -race, adapters 30파일, web, shell guard, autosetup, plugin puller 등). 바꾼 통합 시험은 없다.

## 명령과 결과

- `node --test web/test/*.test.js` → 27 통과, 0 실패(main 병합 뒤 다시 돌림)
- `go test ./internal/relay/` → ok(main 병합 뒤 다시 돌림)
- `KL_WEB_DICT=write go test ./internal/relay -run TestWebDictionary` → ok(main 병합의 dict.json 충돌을 Go 표에서 다시 만듦)
- `python3 scripts/make.py lint` → 통과
- `python3 scripts/make.py test` → 통과(exit 0)
- `fullops lint --from main` → ERROR 0, WARNING 1(connect.jsx 444줄)
- `node scripts/rsi_score_ux.mjs <dist-final> …` → {"8b":{"pass":24,"n":24,"low44":0},"8c":{"pass":24,"n":24},"8f":{"p75ms":2208,"n":20}}
- `node scripts/rsi_score_ux.mjs <dist-base> …` → 8f p75 2300ms, 8b·8c 24/24
- 이동 검사 `node nav.mjs <dist-final> …` → {"gaps":0,"titles":["홈","친구","홈","에이전트","홈"]}

## 확인하지 못한 것

- 실제 Claude Code로 연결하고 첫 부탁이 status를 부르고 조건대로 멈추는지(실제 계정 금지). 모델이 부탁을 어떻게 따르는지는 모델과 판단에 달려 있다. 허용 창이 마지막 안전장치다.
- 1시간이 지난 뒤 다시 붙여 넣을 때 같은 인사가 한 번 더 갈 수 있는 것(위).
- (a) 구현(D198 대기), 홈 분리의 기대 값 변경(D199 대기).

## 마감

- D199: pages.test.js의 기존 기대 값 한 곳(`'/home': 'talk'` → `'home'`)을 바꿨고 주인의 답을 기다린다. 허락된 것이 아니다. 커밋 c7ec91b0은 따로 되돌릴 수 있게 그대로 두었고, 답이 오기 전에는 lead가 병합하지 않는다.
- D198: 답이 없어 (a)를 만들지 않았다. 1b는 16개다. 허락되면 위 설계로 따로 과제를 연다.
- `fullops decision add`로 적은 "D198·D199 답 없이 lead가 멈춤" 항목은 답을 기다리는 동안의 처리일 뿐이고 D198·D199의 답이 아니다.
