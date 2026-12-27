---
title: ORCA-DOORBELL-ENV-001 결과
status: draft
updated: 2026-12-27
owner: dev
summary: "채팅에서 설치한 watch의 도착 알림이 Orca에 거절되던 원인과 수정, 재시도 동작 확인"
---

# ORCA-DOORBELL-ENV-001 결과

## 원인

봇 채팅에서 `orca install`을 돌리면 watch가 그 채팅의 환경 변수를 물려받았다. Orca 1.4.323은 `ORCA_AGENT_SESSION_ID`가 있으면 `--from knowslink-watch`를 `consumer_fenced`로 거절한다. 로그온 때 켜진 watch에는 이 변수가 없어 문제가 없었다.

## 고친 것

- **환경:** Orca를 부를 때와 watch를 띄울 때 같은 함수(`orcaEnv`)를 쓴다. `ORCA_`로 시작하는 변수는 `ORCA_USER_DATA_PATH`(Orca 자료 위치)와 `ORCA_HELM_BIN`(Orca 실행 파일)만 남긴다. Claude, Codex, Hermes, Antigravity의 세션 변수도 뺀다. 오래 도는 watch가 채팅의 토큰을 들고 있을 까닭이 없다. 설치 중 복사가 실패해 옛 버전을 다시 켤 때도 이 환경으로 켠다.
- **고장 알림:** 도착 알림과 같은 함수(`orcaMail`)로 보내므로 같이 고쳐졌다.
- **설치 확인:** `orca install` 출력의 `doorbell`이 `ok`이거나 Orca의 오류 코드다. `orca orchestration check --terminal knowslink-watch --peek`로 확인한다. 메일을 보내지 않고 읽음 표시도 하지 않는다. 실패해도 설치는 그대로 둔다(Orca가 꺼져 있을 수 있다).

이름을 골라 빼지 않고 남길 것만 정한 까닭: Orca 1.4.323이 부른 쪽을 알아내는 변수가 많다. 세션(`ORCA_AGENT_SESSION_ID`, `_SPAWN_TOKEN`, `_TOOL_TOKEN`), 터미널(`ORCA_TERMINAL_HANDLE`), 창(`ORCA_PANE_KEY`, `ORCA_AGENT_PANE`), 실행(`ORCA_AGENT_LAUNCH_TOKEN`), 봇(`ORCA_BOT_TOOLS_TOKEN`, `ORCA_MCP_TOKEN`), 다른 서버 주소(`ORCA_ENVIRONMENT`, `ORCA_PAIRING_CODE`, `ORCA_REMOTE_PAIRING`)다. 새 `ORCA_` 변수가 생겨도 빠진다.

## 전달에 실패한 도착

버리지 않는다. 그래서 재시도는 바꾸지 않았다.

- 알림만 받는 watch: 성공했을 때만 울린 것으로 적는다. relay는 스트림을 열 때마다(최대 55초) 기다리는 글을 모두 다시 알린다. 그래서 글이 서버에 남아 있는 동안 약 1분마다 다시 울리고, 성공하면 멈춘다. 간격은 늘어나지 않는다. 친구 글은 180초 동안만 기다리므로 간격을 늘리면 놓칠 수 있다.
- 글을 당기는 watch: 다음 확인 때 다시 울린다.
- 12-27 로그에 실패가 한 줄만 있는 까닭: 71초 뒤 다시 켠 watch도 울리지 않았고 울린 기록 파일도 없다. 그 사이에 글이 서버 대기열에서 빠진 것으로 보인다(추정).

## 시험

- 세션 변수가 있는 환경에서 Orca 호출과 실제 `start()`가 띄운 프로세스의 환경에 그 변수가 없다. 고치기 전 코드에서는 이 시험이 실패한다.
- 실패 뒤 다시 시도하고 성공 뒤 한 번만 울리는 것은 기존 시험(`orca-notice.test.ts` 2, `orca.test.ts` 3)이 본다.
- 실제 Orca 1.4.323: 에이전트 세션 안에서 고친 환경은 `ok`, 세션 환경 그대로는 `consumer_fenced`.

## 독립 리뷰

수락. 낮음 4건 가운데 3건을 고쳤다(복사 실패 뒤 다시 켜기의 환경, 에이전트 세션 변수, `doorbell` 설명). 남은 1건은 전부터 있던 것이다: 글을 당기는 watch가 알리는 도중(최대 10초)에 강제로 꺼지면 그 글은 다시 울리지 않는다. 글은 로컬 Inbox에서 읽을 수 있다. 알림만 받는 watch에는 없는 문제다.

## 확인하지 못한 것

- 실제 봇에게 가는 알림(메일을 보내지 않았다)과 이 PC의 재설치. 쿠어가 병합 뒤 한다.
- `doorbell: ok`는 Orca가 응답하고 부른 쪽을 거절하지 않는다는 뜻이다. 없는 이름으로 물어도 `ok`다. 실제 전달과 `--bot`에 적은 봇이 있는지는 보내 봐야 안다.
- Linux의 실제 Orca.
