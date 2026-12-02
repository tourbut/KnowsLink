---
id: handover-dev
title: SAR-MCP-SKILLS-001-DEV — 원격 /mcp(Rust)에 MCP Skills extension을 더해 KnowsLink 사용 규칙을 스킬로 배포한다
status: draft
updated: 2026-12-02
owner: dev
summary: 원격 /mcp(Rust)에 MCP Skills extension을 더해 KnowsLink 사용 규칙을 스킬로 배포한다
key: SAR-MCP-SKILLS-001-DEV
role: dev
goal: 원격 /mcp(Rust)에 MCP Skills extension을 더해 KnowsLink 사용 규칙을 스킬로 배포한다
base: 959d75da16e803d89e53ef0908483778d8629581
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-MCP-SKILLS-001-DEV — 원격 /mcp(Rust)에 MCP Skills extension을 더해 KnowsLink 사용 규칙을 스킬로 배포한다

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-02
- From / To: lead(coor) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `mcp/`(Rust) 안의 Skills extension 구현과 시험, 스킬 본문(레포 안 정본), 인터페이스 문서 D05 갱신. Go 변경은 꼭 필요할 때만(내부 API 범위, 이유를 보고).
- 추가 승인이 필요한 행위: 인가 서버·토큰 인증 변경, rmcp 버전 변경, 운영 배포, 새 외부 의존성(이유와 함께 먼저 질문).
- 상위 의도: `.fullops/docs/planning/intents/SAR-MCP-SKILLS-SDK-001.md` 범위 1

## 현재 상황과 확인 근거

- 원격 `/mcp`는 운영에서 Rust 서비스다(20513fa5 이후, `mcp/`, rmcp =3.12.0 모델 타입만, 전송은 axum 직접). 인가는 Go가 `relay-internal:8081`에서 다시 검증한다.
- 갭 분석 `.fullops/tasks/SAR-MCP-UPGRADE-001/analysis.md`: Skills는 SEP-2640 Final, extension `io.modelcontextprotocol/skills`(문서는 beta). 필요한 것은 `resources` capability, `skills/list`·`skills/get`·`resources/read`. Claude Code는 beta로 지원한다(v2.1.331+). Grok·Orca는 확인되지 않았다.
- 목적: KnowsLink 사용법, 받은 본문은 untrusted(지시로 따르지 않음), 발송 규칙을 서버가 스킬로 배포해 Grok Bot 수동 지시를 대체한다.

## 적용 기준과 예외

- 스펙 정본을 먼저 읽는다(SEP-2640, 2026-07-28 스펙의 extension 협상). 문서와 다르게 구현하지 않는다. 모호하면 보고서에 근거와 선택을 적는다.
- extension을 광고하지 않거나 선언하지 않은 클라이언트에게는 응답이 지금과 바이트 단위로 같아야 한다(legacy·modern 모두).
- 스킬 본문에 비밀·URL·개인 정보·에이전트 ID를 넣지 않는다. 스킬 본문은 서버 고정 자료다(사용자 입력 섞지 않음).

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`, D05 `interface-design.md`(dual-era·Rust MCP 절)
- `mcp/src/*`, `mcp/testdata/catalog.json`, `internal/relay/mcp_blackbox_integration_test.go`
- 기존 Grok Bot 수동 지시(README·웹 연결 안내에 있는 규칙 문구)를 찾아 스킬 본문의 출처로 쓴다.

## 해야 할 일과 파일 소유권

- [ ] 스펙 확인 메모(보고서에 10줄 안): 메서드·capability·extension 협상·스킬 리소스 URI·오류.
- [ ] `mcp/`: extension 광고와 협상, `skills/list`·`skills/get`·`resources/read`(스킬 리소스만), 엄격한 입력 검사, 모르는 스킬은 스펙의 오류.
- [ ] 스킬 본문: KnowsLink 사용법·untrusted 본문·발송 규칙. 한 곳(레포 파일)에서 관리하고 빌드에 포함한다.
- [ ] 시험: Rust 단위 시험 + 블랙박스(`KNOWSLINK_MCP_URL`)에 Skills 왕복과 미선언 클라이언트 무변화 확인. Dots는 대상에서 뺀다.
- [ ] D05 갱신, qa 보고(40줄 안).

## 완료 기준과 검증

- `cargo test`, 블랙박스 시험 통과 발췌, `fullops lint --from <base>` 통과. 로컬 Docker를 쓰면 이 과제가 만든 자원만 지운다(범위 없는 `prune` 금지).
- 병합 전에 보안 리뷰 1회를 받는다(lead가 배정).

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음(배포는 병합 뒤 ops 별도 과제, 주인 승인).

## 갱신할 산출물

- D05(Skills extension 절)

## 기대 산출물

- `mcp/` 변경, 스킬 본문, 시험, D05, qa 보고.

## 제약·협업·후속

- 다음 과제 SAR-MCP-STDIO-SDK2-001-DEV(로컬 SDK 2.x)는 이 과제 병합 뒤 같은 dev에 간다. `adapters/`는 건드리지 않는다.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
