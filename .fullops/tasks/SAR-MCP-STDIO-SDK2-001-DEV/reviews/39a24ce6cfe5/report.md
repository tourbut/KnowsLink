# SAR-MCP-STDIO-SDK2-001-DEV 리뷰 보고

- base: e25397f03dc37cb9ba9531af6f9135ffde24ff44
- head: 39a24ce6cfe5aab96d9265f0d24b8cc391e64527
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-71e5b2ba

## 요약

`@modelcontextprotocol/sdk` 1.32.0을 `server`·`client` 2.4.0(lock 고정, integrity 포함)으로 바꾸고, `serveStdio(factory)`로 두 era를 연결마다 고정하며, 도구 결과에 `structuredContent`를 더하고, Codex 소유자 승인을 MRTR(`input_required`)로 옮겼다. legacy는 SDK legacy shim이 같은 `elicitation/create`를 보낸다.

보안 성질(브리프 기준)을 SDK 2.4.0 소스와 대조해 확인했다.

- 일회 코드는 프로세스 메모리에만 있고 `requestState`에는 임의 nonce만 들어간다. 프로세스별 32바이트 키 HMAC(`createRequestStateCodec`, TTL 300초)를 `requestState.verify`에 두어 위조·변조·만료는 handler 전에 `-32602`다.
- nonce는 판정 전에 지워 한 번만 쓰인다. 만료, 질문(도구·본문) 불일치, `action!=="accept"`, 틀린 코드는 모두 승인이 아니다. 모델 인자(`confirmed`)는 여전히 승인이 아니고, `inputResponses`는 프로토콜 계층이라 모델이 넣을 수 없다.
- elicitation 미선언 클라이언트는 era별 capability(modern은 envelope, legacy는 `getClientCapabilities`)로 걸러 승인 불가다.
- `binding`이 라운드 사이에 풀려 두 번째 대화상자가 열릴 수 있으나, 2라운드 bind는 `this.auto`·`binding`으로 직렬화돼 수신기는 하나뿐이다(D05에 기록됨).
- 수신 정지는 인스턴스 `onclose`에서 stdin `end/close`로 옮겨 탐색 인스턴스 폐기가 수신을 끊지 않는다. `startAuto`는 factory마다 불려도 `auto` 이중 확인으로 한 번만 시작한다.
- 문서(D05·tech-stack)는 구현과 맞는다. 클라이언트 import·`callTool` 인자 변경도 정합하다.

## 발견 사항

- medium `adapters/src/mcp.ts:50-63`: modern era에서 자동 수신 `notifications/message` 도착이 시험되지 않았다. modern을 먼저 묻는 호스트는 이제 modern에 고정되는데, 시험 클라이언트 기본값이 legacy라 알림 시험은 legacy만 덮는다. 데이터 손실은 없으나(inbox 보존) 알림이 무시될 수 있다. modern pin 알림 시험 후속을 권한다.
- low `adapters/src/mcp.ts:85-101`: 재진입 때 질문을 다시 만들어 비교하므로, 라운드 사이 contact 조회 실패나 lock 변화가 맞는 코드를 거절로 만든다. 안전 방향 실패다.

## 결론

accept. high 0. 승인 보안 성질은 유지되고, medium 1건은 병합을 막지 않는 미검증 회귀 위험으로 후속 시험을 권한다.
