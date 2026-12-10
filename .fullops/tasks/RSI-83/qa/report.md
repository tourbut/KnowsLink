---
title: RSI-83 검증 보고
status: review
updated: 2026-12-10
owner: web
tasks: [RSI-83]
summary: adapters 잠금 파일의 cross-spawn을 7.1.2로 올려 npm audit critical 경고 없애기
---

# RSI-83 검증 보고

## 변경

- `adapters/package-lock.json`의 `node_modules/cross-spawn`만 7.0.6 → 7.1.2(version·resolved·integrity 3줄). `package.json` 무변경, `^7.0.5` 범위 안.
- 방법: `npm update cross-spawn --package-lock-only`(Node 22.22.2 / npm 10.9.7). `npm install cross-spawn@7.1.2 --package-lock-only --no-save`는 잠금 파일을 쓰지 않아 바꿨다. 7.1.2 의존성(`which`·`path-key`·`shebang-command`)은 7.0.6과 같아 다른 항목 변화 없음.
- `git diff --stat`: `adapters/package-lock.json | 6 +++---` 1 file.

## 검증 (Node v22.22.2, `.devtools/node-v22.22.2-win-x64`)

시스템 Node v24.13.0은 engines(`>=22.22.2 <23`)로 `npm ci`가 EBADENGINE이라 포터블 22.22.2를 썼다.

`npm ci` 뒤 `npm audit --omit=dev` 전:

```
cross-spawn  7.0.0 - 7.1.0
Severity: critical
cross-spawn: Command injection on Windows when spawning batch files - https://github.com/advisories/GHSA-ghv9-86vm-4v8m
cross-spawn: Argument injection on Windows via backslashes before a double quote - https://github.com/advisories/GHSA-m6qr-m48x-3xhh
cross-spawn: Command injection on Windows when the command is not a plain program name or path - https://github.com/advisories/GHSA-w3gc-668g-rf8f
node_modules/cross-spawn

1 critical severity vulnerability
```

후(`npm ci` 재실행 뒤): `found 0 vulnerabilities`, exit 0.

- `npm ls cross-spawn`: `@modelcontextprotocol/client@2.4.0 → cross-spawn@7.1.2`, `eslint@10.12.0 → cross-spawn@7.1.2 deduped`.
- `npm run check`: exit 0.
- `npm test`: exit 0, `all 27 test files passed`.

## 배포 묶음

- `dist/plugin.js`(`bundle:plugin`, esbuild `src/mcp.ts`)를 빌드 뒤 검사: `cross-spawn`·`path-key`·`shebang-command` 문자열 0건. 배포 묶음에 cross-spawn은 들지 않는다. 런타임 노출은 `node_modules` 설치 경로(`@modelcontextprotocol/client`)뿐이다.

## 못 한 것

- 실제 Windows 배치 파일 spawn 경로 재현은 하지 않았다(잠금 버전 교체만).
