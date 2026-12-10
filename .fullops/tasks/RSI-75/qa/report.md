---
title: RSI-75 검증 보고
status: review
updated: 2026-12-10
owner: web
tasks: [RSI-75]
summary: Orca 플러그인이 대기 집합이 줄 때 새 도착으로 세지 않게
---

# RSI-75 검증 보고

## 변경

- relay `internal/relay/text_events.go`: 새 opt-in 헤더 `X-Knowslink-Arrival-Marks: 1`과 `markedArrivalFrame`을 더했다. 기존 `arrivalFrame`은 바꾸지 않았다. 헤더가 있으면 arrival 프레임의 data 줄(`{"queue":"<16 hex>"}`) 뒤에 SSE 필드 줄 `queued: <ID마다 sha256 앞 4바이트 hex, 정렬, 쉼표>`를 더한다. ID 원문은 싣지 않는다. 대기가 256건을 넘으면 이 줄을 빼서 플러그인의 4096바이트 버퍼 안에 머문다. arrival 전송 조건(`pending != "" && pending != last`)은 바꾸지 않았다.
- worker `orca-plugin/src/worker.ts`: 두 헤더를 함께 보낸다. `queued:` 줄이 있으면 저장한 목록에 없는 mark가 하나라도 있을 때만 센다. 목록은 늘 새 값으로 저장한다. 줄이 없으면 기존 digest 규칙을 그대로 쓴다.
- 문서: `orca-plugin/README.md` 중복 거르기 절과 `.fullops/docs/design-docs/interface-design.md`의 `/v1/text/events` 계약에 새 헤더와 줄을 적었다.

## 스스로 정한 선택

- data JSON에 필드를 더하지 않고 별도 SSE 필드 줄로 실었다. 배포된 플러그인 0.2.1은 data 줄을 `^data: ?\{"queue":"([0-9a-f]{16})"\}$`로 정확히 맞춘다. JSON에 필드를 더하면 그 플러그인은 digest를 잃고 다시 알림을 모두 세게 된다. SSE 명세상 모르는 필드는 무시된다.
- 새 헤더로 opt-in을 나눴다. 기존 시험 `TestArrivalFrameQueueDigest`가 queue 프레임 길이를 정확히 단언하고, 통합 시험도 queue 프레임을 바이트 그대로 비교한다. 기존 시험 본문을 고치지 않으려면 `queue` 헤더만 보낸 클라이언트의 프레임이 그대로여야 한다. 옛 relay는 `X-Knowslink-Arrival`을 `"queue"`와 정확히 비교하므로 같은 헤더에 값을 더할 수 없어 헤더를 하나 더 뒀다.
- 되돌리기: 이 커밋을 revert하면 된다. 저장소 키 `marks`가 플러그인 storage에 남아도 옛 코드는 읽지 않는다.

## 호환 근거

- 옛 relay + 새 worker: 옛 relay는 `X-Knowslink-Arrival-Marks`를 읽지 않고 `queue` 헤더만 보고 기존 프레임을 보낸다. `queued:` 줄이 없으니 worker는 `marks`가 undefined이고 `else if (queue && queue === known)` 분기, 곧 기존 digest 규칙을 탄다. 새 시험의 마지막 단계(줄 없는 프레임: 같은 digest는 세지 않고 새 digest는 셈)와 무변경 기존 시험 `a queue repeated on each new stream counts once…`가 이 경로를 확인한다.
- 새 relay + 옛 worker(0.2.1): 옛 worker는 marks 헤더를 보내지 않으므로 `frame`이 `arrivalFrame(pending, queue)` 그대로다. 기존 Go 시험 무변경 통과로 확인.
- relay 변경은 운영 배포 전까지 효과가 없다. 운영 relay는 옛 코드라 위 첫 경우와 같다.

## 검증

- `go test ./internal/relay/... -count=1`: ok. 새 시험 `TestMarkedArrivalFrame`(정렬된 mark 줄과 기존 queue 데이터가 함께 있음, ID 원문 없음, 257건이면 digest 프레임으로 돌아감) 포함. DB가 필요한 통합 시험은 이 환경에서 건너뛰었을 수 있다.
- `orca plugin test . --json`(orca-plugin): 10/10 통과. 새 최상위 시험 `with marks only an unseen message counts…`: marks 헤더 `1` 전송, {a,b} 뒤 {b} 세지 않음, 같은 목록 반복 세지 않음, {b} 뒤 {b,c} 셈, 줄 없는 프레임은 옛 규칙.
- 못 한 것: 실제 Postgres 통합 시험에서 marks 헤더 경로, 실제 Orca에서의 수동 확인.

## 검토 필요

- 기존 시험 함수 본문은 고치지 않았다. 기존 시험 파일도 바꾸지 않았다. 새 시험은 `internal/relay/text_events_marks_test.go`, `orca-plugin/src/worker.marks.test.ts` 새 파일에 있다(worker 쪽은 loopback 서버를 자체로 둔다).
