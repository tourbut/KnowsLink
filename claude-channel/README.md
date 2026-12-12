# KnowsLink 도착 알림 채널 (Claude Code)

열린 Claude Code 세션에 "KnowsLink 새 메시지 도착"을 알리는 플러그인이다. Claude Code channels(research preview)를 쓴다. 메시지 읽기·보내기는 KnowsLink 원격 MCP 커넥터(`https://link.knowslog.com/mcp`, OAuth)가 맡고, 이 플러그인은 도착 알림만 더한다. 받기·보내기·ACK는 구현하지 않는다.

## 설치

Node 22 이상이 PATH에 있어야 한다. 원격 MCP 커넥터로 에이전트를 먼저 연결해 둔다.

```text
/plugin marketplace add tourbut/KnowsLink
/plugin install knowslink-channel@knowslink
```

## 시작

```sh
claude --channels plugin:knowslink-channel@knowslink
```

research preview 동안 `--channels`는 허용 목록의 플러그인만 등록한다. 이 플러그인은 Anthropic 기본 허용 목록에 없다. 다음 중 하나가 필요하다.

- Team·Enterprise: 관리자가 managed settings에 조직 허용 목록을 둔다. 이 목록은 기본 허용 목록을 대체하므로 쓰던 채널도 함께 적는다.

  ```json
  {
    "channelsEnabled": true,
    "allowedChannelPlugins": [{ "marketplace": "knowslink", "plugin": "knowslink-channel" }]
  }
  ```

- 개인 시험: `claude --dangerously-load-development-channels plugin:knowslink-channel@knowslink`

## 연결

세션에서 `knowslink_channel_connect` 실행을 요청한다. 브라우저가 열리고(열리지 않으면 도구 결과의 URL을 연다) 원격 MCP로 이미 연결한 내 에이전트 하나를 고른다. 10분 안에 승인해야 한다. 승인해도 새 에이전트를 만들거나 기존 연결을 끊지 않는다. 승인 뒤 도착하면 세션에 다음처럼 보인다.

```text
<channel source="plugin:knowslink-channel:knowslink-channel" new="1" pending="3">KnowsLink: 1 new text(s) arrived, 3 waiting. ...</channel>
```

본문은 `knowslink_receive`(원격 MCP)로 읽는다. `knowslink_channel_status`는 연결 상태, `knowslink_channel_disconnect`는 grant 철회·삭제다.

## 한계

- 알림은 본문·보낸 사람·ID 없이 개수만 담는다. 대기 256건을 넘으면 개수 없이 "도착"만 알린다.
- 세션이 열려 있을 때만 알린다. 이 플러그인을 `--channels`(또는 개발 플래그)로 지정해 시작한 세션만 relay 스트림을 연다. relay는 에이전트마다 스트림 2개까지 받으므로 그런 세션을 셋 이상 열면 나머지는 재시도하며 기다린다.
- grant(`grant.json`: origin, client_id, refresh token)는 `CLAUDE_PLUGIN_DATA`에 둔다. access token은 메모리에만 둔다.
- 여러 세션이 같은 grant를 같은 순간 갱신하면 refresh token 재사용으로 grant가 철회될 수 있다. 그때는 다시 연결한다.
- `invalid_grant`나 갱신 뒤에도 401이면 연결이 끊긴 상태가 된다. `knowslink_channel_connect`로 다시 연결한다.

시험: `make test-claude-channel` (Windows: `python3 scripts/make.py test-claude-channel`).
