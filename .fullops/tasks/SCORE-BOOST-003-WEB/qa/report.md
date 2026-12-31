---
title: SCORE-BOOST-003-WEB 검증 보고
status: draft
updated: 2026-12-31
owner: web
tasks: [SCORE-BOOST-003-WEB]
summary: 첫 메시지까지 사람이 하는 일을 15개 이하로 줄이고 막힌 연결·빈 화면·이어 쓰기 기본값을 고친다
---

# SCORE-BOOST-003-WEB 검증 보고

앞 세션의 WIP `9bfbafc8`을 이어 받아 조건과 견주고, 8e·시험·측정을 마쳤다. 시험 결과는 모두 이 세션에서 다시 돌린 것이다.

## 1b 첫 메시지까지 사람이 하는 일: 22 → 15 (엄하게 16)

새 회원, Claude Code, 친구 코드를 이미 받음, 친구가 바로 수락. 기준표 1b의 세는 법.

1. 안내의 한 줄 명령 복사
2. 터미널로
3. 붙여넣기
4. Enter (`claude mcp add …; claude mcp login knowslink; claude`)
5. "Google 계정 확인"
6. 계정 고르기
7. Google 계속
8. 동의 화면의 "내 이름" 넣기 (이름 없는 회원만)
9. "친구가 준 친구 코드" 넣기
10. 동의란
11. "이 설치 연결 승인" (연결과 친구 요청이 함께 간다. 브라우저는 앱으로 저절로 넘어간다)
12. 터미널로 (Claude Code가 이미 열려 있다)
13. "KnowsLink로 ○○에게 안녕이라고 보내 줘." 입력(친구 이름을 넣어)
14. Enter
15. knowslink_send 허락

엄하게 세면 13을 "부탁 글 쓰기"와 "친구 이름 넣기" 둘로 나눠 16이다. 사라진 것: 예전 9(안내 탭으로), 10("친구 화면" 링크), 12(저장하고 이동), 15(친구 요청 보내기), 16(안내로 돌아가기), 17·19(첫 메시지 명령 복사·붙여넣기). 안전 단계 5~8(지금 5~7, 11), 동의란, knowslink_send 허락, 친구 수락은 그대로다. Claude Code를 처음 켜는 사람의 첫 실행 화면(테마 고르기, 로그인)은 세지 않았다(예전 22개도 세지 않음).

## 1b 보안 조건과 단언 (remote_friend_ask_integration_test.go, 실제 Postgres·Redis)

| 조건 | 단언 |
|---|---|
| 1 미리 채우지 않음, POST는 본문만 | nothing prefilled from the address or the app, address values are not read on approve (r.PostForm만 읽음) |
| 2 실패해도 연결, 읽기 전 넘어가지 않음, 앱 링크 | full requests still connect and say so (refresh 없음, 앱 링크 있음) |
| 3 없는 코드와 있는 코드의 답이 같음 | sent with code fixture-code-ask-peer / fixture-code-nobody (화면 글 같음, 클라이언트 code만 다름) |
| 4 취소·승인 실패면 요청 없음 | cancel sends nothing, a refused approval sends no friend request (이 세션에서 더함: 오늘 에이전트 한도에 걸린 승인) |
| 5 같은 횟수·CSRF | 같은 `requestFriend`와 상한(`friendsFull`이 그 상한을 나눠 씀)을 쓴다. wrong csrf and an old login stop first. 친구 화면처럼 crossOrigin 검사도 같다 |
| 6 상대 수락 필요 | 보낸 요청은 pending으로 남는다(sent with code …) |
| 7 동의란 없음·이름 틀림은 422, 아무것도 승인 안 됨 | missing consent…, invalid own name… |
| events 범위 | events scope has no friend request |

## 1c 거절 글

- invalid_signature, key_exists: JSON에 `error_description`(까닭과 다음 할 일, 영어). `error`는 그대로. 어댑터 `relayHttpError`가 알려진 코드일 때만 그 글을 받아 `[code] 글`로 실패 글 뒤에 붙인다(제어 문자 있으면 버림). failure-reasons.test.ts가 단언.
- remote_account(원격·기기 화면): 다른 계정이거나 로그인이 끝났다는 까닭 + 기존 문장 + 다른 계정으로 계속하는 법.
- 기기 화면 503과 연결 도중의 unavailable(기기 동의 POST, 연결 확인 화면, Google 콜백의 연결 중 실패): 서버가 답하지 못했다는 까닭, 링크 다시 열기, 10분 만료 뒤 할 일. connect_refusal_test.go가 ko·en 단언.

## 8d 빈 화면

홈·에이전트·새 대화가 "아직 연결한 에이전트가 없습니다."를 먼저 말하고, 새 대화의 친구 없음은 "아직 친구가 없습니다."를 먼저 말한다. Go 틀과 웹 앱(talk.jsx, agents.jsx) 모두.

## 8e 기기 동의 화면 기본값 (D192)

`reattachDefault`를 지우고 `deviceChoice`가 늘 새 에이전트를 고른다. 이어 쓰기 경고는 원격과 같은 `reattach` 틀이다. 422는 새 에이전트를 고른 경우에만 나므로 고른 값("")이 그대로다. reattach_test.go: 265·280행 단언 삭제, 270행 단언을 "새 에이전트가 기본, grok 안 골라짐, 경고 문장 있음"으로 바꿈. 고치기 전 코드(같은 helper가 `reattachDefault`를 부를 때)에서 이 단언이 실패하는 것을 확인했다. 원격(F-01) 단언은 그대로.

## 터미널 한 줄 명령

`claude mcp add --scope user --transport http knowslink <URL>; claude mcp login knowslink; claude`. 줄을 나누지 않아 셸이 한 줄을 다 읽은 뒤 돌리므로 login이 다음 줄을 먹을 일이 없다. PowerShell 5.1에는 `&&`가 없어 `;`를 썼다(login이 실패해도 Claude Code는 열린다).

Orca 실제 터미널, 빈 `CLAUDE_CONFIG_DIR`, 닿지 않는 로컬 주소(`http://127.0.0.1:9/mcp`)로 확인: Windows PowerShell 5.1.26100, PowerShell 7.7.1, Git bash 5.2.37 모두 add → login 시도(ECONNREFUSED) → Claude Code 시작 순서로 돌았다. Claude 첫 실행 화면이 뜨면 아무것도 고르지 않고 터미널을 닫았다.

확인하지 못한 것: zsh(이 PC에 없음). 실제로 로그인을 마친 뒤 `claude mcp login`이 끝나고 `claude`로 넘어가는지(로컬 릴레이로 OAuth를 끝까지 하지는 않았다).

## 8f LCP (같은 PC, 기준표 8b 명령)

- 고치기 전과 같은 코드에서 p75 2300ms(n 20), 분석용 한 번 더 2272ms. 8b 24/24(low44 0), 8c 24/24.
- LCP 요소: 첫 화면은 소개 문단 P("KnowsLink는 원격 MCP 서버입니다…"), 홈은 대화 목록의 이름 SPAN. 둘 다 FCP와 같은 때다.
- 요청 순서(첫 화면): 190ms에 entry·CSS·mount·공용 chunk를 함께 받기 시작, CSS 38KB가 980ms에 끝나야 entry가 돌고(스타일시트가 module 실행을 막음) 그때 /web/api와 화면 chunk를 시작, mount(99KB)·공용(102KB, 대부분 @astryxdesign/core)이 2010~2025ms에 끝나고 2156ms에 그린다. 처음 받는 양이 gzip 약 330KB라 1.6Mbps에서 내려받기만 약 1.65초다.
- 원인: 내려받는 양. API를 일찍 부르는 것은 이미 되어 있고, 순서를 바꿔도 회선이 이미 차 있어 끝나는 때가 거의 같다.
- 하지 않음: 50줄 안의 변경으로 눈에 띄게 줄일 자리가 없다. 필요한 변경은 (1) astryx.css 368KB(gzip 36KB)를 쓰는 규칙만 남기기, (2) 공용 chunk에서 첫 화면이 안 쓰는 Layer·Tooltip·MobileNav·keyboard 모듈 떼기, (3) 첫 화면 HTML을 서버가 그리기 가운데 하나 이상이다. 각각 빌드 설정이나 화면 구조를 바꾸는 큰 일이다.

## 검증

- `python3 scripts/make.py lint` 통과(i18n_en_*.go의 gofmt 정렬만 `make.py fmt`로 고침)
- `go test ./internal/relay/` 통과, `node --test web/test/*.test.js` 26 통과, adapters failure-reasons.test 통과
- 통합: 바꾼 시험(`TestRemoteConsentFriendAskHTTP` 등) 통과, 끝에 전체 `go test -tags=integration ./internal/...` 한 번 통과(relay 174.8s). 실제 Chrome fixture 시험은 환경 변수가 없어 건너뜀.
- 로그: `D:/workspace/KnowsLink/.devtools/score-boost-003-web/logs/`

## 바뀐 기대 값 (허락된 것만)

- D192 reattach_test.go 단언 셋(위 8e).
- D193 member_forms.golden의 remote-consent 줄에 friend_code, member_name, friend_consent.
- human_pages_test.go: 빈 화면 확인이 상태 글까지 보도록 엄해짐(쿠어가 그대로 두라고 함).
- 그 밖의 기대 값은 바꾸지 않았다. 바뀐 글은 뜻이 같고 까닭·다음 할 일을 더한 것이다(ko·en 함께).

## 동의 화면 캡처 (지어낸 데이터, 폭 390)

![동의 화면 ko](consent-ko.png) ![동의 화면 en](consent-en.png)

## 남은 일

- 병합 전 다른 세션의 독립 리뷰.
- zsh와 실제 로그인 완료 뒤의 한 줄 명령 흐름 확인.
- 8f는 위의 큰 변경 가운데 하나를 고를 때까지 2.3초 근처로 남는다.
