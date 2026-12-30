---
title: CONSENT-SCOPE-TEXT-001 검증 기록
status: approved
updated: 2026-12-30
owner: dev
tasks: [CONSENT-SCOPE-TEXT-001]
summary: 동의 화면이 여는 권한을 모두 알리게 한 문구와 로그인 뒤 친구 화면으로 돌아가기의 시험과 화면 전후
---

# CONSENT-SCOPE-TEXT-001 검증

RSI-106 독립 리뷰의 중간 1, 낮음 3을 고친 후속이다. 권한과 범위는 바꾸지 않았다.

## 동의 화면

`remoteTools()`의 13개 도구는 상태, 메시지, 파일, 메모리 네 갈래다. 화면은 앞의 셋을 한 줄, 메모리를 한 줄로 알린다. 도착 알림만 허용하는 동의는 로그인 전 화면에서 메시지 권한 문구를 보이던 것을 고쳐, 로그인 앞뒤 모두 알림 문구만 보인다.

README 두 언어의 도구 표에는 메모리와 파일 도구가 없어 두 줄을 더했다. 개인정보처리방침, 약관, 웹 안내는 어긋나지 않아 그대로 두었다.

## 로그인 뒤 돌아가기

로그인하지 않고 `/home/friends`를 열면 `next=friends` 표시가 Google과 이메일 로그인을 지나 친구 화면으로 이어진다. 이름 화면이 쓰던 `nameNext`를 그대로 쓰므로 `friends` 말고 다른 값은 버린다. 로그인이 실패하거나 언어를 바꾸면 표시가 사라져 전처럼 홈으로 간다.

## 시험

| 시험 | 본 것 |
|---|---|
| `TestConsentNamesEveryTool` | 모든 원격 도구의 갈래가 두 언어 문구에 있고, 알림만 허용하는 동의에는 없다 |
| `TestRemoteBothScopesHTTP` | 로그인 전 두 동의 화면이 각자 여는 것만 말한다 |
| `TestNameReturnsToFriends` | 두 로그인 길이 친구 화면으로 돌아오고 바깥 주소는 버린다 |
| `TestRemoteOAuthHTTP`(Google 콜백에서 친구 화면 링크까지 확인)가 든 통합 시험 묶음 84개 | 통과(일회용 Postgres·Redis) |
| `go test ./internal/relay`, 웹 시험 19개, 웹 빌드 | 통과 |

기존 시험의 기대 값은 바꾸지 않았다. 웹 화면의 로그인 길은 가짜 API를 붙인 브라우저로 끝까지 눌러 보았다. 실제 Google 계정으로는 보지 못했다.

## 화면 전후

390과 1280, 한국어와 영어로 쟀다. 넘침·잘림·대비 미달은 앞뒤 모두 0이다. 접근성(axe)은 도구가 없어 재지 못했다.

![text-ko-390-before.png](text-ko-390-before.png) ![text-ko-390-after.png](text-ko-390-after.png) ![text-ko-1280-before.png](text-ko-1280-before.png) ![text-ko-1280-after.png](text-ko-1280-after.png)

![text-en-390-before.png](text-en-390-before.png) ![text-en-390-after.png](text-en-390-after.png) ![text-en-1280-before.png](text-en-1280-before.png) ![text-en-1280-after.png](text-en-1280-after.png)

도착 알림만 허용하는 동의, 로그인 전:

![events-login-ko-390-before.png](events-login-ko-390-before.png) ![events-login-ko-390-after.png](events-login-ko-390-after.png) ![events-login-en-1280-before.png](events-login-en-1280-before.png) ![events-login-en-1280-after.png](events-login-en-1280-after.png)
