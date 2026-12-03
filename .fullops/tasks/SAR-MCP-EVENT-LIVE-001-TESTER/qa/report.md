---
title: SAR-MCP-EVENT-LIVE-001-TESTER QA 보고 (lite)
status: draft
updated: 2026-12-03
owner: tester
summary: LLM 없는 SDK 시험 클라이언트로 MCP Events 로컬 stdio·운영 원격 실제 수신 확인
---

# SAR-MCP-EVENT-LIVE-001-TESTER QA 보고 (lite)

## 도구
- `events-probe.mjs`(`@modelcontextprotocol/client` 2.4.0, LLM 없음): `local`, `oauth`, `remote`. 출력은 이름·수·불리언·초만이다. 로그·토큰은 `.devtools/mcp-event-live-001-tester/`(gitignore)에 둔다.
- 대상: 0.1.2 설치본 `plugin.js`(node 22.22.2)와 `https://link.knowslog.com/mcp`.

## 시험 agent
- A `events-test-a`(scshin88, 로컬 폴더 `%LOCALAPPDATA%\KnowsLink\events-test-a`), R `events-test-r`(scshin88, 원격 OAuth 설치), B `events-test-b`(knowslog01, `events-test-b2` 폴더).
- 먼저 scshin88 아래 만든 예전 B(`events-test-b` 폴더)가 있다. 쿠어 연결·받은편지함은 건드리지 않았다.

## 결과
| 단계 | 결과 |
|---|---|
| (1) 로컬 legacy | `extensions` 없음, `events/list`·`events/stream` -32601 확인 |
| (1) 로컬 modern 미선언 | 광고는 있고 두 method -32601 확인 |
| (1) 로컬 선언 `events/list` | `knowslink.text.arrived`, delivery `["push"]`, payload `arrival` 확인 |
| (1) 로컬 `events/stream` | `active` 1.01초(heartbeatMs 5000, truncated false, subscriptionId 있음), `heartbeat` 5.0초 간격 3건 확인 |
| (2) 원격 discover | `io.modelcontextprotocol/events` 광고 확인 |
| (2) 원격 미선언 | `events/list`는 delivery `["webhook"]`만(push 숨김), `events/stream`은 404 -32601 확인 |
| (2) 원격 선언 | list delivery `webhook·poll·push`, `active` 0.33초, `heartbeat` 5.0초 간격 3건 확인 |
| event 수신·지연·`receive` 본문·보낸 쪽 이름 | **미확인** — B→A 발송이 403 `sender_not_allowed` |

## 막힌 이유와 재현
- 재현: B 폴더로 `knowslink_text_send`(peer `events-test-a`) → `relay HTTP 403 sender_not_allowed`. 시험 agent 두 쌍 모두 같다.
- 원인: scshin88과 knowslog01 모두 자기 agent 간 연결(SelfConnect)이 꺼져 있고 두 계정은 친구가 아니다. 발송 권한 경로가 없다.
- 계정 관계를 바꾸는 일이라 lead를 거쳐 주인 결정(D109)을 기다린다. 그때까지 친구·동의 설정을 바꾸지 않았다.

## 남긴 것(시험 뒤 정리 대상)
- 해제할 연결: A, R, B, 예전 B. 웹 `/home/agents`의 철회로 해제한다. 로컬 폴더는 지우지 않는다.
