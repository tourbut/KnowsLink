# SAR-RECV-SENDER-NAME-001-DEV 리뷰 보고

- base: c5387d38f1001a0cb5af6afc95352ab4f21a00ff
- head: f7cd4caced24b96bb92686d4c69d152c38be0ec3
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-9061c418

## 요약

보안 초점(untrusted 이름 표시·이름 해석)으로 adapters(text·orca·orca-mcp·mcp), relay 원격 도구, Rust catalog, D05 변경을 읽었다. 서명 봉투·인가는 id만 쓴다. doorbell 이름은 shownLabel 정리 뒤 JSON 따옴표로 한 줄에 들어가 줄·지시 주입이 막힌다. 원격 receive의 senders는 authority 또는 자기 자신일 때만 이름을 준다. `go test ./internal/relay -run Remote` 통과. adapters 시험은 읽기 전용 사본이라 빌드하지 않고 orca.test.ts 경우를 읽어 확인했다.

## 발견 사항

1. medium security `adapters/src/text.ts:254` — 로컬 resolvePeer가 이름 비교를 ID 모양 검사보다 먼저 한다. 승인된 짝이 이름을 다른 agent ID 문자열('agent_x')로 바꾸면, 지금 보낼 수 없는 agent_x로 보낸 글이 relay 거절 대신 그 짝에게 서명·발송된다. 원격은 존재하는 ID면 이름을 찾지 않아 안전하다. 수정: ID 모양이면 이름 해석을 건너뛴다(원격도 같은 규칙), 시험 추가.
2. medium performance `adapters/src/text.ts:238` — contacts()가 1+N(최대 101) relay 요청을 동시에 보내고, 각 요청은 전역 행 잠금 트랜잭션이다. 로컬 status 호출마다, 이름 보내기마다(2+N) 일어나 슬롯을 채우고 다른 요청을 unavailable로 만들 수 있다. 실패한 이름 조회는 빈 이름이 되어 해석이 peer_not_found로 틀어진다.
3. low documentation `interface-design.md:101` — 로컬은 이름 없는 agent에 relay 자리표시 '이름 없는 에이전트 (<short>)'를 받아 peer·From 줄에 넣는다. D05의 '없음'과 원격 모양과 다르다.
4. low security `internal/relay/remote_tools.go:48` — 원격은 a.Name 원문을 비교·출력한다. Cf·Default_Ignorable 문자는 validName을 통과해 로컬 shownLabel 정리와 어긋난다.

## 결론

reject. 1번은 이 변경이 만든 수신자 바꿔치기 경로라 병합 전에 고친다(한 줄 수정 + 시험). 2번은 같은 라운드에서 목록 조회를 한 번으로 줄이는 것을 권한다. 3·4번은 후속으로 둘 수 있다. high 0.
