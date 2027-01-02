---
id: handover-dev
title: SCORE-BOOST-026-DEV — 돌아갈 화면이 없는 재확인의 거절 글이 그 화면에서 되는 할 일을 말하게 한다
status: draft
updated: 2027-01-02
owner: dev
summary: 돌아갈 화면이 없는 재확인의 거절 글이 그 화면에서 되는 할 일을 말하게 한다
key: SCORE-BOOST-026-DEV
role: dev
goal: 돌아갈 화면이 없는 재확인의 거절 글이 그 화면에서 되는 할 일을 말하게 한다
base: b23861608ebc597ffd22e8f79f612dffda68067a
route: direct
from: lead
round: 1
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-026-DEV — 돌아갈 화면이 없는 재확인의 거절 글이 그 화면에서 되는 할 일을 말하게 한다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 아래 한 가지만. 범위와 멈출 조건은 `.fullops/tasks/SCORE-BOOST-026-DEV/dev.r0.md`와 같다. 상태, 세션, 쿠키, 단추, 성공했을 때의 흐름은 바꾸지 않는다.
- 상위 의도와 맡는 성공 기준: 거절 글의 할 일은 그 화면에서 실제로 되는 것이어야 한다.

## 현재 상황과 확인 근거

- b2386160의 나머지는 lead가 읽었고 고칠 것을 찾지 못했다. 이 한 가지만 남았다.
- 재확인 가운데 `next`를 보내지 않는 길이 있다: `/home/legacy`의 `member_pages.go` 108행과 133행, `web/src/pages/talk.jsx`의 `ReauthForm`. `returnTo`가 ""를 돌려주어 `a.Back`이 비고(`human_http.go` 437행 주석: 일부러 뺐다), `googleStopped`는 `googleFailure`의 시작 화면을 그린다.
- 시작 화면에는 "하던 화면으로 돌아가기"와 "로그인 다시 확인" 단추가 없다. 그런데 `signInRefusals`의 `reauth …` 글은 "하던 화면으로 돌아가", "다시 확인하세요", "다시 확인하면서"라고 말한다.
- 새 시험의 `reauth`는 `Back`이 있는 경우만 본다.

## 적용 기준과 예외

- `a.Back`이 빈 재확인에서도 까닭 하나와 그 시작 화면에서 되는 할 일(Google로 다시 로그인)을 말한다. 방법은 둘 가운데 작은 쪽을 고른다: 두 화면 모두에서 참인 글로 바꾸거나, 돌아갈 화면이 없는 재확인의 글을 따로 둔다.
- "reauth other"의 시작 화면 글은 지금 로그인이 그대로 살아 있다는 사실과 어긋나지 않아야 한다. 다른 계정으로 로그인하라고 권하지 않는다.
- 회원인 계정과 아닌 계정의 글이 같다는 것, 내부 이름이 없다는 것은 그대로 지킨다.
- 다른 길(웹, 원격, 기기)도 글이 말하는 할 일이 그 화면에 있는지 한 번 더 본다. 특히 기기 연결은 `googleStopped`가 시작 화면을 그린다. 시작 화면에서 안 되는 할 일은 "앱이 보여 준 링크를 다시 여세요"처럼 사람이 바로 할 수 있는 말이면 된다.

## 먼저 읽을 문서

- `.fullops/tasks/SCORE-BOOST-026-DEV/dev.r0.md`

## 해야 할 일과 파일 소유권

- [x] `google.go`의 글(한국어, 영어, `dict.json`)
- [x] `TestGoogleSignInRefusalSaysCauseAndNext`에 `Back`이 빈 재확인(다른 계정의 회원과 비회원, 세션 끝, 사용 중지, 시간 지남)을 더하고, 고치기 전 코드에서 실패하는지 확인
- [x] `qa/report.md`의 표에 그 길 한 줄

## 완료 기준과 검증

- 목표 숫자: 재확인의 두 화면 × 까닭의 모든 칸이 그 화면에서 되는 할 일을 말한다.
- 확인 명령: `go test ./internal/relay`, 통합 `TestGoogleHTTP`, 끝에 `fullops lint` 한 번. 전체 `verify-mvp`는 lead가 돌린다. 메모리 커밋 여유가 6GB보다 적으면 기다린다.
- 낮추지 않을 조건: 글 전체와 상태를 견주는 시험을 느슨하게 하지 않는다.
- 멈출 때: 상태나 글 밖의 기대 값을 바꿔야 할 때

## 갱신할 산출물

- `tasks/SCORE-BOOST-026-DEV/qa/report.md`

## 제약·협업·후속

- `dev.r0.md`와 같다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-026-DEV/qa/report.md`
- 남은 일:
