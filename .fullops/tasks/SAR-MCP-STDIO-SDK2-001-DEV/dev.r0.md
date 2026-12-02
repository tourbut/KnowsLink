---
id: handover-dev
title: SAR-MCP-STDIO-SDK2-001-DEV — 로컬 adapter MCP SDK를 2.x로 올리고 structuredContent와 MRTR 승인을 넣는다
status: draft
updated: 2026-12-02
owner: dev
summary: 로컬 adapter MCP SDK를 2.x로 올리고 structuredContent와 MRTR 승인을 넣는다
key: SAR-MCP-STDIO-SDK2-001-DEV
role: dev
goal: 로컬 adapter MCP SDK를 2.x로 올리고 structuredContent와 MRTR 승인을 넣는다
base: c8a9edd01996533359db805b896307033aaa6c76
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-MCP-STDIO-SDK2-001-DEV — 로컬 adapter MCP SDK를 2.x로 올리고 structuredContent와 MRTR 승인을 넣는다

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-02
- From / To: lead(coor) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/`의 `@modelcontextprotocol/sdk` 1.32.0 → 2.x(2026-07-28 지원판) 업그레이드, 그에 따른 `adapters/` 코드·시험 수정, `structuredContent`, Codex 승인 elicitation의 MRTR 전환, D05 갱신.
- 추가 승인이 필요한 행위: SDK 외 새 의존성, 승인 규칙(일회 코드·모델 인자로 승인 불가) 완화, 원격 `/mcp`·Go 변경, 운영 배포.
- 상위 의도: `.fullops/docs/planning/intents/SAR-MCP-SKILLS-SDK-001.md` 범위 2

## 현재 상황과 확인 근거

- 갭 분석 `.fullops/tasks/SAR-MCP-UPGRADE-001/analysis.md` 3순위:
  - Claude Code v2는 stdio에서도 modern(2026-07-28)을 먼저 묻고, 지금은 fallback으로 동작한다.
  - Codex 세션의 form elicitation(서버 주도 요청)은 2026-07-28에서 MRTR(`tools/call`의 `InputRequiredResult`)로 바꿔야 한다(MUST).
  - `requestState`를 쓰면 무결성 보호도 MUST다.
- 승인 코드: `adapters/src/mcp.ts` 58행 근처의 `elicitInput`과 `adapters/src/codex-session.ts`. 소유자가 대화창에 일회 코드를 입력해야 bind·send가 된다(SP-01/05/06). 이 성질은 그대로 지킨다.
- 원격 `/mcp`는 Rust이고 방금 Skills가 병합됐다. 이 과제는 로컬 stdio만 다룬다.

## 적용 기준과 예외

- SDK 2.x 공식 이행 문서와 2026-07-28 스펙(MRTR, `InputRequiredResult`, `requestState`)을 먼저 읽는다. 버전은 정확히 고정한다(lock 포함).
- legacy(2025-11-25 이하) 클라이언트는 지금처럼 동작해야 한다. legacy 경로에서는 기존 elicitation을 유지한다.
- `requestState`에 비밀·코드를 평문으로 넣지 않는다. 무결성은 서버 키 HMAC 등으로 보호하고, 위조·재사용·만료를 거부한다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`, D05 `interface-design.md`(로컬 stdio·dual-era 절)
- `adapters/src/mcp.ts`, `orca-mcp.ts`, `codex-session.ts`와 각 시험, `adapters/package.json`

## 해야 할 일과 파일 소유권

- [ ] 스펙·SDK 확인 메모(보고서에 10줄 안): 2.x의 서버 API 변화, MRTR 흐름, legacy 호환 방식.
- [ ] SDK 2.x로 올리고 빌드·시험을 통과시킨다.
- [ ] 도구 결과에 `structuredContent`를 더한다(텍스트 content는 유지).
- [ ] Codex 승인: modern 클라이언트는 MRTR, legacy는 기존 elicitation. 두 경로 모두 일회 코드가 맞아야만 승인된다. 거절·취소·시간 초과·위조 `requestState`는 승인되지 않는다.
- [ ] 시험: 두 경로의 승인·거절, 위조·재사용 `requestState` 거부, structuredContent 모양. 블랙박스·통합 시험 중 로컬 adapter 관련 회귀를 확인한다. Dots는 대상에서 뺀다.
- [ ] D05 갱신, qa 보고(40줄 안).

## 완료 기준과 검증

- adapters 시험 전체 통과 발췌, `fullops lint --from <base>` 통과.
- Docker를 쓰면 이 과제가 만든 자원만 지운다(범위 없는 `prune` 금지).
- 병합 전 보안 리뷰 1회(lead가 배정).

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 로컬 adapter 배포(설치 파일·버전)가 필요하면 보고서에 방법만 적는다.

## 갱신할 산출물

- D05(로컬 stdio 2026-07-28 절)

## 기대 산출물

- `adapters/` 변경, 시험, D05, qa 보고.

## 제약·협업·후속

- `mcp/`(Rust)와 Go는 건드리지 않는다.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
