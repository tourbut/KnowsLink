---
title: RSI-60 검증 보고
status: draft
updated: 2026-12-10
owner: ops
tasks: [RSI-60]
summary: 플러그인 버전 표기 8곳이 어긋나면 실패하는 대조 시험 더하기
---

# RSI-60 검증 보고

## 변경

- [adapters/src/plugin-version.test.ts](../../../../adapters/src/plugin-version.test.ts) 새 시험, `adapters/run-tests.mjs` 목록 한 줄. 버전 값·기존 시험·릴리스 절차·스크립트는 바꾸지 않았다. export 추가 없음(`mcp.ts`는 소스 글자로 읽는다).
- 기준: claude `plugin.json`의 `version`. 대조 7파일: codex·cursor·grok `plugin.json`, `manifest.json`, `mcp.ts` `serverInfo`, `adapters/README.md`, `docs/hosts.md`.
- README 대조 자리: `/install/<판>/` URL, "현재 버전은", validate·list 기대 출력의 `version`. hosts.md: `/install/<판>/` URL, "<판>이/가 현재 설치기 버전". 괄호 안 직전 공개 판은 뺀다.

## 검증 (Node v22.22.2, Windows)

- `npm test` 종료 0: `all 21 test files passed`.
- `npm run check`(format:check·lint·typecheck) 종료 0.
- 새 시험 출력: `plugin version 0.1.7 matches in 7 files; each of 14 changed spots is reported`
- 실패 확인: 시험 안에서 14개 자리를 하나씩 `999.0.0`으로 바꾼 메모리 사본이 해당 파일 한 건으로 보고되는지 단언한다. 실제 파일은 바꾸지 않는다.

## 대조하지 않는 것

- hosts.md의 "<판> 명령을 한 번 다시 실행", "`<판>`은 고정 버전" 같은 설명 문장.
- 대조 자리의 문구가 바뀌면 `no match`로 실패한다. 그때 시험의 패턴을 고친다.
