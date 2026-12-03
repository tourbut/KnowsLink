# SAR-RECV-SENDER-NAME-001-DEV 리뷰 보고

- base: 9972be6da741cb5eff85e358f9f1937cb798694b
- head: 958c64800aac24fae2fd5faacb76f5cc9400868a
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-31538080

## 요약

수정분 보안 리뷰 재실행. base..head 전체(adapters text·orca·orca-mcp·mcp, 시험 4개, relay http·human·remote_tools·remote_mcp, Rust catalog, D05)를 읽었다. 이전 리뷰(f7cd4ca) 4건은 모두 고쳐졌다.

- 1번(medium, 수신자 바꿔치기): 로컬 `resolvePeer`가 `AGENT.test(to)`면 이름을 찾지 않고, 원격도 `agentPattern`이 맞으면 `remotePeer`를 건너뛴다. 두 쪽 시험에 'ID 모양 이름의 짝' 경우가 있다.
- 2번(medium, 1+N 요청): `GET /v1/contacts?names=1` 한 번으로 바뀌었다. relay는 `remoteContacts`(같은 `authority` 규칙)를 쓴다.
- 3번(low, 문서): D05 표에 로컬 자리표시 이름이 적혔다.
- 4번(low, 원격 이름 정리): Go `shownName`이 생겨 원격 contacts·senders·이름 비교에 쓰인다. U+200B 시험이 있다.

서명·인가·발송은 id만 쓴다. 후보 목록은 승인된 짝만 담는다. `go test ./internal/relay -run Remote` 통과. adapters 시험은 읽기 전용 사본이라 돌리지 않고 코드로 확인했다. lint.json은 product-lint 통과다.

## 발견 사항

1. low security `adapters/src/orca.ts:149` — U+2028·U+2029는 validName·shownLabel·shownName 어디에서도 빠지지 않는다. JSON.stringify도 escape하지 않아 doorbell From 줄에 줄 구분 문자가 그대로 들어간다. 따옴표 안이고 40자 이하라 영향은 작다. 정리 규칙에서 Zl·Zp를 빼고 시험에 더한다.
2. low performance `adapters/src/orca.ts:197` — doorbell과 MCP 알림이 메시지마다 `/v1/contacts/{agent}`를 따로 묻는다(같은 보낸 쪽도 다시). 지금 규모에서는 문제 아니다.

## 결론

accept. high 0, medium 0. 두 low는 후속으로 둘 수 있다.
