---
title: RSI-69 검증 보고
status: review
updated: 2026-12-10
owner: web
tasks: [RSI-69]
summary: 플러그인 README·SKILL의 status 네트워크·알림 필드·연결 폴더 문구를 코드와 맞추기
---

# RSI-69 검증 보고

## 변경

- `adapters/README.md` 도구와 결과 절: `knowslink_status`가 네트워크에 접속하지 않는다는 문장을 고쳤다. `state`는 설정만 읽어 정하고(`held`·`synthetic_only`·`trial_configured_unverified`·`public_node_configured_unverified`), 모든 결과에 `version`이 있으며, `public-node`에서는 `me`·`sharedAgent`·`autoReceive`와 relay 연락처 조회 결과 `contacts`를 붙이고 조회 실패 시 `contacts`만 빠진다고 적었다(`mcp-connect.ts` status 핸들러).
- 같은 README 자동 수신 절과 SKILL.md 자동 수신 문단: 알림 data 키에 보낸 쪽 표시 이름 `name`(조회 실패 시 생략)을 더했다(`mcp-events.ts`).
- SKILL.md 연결 문단: 새 `KNOWSLINK_AGENT_FOLDER` 요구를 선택으로 바꾸고 Windows 기본 폴더 `%LOCALAPPDATA%\KnowsLink\<host>-agent` 규칙을 적었다(`defaults.ts`).
- README 기본 폴더 문단의 호스트 목록에 코드에 있는 `orca`를 더했고, Orca 절의 "relay에 연결하지 않고" 문구를 "설정만 읽으므로"로 고쳤다(같은 오해 문구).
- 새 시험 `adapters/src/docs-status-events.test.ts`, `adapters/run-tests.mjs` 목록 한 줄.

## 검증

- 새 시험은 코드 원문에서 알림 data 키, status 상태 문자열·결과 키·`.contacts()` 조회 여부, 기본 폴더 호스트 목록을 읽어 README·SKILL과 대조한다. 문서 쪽 한 곳(README 키·상태·호스트, SKILL 키·호스트)이나 코드 쪽 한 곳(알림 키 추가, 조회 제거, 호스트 추가)을 바꾼 메모리 사본 9개가 모두 실패하는지 같은 시험에서 확인한다.
- Node 22.22.2: `cd adapters; npm test` 26/26 ok, `npm run check` 통과. 기존 시험 무변경.

## 범위 밖으로 둔 것

- `mcp/skills/knowslink/SKILL.md`는 원격 `/mcp` 도구용 별도 문서로 같은 문구의 사본이 아니어서 손대지 않았다.

## 되돌리기

- 이 커밋을 revert하면 된다. 코드 동작은 바뀌지 않았다.
