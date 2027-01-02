---
title: SCORE-BOOST-026-DEV 검증 보고
status: draft
updated: 2027-01-02
owner: dev
tasks: [SCORE-BOOST-026-DEV]
summary: "Google에서 돌아온 뒤의 거절을 까닭마다 나누고, 없는 id의 메모리 시험과 README의 시험 기록 한 줄을 맞춘다"
---

# SCORE-BOOST-026-DEV 검증 보고

제품 결함: 새 메모리 시험이 드러낸 결함은 없다.

## 1. Google에서 돌아온 뒤의 거절 (1c)

`googleCallback` 끝의 글 하나(403)를 `signInRefusals`(길 × 까닭)로 나눴다. 상태 403, 세션, 쿠키, 다시 시도 여부는 그대로다. `identity.go`의 `verifyResult`에 `Ended`를 더했다. `signIn`의 판정 순서와 부작용은 같고, `identity_mismatch`일 때 하던 세션이 끝났는지만 적는다. 이메일 로그인(`member.go`)은 `requiredMember`가 ""라 이 값이 생기지 않고 `Problem`만 읽는다.

| 길 \ 값 | expired | capacity | inactive | invalid_auth | identity_mismatch |
|---|---|---|---|---|---|
| 웹 로그인 (`googleFailure` 시작 화면) | 시간 지남 → 다시 시작 | 회원 아님·가입 닫힘 → 쓰던 계정으로 | 사용 중지 → 다른 계정으로 | 안 옴(연결·원격만 냄) | 안 옴(`requiredMember` "") |
| 재확인 (`Reauth`·`Back` 단추) | 시간 지남 → 다시 확인 | 안 옴(`member != required`가 먼저) | 사용 중지 → 하던 화면에서 다른 계정 | 안 옴 | 다른 계정 → 지금 계정 고르기 / 세션 끝(`Ended`) → 하던 화면에서 다시 로그인 |
| 돌아갈 화면 없는 재확인 (`next` 없음: `/home/legacy`, 웹 앱 `ReauthForm`. 시작 화면 `Google로 계속`뿐) | 시간 지남 → Google로 다시 로그인 | 안 옴 | 사용 중지 → 다른 계정으로 로그인 | 안 옴 | 다른 계정 → 로그인은 그대로, Google로 다시 로그인하며 지금 계정 고르기 / 세션 끝 → Google로 다시 로그인 |
| 원격 연결 (`연결 화면 다시 열기`) | `consentRefused`가 먼저(270행) | 가입 닫힘 → 연결 화면에서 쓰던 계정 | 사용 중지 → 연결 화면에서 다른 계정 / 묶인 계정 중지 → 앱에서 다시 시작 | 다른 계정으로 시작됨 → 처음 계정 | 세션 끝 → 앱에서 다시 시작. 다른 계정은 안 옴(소유자 검사가 먼저) |
| 기기 연결 (시작 화면) | `connectFailure`(그대로) | `connectFailure` | 사용 중지 → 연결 링크에서 다른 계정 / 묶인 계정 중지 → 앱에서 다시 시작 | `connectFailure` | 세션 끝 → 다시 로그인 뒤 연결 링크. 다른 계정은 안 옴 |

- 근거: 칸마다 `TestGoogleSignInRefusalSaysCauseAndNext`가 실제 `finishGoogleLogin`으로 그 값을 만들고, 한국어·영어 화면의 글 전체, 403, 그 길의 단추(`/auth/google`, `/auth/reauth`, 하던 화면 주소, `/remote/consent/att`)를 본다.
- "다른 계정" 글은 회원(b)과 비회원(x)에 같다(재확인, 원격 둘 다 시험). 세션이 끝났으면 어떤 계정이 와도 같은 글이다(`Ended` 우선).
- 드러내지 않는 것: 글에 `@`, 내부 이름(`capacity`, `inactive`, `identity_mismatch`, `invalid_auth`, `expired`), 한도·자리 수가 없음을 시험이 본다. 나누면 무엇이 드러나는 칸은 없었다.
- "안 옴" 칸과 표에 없는 값은 `signInRefused`("로그인을 마치지 못했습니다. 바뀐 것은 없습니다. 처음부터 다시 시작하세요.")로 간다. `surprise`, 재확인의 `capacity`·`invalid_auth`로 시험했다.
- 묶인(`a.Member`가 있는) 원격·기기 연결의 `inactive`는 Google이 답하는 사이에 계정이 중지된 경우뿐이라 같은 글 하나를 쓴다.
- 옛 글은 `i18n_en_member.go`와 `web/src/i18n/dict.json`(`KL_WEB_DICT=write`)에서 지웠다. D204, `connectFailure`, `consentRefused`의 글은 그대로다.
- 고치기 전 실패 확인: `signInRefusal`이 옛 글을 돌려주게 하면 `web expired`에서, `Ended`를 지우면 `reauth ended`에서 실패했다. 되돌린 뒤 통과.

## 2. 없는 id의 메모리 고치기·지우기 (5a)

`memory_loss_integration_test.go`의 `TestMemoryMissingIDTouchesNothingElse`. 지운 메모리의 id와 없던 UUID × A·B 에이전트 × user·agent × 고치기·지우기 16번의 답이 200과 `memory_not_found` 본문 전체로 같고, A·B·다른 주인의 메모리 목록 전체와 두 주인의 저장량이 그대로인지 본다. 분당 40회 한도 때문에 목록과 저장량은 끝에 한 번 본다. 제품을 잠깐 망가뜨려(없는 id의 고치기 뒤 bytes +1, 지우기 뒤 그 에이전트 메모리 전부 지우기) 둘 다 실패함을 보고 `memory.go`를 되돌렸다(`git diff` 빔).

## 3. README

`README.md`, `README.en.md`의 시험 기록 줄을 ops-guide "실계정 연결 확인 기록 — 2026-12-30"에 맞췄다. Claude Code는 이미 해 둔 연결로 메시지를 주고받은 것뿐이고 새 로그인은 확인하지 않았다. Claude 웹·데스크톱, ChatGPT, Codex는 기록이 없다.

## 검증

- `go test ./internal/relay` 통과. `go vet -tags=integration ./internal/relay` 통과.
- 통합(새 Postgres 17·Redis 컨테이너 `kl-score-boost-026-dev-*`, 끝나고 볼륨과 함께 지움): `TestGoogleHTTP`, `TestMemoryMissingIDTouchesNothingElse`, 기존 `TestMemory*` 통과.
- `module-design.md`에 W-05(SCORE-BOOST-026) 줄을 더했다.
- `fullops lint` 통과(ERROR 0). SIZE-001 경고 3건(`google.go` 372줄, `google_test.go` 329줄, `i18n_en_member.go` 495줄)은 이미 상한을 넘던 파일이라 이 과제에서 나누지 않았다. 옛 글을 지워 이웃 줄의 공백 정렬이 바뀌었다(글 바뀜 없음).

## 재작업 1 — 돌아갈 화면이 없는 재확인

- 결함: `next` 없이 보낸 재확인은 `a.Back`이 비어 `googleStopped`가 시작 화면을 그리는데, `reauth …` 글이 그 화면에 없는 "하던 화면으로 돌아가", "다시 확인하세요"를 말했다.
- 고침: 길 `recheck`(`Member`는 있고 `Back`이 빔)와 글 4개를 따로 뒀다(한국어, 영어, `dict.json`). "다른 계정" 글은 로그인이 그대로라고 말하고 다른 계정을 권하지 않는다. `inactive_bound`는 원격·기기 연결에만 붙인다.
- 시험: `recheck` 다섯 줄(다른 계정의 회원 b·비회원 x, 세션 끝, 사용 중지, 시간 지남)을 더했다. 모든 줄에서 글이 말하는 할 일("하던 화면", "다시 확인하세요", "다시 확인하면서", "연결 화면을 다시 열고")의 단추나 링크가 그 화면에 있는지도 본다. `recheck`를 `reauth`로 되돌린 코드에서 `recheck expired`로 실패했다.
- 다른 길 다시 봄: 웹은 시작 화면의 Google 로그인, 원격은 `연결 화면 다시 열기`·`로그인 화면으로 이동`, 기기는 시작 화면의 Google 로그인과 "앱이 보여 준 연결 링크를 다시 여세요"로 모두 그 화면에서 되거나 사람이 바로 할 수 있다. 바꾸지 않았다.
- 검증: `go test ./internal/relay` 통과, 통합 `TestGoogleHTTP` 통과(컨테이너 `kl-score-boost-026-dev-*`, 끝나고 지움), `fullops lint --from b2386160` ERROR 0.
