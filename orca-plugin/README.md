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

## 시험

```sh
orca plugin test . --json
orca plugin check . --json
```
