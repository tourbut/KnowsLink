---
title: SAR-MCP-SKILLS-SDK-001 — MCP Skills(원격) + 로컬 SDK 2.x
status: draft
updated: 2026-12-02
owner: coor
summary: 원격 MCP Skills와 로컬 SDK 2.x 묶음 계획
---

# SAR-MCP-SKILLS-SDK-001 — MCP Skills(원격) + 로컬 SDK 2.x

- 요청: 쿠어 msg_a4f5c250a8e1(2026-12-02, 주인 결정). 근거: [SAR-MCP-UPGRADE-001 갭 분석](../../../tasks/SAR-MCP-UPGRADE-001/analysis.md) 우선순위 2·3.
- 승인: 주인 결정으로 착수 승인. 운영 배포는 과제마다 따로 주인 승인.

## 범위

1. **SAR-MCP-SKILLS-001-DEV (dev, 먼저)**: 원격 `/mcp`(Rust `mcp/`)에 Skills extension(SEP-2640, `io.modelcontextprotocol/skills`)을 더한다.
   - 서버가 KnowsLink 사용법, 본문은 untrusted, 발송 규칙을 스킬로 배포해 Grok Bot 수동 지시를 대체한다.
   - 필요한 것: extension 광고, `resources` capability, `skills/list`·`skills/get`·`resources/read`.
   - 광고하지 않는 클라이언트는 지금 동작 그대로다. 인가 서버·토큰 인증은 Go 그대로 두고, Go 쪽 변경은 필요할 때만 내부 API 범위 안에서 한다.
2. **SAR-MCP-STDIO-SDK2-001-DEV (dev, Skills 병합 뒤)**: 로컬 adapter `@modelcontextprotocol/sdk` 1.32.0 → 2.x(2026-07-28).
   - `structuredContent`를 더한다.
   - Codex form elicitation을 MRTR(`InputRequiredResult`)로 바꾼다(2026-07-28 MUST). `requestState`를 쓰면 무결성 보호도 한다.
   - legacy 클라이언트 fallback은 유지한다.

## 공통 완료 조건

- 과제마다 보안 리뷰 1회.
- 블랙박스 호환 시험을 통과한다(`mcp_blackbox_integration_test.go`, 로컬은 adapters 시험). Dots는 시험 대상에서 뺀다.
- Docker 정리는 과제가 만든 자원만 한다. 범위 없는 `prune`은 금지다.
- 운영 배포는 스크립트 + sha256 + 주인 실행이다(ops 별도 과제).

## 순서와 이유

Skills → SDK 2.x 순서로, 같은 dev worktree에서 차례로 한다. 두 과제의 파일(`mcp/` 대 `adapters/`)은 겹치지 않는다. 하지만 dev 역할이 하나라 병렬로 하려면 역할을 하나 더 만들어야 한다. Skills가 주인 우선순위 2순위이고, Grok Bot 지시를 대체해 효과가 바로 보인다.

## 위험

- **스펙 성숙도:** Skills는 SEP Final이지만 문서는 beta다. 클라이언트 지원은 Claude Code beta만 확인됐고, Grok Bot은 확인되지 않았다. 지원하지 않으면 효과가 없고 해도 없다.
- **rmcp 버전:** rmcp =3.12.0에 skills 타입이 없을 수 있다. 그러면 모델 타입을 직접 정의한다. rmcp 업그레이드는 별도 과제다.
- **SDK 2.x 변경 폭:** 의존성이 크게 바뀐다. 시험 범위 안에서 회귀를 확인한다.
