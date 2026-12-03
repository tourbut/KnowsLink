---
title: SAR-PEER-NAME-EVENTS-FIX-002-DEV 검증 보고
status: draft
updated: 2026-12-03
owner: dev
summary: "생성 ID 형식 이름 거절·해석 제외, contacts 실패 시 ID 발송, abort 리스너 누적 수정 검증"
---

# SAR-PEER-NAME-EVENTS-FIX-002-DEV 검증 보고 (lite)

## 변경
- medium: `validName`이 보이는 글자(`shownName`)가 `^agent_[0-9a-f]{22}$`인 이름을 거절한다. `U+200B` 같은 형식 문자를 끼워도 같다. `nameRefusal`은 전용 문구를 준다(EN 사전·web dict 추가). 모든 이름 설정 경로(내 이름·에이전트 이름·추가·device·remote)가 `validName`을 쓴다.
- medium 이중 방어: `remotePeer`(Go)와 `resolvePeer`(TS)는 생성 ID 형식 입력을 이름으로 풀지 않는다. 이미 저장된 그런 이름은 바꾸지 않는다.
- low: `resolvePeer`는 contacts 조회가 실패하면 생성 ID 형식 입력을 그대로 보낸다(relay가 인가). 그 밖의 입력은 조회 오류를 그대로 알린다. 소문자 이름(`coder`)도 `AGENT` 모양이라 fallback 기준을 생성 ID 형식으로 좁혔다.
- low: `mcp.ts` 재연결 대기를 `timers/promises` `setTimeout`(signal, ref:false)으로 바꿨다. 대기가 끝나면 Node가 abort 리스너를 뗀다.
- D05 `interface-design.md`, `module-design.md` `nameRefusal` 행 갱신.

## 시험
| 항목 | 위치 | 결과 |
|---|---|---|
| 생성 ID 형식 이름(형식 문자 포함) 설정 거절, 전용 문구 | `human_test.go` `TestHumanNamesAndIdentity` | 통과 |
| 그런 이름의 짝(agent_c)이 있어도 그 ID로 보낸 글이 짝에게 가지 않음(미승인 ID라 거절) | `remote_test.go`, `orca.test.ts`(agent_g) | 통과 |
| contacts 실패: 생성 ID 발송은 그대로, 이름(`코디`)은 오류 | `orca.test.ts` | 통과 |
| 리스너 수: 같은 호출 100회 뒤 abort 리스너 0(이전 방식 100), abort로 즉시 깸 | scratch `getEventListeners` 확인(저장소 시험 없음) | 통과 |
- 명령: `go test ./internal/relay`(ok), `cd adapters && npm test`(14개 PASS), web dict는 `KL_WEB_DICT=write go test ./internal/relay -run TestWebDictionary`로 생성.

## 운영의 기존 이름 수 세기(읽기 전용, 실행하지 않음)
잠금 없는 일반 SELECT다(`FOR UPDATE` 없음). 형식 문자 제거는 근사치다.

```sql
SELECT k.kind, count(*) FROM relay_state s,
  LATERAL (SELECT 'agent' AS kind, value->>'Name' AS name FROM json_each(s.state->'Agents')
           UNION ALL SELECT 'connection', value->>'Name' FROM json_each(s.state->'Connections')) k
WHERE s.singleton AND btrim(regexp_replace(k.name, '[​-‏⁠-⁯﻿]', '', 'g')) ~ '^agent_[0-9a-f]{22}$'
GROUP BY k.kind;
```
- 0이 아니어도 해석 규칙이 막으므로 데이터는 바꾸지 않는다. 그런 이름은 다음 저장 때 거절 문구가 나온다.

## 운영 반영 범위(이 과제에서 하지 않음)
- relay(Go) 재배포, 로컬 adapter 재게시·재설치.
