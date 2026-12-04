---
title: SAR-ORCA-DOORBELL-FIX-001-DEV QA (lite)
status: draft
updated: 2026-12-04
owner: dev
summary: Orca 도어벨 --from 고정과 같은 agent 옛 watch 정리의 lite QA 보고
---

# SAR-ORCA-DOORBELL-FIX-001-DEV QA (lite)

## Orca CLI 근거 (1.4.287, 이 PC)
- ORCA_* 없이 `orchestration send --to bot:…`는 type(status·question·handoff) 무관 `no_active_sender_terminal`. `--from <값>`이 있으면 보내는 쪽 검사를 통과한다(없는 봇 대상 시험: 수신자 오류까지 진행).
- `out/cli/orchestration/identity/terminal-identity.js`: 보내는 쪽은 `--from` 또는 ORCA_TERMINAL_HANDLE로만 정한다. 실제 창 handle은 그 창 메일함을 건드린다.
- 런타임(app.asar): status를 item 기록으로 돌리는 경로(`Ju`/`Zu`)는 보내는 쪽이 봇 세션일 때만이다. 봇 아닌 보내는 쪽의 status는 메일로 배달되고, 조용한 status(`from_handle`이 `orca:`가 아님)는 대상이 idle일 때 2초 모아 배달한다(`TJ=2e3`). → 봇 턴을 연다.
- 선택: `--type status` 유지, `--from knowslink-watch`(어느 창도 갖지 않는 고정 이름, `orca:` 아님). 되돌리기: `watch --from <handle>`로 바꾸거나 `DOORBELL_FROM` 수정.

## 변경
- `orca.ts`: 도어벨에 `--from`(기본 `knowslink-watch`). 실패 시 Orca 오류 코드만 `code`로 기록(stderr는 본문을 되풀이하므로 버림). `orcaBin`·`orcaEnv` 한곳에 모음.
- `orca-host.ts`: install이 같은 agent ID(그 폴더 `agent.json`)로 다른 폴더에서 도는 watch를 멈추고 `oldWatches`로 알린다. 다른 agent는 제외.
- 0.1.4: plugin.json 4개, manifest.json, mcp.ts, adapters/README.md, docs/hosts.md(0.1.3과 같은 목록).

## 검증
- `npm run check` 통과, `npm test` 전체 PASS(orca 줄: `… doorbell sender and refusal code, same-agent old watch`).
- `fullops lint --from fb45ab4b` 통과(ERROR 0, WARNING 6: 파일 크기·스프레드).
- 실기 install(설치본 node, `orca-agent-20261203`, `--bot 쿠어`): exit 0, `watch.state=started`. 옛 watch 없음(`oldWatches` 없음, 사전 목록도 1개).
- 시험 도어벨 1건(ORCA_* 제거, 수정본 `OrcaWake` 경로, 가짜 ID `01a23e9d-…`): `{"event":"knowslink_orca_doorbell","ids":1}`, `accepted_unverified`.
- watch.log: 설치 뒤 대기 메시지가 없어 watch 자체 성공 기록은 다음 실제 수신 때 생긴다(마지막 실패 09:55, 그 뒤 수신 없음).

## 남은 것
- 실제 수신 확인은 아직: 실제 수신 때 watch.log 성공 기록은 병합 뒤 lead가 쿠어를 통해 확인한다(lead 결정, 이 시험으로 완료).
- 시험 도어벨이 쿠어에게 도착했는지는 lead가 쿠어에게 확인 중이다.
- Linux 경로(`orcaBin` Unix, `watchFolders` ps)는 다음 과제.

## 병합 뒤 lint 수정 (재작업 1)
- origin/main(a324dd4 포함)은 이미 HEAD 조상(82308802)이라 추가 병합 없음.
- ERROR DOC-003: 이 보고에 front matter가 없었다. `fullops doc stamp`로 붙였다.
- SLOP-002 `orca.ts:199`: `...(code ? { code } : {})`를 `code`로 바꿨다. `say`가 `JSON.stringify`로 쓰므로 `undefined`는 빠지고 출력은 같다(189행 `item`과 같은 방식).
- 남긴 WARNING: `orca-host.ts:338` SLOP-002와 SIZE-001 3건은 이번 범위 밖이라 그대로 둔다.
- 검증: `fullops lint --from origin/main` → `통과: head f956de564679 / ERROR 0 / WARNING 5`, product-test 통과.
