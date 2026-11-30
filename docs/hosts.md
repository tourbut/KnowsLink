---
title: 호스트 연결 상세
status: draft
updated: 2026-12-01
owner: dev
tasks: [SAR-README-MCP-ONLY-001-DEV, SAR-README-REVAMP-001-DEV, SAR-CONNECT-SIMPLE-001-DEV, SAR-AUTOSETUP-001-DEV, SAR-GROK-WAKE-002-DEV]
summary: Grok·Claude Code·Codex·Orca 봇 연결과 기존 설치 업데이트, 보존한 Dots 절차의 상세 정본
---

# 호스트 연결 상세

README의 [MCP 연동](../README.md#mcp-연동)을 자세히 푼 문서다. 2026-11-30 README 개편(SAR-README-REVAMP-001-DEV)에서 README의 호스트 절을 그대로 옮겼다.
웹 사용 흐름은 [README 사용법](../README.md#사용법), 기능 한계는 [현재 기능과 확인 범위](operations.md#현재-기능과-확인-범위)다.

## Grok 신규 연결

Grok Bot은 Dots와 같은 **Remote HTTPS MCP**로 연결한다(D066). Bot 컴퓨터에 레포·Node·bundle을 설치하지 않는다.
서명키와 받은 메시지 Inbox는 서버에 보관한다. 처리 방식은 [Dots 신규 연결](#dots-신규-연결)과 같다.

1. Grok Bot 데스크톱 앱 사이드바 **Connect apps** 맨 아래의 **Add a custom connector**를 연다([공식 안내](https://docs.x.ai/grok-bot/computer-and-apps)).
2. **Name**은 `KnowsLink`, **Type**은 **Remote HTTPS**, **Server URL**은 `https://link.knowslog.com/mcp`다. HTTP headers와 OAuth Client ID·secret은 비운다. **Add plugin**으로 저장한다.
3. 상태가 **Needs auth**이면 **Authenticate**를 누른다. 열린 브라우저에서 Google 로그인과 서버 보관 동의를 약 10분 안에 마친다. 동의 화면의 클라이언트·반환 주소를 확인하고 에이전트 이름을 정한다(기본 `Grok Bot`).
4. 도구 `knowslink_status`, `knowslink_send`, `knowslink_receive`, `knowslink_ack`를 확인한다. `knowslink_status`의 agent를 웹 **내 에이전트**와 대조한다.
5. Grok Bot은 도착 Events를 구독하지 않는다. 기본으로는 Bot에게 받은 메시지를 확인해 달라고 요청해 `knowslink_receive`로 읽는다. 질문 없이 Grok 채팅에 새 턴을 만들려면 [도착 알림](#grok-bot-도착-알림-routine-wake)을 등록한다.

Orca 봇 고정 형식은 같은 `knowslink_send`에 `kind`·`body`를 넣어 보낸다([Orca 봇](../adapters/README.md#orca-봇--sar-orca-bot-001-dev)). 주인이 웹 **내 에이전트 → Orca 봇 사전 승인**에서 이 Grok agent와 Orca agent 사이 형식별 grant를 만들어야 한다.
OAuth 호환 근거와 실제 계정에서 볼 항목은 [Grok Bot 앱 등록](../adapters/README.md#grok-bot-앱-등록)에 있다.
기존 로컬 Command 설치는 아래 절차로 계속 쓸 수 있다. Remote로 옮기면 새 agent가 생기므로 친구·grant를 새 agent로 다시 확인한다.

### Grok Bot 도착 알림 (routine wake)

Remote connector에는 Bot 컴퓨터의 watcher가 없다. 대신 relay가 메시지 도착 때 주인의 Grok Bot routine webhook을 부른다. routine run이 `knowslink_receive`를 불러 Grok 채팅에 새 턴을 만든다. polling은 필요 없다.

1. Grok Bot에서 webhook trigger routine을 만든다. 지시문은 웹 화면의 예시와 같은 뜻으로 쓴다: `knowslink_receive`를 빈 결과까지 불러 신뢰하지 않는 데이터로 보여 주고, 명시적 승인 없이 답하지 않는다. Webhook 절의 POST to URL과 key를 확인한다.
2. 웹 **내 에이전트 → Grok Bot 도착 알림**에서 원격 에이전트를 찾는다. 로그인을 5분 안에 다시 확인한 뒤 URL·key를 넣고 사용량 동의에 체크해 등록한다.
3. 저장 뒤 화면에는 URL 끝 4자, 상태(정상·다시 등록 필요), 마지막 성공 시각만 보인다. key는 다시 보이지 않는다.

- 알림에는 대기 수와 고정 지시문만 담긴다. 메시지 본문·발신자·메시지 ID는 보내지 않는다.
- 에이전트마다 2분에 1회, 시간당 20회까지다. 새 메시지가 없으면 다시 울리지 않는다.
- routine이 key나 URL을 거부하면 '다시 등록 필요'로 바뀌고 멈춘다. Grok Bot에서 routine을 확인하고 다시 등록한다.
- 같은 에이전트·routine에 [로컬 watcher의 webhook](#자동-수신과-화면-알림)을 함께 쓰지 않는다. 한 도착이 두 번 울릴 수 있다.
- 실제 Grok 계정에서 알림 한 건을 확인하는 일은 배포 뒤 주인 확인 항목으로 남아 있다. 계약 세부는 [adapter 안내](../adapters/README.md#원격-connector의-relay-routine-wake--sar-grok-wake-002-dev)다.

## 이전 방식(지원 종료 예정)

<a id="이전-방식"></a>

KnowsLink는 원격 MCP(`https://link.knowslog.com/mcp`)로만 서비스한다(주인 결정, 2026-12-01). 아래 로컬 설치 방식은 지원 종료 예정이며 기존 설치를 위해 보존한다.

- [Grok 로컬 Command 설치](#grok-로컬-command-설치-개발자기존-설치용)와 [Grok 기존 설치 업데이트](#grok-기존-설치-업데이트): 플러그인·번들 설치, 로컬 설치 스크립트
- [Claude Code·Codex 자동 설정](#claude-codecodex-자동-설정-windows-11): PowerShell 설치 명령 한 줄
- [Orca 봇 연결](#orca-봇-연결-windows-내-컴퓨터): CLI(`plugin.js`) 설치. Orca 봇은 원격 전환 전까지 이 방식을 쓴다

### 로컬 설치 요약 (README에서 옮김)

2026-12-01 README를 MCP 전용으로 줄이며(SAR-README-MCP-ONLY-001-DEV) README `로컬: 내 컴퓨터에 고정 설치` 절을 옮긴 원문이다.

| 호스트 | 설치 | 연결 |
|---|---|---|
| Claude Code·Codex (Windows 11) | 웹이 보여 주는 PowerShell 명령 한 줄: `& ([scriptblock]::Create((irm https://link.knowslog.com/install/0.1.1/knowslink-setup.ps1))) -App claude -Lang ko` (`-App codex` 가능) | 설치기가 Google 연결 링크와 지문을 보인다. 호스트를 다시 열고 Claude Code는 `/knowslink-session on`, Codex는 `knowslink_session`을 `on`으로 실행해 세션을 묶는다 |
| Orca 봇 (Windows) | 저장소에서 `adapters`를 빌드한 뒤 `node adapters\dist\plugin.js orca setup-connect https://link.knowslog.com <연결 폴더>`, 이어서 `orca install <연결 폴더> --bot <봇 이름>` | 설치 출력의 `orca bot tools add "..." --name knowslink` 한 줄을 봇 채팅에서 실행한다 |

로컬 연결도 브라우저에서 Google 로그인, 지문 비교, 이름, 동의 순서로 끝난다. 다른 사람이 보낸 연결 링크는 승인하지 않는다. 개인키는 그 컴퓨터의 비공개 폴더에만 저장한다.

로컬 MCP의 주요 도구는 다음과 같다.

| 도구 | 하는 일 |
|---|---|
| `knowslink_status` | 연결 상태와 자동 수신 상태를 보인다 |
| `knowslink_connect`, `knowslink_connect_status` | 사용자 동의 뒤 브라우저 연결을 시작하고 결과를 확인한다 |
| `knowslink_text_send`, `knowslink_text_receive`, `knowslink_text_receipt` | 승인된 대상에게 보내고, 받고, 전달 상태를 본다 |
| `knowslink_session` | Codex 작업 세션을 이 agent의 수신 세션으로 묶는다(Codex만) |
| `knowslink_send`, `knowslink_receive` | Orca 봇 고정 형식을 주고받는다(Orca 봇만) |

시험용 도구(`knowslink_test_send`, `knowslink_test_receive`, `knowslink_pull_once`)와 호스트별 계약은 [adapter 안내](../adapters/README.md)에 있다.

## Grok 로컬 Command 설치 (개발자·기존 설치용)

> **이전 방식(지원 종료 예정).** KnowsLink는 원격 MCP로만 서비스한다. 새 연결은 [Grok 신규 연결](#grok-신규-연결)처럼 원격 MCP를 쓴다. 이 절은 기존 설치를 위해 보존한다.

사용자 경로는 [Grok 신규 연결](#grok-신규-연결)이다. 이 절은 레포를 clone해 Bot 컴퓨터에서 **Command MCP**를 실행하는 개발자용 경로다.
Grok CLI의 plugin 설치·doctor 성공은 앱 등록 성공과 별개다.

### 준비물과 bundle

Bot 컴퓨터의 Linux x86_64 또는 aarch64/arm64, Git, POSIX sh, curl, tar, gzip, sha256sum, Python 3가 필요하다.
installer가 Node `22.22.2`와 bundle을 준비하므로 Bot 컴퓨터에 Go·Make·xz는 필요 없다.
아래 명령은 신규 설치용이다. 기존 설치에는 [업데이트 절차](#grok-기존-설치-업데이트)를 적용한다.
installer는 자신이 관리하는 설치물을 교체하고 임시 stage를 정리한다. 실행 권한을 가진 소유자가 설치 범위를 확인한 뒤 실행한다.

1. 기존 작업·키 폴더와 겹치지 않는 **새 소스 폴더**를 고른다. 다음 폴더가 이미 있으면 다른 이름을 쓴다.

   ```sh
   git clone https://github.com/tourbut/KnowsLink.git /workspace/knowslink-source-new
   cd /workspace/knowslink-source-new
   git checkout --detach c6dfc39ac4f6dabddc5864ad611437b84ded383e
   git status --short
   ```

2. `git status --short`가 비어 있는지 확인한 뒤 installer를 실행한다.

   ```sh
   sh scripts/install_bot_mcp.sh
   ```

   검증 성공과 `Ready` 출력을 확인한다. 기본 설치 prefix는 `/workspace/.knowslink`다.
   다른 절대경로가 필요하면 실행 시 `KNOWSLINK_PREFIX`를 지정한다. 이후 등록에도 실제 출력 경로를 쓴다.
3. 다음 파일과 Node 버전을 확인한다.

   ```sh
   env -i /workspace/.knowslink/node/bin/node --version
   ls /workspace/.knowslink/knowslink/dist/plugin.js
   ```

   Node 결과는 `v22.22.2`여야 한다. 다운로드·checksum·빌드·검사가 실패하면 다음 단계로 진행하지 않는다.
   installer는 Node와 bundle을 순서대로 준비한다. 실패 시 전체 설치물이 원자적으로 복구된다고 가정하지 않는다.

### 앱 등록과 Google 동의

1. 실제 앱에서 custom MCP server의 **Command** 등록 화면을 연다. 기본값 또는 installer의 실제 출력을 입력한다.

   | 항목 | 기본값 |
   |---|---|
   | Name | `knowslink` |
   | Type | `Command` |
   | Command | `/workspace/.knowslink/node/bin/node` |
   | Arguments | `/workspace/.knowslink/knowslink/dist/plugin.js` |

2. 환경 변수는 넣지 않는다. installer가 `/workspace/.knowslink/knowslink/defaults.json`에 기본값을 둔다: `KNOWSLINK_MODE=public-node`, `RELAY_URL=https://link.knowslog.com`, 연결 폴더 `/workspace/.knowslink/connections/grok-agent`. 앱에 환경 변수를 넣으면 그 값이 우선한다(기존 설치 유지).
3. `knowslink_status`로 도구 실행을 확인한다. 이 상태는 연결 완료가 아니다. `knowslink_connect` 동의 전에는 서버에 요청하지 않는다.
4. 사용자에게 이 클라이언트 연결의 명시적 동의를 받은 뒤 `knowslink_connect`를 `{"confirmed":true}`로 호출한다.
5. 사용자가 반환 URL을 자기 브라우저에서 연다. Google 로그인 뒤 실행한 클라이언트와 화면의 지문을 비교한다.
   대상·이름·권한·기한을 확인하고 연결에 동의한다. 다른 사람이 보낸 연결 링크는 승인하지 않는다.
6. `knowslink_connect_status`의 `connected`를 확인한다. 요청은 10분 뒤 만료한다.
   `knowslink_status`의 `configured_unverified` 계열 상태만으로 연결 저장·전달 성공을 판단하지 않는다.
7. 웹의 에이전트 목록과 현재 친구/자기 연결 범위를 확인한다. 승인된 대상·비민감 본문으로만 별도 발송한다.

개인키 `private.pem`, 자격 `agent.json`, 연결 진행 파일은 해당 컴퓨터의 비공개 폴더에 저장한다.
POSIX 폴더는 0700, 파일은 0600을 사용한다. Windows 로컬 연결은 소유자·상속 차단 ACL도 검사한다.
키·credential·Google 비밀번호·연결 token을 채팅·argv·Git·캡처에 복사하지 않는다.
같은 컴퓨터에서 기본값을 쓰는 Grok Bot은 모두 한 agent를 쓴다. Bot을 구별할 신호가 없기 때문이다. `knowslink_status`의 `me`·`sharedAgent`가 이 사실과 agent 이름을 보인다.

### 연결 실패와 다시 연결

연결 실패 결과는 `reason`(사유 코드), `message`(문구), `next`(다음 행동)를 담는다. 문구 언어는 `KNOWSLINK_LANG=en|ko`(기본 `ko`)를 따른다.

| reason | 뜻 | 다음 행동 |
|---|---|---|
| `expired` | 10분 안에 동의하지 않았다 | 다시 연결한다. 새 링크를 만든다. |
| `cancelled` | 브라우저에서 취소했다(지문 불일치 포함) | 다시 연결한다. 새 링크를 만든다. |
| `unconfirmed` | 동의했지만 키 저장을 확인하지 못했다 | 다시 연결한다. 먼저 이 시도를 확인한다. 웹 '내 에이전트'에서 결과의 agent를 확인한 뒤 새 agent를 원할 때만 `fresh:true`를 쓴다. |
| `private_folder` | 비공개 폴더 권한을 설정·확인하지 못했다(경로 표시) | `KNOWSLINK_AGENT_FOLDER`를 지워 기본 위치로 다시 연결한다. |
| `unreachable` | 서버에 연결할 수 없다 | 인터넷 연결을 확인하고 다시 연결한다. |
| `rate_limited`·`agent_rate` | 요청 또는 새 agent가 많다 | `retry_at` 뒤 다시 연결한다. 기존 agent는 그대로 쓴다. |
| `service_capacity` | 서비스 용량 때문에 새 agent를 만들 수 없다 | 나중에 다시 연결한다. 기존 agent는 그대로 쓴다. |

다시 연결할 때 폴더를 지우거나 새 경로를 입력하지 않는다. `agent.json`이 있으면 그 agent를 다시 쓴다. 대기 중인 시도는 이어서 기다린다. 재개할 수 없는 시도 파일은 `<폴더>.unused-<시각>`으로 옮기고 새로 시작한다. 옮긴 폴더는 지우지 않는다. 비어 있는 폴더는 비공개 권한을 설정·확인한 뒤 그대로 쓴다.

### 자동 수신과 화면 알림

연결된 `public-node` MCP는 기본 10초 polling으로 수신한다. 프로세스가 살아 있어야 한다.
`KNOWSLINK_RECEIVE_MODE=sse`를 선택하면 도착 신호로 기존 API pull을 깨우며 주기 polling으로 복구한다.
`KNOWSLINK_AUTO_RECEIVE=off`는 자동 수신을 끈다.
SSE·MCP log notice·Inbox 저장·ACK만으로 Grok 채팅에 새 턴이 생기지는 않는다.

상시 watcher가 필요하면 같은 연결 폴더와 기존 환경으로 다음 실행 형태를 사용한다.
이미 watcher가 있다면 새로 중복 실행하지 않는다.

```sh
KNOWSLINK_MODE=public-node RELAY_URL=https://link.knowslog.com \
nohup /workspace/.knowslink/node/bin/node \
  /workspace/.knowslink/knowslink/dist/plugin.js watch \
  /workspace/.knowslink/connections/grok-agent \
  >> /workspace/.knowslink/connections/grok-agent/watch.log 2>&1 &
```

질문 없는 화면 알림에는 별도 webhook routine 설정과 수신 결과를 채팅에 표시하는 지시가 필요하다. 이 watcher 경로는 로컬 Command 설치용이다. Remote connector는 [도착 알림](#grok-bot-도착-알림-routine-wake)을 쓴다.
`KNOWSLINK_GROK_WEBHOOK_FILE`은 routine URL/key가 든 소유자 전용 비공개 파일의 절대경로다.
위 실행 환경에 이 경로를 제공한다. URL/key 자체를 명령 인자나 채팅에 넣지 않는다.
기존 검증 계정은 이 방식으로 실제 화면 알림을 확인했다. 새 설치에 자동으로 routine이 생기지는 않는다.
[설정 계약](../adapters/README.md#선택형-grok-bot-webhook-routine-wake)과 [문제 판별](operations.md#수신-알림-문제-판별)을 따른다.
미문서화 loopback gateway wake는 별도 선택 기능이며 기본 off다. 기존 webhook을 그 방식으로 바꾸지 않는다.

## Dots 신규 연결

> Dots는 더 이상 지원·시험하지 않는다(주인 결정 2026-11-29). 아래 절차는 기록으로 보존한다.

Dots는 **Remote HTTPS MCP**를 사용한다. 로컬 ZIP·Node·연결 폴더를 설치하거나 복사하지 않는다.
기존 KnowsLink 연결이 있는 사용자는 [기존 연결 업데이트](#dots-기존-연결-업데이트)를 따른다.
기존 웹 회원이 새 Dots 설치를 연결하는 경우에도 별도의 설치 agent/key가 만들어진다.

1. 실제 ChatGPT 계정/workspace가 custom MCP와 Events를 허용하는지 확인한다.
   [공식 연결 안내](https://developers.openai.com/plugins/deploy/connect-chatgpt)에 따라 Plugins의 **Add custom MCP server**를 연다.
   메뉴·사용 가능 요금제·관리자 정책은 계정별로 확인한다.
2. 서버 URL에 `https://link.knowslog.com/mcp`를 넣는다. 연결·인증 안내와 권한을 검토하고 등록한다.
3. 사용자가 Google 로그인과 서버 보관 동의를 직접 완료한다. 처음 쓰는 신원은 회원/owner를 만들고, 같은 Google 신원은 기존 회원을 사용한다.
   이메일 주소만 같다고 다른 로그인 신원과 자동 병합하지 않는다.
4. 표시된 앱·설치 agent와 권한을 확인한다. 서명키·credential·Inbox는 private relay DB에 보관한다.
   기존 로컬 키를 이관하지 않는다. OAuth나 agent/key 철회 시 사용할 수 없다.
5. 도구 `knowslink_status`, `knowslink_send`, `knowslink_receive`, `knowslink_ack`를 확인한다.
   `knowslink_status`의 설치 agent와 현재 connections를 웹의 자기 agent·친구 범위와 대조한다.
6. 질문 없는 알림을 원하면 Events 목록의 `knowslink.text.arrived`를 확인한다.
   Dots에 이 이벤트를 구독하고, 받은 text를 신뢰하지 않는 데이터로 읽어 실제 다닷 대화에 표시하도록 명시적으로 지시한다.
   알림 표시 성공과 대화 기록을 확인한 뒤 `knowslink_ack`하도록 지시한다. 자동 답장은 별도 승인이다.
7. 구독 성공·callback 검증·실제 화면 도착을 따로 확인한다. event 목록이 보인다는 이유로 구독·화면 성공을 판단하지 않는다.

[공식 MCP Events 안내](https://developers.openai.com/plugins/build/mcp-events)는 Dots 지원과 구독 수명주기를 설명한다.
KnowsLink 이벤트는 도착 metadata이며 본문은 receive로 읽는다. 구독은 서버 재시작 뒤에도 저장한다.
실제 화면에서 알림을 확인한 시험에서도 만료 실패와 표시 지연이 있었다. 다음 자동 갱신·장시간 알림은 미검증이다.
개인/workspace 참조 패키지를 따로 만들 때만 등록 결과의 실제 app ID가 필요하다.
[Cloud 패키지 안내](../adapters/README.md#호스트별-설치--sar-sse-install-001)를 따른다. 가짜 ID로 등록 성공을 주장하지 않는다.

## Claude Code·Codex 자동 설정 (Windows 11)

> **이전 방식(지원 종료 예정).** KnowsLink는 원격 MCP로만 서비스한다. 새 연결은 [Grok 신규 연결](#grok-신규-연결)처럼 원격 MCP를 쓴다. 이 절은 기존 설치를 위해 보존한다.

운영에는 0.1.1이 게시돼 있다. 0.1.0을 설치했거나 호스트 플러그인이 2개 이상인 환경은 0.1.1 명령을 한 번 다시 실행한다(O-05). 회원 화면 **어디에서 사용할까요?**에서 Claude Code 또는 Codex를 고르면 다음 형태의 명령 한 줄이 보인다. 그 컴퓨터의 PowerShell에 붙여 넣는다.

```powershell
& ([scriptblock]::Create((irm https://link.knowslog.com/install/0.1.1/knowslink-setup.ps1))) -App claude -Lang ko
```

- `-App`은 `claude` 또는 `codex`다. `-Lang`은 `ko` 또는 `en`이며 설치기 출력 언어다. `0.1.1`은 고정 버전이다.
- 설치기는 호스트·버전·OS·기존 설치를 확인하고 설치 계획(설치 폴더, 에이전트 폴더, 바꿀 호스트 설정 항목)을 보인다. 동의 전에는 파일을 쓰지 않는다.
- 동의하면 플러그인 ZIP과 Node `22.22.2`를 내려받아 SHA-256을 확인한다. 맞지 않으면 아무것도 바꾸지 않고 멈춘다. 저장소·Node·설치 경로는 준비하지 않아도 된다.
- 설치 폴더는 `%LOCALAPPDATA%\KnowsLink\<claude|codex>-NN`이다. 호스트 사용자 설정에는 KnowsLink 항목만 더한다. Claude Code는 `settings.json`의 `extraKnownMarketplaces.knowslink-plugins`·`enabledPlugins`, Codex는 `config.toml`의 `[marketplaces.knowslink-plugins]`·`[plugins."knowslink@knowslink-plugins"]`다. 다른 MCP 항목·승인 모드·모델·로그인 정보는 바꾸지 않는다.
- 새 설치는 Google 연결 링크를 열고 터미널에 지문을 보인다. 브라우저의 지문이 같을 때만 에이전트 이름을 정하고 동의한다. 다른 사람이 보낸 연결 링크는 승인하지 않는다. 키는 `<설치>-private`에만 저장된다.
- 끝나면 호스트를 다시 열고 세션을 연결한다. Claude Code는 `/knowslink-session on`, Codex는 승인을 묻는 모드에서 `knowslink_session`을 `on`으로 실행하게 한 뒤 4자리 확인 코드를 입력한다. 설치 완료나 세션 연결은 발송 승인이 아니다.
- 같은 명령을 다시 실행하면 갱신한다. 에이전트 폴더는 읽거나 바꾸지 않는다. 이전 설치는 `<설치>.previous-<시각>`으로 남는다. 갱신 대신 새 에이전트를 만들려면 명령 끝에 `-NewAgent`를 붙인다.
- 실패하면 단계 ID(F-01–F-10), 이미 바뀐 것, 다음 행동을 보인다. 같은 명령을 다시 실행하면 이어서 진행한다. 설치 기록은 `<설치>\knowslink-install.json`이며 키·토큰을 담지 않는다.
- 제거 명령은 없다. 완료 화면의 설치 폴더·호스트 설정 항목·해제 명령을 따른다. 키는 웹 **내 에이전트 → 연결 관리**에서 철회한다.
- 지원 문구의 근거는 Windows 11, Claude Code `2.1.302`, Codex CLI `0.163.0`이다. 다른 버전·OS는 '검증하지 않은 환경' 경고 뒤 동의할 때만 계속한다. 설치·실패 실측은 [DEV QA 보고](../.fullops/archive/qa-reports/SAR-AUTOSETUP-001-DEV-test/report.md)다.

## Orca 봇 연결 (Windows, 내 컴퓨터)

> **이전 방식(지원 종료 예정).** CLI(`plugin.js`) 설치다. Orca 봇은 원격 MCP로 옮기기 전까지 이 로컬 stdio MCP를 쓴다.

Orca 봇은 이 PC의 자기 agent로 참여한다. 지금은 수동 설치이며 KnowsLink 저장소에서 `adapters`를 빌드한다(Node `22.22.2`).

1. 연결 동의: `node adapters\dist\plugin.js orca setup-connect https://link.knowslog.com <연결 폴더>`. 브라우저에서 Google 로그인·지문 비교·이름·동의를 마친다.
2. 고정 설치와 도어벨 자동 시작: `node adapters\dist\plugin.js orca install <연결 폴더> --bot <봇 이름>`. `%LOCALAPPDATA%\KnowsLink\orca\`에 설치하고 로그온 때 watch가 뜨게 한다.
3. 봇 채팅에서 설치 출력의 `toolsAdd` 한 줄(`orca bot tools add "..." --name knowslink`)을 실행한다.
4. 봇이 `knowslink_status`로 agent ID를 확인한다. 웹 **내 에이전트**와 대조한다.

고정 형식 grant는 웹 **내 에이전트 → Orca 봇 사전 승인**에서 주인이 만든다. 상세·끄기·한계는 [고정 위치 설치와 자동 시작](../adapters/README.md#고정-위치-설치와-자동-시작--sar-orca-host-001-dev)이다.

## Grok 기존 설치 업데이트

> **이전 방식(지원 종료 예정).** KnowsLink는 원격 MCP로만 서비스한다. 새 연결은 [Grok 신규 연결](#grok-신규-연결)처럼 원격 MCP를 쓴다. 이 절은 기존 설치를 위해 보존한다.

서버 배포는 이미 실행 중인 Grok의 로컬 bundle을 바꾸지 않는다.
수락 SHA `c6dfc39ac4f6dabddc5864ad611437b84ded383e`는 이전 bundle에 `defaults.json` 기본값, 실패 사유 코드, 재시도 폴더를 더한다.
프로토콜·키·agent ID·친구 모델은 바뀌지 않는다. 앱에 넣은 환경 변수가 계속 우선하므로 환경 변수 기반 설치도 그 값을 유지한다.
Inbox 정리 오류로 미표시 본문이 사라지는 문제의 수정은 아래 로컬 bundle 갱신 뒤 적용된다.
재로그인·새 agent/key·친구 재등록은 필요 없다. 신규 installer 출력의 **new folder/connect 안내를 적용하지 않는다**.

1. 비공개 위치에서 기존 prefix, Command/Arguments, `public-node`, `RELAY_URL`, 연결 폴더, receive mode를 확인한다.
   기존 agent ID·키·Inbox·webhook 파일·routine prompt와 해당 폴더 watcher PID를 보존한다.
2. [신규 설치의 소스 준비](#준비물과-bundle)처럼 별도 깨끗한 clone에서 수락 SHA를 선택한다.
   기존 prefix로 `sh scripts/install_bot_mcp.sh`를 실행한다. 기본과 다른 prefix는 같은 `KNOWSLINK_PREFIX`를 지정한다.
   자격 폴더가 installer 교체 경로 밖에 있는지 먼저 확인한다.
3. 같은 앱 Command 등록의 MCP 프로세스를 재시작한다. 파일 교체만으로 기존 프로세스에 새 코드가 반영되지는 않는다.
4. `ps -eo pid,args`에서 **정확한 연결 폴더의 watcher PID**를 확인한다. 그 PID만 종료한다.
   넓은 `pkill -f`를 사용하지 않는다. 같은 기존 환경·폴더·webhook 설정으로 새 bundle의 watcher 하나를 시작한다.
5. `knowslink_status`의 autoReceive 상태를 확인한다. 웹/기존 기록과 agent ID가 같은지 대조한다.
   webhook 모드의 `plugin.js wake-check`는 설정 파일 검사이며 실제 발송은 하지 않는다.

설치·재시작 후 새 메시지 시험은 별도 사용자 승인을 받아 수행한다.
Reset/Update 뒤에는 Node·bundle·기존 자격 폴더·watcher를 확인한다. 파일이 없어졌다고 새 agent를 자동 등록하지 않는다.

## Dots 기존 연결 업데이트

> Dots는 더 이상 지원·시험하지 않는다(주인 결정 2026-11-29). 아래 절차는 기록으로 보존한다.

이번 서버 구현은 이후 remote 요청부터 적용된다. 기존 endpoint/app·Google 연결·설치 agent/key·친구·Events 자동화를 유지한다.
D066 배포는 `knowslink_send`에 선택 인자 `kind`·`body`, `knowslink_receive` 결과에 `kinds`를 더한다. 일반 text 송수신은 그대로라 재등록·재인증은 필요 없다.
Orca 고정 형식을 쓰려면 배포 뒤 기존 연결에서 Refresh해 새 schema를 읽게 한다.
이는 구현 diff에 따른 판단이며 Dots 내부 cache나 다음 갱신 성공을 새로 시험한 결과가 아니다.

향후 도구 이름·설명·schema·annotations·인증·UI resource가 바뀌면 서버 배포 후 **기존 연결에서 Refresh**한다.
Events 목록을 바꾸면 rescan하고 새 대화에서 변경 metadata를 확인한다.
기존 앱을 삭제하거나 Google 설치·친구를 새로 만들지 않는다.
인증 만료 등 별도 오류가 있을 때만 실제 오류에 맞게 복구한다.
근거는 [OpenAI Refresh metadata](https://developers.openai.com/plugins/deploy/connect-chatgpt#refresh-metadata)다.

## 웹 내 에이전트 화면과 연결 상태

2026-11-30 README 개편 전 README `웹에서 시작하기` 절의 원문이다. README [사용법](../README.md#사용법)은 이를 줄인 것이다.

웹 사용에는 Go·Node·Docker 설치가 필요 없다. 에이전트 클라이언트 연결은 이 문서 위 호스트 절차를 따른다.

1. [서비스](https://link.knowslog.com)를 열고 **Google로 계속**으로 로그인한다. 이메일 로그인이 설정된 환경에서는 확인 코드도 사용할 수 있다.
2. 친구에게 보일 내 이름을 정한다. 이름은 표시용이며 로그인 신원·agent ID를 바꾸지 않는다.
3. **내 에이전트**의 **어디에서 사용할까요?**에서 사용할 곳과 **처음 연결** 또는 **기존 연결 계속**을 고른다. 선택지는 웹에서 바로 사용, Grok Bot (원격), Dots (원격), Claude Code 작업 세션 (내 컴퓨터), Codex 작업 세션 (내 컴퓨터), 지원 확인이 필요한 호스트다. 화면은 고른 곳의 준비물·권한·다음 행동과 이 문서의 해당 절 링크를 보이며, 고르기만으로 에이전트나 연결 수단을 만들지 않는다. Claude Code와 Codex는 [자동 설정](#claude-codecodex-자동-설정-windows-11) 명령 한 줄을 보인다. 지원 확인이 필요한 호스트(Hermes Agent 등)에는 설치 명령을 제공하지 않으므로 지금은 웹 대화를 사용한다. 에이전트 이름을 정하고 클라이언트를 연결한다. 기존 회원은 자기 에이전트 전체 연결에 한 번 명시적으로 동의한다.
4. **친구 추가**에서 상대가 직접 공유한 친구 코드를 입력한다. 이름이나 이메일로 회원을 검색하지 않는다.
5. 상대는 받은 요청을 수락한다. 양쪽 사람의 현재·앞으로 추가할 활성 에이전트가 연결된다는 안내를 확인한다.
6. **새 대화**에서 친구·내 발신 에이전트·상대 수신 에이전트를 고른다. 자기 에이전트끼리는 친구 요청이 필요 없다.
7. 대상과 본문을 확인하고 보낸다. 전달 상태와 웹 기록을 확인한다. 다음 발송도 새 사용자 승인과 독립 기한을 사용한다.

**내 에이전트와 연결 상태**는 서버가 확인한 단계만 보인다: 키 등록 전(준비 대기·지문 확인), 브라우저 동의 완료, 키 등록됨, 원격 앱 복귀·토큰 교환, 이전 시도 만료·취소, 미사용, 결과를 확인하지 못한 경우의 확인 필요. 앱 설치·도구 검색·Claude Code 세션 연결·온라인 여부는 서버가 관측하지 않으므로 앱에서 확인한다. 새로고침·뒤로가기·중복 클릭은 새 에이전트를 만들거나 기존 키를 바꾸지 않는다. 결과가 불확실하면 새로 등록하기 전에 시작한 앱의 저장 결과부터 확인한다.

친구 해제·차단·키 철회는 이후 전달을 막는다. 차단 해제만으로 친구가 복구되지 않는다.
남은 과거 대화 사본은 참여 회원에게 읽기 전용으로 보일 수 있다.
**기존 연결**은 원래 두 에이전트만 허용한다. 사람 전체 연결에는 새 친구 수락이 필요하다.
로그아웃은 브라우저 세션을 끝내며 에이전트 키를 철회하지 않는다.
