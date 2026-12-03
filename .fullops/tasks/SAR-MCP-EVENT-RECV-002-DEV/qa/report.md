---
title: SAR-MCP-EVENT-RECV-002-DEV QA 보고 (lite)
status: draft
updated: 2026-12-03
owner: dev
summary: Events 리뷰 low 2건 수정 검증
---

# SAR-MCP-EVENT-RECV-002-DEV QA 보고 (lite)

## 변경
- low 1 `remote_stream.go`: 입장 클로저는 agent를 반환값으로만 넘긴다. transaction이 성공한 뒤에만 agent를 채운다(textEvents와 같음). 저장·commit이 실패하면 JSON 오류만 쓰고 끝난다.
- low 2 `text_events.go`: `eventStream.Remote`(omitempty)를 더하고 `enterStream(..., remote)`가 원격 입장을 8개(`remoteStreamLimit`)로 따로 막는다. 전체 16·agent당 2는 그대로라 LISTEN 전용 연결 상한도 16 그대로다. 원격이 가득 차도 로컬 몫이 8개 이상 남는다.
- 문서: interface-design(Events 상한), data-model(`Streams` 필드).

## 시험 (통과)
- `go test ./cmd/... ./internal/...` 통과. 새 단위 시험 `TestRemoteStreamsLeaveLocalBudget`: 원격 8개 뒤 9번째 원격 `capacity`, 로컬 8개 입장, 17번째 `capacity`.
- 통합(임시 Postgres 17·Redis 8 컨테이너, 끝난 뒤 삭제): `go test -tags=integration ./internal/relay -run 'TestInternalEventStream|TestInternalMCPAPI|TestMCPBlackbox|TestTextEvent|Remote|Stream'` → `ok 25.067s`.
- 새 통합 시험 `TestInternalEventStreamCommitFailure`: `Streams`가 든 저장만 거절하는 임시 trigger로 클로저 성공 뒤 저장 실패를 만든다. 수정 전 코드에서는 실패했다(오류 JSON 뒤 `data:` 프레임이 이어지고 5초 읽기 기한 초과). 수정 뒤 통과(0.05s).
