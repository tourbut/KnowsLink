# KnowsLink Notify (Orca 플러그인)

Claude Code 등은 아직 MCP Events를 받지 못한다. 이 플러그인은 Orca worker가 relay의 도착 도어벨(`GET /v1/text/events`, `event: arrival` = `knowslink.text.arrived`)을 대신 듣는다.

- 도착하면 데스크톱 알림을 띄우고 상태 표시줄 `KnowsLink N`(미확인 수)을 올린다. 항목을 누르면 0으로 지운다.
- 알림만 한다. 메시지를 받거나 소비하지 않고, 터미널에 입력하지 않으며, MCP 서버를 제공하지 않는다. 본문은 그 agent의 원래 경로(쿠어의 `knowslink_text_receive` 등)로 읽는다.

## 처음 설정

1. 플러그인 승인: `orca plugin dev load <이 폴더> --json`이 보여 주는 권한과 `--approve` 지문을 확인하고 승인한다.
2. 명령 팔레트 `KnowsLink: 연결 자격 가져오기`: agent 폴더(설정 `agentFolder`, 비우면 설치된 watch의 `defaults.json` 폴더)의 `agent.json`에서 자격을 읽어 플러그인 secrets에만 둔다. 로그·storage에는 남기지 않는다.

relay는 agent마다 동시 도어벨 연결을 2개까지 받는다. watch를 `KNOWSLINK_RECEIVE_MODE=sse`로 돌리면 한 자리를 같이 쓴다.

## 한계

- **중복 거르기:** 플러그인은 헤더 `X-Knowslink-Arrival: queue`를 보낸다. 이를 지원하는 relay는 arrival 프레임에 대기 집합의 digest를 싣는다(`data: {"queue":"<16 hex>"}`, 메시지 id 자체는 싣지 않음). relay는 스트림을 55초마다 닫고 새 스트림에서 남은 대기열을 다시 알리는데, digest가 직전 것과 같으면 세지 않는다. 다르면 새 도착으로 센다. 플러그인은 헤더 `X-Knowslink-Arrival-Marks: 1`도 보낸다. 이를 지원하는 relay는 대기 메시지마다 id sha256 앞 4바이트 hex를 정렬해 `queued:` 줄에 싣는다. 이 줄이 있으면 직전 목록에 없는 값이 있을 때만 센다. 그래서 메시지 하나가 빠져 대기 집합이 줄어든 변화는 세지 않는다. 이 줄이 없는 relay에서는 digest 규칙을 쓰므로 집합이 줄어든 변화도 한 번 셀 수 있다. digest를 주지 않는 이전 relay에서는 다시 알림도 모두 센다(놓치지 않는 쪽).
- **자격 거절:** 401·403을 받으면 재시도하지 않는다. 상태 표시줄에 `KnowsLink 연결 끊김`이 뜬다. 연결 자격을 다시 가져오면 다시 붙는다.
- **설치 위치:** `agentFolder`를 비우면 기본 설치 위치(`%LOCALAPPDATA%\KnowsLink\orca`, Linux `~/.local/share/knowslink/orca`)의 `defaults.json`에서 폴더를 찾는다. `orca install --dir`로 위치를 바꿨다면 `agentFolder`를 직접 적는다.

## 시험

```sh
orca plugin test . --json
orca plugin check . --json
```

`tsc` 확인에는 `@types/node`가 필요하다. 예: `npm i --no-save typescript @types/node` 뒤 `npx tsc -p . --types node,orca,orca-host,orca-frame,orca-worker,orca-services,orca-testing`.
