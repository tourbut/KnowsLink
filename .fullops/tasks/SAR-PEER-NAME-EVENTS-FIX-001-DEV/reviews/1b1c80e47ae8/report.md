# SAR-PEER-NAME-EVENTS-FIX-001-DEV 리뷰 보고

- base: f3e1702cd9e6523b27856cb4381aab1ab6adc9ab
- head: 1b1c80e47ae86aebb321198db8dec57cee12c220
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-9cf04dfe

## 요약

이름 해석(TS `resolvePeer`, Go `remotePeer`)과 자동 수신 off일 때 Events 도착 신호(`mcp.ts` `signalArrivals`)를 보안 관점으로 읽었다. 두 구현은 같은 세 단계 규칙이다. 승인된 짝의 ID를 이름보다 먼저 보므로 지난 리뷰가 막은 오발송(짝 이름 = 다른 짝 ID)은 생기지 않는다. 시험도 이를 보인다. Events 경로는 pull·저장·announce를 하지 않고 도착 신호만 보낸다. 마지막 구독 해제, 자동 수신 시작, stdin 종료 때 relay 스트림을 닫는다. 컨트롤러 교체 경쟁(`signals === c`)도 안전하다. D05 갱신은 구현과 맞는다. 단, 아래 1번 범위는 빠져 있다. `go test ./internal/relay -run TestRemoteSenderNamesAndSendByName` 재실행 통과, 제품 lint 통과(lint.json).

## 발견 사항

1. medium(security) `adapters/src/text.ts:257`, `internal/relay/remote_tools.go:48`: 승인된 짝이 이름을 철회됐거나 아직 승인되지 않은 agent의 ID(agent_+22hex, 28자, validName 허용)로 바꿀 수 있다. 그러면 그 ID로 보낸 글이 403 대신 그 짝에게 간다. 지시된 순서 그대로이고, 공격자는 이미 승인된 짝이어야 하며 대상 ID도 알아야 한다. 그래서 차단하지 않는다. 생성 ID 형식 이름을 거절하거나 Go에서 실존 agent ID를 ID로 취급하는 후속을 권한다.
2. low `adapters/src/text.ts:258`: 모든 발송이 contacts 조회 성공에 묶인다. 조회가 실패하면 ID 발송도 막힌다. 실패하면 ID 모양 입력은 그대로 통과시키는 것을 권한다.
3. low `adapters/src/mcp.ts:192`: 재연결마다 abort 리스너가 쌓인다. 시간당 약 60개이고 MaxListeners 경고가 난다. 타이머가 끝나면 리스너를 떼는 것을 권한다.

## 결론

accept. high 0. medium 1은 후속 과제로 다룬다.
