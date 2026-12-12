# SAR-CLAUDE-CHANNEL-001 리뷰 보고 (PR #16 feat/claude-channel)

- base: e36897d62f1ef521af51181bf011301ea5fd126a
- head: b6e219ff8cda9a4920675bd0f9e67ed692c3f7fa
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-6b68f946
- 리뷰어: orca_session_id:6cdf0c60-4cd7-4201-a5f3-623e2569ec4d (구현: structworker_81936de5…, dispatch ctx_02585d7a186a)
- 적용 규칙: `.fullops/guide/rules/common/`(security 포함), 주인 결정(인가 서버·토큰 인증은 기존 방식 유지)

## 요약

relay에 OAuth scope `knowslink.events`, Claude Code 플러그인 `knowslink-channel`, `/knowslink-session` 20초 끊김 수정.

확인한 사항:
- 동의 화면: `Events`일 때 `humanAgents`를 `eventsInstall`(소유자·에이전트·살아 있는 설치)로 걸러 보이고, POST는 `approveEvents`가 제출 ID를 다시 검사한다. CSRF·재인증 검사는 기존 경로 그대로. 에이전트·키·설치를 만들거나 바꾸지 않는다.
- 토큰: Kind `events-access`/`events-refresh`, Scope `knowslink.events`. `remotePrincipal`(/mcp, capacity)은 Kind `access`+Scope ""만, 로컬 `principal(…,"agent")`는 다른 저장소라 거절. `streamPrincipal`만 `GET /v1/text/events`에서 받는다(재인가 루프도 같은 함수라 revoke 시 스트림 종료).
- refresh: 자기 client의 events-refresh만 회전, text grant 토큰 불변, text refresh도 events 토큰 불변. scopeFits로 넓히기 거절.
- replay: events refresh는 MAC에 `resource#events`를 넣어 구분, 재사용 시 `dropEvents(install, client)`만. text replay는 기존대로 설치 종료(events 포함).
- revoke: events 토큰이면 그 grant만. 설치 수명 연장 없음(refreshExp=i.Exp, accessExp≤i.Exp), dropInstalls·만료 시 같이 죽음.
- 롤백: 이전 relay는 Kind로 /mcp·refresh·rotate·remoteCredentials 모두 거절. 단 revoke 예외(finding 1).
- 토큰 오류는 모두 400 invalid_grant → 플러그인 Gone 처리.
- 플러그인: loopback 127.0.0.1 임의 포트, PKCE S256, state·iss 검사, 10분 만료. 알림은 개수(new, pending)만, 본문·보낸 사람·id 없음. marks 차집합으로 재알림 없음, 동시 2건=알림 1회. 부모 명령줄에 `--channels …knowslink-channel` 있을 때만 스트림. 로그는 상태·오류 코드만, 토큰·code·verifier 출력 없음. grant 파일 0600, access는 메모리.
- hook: bound/busy에서 시작 시한 타이머 취소.

## 검증 근거

- 구현자 lint: `lint.json`(head b6e219ff, product-lint passed).
- 리뷰어 확인(detached 워크트리 `.devtools/review-pr16`): `go test ./internal/relay` 전체 ok, `TestEvents*` 2개 pass; `node --test claude-channel/server.test.mjs` 5/5 pass; `scripts/test_claude_mod.py` 15/15 pass(“a bound session stays connected past the 20 s start deadline” 포함).

## 발견 사항

1. medium [버그] 롤백 relay의 revoke가 events 토큰으로 MCP 설치를 끊음 — 처분: 롤백 절차 주의 + PLANS 후속.
2. low [버그] events refresh가 이전 access를 지우지 않아 반복 refresh 시 토큰 누적 — PLANS 후속.
3. low [버그] 두 채널 세션 동시 refresh 시 grant 종료(shortcut 주석 있음) — 발생 시 후속.

critical·high 없음.

## 결론

accept. 운영 relay 배포는 이 리뷰 범위 밖(주인 승인 대상).
