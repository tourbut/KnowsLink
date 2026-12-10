---
title: RSI-66 검증 보고
status: draft
updated: 2026-12-10
owner: web
tasks: [RSI-66]
summary: knowslink_status에 실행 중인 플러그인 판 보이기
---

# RSI-66 검증 보고

## 방법

- 판 글자는 `adapters/src/mcp.ts`의 `const info = { name: "knowslink", version: "0.1.8" }` 한 곳. `new McpServer(info, …)`와 `registerConnectTools(s, info.version)`이 같은 객체를 쓴다. 순환 import 없음(인자로 전달), RSI-60 시험이 찾는 글자 꼴 유지.
- `knowslink_status`: held·trial·synthetic은 `{ ...status(state), version }`, public-node는 `base` 뒤에 `version`. 기존 필드 변경·삭제 없음. description에 `version: the running plugin version` 구절 추가.
- README 재시작 확인 절에 "`version`이 설치한 판인지" 한 구절.

## 시험 (Node 24.13.0 로컬; 22.22.2는 이 기계에 없음)

새 `adapters/src/status-version.test.ts`: 번들 `dist/plugin.js`를 4개 모드로 띄워 status의 `state`와 `version == .claude-plugin/plugin.json version`, `structuredContent` 일치를 확인. public-node는 폴더 없음·`KNOWSLINK_AUTO_RECEIVE=off`로 relay 없이 돈다(연결 폴더가 있는 `me`/`contacts` 경로는 같은 return이라 따로 돌리지 않음).

```
--- ok dist/status-version.test.js (2s)
knowslink_status reports version 0.1.8 in 4 modes
plugin version 0.1.8 matches in 7 files; each of 14 changed spots is reported
all 24 test files passed
npm run check: exit 0
```
