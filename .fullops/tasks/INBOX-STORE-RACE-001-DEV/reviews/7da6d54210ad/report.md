# INBOX-STORE-RACE-001-DEV 리뷰 보고

- base: d667eccddf1e6846d1e98110f08c39bcf0af4158
- head: 7da6d54210ad81469d38fb22d3f5add4de6ab066
- snapshot: D:/workspace/.fullops-review-6e9b7f1d

## 요약

`Inbox.store`가 같은 파일 경로의 진행 중 저장을 모듈 전역 `Map`에 두고, 뒤에 온 같은 id 저장은 첫 쓰기를 기다려 `false`를 받거나 그 실패를 그대로 다시 던진다. 근본을 `store` 한 곳에서 고쳤고 부르는 곳은 바꾸지 않았다. 시험 4가지를 `inbox-retry.test.ts`에 더했다.

검증(임시 폴더만 사용, 산출물 `D:/workspace/KnowsLink/.devtools/inbox-store-race/review-7da6d542/`): esbuild로 시험을 묶어 head 코드로 20번 실행 실패 0. base의 `inbox.ts`로 바꿔 묶으면 새 시험이 `EEXIST ... .json.<pid>.tmp`로 실패한다(exit 1). 기존 단언과 제한 시간은 바뀌지 않았고, 기존 절에 `take()` 단언 하나가 더해졌을 뿐이다.

## 발견 사항

high 0, medium 0, low 2.

1. low `inbox.ts:33-41` 첫 쓰기 거절 뒤 finally가 Map을 지우기 전의 마이크로태스크 틈에 온 같은 id 저장은 낡은 거절을 받는다. ACK하지 않으므로 잃지 않고 다음 lease에 다시 저장된다. 기록만.
2. low `inbox.ts:34` 기다리는 쪽에 제한 시간이 없어 첫 쓰기가 멈추면 같은 id 뒤 저장도 묶인다. relay pull이 이미 serial이라 실질적으로 나빠지지 않는다. 기록만.

## 결론

accept.

## lead가 꼭 보라고 한 것

1. 메시지를 잃는 길: 기다리는 쪽은 `running.then(() => false)`라 첫 쓰기가 끝나(rename 완료) 디스크에 `.json`이 있거나 이미 `take()`가 `.read`로 옮긴 뒤에만 `false`를 받는다. 첫 쓰기가 실패하면 같은 거절을 받아 `text.ts:293`에서 persist/ACK 전에 던지므로 ACK하지 않는다. 프로세스가 중간에 끝나면 아무도 ACK하지 않아 relay가 다시 준다. 잃는 길 없음.
2. 두 번 보이거나 알리는 길: `true`를 쓰는 곳은 `AutoReceiver.tick`(`inbox.ts:255`)뿐이고 첫 쓰기만 `true`다. `mcp-text.ts`, `orca.ts`, `text.ts`는 반환값을 쓰지 않고 `take()`로 보여 준다. 같은 프로세스의 뒤 저장은 쓰지 않으므로 늦은 rename이 읽힌 `.json`을 되살리지 않는다. 시험 (1)(2)가 이를 확인한다.
3. `Map` 열쇠: 열쇠는 `join(folder, "inbox", id.json)`이다. 한 프로세스에서 폴더는 `KNOWSLINK_AGENT_FOLDER`(mcp-receive, mcp-text) 또는 codex 호스트일 때 세션의 `this.folder` 하나이며, mcp-text는 가능하면 이미 연 `inbox` 객체를 다시 쓴다. codex 호스트는 mcp 자동 받기를 켜지 않는다. 같은 프로세스에서 다른 글자로 같은 폴더를 여는 실제 길은 찾지 못했다. id는 `MESSAGE_ID`가 소문자만 허용해 대소문자 차이도 없다.
4. unhandled rejection: `run`은 첫 호출이 `await`하고, 뒤 호출은 `.then`으로 만든 약속을 돌려받아 각자 처리한다. Map은 finally에서 늘 지워진다. 끝나지 않는 쓰기는 발견 2.
5. 새 시험은 base 코드에서 실패하고 head에서 20번 통과한다(위 요약).
6. 다른 프로세스끼리의 틈: pid별 tmp라 두 프로세스가 같은 id에 모두 `true`를 낼 수 있는 것은 전과 같다. relay가 lease 만료 전에는 같은 id를 다시 주지 않아 저장이 lease 시간보다 느릴 때만 겹치고, 막으려면 파일 잠금 같은 큰 변경이 필요하며, 이번 변경은 프로세스 사이 동작을 바꾸지 않는다. 판단에 동의한다.
