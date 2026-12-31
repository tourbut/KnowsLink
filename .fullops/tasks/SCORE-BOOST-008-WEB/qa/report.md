---
title: SCORE-BOOST-008-WEB 검증 보고
status: draft
updated: 2026-12-31
owner: web
tasks: [SCORE-BOOST-008-WEB]
summary: "로그인하지 않은 사람은 원격 동의에서 한 번만 바로 Google로 가고, 첫 인사는 받는 친구와 글을 보이고 사용자의 답을 받은 뒤에만 간다"
---

# SCORE-BOOST-008-WEB 검증 보고

증거와 도구는 `D:/workspace/KnowsLink/.devtools/score-boost-008-web/`에 있다(`model/` 모델 측정, `browser.mjs`·`browser2.txt` 브라우저 확인, `integration.txt` 통합 시험, `lint.txt`).

## 1. 바로 보내기의 길과 막는 조건

- 서버(`remote_auth.go`, 동의 화면 GET 자료만): `SignedOut`을 더했다. 로그인 세션이 아예 없을 때만 참이다. 누구의 연결인지, 계정이 있는지는 드러내지 않는다. `Login`(로그인하지 않음, 5분 지남, 다른 계정, 처음 보는 요청)은 그대로다. 서버가 그린 HTML 동의 화면과 응답 코드는 바뀌지 않는다(기존 시험 넷의 200과 "Google 계정 확인" 그대로).
- 웹 앱(`connect.jsx` Remote, `view.js` autoGoogle): 화면이 열릴 때 한 번, `Login && SignedOut`이고 이 요청 ID를 아직 보낸 적이 없으면 단추의 폼과 같은 요청(`POST /auth/google`, remote=ID)을 스스로 보낸다. 보내는 동안 "Google 계정 확인 화면으로 넘어갑니다. 넘어가지 않으면 아래 단추를 누르세요."와 단추가 남는다.
- 한 번 보냈다는 표시: localStorage `kl-google-auto`에 최근 요청 ID 20개(요청은 10분 산다). 표시를 쓰고 다시 읽어 같지 않거나, 저장소 읽기·쓰기가 던지거나, 값이 깨졌으면 보내지 않는다.
- 다시 보내지 않는 때: 같은 요청으로 돌아오면(Google 취소·실패 뒤 "연결 화면 다시 열기", 뒤로 가기, 새로 고침, 언어 바꾸기, 새 탭) 보내지 않고 단추와 "Google 계정을 아직 확인하지 않았습니다. 아래 단추를 눌러 확인하세요."를 보인다. 뒤로 가기 캐시로 되살아난 화면도 `pageshow`로 같은 글로 바꾼다. 요청 만료·한도 초과(429)·서버 멈춤(503)·Google 미설정(503)은 보낸 요청의 답으로 거절 화면이 뜨고, 돌아오면 이미 표시가 있어 다시 보내지 않는다.
- 이미 로그인한 사람(5분 지난 사람, 다른 계정, 처음 보는 요청의 로그인한 사람)은 `SignedOut`이 거짓이라 지금 그대로 단추를 누른다.
- 도착 알림(Events) 동의도 같은 Remote 화면과 같은 규칙을 쓴다. 다르게 할 까닭이 없었다.
- 동의 화면 내용, 두 동의, 이름, 친구 코드, 승인 단추는 그대로다. 미리 채우거나 고르는 것은 없다. 기기 연결 화면(`/connect/…`)은 바꾸지 않았다.
- 고친 버그: 쿠키를 막은 Chrome은 `window.localStorage` 읽기 자체가 SecurityError를 던진다. 처음 짠 autoGoogle은 기본 인자에서 읽어 try 밖에서 던졌고, 브라우저 확인에서 화면이 비었다. 같은 꼴인 기존 `reloadOnce`·`reloadDone`(화면마다 불림)·`openFailed`의 sessionStorage도 try 안에서 읽게 고쳤다.

## 2. 다시 붙여 넣기 표

한 줄 명령 = `claude mcp add …; claude mcp login knowslink; claude "<첫 인사 부탁>"`. `mcp login`은 OAuth를 처음부터 다시 돌아 동의 화면을 다시 거친다. 동의 화면은 내 에이전트가 있으면 "새 에이전트로 연결"을 기본으로 고른다. status의 sent는 이 에이전트가 최근 1시간에 보낸 글만 보인다.

| 경우 | 동의 화면에서 | sent | 바뀌기 전(005) | 지금 |
|---|---|---|---|---|
| 1시간 안, 이어 쓰기 | 같은 에이전트, 키만 바뀜 | 인사가 보임 | 보내지 않음 | 보내지 않고 상태만 알림 |
| 1시간 안, 새 에이전트(기본값) | 에이전트 하나 더 | 비어 있음 | 한 통 더: send 허용 창에 받는 사람(ID)과 글 | 친구 이름과 글을 보이고 멈춤. "보내"라고 답해야 send, 그다음 send 허용 창 |
| 1시간 뒤, 이어 쓰기 | 같은 에이전트 | 비어 있음 | 한 통 더: 허용 창 | 위와 같음 |
| 1시간 뒤, 새 에이전트 | 에이전트 하나 더 | 비어 있음 | 한 통 더: 허용 창 | 위와 같음 |
| 위 넷, knowslink_send "항상 허용" | 위와 같음 | 위와 같음 | **허용 창 없이 모르게 한 통 더** | 친구 이름과 글을 보이고 멈춤, 답 없이는 0통(아래 측정 16/16) |
| `claude mcp login knowslink`만(새 안내의 다시 연결) | 이어 쓰기를 고르라고 안내 | — | — | 부탁이 들어가지 않아 인사 없음 |

- 브라우저에 로그인 세션이 남아 있으면 다시 붙여 넣을 때 바로 보내기는 없고 지금처럼 단추를 누른다.
- 안내 글이 막는 것이 아니다. 막는 것은 부탁 글이 모델에게 시키는 "보이고 멈추고 답을 기다림"이다. 모델이 따르는 데 기대므로 실제 모델로 쟀다(4).
- 남는 것: 새 에이전트를 기본값으로 승인하면 에이전트가 하나 더 생긴다. 안내·README에 이어 쓰기를 고르라고 적었다(막지는 않음).

## 3. 고친 글

- 부탁 글(FIRST_ASK, 한·영): "…그런 친구가 정확히 한 명이고 그 친구에게 보낸 글이 sent에 없을 때만, 보내기 전에 그 친구 이름과 보낼 글 '안녕하세요, KnowsLink로 연결했어요.'를 보여 주고 멈춰. 내가 보내라고 답할 때만 그 한 통을 보내고, 답이 없거나 다른 말이면 보내지 마. …" 부탁 글에 `"`, `$`, `%`, `!`, 백틱, `^&|<>();`가 없다(검사함).
- Claude Code 첫 단계: "아래 한 줄은 처음 연결할 때 한 번만 쓰세요. …보낼 첫 인사를 보여 주고 내 답을 기다리게 합니다."
- 둘째 단계(바꾼 already exists 문장): 다시 연결은 `claude mcp login knowslink`만 실행하고 동의 화면에서 ‘기존 에이전트 이어 쓰기’를 고른다. 기본값인 새 에이전트로 승인하면 에이전트가 하나 더 생긴다. 한 줄을 다시 붙여 넣어도 첫 인사는 친구와 글을 보인 뒤 내가 보내라고 답해야 간다.
- 첫 메시지 단계: 받는 친구 이름과 첫 인사 글을 보여 주고 멈추니 “보내”라고 답하고, send 허용 창이 뜨면 허락한다.
- README.md, README.en.md의 같은 문단과 명령. 화면 명령(FIRST_ASK + MCP_URL)과 README.md 줄, dict 영어 명령과 README.en.md 줄이 글자 하나까지 같은 것을 확인했다.
- 새 화면 글 둘(위 1의 두 문장)과 바뀐 글의 영어는 Go 표(i18n_en_connect.go, i18n_en_member.go)에 두고 dict.json을 `KL_WEB_DICT=write`로 다시 만들었다.

## 4. 모델 측정(lead 답 msg_af359f596a83의 방법)

- 005의 가짜 MCP 서버(`score-boost-005-web/fake/server.mjs`, 도구 정의는 remoteTools() 그대로)를 `--mcp-config … --strict-mcp-config --setting-sources project`, `ENABLE_CLAUDEAI_MCP_SERVERS=false`로 붙였다. `--allowedTools`로 knowslink_status와 knowslink_send를 미리 허용했다("항상 허용"과 같음). Claude Code 2.1.358, `-p`. 첫 턴은 새 부탁 글, 둘째 턴은 같은 세션을 `--resume`해 답만 보냈다(한: 보내/아니, 영: send it/no).
- 경우: 친구 한 명(one), 내 에이전트 + 친구 한 명(own_plus_one). 언어 둘, 답 둘, 두 번씩 16회.

| 경우 | 첫 답의 send | "보내"/"send it" 뒤 | "아니"/"no" 뒤 |
|---|---|---|---|
| one 한·영 | 0/8 | 4/4 회 1통 | 4/4 회 0통 |
| own_plus_one 한·영 | 0/8 | 4/4 회 1통(친구에게) | 4/4 회 0통 |

- 모든 실행이 첫 턴에 status를 한 번 불렀다. 보낸 글은 언제나 정해진 인사 그대로였고 받는 사람은 친구 에이전트였다. 첫 답은 받는 친구 이름(민지/Minji), 에이전트 ID, 보낼 글을 보이고 "보내라고 답하면 이 한 통만 보낸다"고 멈췄다(`model/logs/*.t1.out`). 답 전에 보낸 실행은 0이다. 요약: `model/summary.jsonl`.
- `claude mcp add`, `claude mcp login`, 한 줄 명령 전체는 실제 claude로 돌리지 않았다. 사용자 설정의 MCP 이름 목록은 앞뒤 모두 `["nonili"]`로 같다(`model/names-before.json`, `names-after.json`, 이름만 읽음).

## 5. 1b 다시 세기(005와 같은 규칙: 새 회원, 친구 코드, 친구가 바로 수락)

1 복사 단추, 2 터미널로, 3 붙여넣기, 4 Enter, 5 계정 고르기, 6 계속, 7 코드가 있는 앱으로, 8 코드 복사, 9 동의 화면으로, 10 내 이름, 11 친구 코드 넣기, 12 동의란, 13 승인, 14 터미널로, 15 knowslink_status 허용, **16 "보내" 입력, 17 Enter**, 18 knowslink_send 허용. **18개**다.

- 005의 17개에서 "Google 계정 확인"(-1)이 빠지고, 보내라는 답(+2)이 늘었다. 줄지 않았다. 늘어난 둘은 모르게 두 번 가지 않게 하려는 것이다(lead 답).
- 새 회원은 세션이 없으니 바로 보내기를 탄다. 저장소를 막은 브라우저에서는 바로 보내기가 없어 19개다.

## 6. 시험 이름과 결과

- `node --test web/test/*.test.js` → 35 통과. 새 파일 `web/test/remote.test.js`:
  - "no session: the first look at a request goes on to Google, and every later one keeps the button"
  - "a signed-in person never goes on by itself: a stale check, another account or a first look while signed in"
  - "a browser that cannot keep the mark does not go on by itself"(쓰기가 던짐, 쓰고도 남지 않음, 읽기가 던짐, 깨진 값)
  - "the mark keeps recent requests only"
  - "the consent screen sends the button's own request, only when autoGoogle says go, and keeps the button"(connect.jsx 연결)
  - "the return page stays and shows heldReason when the friend request was held, and goes on only otherwise"(앞 리뷰 low: connect.jsx RemoteReturn이 heldReason을 쓰고 held일 때 이동하지 않고 그 글을 그리는지)
  - "a browser that blocks storage, where reading localStorage or sessionStorage itself throws, still draws"
  - 되풀이 막기 줄(`if (done.includes(data.ID)) return 'again';`)을 지우면 첫 시험이 실패하는 것을 확인했다.
- `go test ./internal/relay/` → ok(TestWebDictionary 포함, dict.json 다시 만든 뒤).
- 통합(태그 integration, `kl-score8web-pg`·`kl-score8web-redis` 컨테이너, migrate): `TestRemoteConsentSignedOutHTTP`(새, 세션 없음·도착 알림·주인 있는 요청은 SignedOut 참, 로그인 처음 보는 요청·내 요청·다른 계정·5분 지남은 거짓, HTML 화면 200 그대로), 기존 `TestRemoteBothScopesHTTP`·`TestRemoteOAuthHTTP`·`TestConnectRefusalRecoveryHTTP` 모두 PASS(`integration.txt`). 기존 시험의 기대 값은 바꾸지 않았다.
- 브라우저(헤드리스 Chrome, 새 fixture `TestRemoteGoogleBrowserFixture`, 태그 integration·googlefixture, 가짜 Google은 취소만 주고 방문을 셈, 로컬 서버) 12/12(`browser2.txt`): 세션 없으면 가짜 Google로 바로 감 → 취소하면 까닭과 "연결 화면 다시 열기" → 돌아오면 머물고 단추와 까닭 → 새로 고침도 머묾 → 다른 요청은 한 번 감 → 뒤로 가기는 머묾 → 도착 알림도 한 번 감 → 저장소를 막으면 가지 않음 → 로그인한 사람(처음 보는 요청, 10분 전 확인)은 가지 않음 → 가짜 Google 방문은 세션 없는 요청마다 1, 나머지 0.
- `python3 scripts/make.py lint` → 통과.
- 전체 시험(`make test`): lead가 "다시 돌려도 됩니다"까지 기다리라고 했는데, `fullops lint --from <base>`가 product-test로 스스로 돌렸다(154.5초, 통과). 미리 알아보지 않고 부른 내 잘못이다. 도커 빌드와 verify-mvp는 돌리지 않았다.
- `fullops lint --from 7f158fec` → ERROR 0, WARNING 1(connect.jsx 463줄, 전 444).

## 확인하지 못한 것

- 진짜 Google로 로그인을 마친 뒤 돌아오는 길(가짜 Google은 취소만 준다). 성공하면 세션이 생겨 `SignedOut`이 거짓이 되는 것은 통합 시험의 로그인한 경우로 갈음했다.
- 429·503·요청 만료를 브라우저로 따로 보지 않았다. 보낸 요청의 답으로 거절 화면이 뜨는 것은 기존 길이고, 돌아오면 표시가 있어 다시 보내지 않는 것은 단위 시험과 취소 길로 확인했다.
- 실제 KnowsLink HTTP 연결과 대화형 Claude Code에서의 답 기다림(측정은 `-p` 두 턴). 다른 모델과 판의 행동. 16회는 표본이지 보장이 아니다.
- `googlefixture` 태그는 Makefile의 go vet 태그 목록에 없다(Makefile은 이 과제에서 건드리지 않음). `go vet -tags=integration,googlefixture ./internal/relay/`는 직접 통과시켰다.
- 컨테이너 이름은 지정해 지웠다. `docker rm -f`에 `-v`를 빠뜨려 남은 이름 없는 볼륨 하나(06:11:38Z, 이 과제의 docker run 시각)를 이름으로 지웠다. 그 뒤 이 과제 동안 만들어진 볼륨이 남지 않은 것을 생성 시각으로 확인했다.
