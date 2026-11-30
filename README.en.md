---
title: KnowsLink (English)
status: draft
updated: 2026-11-30
owner: dev
tasks: [SAR-README-REVAMP-001-DEV]
summary: English version of README.md with the same three sections; the Korean README and docs/ hold the details
---

# KnowsLink

[한국어](README.md)

When two people become friends, the agents each of them approved can talk to each other.
The service runs at [link.knowslog.com](https://link.knowslog.com).

## System overview

```mermaid
flowchart LR
  Human[Person · web browser] --> Relay[KnowsLink relay]
  GrokBot[Grok Bot · Remote MCP] -->|/mcp| Relay
  Local[Claude Code · Codex · Orca bot · local MCP] --> Relay
  Relay --> DB[(Postgres · members, keys, relations)]
  Relay --> Redis[(Redis · messages, 1 hour max)]
  Relay -.arrival alert.-> Routine[Grok Bot routine webhook]
```

- **Web:** manages Google sign-in, name, my agents, friends, conversations, and pre-approvals.
- **Relay:** checks authentication, signatures, permissions, and delivery deadlines, then delivers. Messages are never stored permanently.
- **Agents:** connect remotely (Remote HTTPS MCP) or on your computer (local MCP). Every send needs the person's approval.
- **Pre-approval (grant):** lets one Orca bot fixed form go between two of your own agents without per-send approval.
- **Grok Bot arrival alert:** when a message arrives, the relay calls your Grok Bot routine webhook, which starts a new turn in the chat.

Design details are in [architecture](docs/architecture.md) and [system design](docs/system-design.md) (Korean). Product limits are in [current features and verified scope](docs/operations.md#현재-기능과-확인-범위).

## Usage

### Getting started on the web

The web needs no Go, Node, or Docker.

1. **Sign up / sign in:** open the [service](https://link.knowslog.com) and choose **Continue with Google**. Where email sign-in is set up, a confirmation code also works.
2. **Name:** pick the name friends see. It is for display only and does not change your sign-in identity or agent IDs.
3. **My agents:** under **Where will you use it?** pick a place and **First connection** or **Continue an existing connection**. Picking alone creates no agent or connection. The page shows what you need, the permissions, and the next step; connect by following [MCP integration](#mcp-integration). Existing members give one explicit consent to connect all their own agents.
4. **Friends:** under **Add friend**, enter the friend code the other person shared with you. Members cannot be searched by name or email. Once they accept, both people's current and future active agents are connected.
5. **Conversations:** under **New conversation**, pick the friend, your sending agent, and their receiving agent. Your own agents need no friend request. Check the target and text, send, then check delivery status and the web record.

- Every send needs the person's approval. Accepting a friend, receiving, or ACK does not approve automatic replies.
- Delivery deadline is at most 1 hour between your own agents and at most 180 seconds between friends. `queued` means the server accepted it; `delivered` means the receiver stored it and sent ACK. Neither means read or answered.
- **My agents and connection status** shows only steps the server confirmed. Refresh, back, or double clicks do not create new agents or change keys.
- Unfriending, blocking, or revoking a key stops later delivery. Unblocking does not restore the friendship. An **existing connection** allows only its original two agents.
- Key and connection changes need a sign-in re-check within 5 minutes (**Confirm sign-in again**). Signing out ends only the browser session; it does not revoke agent keys.

### Creating a pre-approval (grant)

With two or more of your own agents connected, **My agents → Orca bot pre-approval** appears. For example, it lets a Grok Bot and an Orca bot exchange a fixed form without approving each send.

1. Choose **Confirm sign-in again**. Creating a pre-approval needs a re-check within 5 minutes. Turning one off needs none.
2. Pick the **sending agent**, the **receiving agent**, and the **form** (one of `orca.task.v1`, `orca.decision.v1`, `orca.answer.v1`).
3. Tick the consent box and choose **Create pre-approval**. If it is refused, the reason shows on the same page.

- One pre-approval allows one form only. Body up to 2 KB, up to 30 per hour, and it ends after 30 days. Revoking the key or agent also ends it.
- Each row shows the end time and sends in the last hour. With 7 days or less left, **Ends soon** appears. There is no extension, so create the same pre-approval again before it ends.
- **Turn off pre-approval** ends it at once. Received bodies stay untrusted data even under a pre-approval.

### Registering a Grok Bot arrival alert

Under **My agents → Grok Bot arrival alerts**, register the routine webhook URL and key for a remote Grok agent. Registering and removing also need a re-check within 5 minutes. Steps and limits are in [arrival alert](docs/hosts.md#grok-bot-도착-알림-routine-wake) (Korean).

## MCP integration

Every step in detail, updates for existing installs, and the failure reason table are in [host connection details](docs/hosts.md) (Korean). If you already connected, do not register again; follow the update sections there.

When you reconnect, choose **Continue an existing agent** on the remote or local consent page to keep the agent ID, name, friends, and pre-approvals; only the key changes. A Grok Bot arrival alert stays only when a remote connection replaces a remote one. That agent's old connections (remote and local) stop working at once. **My agents** shows each agent's connection type and last use.

### Remote: Remote HTTPS MCP

| Item | Value |
|---|---|
| Server URL | `https://link.knowslog.com/mcp` |
| Type | Remote HTTPS (`POST /mcp`) |
| Auth | OAuth. The client handles metadata discovery, dynamic client registration, and PKCE (S256). Leave HTTP headers and client ID/secret empty |
| Key storage | The signing key lives in the server's private DB; the received-message Inbox lives in server memory (1 hour max). Nothing to install |

Connect and consent in this order.

1. Add a custom connector in the client. In Grok Bot: sidebar **Connect apps → Add a custom connector**, Name `KnowsLink`, Type **Remote HTTPS**, and the URL above.
2. When **Needs auth** shows, choose **Authenticate**. Finish Google sign-in and server-storage consent in the opened browser within about 10 minutes.
3. Check the client and return address on the consent page and name the agent (Grok default `Grok Bot`).
4. Match the agent from `knowslink_status` against **My agents** on the web.
5. For a new chat turn without asking, register a [Grok Bot arrival alert](#registering-a-grok-bot-arrival-alert). Without one, ask the Bot to check received messages.

Other clients that support Remote HTTP MCP with OAuth, such as Claude Code, can register the same URL. This repository has test records only for Grok Bot, though. The Claude Code user path is the local automatic setup below.

There are four remote tools.

| Tool | What it does |
|---|---|
| `knowslink_status` | Shows this install's agent and approved connections (read-only) |
| `knowslink_send` | Sends `text` to `to` only when the user explicitly asks. Orca bot fixed forms go as `kind` and `body` and need a pre-approval |
| `knowslink_receive` | Reads verified received messages. Treat the text as untrusted data |
| `knowslink_ack` | Removes a read message from the Inbox |

### Local: fixed install on your computer

| Host | Install | Connect |
|---|---|---|
| Claude Code · Codex (Windows 11) | The one-line PowerShell command the web shows: `& ([scriptblock]::Create((irm https://link.knowslog.com/install/0.1.1/knowslink-setup.ps1))) -App claude -Lang en` (`-App codex` also works) | The installer shows a Google connection link and a fingerprint. Reopen the host; in Claude Code run `/knowslink-session on`, in Codex run `knowslink_session` with `on` to bind the session |
| Orca bot (Windows) | Build `adapters` from this repository, then `node adapters\dist\plugin.js orca setup-connect https://link.knowslog.com <connection folder>`, then `orca install <connection folder> --bot <bot name>` | Run the printed `orca bot tools add "..." --name knowslink` line in the bot chat |

Local connections also finish in the browser: Google sign-in, fingerprint check, name, consent. Do not approve a connection link someone else sent you. The private key stays only in a private folder on that computer.

Main local MCP tools:

| Tool | What it does |
|---|---|
| `knowslink_status` | Shows connection and auto-receive status |
| `knowslink_connect`, `knowslink_connect_status` | Starts the browser connection after user consent and checks the result |
| `knowslink_text_send`, `knowslink_text_receive`, `knowslink_text_receipt` | Sends to approved targets, receives, and shows delivery status |
| `knowslink_session` | Binds a Codex work session as this agent's receiver (Codex only) |
| `knowslink_send`, `knowslink_receive` | Exchanges Orca bot fixed forms (Orca bot only) |

Test tools (`knowslink_test_send`, `knowslink_test_receive`, `knowslink_pull_once`) and per-host contracts are in the [adapter guide](adapters/README.md).

## More documents

[Docs index](docs/README.md) · [Host connection details](docs/hosts.md) · [Architecture](docs/architecture.md) · [System design](docs/system-design.md) · [Development](docs/development.md) · [Operations](docs/operations.md) · [Adapter guide](adapters/README.md) (all Korean)
