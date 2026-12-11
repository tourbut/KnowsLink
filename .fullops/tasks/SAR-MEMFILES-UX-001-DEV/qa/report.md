---
title: SAR-MEMFILES-UX-001-DEV 검증 보고
status: draft
updated: 2026-12-11
owner: dev
tasks: [SAR-MEMFILES-UX-001-DEV]
summary: "memory 도구 응답에 사용량, 파일 이름 거절 이유 표시"
---

# SAR-MEMFILES-UX-001-DEV 검증 보고

설계는 [인터페이스](../../../docs/design-docs/interface-design.md)의 파일·메모리 절이다.

## 바뀐 응답(시험 값)

- `knowslink_memory_save`: `{"id":"…","scope":"user","bytes":9,"usage":{"items":1,"max_items":3,"bytes":9,"max_bytes":24}}`
- `knowslink_memory_list`: `{"memories":[],"untrusted":true,"usage":{"items":2,"max_items":3,"bytes":19,"max_bytes":24}}`
- `search`·`update`·`delete`의 성공 응답에도 같은 `usage`가 있다. 유저의 모든 에이전트 메모리 합계이고 파일은 세지 않는다.
- `knowslink_file_send`에 이름 `../evil.txt`: `{"code":-32602,"message":"File name refused: it contains a path separator; send the file name alone","data":{"reason":"file_name_invalid"}}`

## 선택

- 거절 코드 `file_name_invalid`는 전에도 `data.reason`에 있었다. `message`만 보여 주는 호스트에서 보이지 않았으므로 코드는 두고 `message`만 바꿨다. 이유는 빈 이름·200바이트 초과·경로 구분자·금지 문자·제어 또는 보이지 않는 문자·앞뒤 점과 공백·Windows 예약 이름의 일곱 가지다. 보낸 이름과 서버 정보는 싣지 않는다.
- 사용량은 저장·목록 일을 마친 뒤 웹과 같은 `storageUsage`로 읽는다. 저장이 끝난 뒤 이 조회만 실패하면 오류 대신 `usage`를 뺀다. 오류로 답하면 에이전트가 같은 글을 또 저장하기 때문이다.
- 로컬 adapter의 파일 이름 안내는 그대로다. 파일 경로에서 이름을 얻으므로 이번에 확인된 문제가 없다.

## 검증

| 검사 | 결과 |
|---|---|
| `go test -count=1 -tags integration ./internal/relay -run 'Memory\|File'`(격리 Postgres·Redis) | 통과 |
| `go test -count=1 ./internal/relay ./cmd/...` | 통과 |
| `cd mcp && cargo test --locked` | 19개 통과(`catalog_matches_go` 포함) |

기존 시험의 기대 값은 바꾸지 않았다. `mcp/testdata/catalog.json`은 도구 설명에서 다시 생성했다. Rust `/mcp` 프로세스를 거친 통합 시험은 돌리지 않았다. Rust 쪽은 relay의 오류와 결과를 그대로 넘기고 이번에 도구 설명만 바뀌었다.
