# SAR-MCP-EVENT-RECV-001-DEV 리뷰 보고

- base: e4c691e5b955ad59debc04664ab2a02e4d25fb40
- head: 7538edeb891036388d779bcb4d25109ffacc6011
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-4c237bfe

## 요약

D105의 병합 전 보안 리뷰다. 원격 `events/stream`(Go 내부 스트림·Rust 셸 통과), 로컬 stdio `events/*`, doorbell 이름 정리·묶음 조회, D05를 읽었다. 연결 코드도 함께 확인했다: `boundedHTTP`, `transaction`, `enterStream`, `eventVersion`, `remotePrincipal`, 셸 `send`·`reply`.

보안 확인 결과:
- 인가: 입장 때 Go가 `remotePrincipal`로 다시 검증한다. 깰 때마다 설치 철회(terminated -32024)와 token 교체·만료(최종 result)를 다시 확인한다.
- 철회 알림: `eventVersion`에 remote 자격 증명이 들어 있어 철회가 NOTIFY를 깨운다.
- 수명: 10분과 token 만료 중 이른 쪽이다.
- payload: arrival만 담는다. cursor·eventId는 해시다. 본문·발신자·ID는 나가지 않으며 통합 시험이 이를 확인한다.
- 셸 경로: 선언한 modern 요청만 스트림으로 간다. 본문은 검증된 RawValue로 조립한다. 내부 비밀 검사 뒤에만 분기한다.
- 미선언·legacy·Go `/mcp`: 응답이 그대로다.
- 로컬 stdio: 2026-07-28 연결에만 handler를 등록한다. 프로세스당 4개이고 취소하면 해제된다.
- doorbell: U+2028·U+2029를 지운다. `contacts()`도 `shownLabel`을 거친다.

high·medium은 없다. lint 기록(2f8c7216, 이후 문서 커밋만 있음)은 product-lint·product-test 통과다.

## 발견 사항

1. low `internal/relay/remote_stream.go:63`: 입장 클로저가 성공한 뒤 commit이 실패해도 agent가 남는다. 그러면 JSON 오류를 쓴 다음에도 Streams 입장 없이 LISTEN 스트림이 이어진다. 셸의 10초 읽기 기한으로 영향은 요청당 약 10초다. textEvents처럼 성공 뒤에만 agent를 채우면 된다.
2. low `internal/relay/text_events.go:67`: 원격 push가 로컬 `/v1/text/events`와 전체 16 상한을 함께 쓴다. 원격 설치 8개면 로컬 자동 수신 스트림이 capacity로 막힌다. 지시서의 "상한은 따로 둔다"와도 어긋난다.

참고(발견 아님): 셸의 graceful shutdown은 열린 SSE를 기다린다. 그래서 mcp 재배포는 stop grace 뒤 강제 종료로 끝나고, 클라이언트는 최종 프레임 없이 다시 연결한다. fast-agent 실기 확인은 하지 않았고, 수동 절차만 남아 있다.

## 결론

accept. low 2건은 운영 배포 전 짧은 후속 수정을 권한다. 1번은 한 줄 수정이다.
