---
title: RSI-74 검증 보고
status: review
updated: 2026-12-10
owner: web
tasks: [RSI-74]
summary: Inbox 저장 실패 때 임시 파일을 지워 다음 시도에서 저장되게
---

# RSI-74 검증 보고

## 변경

- `adapters/src/inbox.ts` `Inbox.store`: 쓰기·sync·close·rename 중 실패하면 `<id>.json.<pid>.tmp`를 지우고(지우기 실패는 무시) 원래 오류를 다시 던진다. 성공 경로·반환값(이미 있으면 false)·ACK 순서·prune 규칙은 그대로.
- 새 시험 `adapters/src/inbox-retry.test.ts`, `adapters/run-tests.mjs` 목록에 `inbox-retry` 한 줄.
- 이음매: 코드 이음매를 추가하지 않았다. 기존 `inbox-files.test.ts`처럼 `mock.method(fs, "rename")` + `syncBuiltinESMExports()`로 rename 첫 호출만 EPERM을 던지게 했다.

## 검증

- 새 시험: 첫 store가 EPERM으로 거부되고 inbox 폴더가 비어 있음(tmp 없음) → 같은 메시지 재store가 true, 폴더에 `<id>.json`만 남음.
- `cd adapters; npm run check` 통과, `npm test` 25개 파일 전부 통과(기존 inbox·inbox-files 포함).
- 못 한 것: 로컬 Node가 v24.13.0이라 Node 22.22.2로는 돌리지 않았다(22 설치본 없음). 수정 전 코드에서 새 시험이 실패하는지는 따로 돌리지 않았다(수정 전에는 tmp가 남아 첫 `readdir` 단언에서 실패하는 구조).
