---
title: RSI-71 검증 보고
status: review
updated: 2026-12-10
owner: web
tasks: [RSI-71]
summary: text.ts에서 이벤트 수신(listen·SSE)을 새 모듈로 떼어 내기(동작 무변경)
---

# RSI-71 검증 보고

## 변경

- `adapters/src/text.ts` 533줄 → 478줄, 새 `adapters/src/text-events.ts` 62줄.
- 옮긴 것: `TextTransport.listen`의 `openEvents` 뒤 본문 전체(오류 응답 `relayHttpError`, content-type 확인, SSE frame 읽기·상한·abort)를 `readArrivalStream(response, onSignal, signal)`로 옮겼다. `listen`은 같은 시그니처로 `return readArrivalStream(await this.openEvents(signal), onSignal, signal)` 한 줄이다.
- 새 공개 이름: `readArrivalStream`(text-events.ts에서만 export). 기존 공개 이름은 옮기지 않아 `text.ts` 재수출은 필요 없다. `text.ts`의 `relayHttpError` import는 쓰는 곳이 없어 뺐다.
- 줄 이동 외 변경: 들여쓰기 2칸 감소, prettier가 content-type `if`를 한 줄로 합침. 오류 문구·상한·로직은 그대로다.

## 검사 (Node 22.22.2, `.devtools/node-v22.22.2-win-x64`)

- `cd adapters; npm run check` exit 0, `npm test` "all 26 test files passed"(시스템 Node 24에서도 같음).
- `python scripts/package_plugin.py --verify` exit 0: `extracted standalone MCP test exit=0` 5줄, `preparation/private-folder boundaries PASS` 3줄. `dist/plugin.js` 묶음에 `readArrivalStream`이 들어 있다(esbuild 단일 파일).
- `git diff --stat`에 시험 파일 없음.

## lint 재실행 메모

- 0684ed91 첫 lint에서 `dist/inbox.test.js` 한 번 실패: `assert(Date.parse(status.nextPollAt) - Date.now() > 10000)`(inbox.test.ts:264, HTTP 500 backoff 시각). poll 경로라 SSE와 무관하고, 같은 커밋 재실행은 통과(ERROR 0). 부하 때 타이밍 flake로 본다.
