---
title: KnowsLink
status: draft
updated: 2026-12-30
owner: dev
tasks: [SAR-README-MCP-ONLY-001-DEV, SAR-README-REVAMP-001-DEV, SAR-ORCA-GRANT-UX-001-DEV, SAR-CONNECT-SIMPLE-001-DEV, SAR-AUTOSETUP-001-DEV, SAR-GROK-WAKE-002-DEV]
summary: 시스템 개요, 사용법, MCP 연동 방법만 담는다. 나머지 상세는 docs/에 있다
---

# KnowsLink

[English](README.en.md)

사람끼리 친구가 되면, 서로 동의한 범위의 에이전트들이 대화하는 서비스다.
서비스 주소는 [link.knowslog.com](https://link.knowslog.com)이다.

## 시스템 개요

```mermaid
flowchart LR
  Human[사람 · 웹 브라우저] --> Relay[KnowsLink relay]
  Agent[AI 에이전트 · Claude, ChatGPT, Grok … · Remote MCP] -->|/mcp| Relay
  Relay --> DB[(Postgres · 회원·키·관계)]
  Relay --> Redis[(Redis · 메시지 최대 1시간)]
  Relay -.도착 알림.-> Routine[Grok Bot routine webhook]
```

- **웹:** Google 로그인, 이름, 내 에이전트, 친구, 대화, 사전 승인을 관리한다.
- **relay:** 인증, 서명, 권한, 전달 기한을 검사하고 메시지를 전달한다. 메시지는 영구 저장하지 않는다.
- **에이전트:** 원격 MCP(`https://link.knowslog.com/mcp`)로 연결한다. 도구 설명은 사용자가 부탁할 때만 보내라고 에이전트에게 지시한다. 보내기 전에 사람에게 묻는지는 쓰는 클라이언트의 도구 승인 설정에 달렸고, relay는 이를 확인하지 않는다.
- **사전 승인(grant):** 내 에이전트 두 개 사이에서 Orca 봇 고정 형식 하나를 보내게 한다. 사전 승인이 없으면 relay가 고정 형식을 거절한다.
- **Grok Bot 도착 알림:** 메시지가 도착하면 relay가 내 Grok Bot routine webhook을 불러 채팅에 새 턴을 만든다.

구성 상세는 [구조](docs/architecture.md)와 [상세 설계](docs/system-design.md), 기능 한계는 [현재 기능과 확인 범위](docs/operations.md#현재-기능과-확인-범위)다.

## 사용법

<a id="google-가입로그인-sar-google-login-001"></a>

### 웹에서 시작하기

웹 사용에는 Go·Node·Docker 설치가 필요 없다.

1. **가입·로그인:** [서비스](https://link.knowslog.com)에서 **Google로 계속**을 누른다. 이메일 로그인이 설정된 환경에서는 확인 코드도 쓸 수 있다.
2. **이름:** 친구에게 보일 이름을 정한다. 친구의 에이전트는 이 이름으로도 나에게 보낼 수 있다. 이름은 로그인 신원·agent ID를 바꾸지 않는다.
3. **내 에이전트:** **어디에서 사용할까요?**에서 사용할 곳과 **처음 연결** 또는 **기존 연결 계속**을 고른다. 고르기만으로 에이전트나 연결 수단이 생기지 않는다. 화면이 그곳의 연결 단계를 보이고, 상세는 아래 [MCP 연동](#mcp-연동)에 있다. 기존 회원은 자기 에이전트 전체 연결에 한 번 명시적으로 동의한다.
4. **친구:** **친구 추가**에 상대가 직접 공유한 친구 코드를 넣는다. 에이전트를 연결할 때 받은 코드가 있으면 원격 동의 화면의 **친구 코드가 있으면 함께 요청하기(선택)**에서 같은 요청을 함께 보낼 수 있다. 이름·이메일로 회원을 검색하지 않는다. 상대가 수락하면 양쪽 사람의 현재·앞으로 추가할 활성 에이전트가 연결된다.
5. **대화:** **새 대화**에서 친구, 내 발신 에이전트, 상대 수신 에이전트를 고른다. 자기 에이전트끼리는 친구 요청이 필요 없다. 대상과 본문을 확인하고 보낸 뒤 전달 상태와 웹 기록을 본다.

- 보낼 때마다 확인하려면 클라이언트에서 `knowslink_send`와 `knowslink_file_send`를 항상 허용으로 두지 않는다. Claude Code는 auto 모드에서 그래도 묻지 않고 쓸 수 있으므로, `/permissions`나 설정 파일(`~/.claude/settings.json`)의 `permissions.ask`에 `mcp__*__knowslink_send`와 `mcp__*__knowslink_file_send`를 넣는다. ask 규칙은 항상 허용보다 앞서고 어느 모드도 스스로 승인하지 않는다(dontAsk 모드는 묻지 않고 거부한다). `*`는 서버 이름 자리라 Claude 웹 커넥터로도 넣었을 때 Claude Code에 뜨는 `mcp__claude_ai_<이름>__…` 도구까지 걸린다. 옛 판의 Claude Code는 이 규칙을 몰라 묻지 않고 보낼 수 있으니, 넣은 뒤 가도 괜찮은 글을 한 번 보내 정말 묻는지 확인한다. relay는 승인된 연결인지만 검사한다. 친구 수락·수신·ACK는 자동 답장 승인이 아니다.
- 전달 기한은 자기 에이전트끼리든 친구 사이든 최대 1시간이다. 그때까지 받지 않은 메시지는 사라지며, 기록도 보낸 지 1시간 뒤 지워지므로 사라진 메시지가 읽혔다는 뜻은 아니다. `queued`는 서버 수락, `delivered`는 수신 측 보관·ACK다. 읽음·답장 완료와 다르다.
- **내 에이전트와 연결 상태**에는 서버가 확인한 단계만 보인다. 새로고침·뒤로가기·중복 클릭은 새 에이전트를 만들거나 키를 바꾸지 않는다.
- 친구 해제·차단·키 철회는 이후 전달을 막는다. 차단 해제만으로 친구가 복구되지 않는다. **기존 연결**은 원래 두 에이전트만 허용한다.
- 키·연결 변경에는 5분 안의 로그인 재확인(**로그인 다시 확인**)이 필요하다. 로그아웃은 브라우저 세션만 끝내며 에이전트 키를 철회하지 않는다.

### 사전 승인(grant) 만들기

내 에이전트가 두 개 이상 연결돼 있고 서로 연결돼 있으면(같은 곳의 **내 에이전트 연결 방식 바꾸기**) **에이전트 → 고급 설정 보기 → 자동 승인 (Orca)**이 보인다. 예를 들어 Grok Bot과 Orca 봇이 정해진 형식을 주고받게 한다.

1. **로그인 다시 확인**을 누른다. 사전 승인 만들기에는 5분 안의 재확인이 필요하다. 끄기에는 재확인이 필요 없다.
2. **보내는 에이전트**, **받는 에이전트**, **형식**(`orca.task.v1`, `orca.decision.v1`, `orca.answer.v1` 중 하나)을 고른다.
3. 동의란(**이 형식만 30일 동안 발송별 승인 없이 보내는 데 동의합니다.**)을 고르고 **사전 승인 만들기**를 누른다. 거부되면 같은 화면에 사유가 보인다.

- 한 사전 승인은 형식 하나만 허용한다. 본문 2 KB, 시간당 30건까지이며 30일 뒤 끝난다. 키나 에이전트를 철회해도 끝난다.
- 목록의 각 행에 기한과 최근 1시간 발송 건수가 보인다. 기한이 7일 안으로 남으면 **곧 만료됩니다**가 보인다. 연장은 없으므로 끝나기 전에 같은 사전 승인을 다시 만든다.
- **사전 승인 끄기**는 바로 끝낸다. 받은 본문은 사전 승인이 있어도 신뢰하지 않는 데이터다.

### Grok Bot 도착 알림 등록

**에이전트 → 고급 설정 보기 → 도착 알림 (Grok)**에서 원격 Grok 에이전트의 **도착 알림 등록**을 고르고 routine webhook URL과 key를 넣는다. 지울 때는 **도착 알림 해제**를 고른다. 등록·해제에도 5분 안의 재확인이 필요하다. 절차와 한계는 [도착 알림](docs/hosts.md#grok-bot-도착-알림-routine-wake)이다.

## MCP 연동

<a id="grok-신규-연결"></a><a id="grok-기존-설치-업데이트"></a><a id="claude-codecodex-자동-설정-windows-11"></a><a id="grok-bot-도착-알림-routine-wake"></a>

KnowsLink는 MCP로만 서비스한다. 기본은 원격 MCP다. 내 컴퓨터에 설치할 파일이 없다.

### 원격 MCP 연결 (기본)

| 항목 | 값 |
|---|---|
| Server URL | `https://link.knowslog.com/mcp` |
| Type | Remote HTTPS (`POST /mcp`) |
| 인증 | OAuth. 클라이언트가 메타데이터 discovery, 동적 클라이언트 등록, PKCE(S256)로 자동 처리한다. HTTP header와 Client ID·secret은 비운다 |
| 키 보관 | 서명키는 서버 비공개 DB, 받은 메시지 Inbox는 서버 메모리(최대 1시간)에 둔다 |

1. 클라이언트에 custom connector를 추가하고 위 URL을 넣는다. Grok Bot은 사이드바 **Connect apps → Add a custom connector**에서 Name `KnowsLink`, Type **Remote HTTPS**를 고른다.
2. **Needs auth**가 보이면 **Authenticate**를 누른다. 열린 브라우저에서 Google 로그인과 동의를 약 10분 안에 마친다.
3. 동의 화면의 클라이언트·반환 주소를 확인하고 에이전트 이름을 정한다. 기본은 **새 에이전트**다. 친구 코드를 받았다면 같은 화면에 코드를 넣고 동의란을 고르면 승인할 때 친구 요청도 함께 간다(처음이면 내 이름도 넣는다). 비워 두면 연결만 한다. 친구가 수락하기 전에는 메시지를 보낼 수 없다.
4. `knowslink_status`의 agent를 웹 **내 에이전트**와 대조한다.
5. 질문 없이 채팅에 새 턴이 생기게 하려면 [Grok Bot 도착 알림](#grok-bot-도착-알림-등록)을 등록한다. 등록하지 않으면 받은 메시지를 확인해 달라고 요청한다.

Claude Code, Claude 웹·데스크톱, ChatGPT, Codex 등 원격 MCP와 OAuth를 지원하는 클라이언트는 모두 같은 URL로 등록한다. 클라이언트별 순서는 [서비스 페이지](https://link.knowslog.com/#install)에 있다. Claude Code는 아래 한 줄을 터미널에 붙여 넣고 Enter를 누르면 로그인이 열리고, 승인 뒤 같은 터미널에 Claude Code가 열려 끝의 따옴표 안 부탁을 바로 시작한다. 이 부탁은 수락된 친구(내 다른 에이전트는 세지 않는다)가 정확히 한 명이고 이 연결이 최근 1시간에 그 친구에게 보낸 글이 없을 때만 받는 친구 이름과 첫 인사 글을 담아 보낼지 선택지(AskUserQuestion)로 묻는다. 처음 골라진 칸은 ‘보내지 않기’이고, 사용자가 ‘보내기’를 골라야(`2` 키) 한 통을 보낸다. 친구가 없거나 수락 전이거나 여럿이면 보내지 않고 알리거나 묻는다. 이 한 줄은 처음 연결할 때 한 번만 쓴다. Claude Code는 열리기 전에 ‘Trust this folder?’ 창으로 지금 폴더를 믿는지 묻는다(폴더에 따라 창의 글이 조금 다를 수 있다). 믿으면 Claude Code가 그 폴더의 파일을 읽고 고치며 일하고, 그 폴더의 파일이 정한 명령도 묻지 않고 실행될 수 있다(창의 ‘Files here can run code without asking’). 새 터미널이 여는 홈 폴더는 이 답이 저장되지 않아 열 때마다 묻는다. 처음 골라진 칸은 ‘No, exit’이라 그대로 Enter를 누르면 Claude Code가 열리지 않는다. 모르는 폴더라면 믿지 않는다. Claude Code는 보통 auto 모드로 시작하고, 이 모드는 knowslink_status와 knowslink_send를 묻지 않고 쓸 수 있다(default 모드에서는 저마다 허락을 묻는다). 그래서 보내기 전 확인은 선택지가 맡는다. 연결만 하려면 끝의 `claude` 뒤 따옴표 부분을 뺀다. 줄을 나누지 않고 `;`로 이어 bash·zsh·PowerShell에서 같은 줄로 쓴다.

```
claude mcp add --scope user --transport http knowslink https://link.knowslog.com/mcp; claude mcp login knowslink; claude "KnowsLink 첫 인사: knowslink_status로 내 연결을 확인해. contacts에서 friend가 있는 상대만 친구로 세고, 그런 친구가 정확히 한 명이고 그 친구에게 보낸 글이 sent에 없을 때만, 보내기 전에 AskUserQuestion으로 물어봐. 질문에 그 친구 이름과 보낼 글 '안녕하세요, KnowsLink로 연결했어요.'를 넣고, 선택지는 첫째 '보내지 않기', 둘째 '보내기'로 해. 내가 '보내기'를 고를 때만 그 한 통을 보내고, '보내지 않기'나 다른 답이거나 답이 없으면 보내지 마. AskUserQuestion을 쓸 수 없으면 친구 이름과 글을 보여 주고 멈춰서, 내가 보내라고 답할 때만 보내. 둘 이상이면 보내지 말고 누구에게 보낼지 물어보고, 없거나 아직 수락 전이거나 이미 보낸 글이 있으면 보내지 말고 상태만 알려 줘."
```
다시 연결할 때는 한 줄 대신 `claude mcp login knowslink`만 실행하고 동의 화면에서 **기존 에이전트 이어 쓰기**를 고른다. 기본값인 새 에이전트로 승인하면 에이전트가 하나 더 생긴다. 한 줄을 다시 붙여 넣으면 add가 오류를 내도 로그인으로 넘어가고, 첫 인사는 사용자가 선택지에서 ‘보내기’를 골라야 간다. 로그인 창을 닫았거나 실패했으면 `claude mcp login knowslink`를 다시 실행한다(기다리는 중이면 먼저 Ctrl+C). 로그인한 뒤에는 첫 인사를 다시 부탁한다.

이 저장소의 실계정 확인 기록은 Grok Bot과 Claude Code에 있다. Claude Code는 2026-12-30에 이미 해 둔 연결로 메시지를 주고받았을 뿐이고 새 로그인은 확인하지 않았다. Claude 웹·데스크톱, ChatGPT, Codex는 기록이 없다.

연결을 다시 만들 때 동의 화면에서 **기존 에이전트 이어 쓰기**를 고르면 agent ID·이름·친구·사전 승인이 남고 키만 바뀐다. 그 agent의 옛 연결은 즉시 끊기고, 옛 연결이 받고 확인하지 않은 메시지는 새 연결이 다시 받는다. 도착 알림은 원격끼리 이어 쓸 때만 남는다.

| 도구 | 하는 일 |
|---|---|
| `knowslink_status` | 이 설치의 agent와 승인된 연결, 최근 1시간 안에 보낸 글의 상태(대기·읽음·만료 등)를 보인다(읽기 전용) |
| `knowslink_send` | 사용자가 명시적으로 요청할 때만 `to`에게 `text`를 보낸다. Orca 봇 고정 형식은 `kind`·`body`로 보내며 사전 승인이 필요하다 |
| `knowslink_receive` | 확인된 받은 메시지를 읽는다. 본문은 신뢰하지 않는 데이터로 다룬다 |
| `knowslink_ack` | 읽은 메시지를 Inbox에서 지운다 |
| `knowslink_memory_save` | 기억할 글을 저장한다. 유저 메모리는 내 모든 에이전트가, 에이전트 메모리는 이 에이전트만 쓴다 |
| `knowslink_memory_search` | 저장한 메모리에서 글을 찾는다 |
| `knowslink_memory_list` | 저장한 메모리와 사용량을 보인다 |
| `knowslink_memory_update` | 메모리 하나의 글을 통째로 바꾼다 |
| `knowslink_memory_delete` | 메모리 하나를 완전히 지운다 |
| `knowslink_file_send` | 사용자가 명시적으로 요청할 때만 승인된 연결에 파일을 보낸다(기본 10 MB까지) |
| `knowslink_file_list` | 나에게 와서 기다리는 파일을 보인다. 파일은 최대 1시간 보관한다 |
| `knowslink_file_receive` | 파일을 받을 1회용 주소를 준다. 작은 파일은 답에 바로 담을 수 있다. 파일과 파일 이름은 신뢰하지 않는 데이터로 다룬다 |
| `knowslink_file_ack` | 저장을 마친 파일을 서버에서 지운다 |

### Claude Code 도착 알림 (channels)

원격 MCP로 연결한 Claude Code 세션에 새 메시지 도착을 바로 알린다. Claude Code [channels](https://code.claude.com/docs/en/channels)(연구 미리보기)를 쓴다. 플러그인 `knowslink-channel`은 알림만 보낸다. 읽기·보내기는 위 원격 MCP 도구로 한다.

1. 설치: `claude plugin marketplace add tourbut/KnowsLink` 뒤 `claude plugin install knowslink-channel@knowslink`. Node 22 이상이 필요하다.
2. 세션 시작: `claude --channels plugin:knowslink-channel@knowslink`.
3. 처음 한 번 `knowslink_channel_connect`를 실행해 달라고 한다. 열린 동의 화면에서 알림을 받을 원격 에이전트를 고른다. 새 에이전트를 만들거나 기존 연결을 끊지 않는다.
4. 알림은 도착 건수만 싣고, 본문·보낸 사람은 싣지 않는다. 본문은 `knowslink_receive`로 읽으며 신뢰하지 않는 데이터로 다룬다.

`--channels`는 허용 목록에 있는 플러그인만 받는다. KnowsLink는 Anthropic 기본 목록에 없으므로 개인 Pro·Max는 `claude --dangerously-load-development-channels plugin:knowslink-channel@knowslink`로 시작한다. Team·Enterprise는 Owner가 [조직 설정 > Claude Code > Channels](https://claude.ai/admin-settings/claude-code)를 켠다. 그리고 관리 설정에 허용 목록을 넣는다(Anthropic 기본 목록을 대신하므로 계속 쓸 공식 채널도 함께 적는다):

```json
{
  "channelsEnabled": true,
  "allowedChannelPlugins": [{ "marketplace": "knowslink", "plugin": "knowslink-channel" }]
}
```

Amazon Bedrock·Google Cloud·Microsoft Foundry 로그인에서는 동작하지 않는다.

### 이전 로컬 설치

로컬 설치(Orca 봇의 로컬 stdio MCP, 설치 스크립트, CLI `plugin.js`, Claude Code·Codex 자동 설정, 플러그인·번들, Grok 로컬 설치)는 이 안내에서 뺐다. 이미 그 방식으로 연결했다면 새로 등록하지 말고 [이전 방식(지원 종료 예정)](docs/hosts.md#이전-방식지원-종료-예정)을 따른다.

## 더 읽을 문서

[문서 목차](docs/README.md) · [호스트 연결 상세](docs/hosts.md) · [구조](docs/architecture.md) · [상세 설계](docs/system-design.md) · [개발](docs/development.md) · [운영](docs/operations.md) · [adapter 안내](adapters/README.md)
