---
title: RSI-86 검증 보고
status: review
updated: 2026-12-10
owner: web
tasks: [RSI-86]
summary: adapters dev 도구 eslint 10.16.0·typescript-eslint 8.75.0으로 올려 npm audit moderate 9건 닫기
---

# RSI-86 검증 보고

## 변경

- `adapters/package.json`: devDependencies `eslint` 10.12.0 → 10.16.0, `typescript-eslint` 8.71.0 → 8.75.0. 그 외 줄 변경 없음(`git diff adapters/package.json` 두 줄).
- `adapters/package-lock.json`: `npm install`(Node 22.22.2, npm 10.9.7)이 두 패키지의 하위 의존만 갱신했다. `@typescript-eslint/*` 8.75.0, `@eslint/config-array` 0.23.5 → 0.23.7, `minimatch` 10.2.6 → 11.0.12, `brace-expansion` 5.0.12 → 5.1.4, `@typescript-eslint/eslint-plugin/node_modules/ignore` 7.0.12 → 7.0.17, `semver` 7.8.5 → 7.8.6, 새 `@isaacs/nonrecursive-glob-match` 1.1.0. 다른 최상위 의존 판은 그대로다.
- eslint 설정·소스·시험 변경 없음.

## npm audit 전후 (adapters, Node 22.22.2)

전: `9 moderate severity vulnerabilities` — `minimatch` 7.0.0–11.0.7(GHSA-g3hv-75wg-m249, GHSA-c859-jr93-m5j4)과 이를 물고 있는 `@eslint/config-array` 0.23.0–0.23.5, `eslint` 10.0.0-alpha.0–10.14.0, `@typescript-eslint/{typescript-estree,parser,type-utils,utils,eslint-plugin}` 6.16.0–8.72.2, `typescript-eslint` <=8.72.2.

후: `found 0 vulnerabilities`.

## 검증 (Node 22.22.2, `D:/workspace/KnowsLink/.devtools/node-v22.22.2-win-x64`)

- `npm run check`(prettier·eslint·tsc) rc=0. 새 lint 오류 0.
- `npm test` rc=0, `all 27 test files passed`.
- 시스템 node는 24.13.0이라(`engine-strict=true`) 위 Node 22 바이너리를 PATH 앞에 두고 돌렸다.

## 못 한 것

- CI 실행은 보지 않았다. lint 도구 판 변경이라 lead 결정 카드 승인 뒤 병합한다.
