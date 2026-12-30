---
title: RSI-106 검증 기록
status: approved
updated: 2026-12-30
owner: dev
tasks: [RSI-106]
summary: 첫 연결 단계 줄이기와 claude mcp login 범위 거절 고침의 시험과 화면 전후
---

# RSI-106 검증

## 사람이 하는 일 세기 (Claude Code, 안내의 처음부터 첫 발송까지)

1 터미널 열기, 2 두 줄 복사, 3 붙여넣고 Enter, 4 Google 계정 확인, 5 계정 고르기, 6 확인 뒤 연결 계속, 7 에이전트 이름 확인, 8 승인, 9 안내의 친구 화면 열기, 10 내 이름 저장, 11 친구 코드 붙여넣기, 12 연결 범위 동의, 13 요청 보내기, 14 Claude Code 열기, 15 첫 메시지 부탁, 16 보내기 승인.

16개다. 2026-12-28 측정은 23개였고 그때는 6을 세지 않았다. 이름 정하기와 연결 범위 동의가 안내에 적혀 있다.

## claude mcp login이 막히던 결함

`claude mcp login`(2.1.358)은 401을 먼저 받지 않고 서버가 알린 범위를 모두 넣어 `knowslink.text knowslink.events`로 등록한다. relay는 범위 하나만 받아 등록을 400 `invalid_client_metadata`로 거절했다. 두 범위를 함께 물으면 `knowslink.text` 하나로 받는다. 도착 알림만 허용한 승인은 이 요청으로 넓어지지 않는다.

일회용 Postgres·Redis와 로컬 relay에 실제 Claude Code를 붙여 쟀다. 고치기 전 `POST /remote/oauth/register` 400, 고친 뒤 201이고 `GET /remote/oauth/authorize`가 303으로 동의 화면을 연다. Google 로그인부터 토큰까지는 실계정이 필요해 이 방법으로 보지 못했다.

## 시험

| 시험 | 고치기 전 | 고친 뒤 |
|---|---|---|
| `TestNameReturnsToFriends` (실제 Postgres·Redis) | 실패: `/home/friends goes to "/home/name"` | 통과 |
| `TestRemoteBothScopesHTTP` (실제 Postgres·Redis) | 실패: 등록 400 | 통과 |
| `TestBothScopesMeanText` | 없던 함수 | 통과 |
| `TestHumanPostgres`, `TestWebAPI*`, `TestRemote*`, 웹 시험 19개 | 통과 | 통과 |

기존 시험의 기대 값은 바꾸지 않았다.

## 화면 전후

390과 1280, 한국어와 영어로 쟀다. 넘침·잘림·대비 미달은 앞뒤 모두 0이다. 접근성(axe)은 도구가 없어 재지 못했다.

![guide-390-before.png](guide-390-before.png) ![guide-390-after.png](guide-390-after.png) ![guide-1280-before.png](guide-1280-before.png) ![guide-1280-after.png](guide-1280-after.png)
