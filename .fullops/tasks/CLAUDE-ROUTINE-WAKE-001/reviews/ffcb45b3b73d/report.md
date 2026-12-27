# CLAUDE-ROUTINE-WAKE-001 리뷰 보고

- base: b1f74d6d3c599da081448b5065515655de568a67
- head: ffcb45b3b73d22864a47519d917470201e3d582b
- snapshot: D:/workspace/.fullops-review-6e506519

## 요약

결론 accept, high 0, medium 0, low 2. 1차 구현(claude.ai fire API 부르기)과 1차 수정(429 쉼 유지, 호출 중 새 도착 놓침, 멈춘 작업 다시 켜기)을 함께 읽었다.

- 429 쉼: `claimWake`가 새 집합을 잡을 때 `w.Next`를 `Last+2분` 이상으로만 올리므로 Retry-After 쉼이 새 도착·대기 집합 비움·끄고 켜기에서 남는다. Grok 429(다음 시간 창)도 같은 길로 지켜진다.
- 새 도착 놓침: lease 중에는 대기 집합이 비어도 `Pending`을 지우지 않고, `finishRoutine`·`finishClaude`는 `job.Wake.Pending`만 `Seen`으로 적는다. 호출 중 온 B는 다음 claim에서 `routineFresh`로 울린다. lease 만료 갈래도 한 틱 늦게 같은 결과가 된다.
- 다시 켜기: 5분 재확인 뒤 저장 토큰으로 켜고 `routineSealLost`만 `claude_reregister`로 거부한다. 서버 템플릿과 agents.jsx의 버튼 조건이 같다.
- 송신 차단 규칙: Claude Code 공식 permissions 문서(context7, code.claude.com/docs/en/permissions)상 deny 규칙은 tool-name 위치의 glob을 받으므로 `mcp__*__knowslink_send` 꼴은 유효한 문법이다. 실제 예약 작업 세션 적용은 문서대로 미검증으로 남는다.
- 병렬 호출: 슬롯 4개, 이 루프만 슬롯을 잡으므로 `free` 판정이 안전하고, 같은 agent 중복 호출은 lease와 2분 간격이 막는다. 봉인 AAD `claude:<agent>`, Reseal·sweep 모두 Claude map을 포함한다.

검증: `go test ./internal/relay/ -run 'Routine|Claude' -count=1` 통과(Postgres 통합 시험은 이 환경에서 돌리지 않았다). 실제 claude.ai 호출은 하지 않았다.

## 발견 사항

1. low, `internal/relay/claude_wake.go:81-82` — 끄기·켜기가 호출 중 lease를 지워 그 호출의 결과(429 쉼, 멈춤, 마지막 성공)가 버려진다. 한 번 더 거절받는 정도이고 시간당 상한과 간격은 지켜진다.
2. low, `internal/relay/human_pages.go:38`(agents.jsx 같은 조건) — 401·404·410·redirect 멈춤에도 "다시 켜기"가 보여 확실히 실패할 호출 1회를 쓸 수 있다. 문구는 "다시 등록"을 권한다. 지시서 범위 안이라 후속 후보로만 둔다.
