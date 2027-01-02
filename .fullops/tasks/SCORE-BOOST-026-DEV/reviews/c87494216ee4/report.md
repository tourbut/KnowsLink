# SCORE-BOOST-026-DEV 리뷰 보고

- base: 20139e15c27dcd2b033d71aa20214f1b593d10a7
- head: c87494216ee433dd05c2f95cb3f2d26556c35e1c
- snapshot: D:/workspace/.fullops-review-17328ed2

## 요약

Google에서 돌아온 뒤의 403 거절 글 하나(`이 계정으로 로그인하거나 재확인할 수 없습니다…`)를 길(web·reauth·recheck·remote·device) × 까닭 표 `signInRefusals`로 나눴다. `signIn`은 `Ended`만 더했고 돌려주는 조건은 같다. 상태 403, 쿠키, `connectFailure`·`consentRefused`의 먼저 답하는 값은 그대로다. 메모리 없는 id 시험 하나와 README 실계정 기록 두 줄이 더해졌다. 코드와 시험을 읽어 판단했고 시험은 돌리지 않았다(lead가 같은 SHA에서 verify-mvp를 돈다).

## 발견 사항

high 0, medium 0, low 3. 모두 막을 일이 아니다.

1. low `README.en.md:96`(과 `README.md:100`): 괄호 날짜가 '연결을 만든 날'로 읽힌다. ops-guide 기록은 12-30에 주고받았고 연결은 그 전의 것이라고만 적는다.
2. low `internal/relay/google.go:247,254`: 같은 callback 갈래의 401 'Google 신원을 확인하지 못했습니다'(이메일 미인증 계정이면 같은 계정 재시도가 또 실패)와 503 '로그인을 완료하지 못했습니다'는 까닭·할 일이 아직 모호하다. 이번 범위(403) 밖이다.
3. low `internal/relay/google.go:339`: 'remote ended' 글은 맞지만 화면 주 단추 '연결 화면 다시 열기'는 그 경우 remote_account로 다시 거절되는 헛걸음이다. 글이 그 단추를 시키지 않아 거짓은 아니다.

## 결론

accept. 새 글은 본인 계정·세션만 말하고, 다른 계정 글은 회원·비회원·사용 중지 회원에 같으며, 상태와 부작용이 전과 같다.

## lead가 꼭 보라고 한 것

1. **다른 회원의 일이 드러나는 길: 없다.** reauth/recheck에서 `signIn`은 `member != requiredMember`를 가입 한도·사용 중지 검사보다 먼저 돌려주므로, 고른 계정이 회원(b), 비회원(x, 한도 참), 사용 중지 회원이어도 모두 `identity_mismatch` → 같은 'other' 글이다. 'other'와 'ended'의 갈림은 `Ended`(시작한 브라우저 세션의 상태)만 보고 돌아온 계정은 보지 않는다. remote의 `invalid_auth`는 `m == nil`(비회원)과 `m.Owner != pending.Owner`(회원·중지 회원) 모두 같은 글이다. 링크를 가진 남이 주인이 묶인 뒤 돌아오는 경합에서 '다른 Google 계정으로 시작되어'를 보지만, 같은 사람이 시작 단계에서 이미 `remote_account`(consentRefused)로 같은 사실을 보므로 새로 드러나는 것이 없고 주인이 누구인지는 없다. 'capacity' 글의 '지금은 새 가입을 받지 않아'는 방금 인증한 비회원 본인에게만 나오고, 기기 연결(`connectFailure`)·이메일 로그인(`authVerify` 503)이 이미 같은 사실을 말한다. 남은 자리 수, 이메일, 내부 이름은 글에 없다(시험의 leak 목록으로도 KO/EN 확인).
2. **`signIn`: 같다.** 옛 조건 `member != requiredMember || previous == nil || previous.Member != member || 만료`와 새 조건 `member != requiredMember || (previous == nil || previous.Member != requiredMember || 만료)`는 `member == requiredMember`일 때 같은 식이고 아니면 둘 다 `identity_mismatch`다. 그 가지는 부작용 없이 돌아가고 nil 검사가 먼저라 순서도 안전하다. 이메일 로그인(`verifyChallenge`)은 `requiredMember == ""`라 안 닿는다. `verified`에 묻힌 `verifyResult`는 템플릿 map만 쓰고 직렬화되지 않아 `Ended`가 밖으로 나가지 않는다. `Ended`가 참이면 시작할 때 살아 있던(memberHit가 확인한) 세션이 지워지거나 만료된 것이고, 어느 계정이 돌아왔든 같다 — 'ended' 글('이 브라우저의 로그인이 끝나')과 맞다. `previous.Member != requiredMember`는 CurrentHash와 a.Member가 같은 쿠키에서 나와 실제로는 생기지 않는다. 거짓이면 세션이 살아 있고 다른 계정이 돌아온 것 — 'other' 글과 맞다.
3. **까닭과 할 일: 참이다.** 각 줄을 만드는 값을 따라갔다. 'inactive_bound'는 a.Member가 있고(세션 주인) 소유자 검사를 지나야 하므로 본인 계정이다. 할 일은 googleStopped가 그리는 화면과 맞는다: reauth는 refusal(Reauth 단추 `/auth/reauth`+next, '하던 화면으로 돌아가기' 링크), recheck·web·device는 `googleFailure` → start 화면(`startView`에 Authenticated가 없어 늘 'Google로 계속' `/auth/google`이 보인다, `start.jsx` 226행), remote는 '연결 화면 다시 열기'. recheck는 `talk.jsx:944`, `member_pages.go:108,133`처럼 next 없이 오는 재확인이고 '다시 확인하세요'가 아닌 'Google로 다시 로그인'을 말해 화면과 맞다. '바뀐 것은 없습니다'는 signIn의 거절 가지가 세션 삭제·회원 생성 전에 돌아가고 쿠키도 안 바뀌므로 참이다(소비된 것은 로그인 시도 하나뿐). 'recheck other'의 '지금 로그인은 그대로'도 세션을 지우지 않으므로 참이다. 표에 없는 조합(예: 한 주인에 회원이 둘일 때의 remote other)은 까닭을 말하지 않는 `signInRefused`로 간다. 작은 어긋남 하나는 발견 3.
4. **상태·세션·쿠키·재시도: 같다.** `googleStopped(…, 403, …)` 그대로이고 reauth 가지의 403은 글을 바꾸지 않는다. 세션 쿠키는 거절에서 안 심는다. `connectFailure`(Retry 포함)와 remote `expired`의 `consentRefused`는 `signInRefusal`보다 먼저 답한다(코드 순서 그대로, 시험도 `connectFailure`가 빈 값인지 먼저 본다). D204 관련 길은 바뀌지 않았다. 바뀐 기존 시험은 없다(시험 diff는 추가뿐). 옛 글은 레포(보관 기록 제외)에 남은 곳이 없고 `dict.json`·`enMember`에서 함께 지워졌다.
5. **`TestMemoryMissingIDTouchesNothingElse`: 실패한다.** 지운 id와 없던 id(`firstID`)로 a·b 두 에이전트 × user/agent × update/delete 16번을 부르고, 답이 정확한 거절 JSON인지 본 뒤, a의 user·agent, b의 agent, 다른 주인의 user 목록 글과 두 주인의 usage가 처음과 같은지 본다. 고치기가 남의 글을 덮거나, 지우기가 하나를 지우거나, upsert로 새 글을 만들면 목록이나 usage가 달라져 실패한다. 빠진 것: 글 본문만 비교해 시각 같은 메타만 바뀌면 못 잡고, 다른 에이전트·다른 주인의 '있는' id는 이 시험이 아니라 `memory_integration_test.go:143-157`이 맡는다. 막을 빈틈은 아니다.
6. **README 두 줄: 기록보다 넓지 않다, 표현 하나만 모호하다.** ops-guide 50–59행: Claude Code는 12-30에 이미 해 둔 OAuth 연결로 1건 보내고 1건 받았고 새 로그인은 안 했다, Claude 웹·데스크톱·ChatGPT·Codex는 없음. README는 이와 맞는다. Grok 기록의 근거는 같은 절 끝 'Grok은 … 따로 남은 기록이 있다'와 ops-guide 803행 '실제 Grok 왕복이 확정된 뒤'다. 날짜가 연결 날로 읽히는 점은 발견 1.
7. **모호한 글이 더 남았는가: 403 거절 안에는 없다.** 같은 callback 갈래의 401(신원 확인 실패)과 503(완료 실패) 글은 남아 있다(발견 2). 이메일 로그인의 '이 계정으로는 로그인할 수 없습니다.'(`member.go` authVerify 403)도 까닭·할 일이 없지만 다른 갈래다.
