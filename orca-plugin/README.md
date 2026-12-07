# KnowsLink Notify (Orca 플러그인)

Claude Code 등은 아직 MCP Events를 받지 못한다. 이 플러그인은 Orca worker가 relay의 도착 도어벨(`GET /v1/text/events`, `event: arrival` = `knowslink.text.arrived`)을 대신 듣는다.

- 도착하면 데스크톱 알림을 띄우고 상태 표시줄 `KnowsLink N`(미확인 수)을 올린다. 항목을 누르면 0으로 지운다.
- 설정 `targetTerminal`의 에이전트가 `done`일 때만 한 줄을 입력한다: `새 KnowsLink 메시지가 있습니다. knowslink_text_receive로 확인하세요.` `working`·`blocked`·`waiting`이면 `agent.status.changed`로 `done`이 올 때까지 미룬다. 도착이 여러 번이어도 다음 `done`에 한 번만 넣는다.
- 메시지 본문은 받지도, 터미널에 넣지도 않는다. 본문은 에이전트가 MCP `knowslink_text_receive`로 읽는다.
- `contributes.mcpServers`의 `knowslink-orca`는 설치된 로컬 묶음(`%LOCALAPPDATA%\KnowsLink\orca`, Linux `~/.local/share/knowslink/orca`)의 `node dist/plugin.js`를 Orca가 띄우는 에이전트에 준다. 실행에 `PATH`의 `node`가 필요하다(manifest 값은 경로 변수를 펼치지 않아서 `node -e` 로더로 경로를 찾는다).

## 처음 설정

1. 플러그인 승인: `orca plugin dev load <이 폴더> --json`이 보여 주는 권한과 `--approve` 지문을 확인하고 승인한다.
2. 명령 팔레트 `KnowsLink: 연결 자격 가져오기`: agent 폴더(설정 `agentFolder`, 비우면 설치된 watch의 `defaults.json` 폴더)의 `agent.json`에서 자격을 읽어 플러그인 secrets에만 둔다. 로그·storage에는 남기지 않는다.
3. 대상 에이전트가 있는 워크스페이스에서 `KnowsLink: 알림 대상 터미널 지정`. 에이전트가 여럿이면 목록이 나오고 설정 `targetTerminal`에 하나를 적는다.

relay는 agent마다 동시 도어벨 연결을 2개까지 받는다. watch를 `KNOWSLINK_RECEIVE_MODE=sse`로 돌리면 한 자리를 같이 쓴다.

## 한계

- **중복 거르기:** 플러그인은 헤더 `X-Knowslink-Arrival: queue`를 보낸다. 이를 지원하는 relay는 arrival 프레임에 대기 집합의 digest를 싣는다(`data: {"queue":"<16 hex>"}`, 메시지 id 자체는 싣지 않음). relay는 스트림을 55초마다 닫고 새 스트림에서 남은 대기열을 다시 알리는데, digest가 직전 것과 같으면 세지 않는다. 다르면 새 도착으로 센다. 메시지 하나가 빠졌는데 다른 메시지가 남아 있으면, 그 변화도 한 번 셀 수 있다. digest를 주지 않는 이전 relay에서는 다시 알림도 모두 센다(놓치지 않는 쪽).
- **대상 상태:** `agents.list`는 포커스된 워크스페이스만 본다. 대상이 다른 워크스페이스에 있으면 `agent.status.changed`로 받은 상태만 쓴다. 그래서 재시작 직후에는 그 에이전트의 다음 상태 변화까지 안내를 미룬다.
- **자격 거절:** 401·403을 받으면 재시도하지 않는다. 상태 표시줄에 `KnowsLink 연결 끊김`이 뜬다. 연결 자격을 다시 가져오면 다시 붙는다.
- **`knowslink-orca` MCP 로더:**
  - `PATH`에 시스템 `node`가 있어야 한다. 설치본에도 node가 있어서 node가 둘 필요하다.
  - Windows에서 `LOCALAPPDATA`가 비어 있으면 경로가 상대경로로 풀린다.
  - macOS는 지원하지 않는다.
  - `orca install --dir`로 설치 위치를 바꿨다면 로더가 찾지 못한다. `agentFolder`의 기본값도 같다. 이때는 설정 `agentFolder`를 직접 적는다.
  - Linux에서 부모 프로세스만 SIGTERM으로 끝나면, 자식은 stdin EOF가 올 때까지 남을 수 있다.
- **MCP는 하나만:** 이미 `orca bot tools add`로 `knowslink`를 등록했다면 같은 agent 폴더를 쓰는 MCP가 둘이 된다. 둘 중 하나만 켠다.

## 시험

```sh
orca plugin test . --json
orca plugin check . --json
```

`tsc` 확인에는 `@types/node`가 필요하다. 예: `npm i --no-save typescript @types/node` 뒤 `npx tsc -p . --types node,orca,orca-host,orca-frame,orca-worker,orca-services,orca-testing`.
