---
id: D12
title: 운영자설명서
status: draft
updated: 2027-01-01
owner: dev
tasks: [SCORE-BOOST-009, WEB-VERIFY-ASSETS-001-OPS, SCORE-BOOST-002, SCORE-BOOST-002-WEB, SCORE-BOOST-001, CONSENT-SCOPE-TEXT-001, RSI-106, SAR-MSG-TTL-1H-LOW-001-DEV, INGRESS-CLAUDE-ROUTINE-001, CLAUDE-ROUTINE-WAKE-001, CLAUDE-ROUTINE-GUARD-001, MSG-NOTICE-STATE-001, FIRST-MESSAGE-UX-001, RSI-103, SAR-MCP-SKILLS-DEPLOY-001-OPS, SAR-WEB-ASTRYX-DEPLOY-001-OPS, SAR-MCP-RUST-DEPLOY-001-OPS, SAR-PUBLISH-001-OPS, SAR-DEPLOY-001-OPS, SAR-BETA-001-OPS, SAR-MVP-002-BOT-CATALOG-DEV, SAR-MVP-002-BOT-CATALOG-DEV-FIX, SAR-MVP-003-BIDIRECTIONAL, SAR-MVP-003-BIDIRECTIONAL-OPS, SAR-MVP-003-BIDIRECTIONAL-OPS-RENEW, SAR-PUBLIC-SERVICE-OPS-READINESS, SAR-PUBLIC-SERVICE-OPEN-PREP, SAR-GOOGLE-CONNECT-001-DEV, SAR-GOOGLE-CONNECT-002-DEV, SAR-AUTO-RECEIVE-001-DEV, SAR-SSE-INSTALL-001-DEV, SAR-SSE-INSTALL-001-TESTER, SAR-SSE-INSTALL-001-OPS, SAR-SSE-INSTALL-001-OAUTH-RETURN-DEV, SAR-SSE-INSTALL-001-OAUTH-RETURN-OPS, SAR-GROK-WEBHOOK-001-DEV, SAR-SERVICE-UI-001-OPS, SAR-HUMAN-PEER-001-DEV, SAR-HUMAN-PEER-001-OPS, SAR-REFACTOR-001-OPS, SAR-REFACTOR-002-OPS, SAR-RELEASE-001-OPS, SAR-RELEASE-002-OPS, SAR-RELEASE-003-OPS, SAR-PUBLISH-001-DEV, SAR-PUBLISH-001-RETENTION, SAR-PUBLISH-001-P03-DEPLOY, SAR-CONNECT-SIMPLE-001-DEV, SAR-CONNECT-SIMPLE-001-FIX-DEV, SAR-CONNECT-SIMPLE-001-OPS, SAR-CONNECT-SIMPLE-001-FOLLOWUP-DEV, SAR-AUTOSETUP-001-O04-DEV, SAR-AUTOSETUP-001-OPS, SAR-DB-WAIT-001, SAR-MSG-EPHEMERAL-001, SAR-VULTR-MIGRATE-001, SAR-RELEASE-004-OPS, SAR-ORCA-BOT-001-OPS, SAR-ORCA-HOST-001-OPS, SAR-MCP-DEPLOY-001-OPS, SAR-REDIS-CAP-001-DEV, SAR-EVENTS-SECRET-001-DEV, SAR-EVENTS-DEPLOY-001-OPS, SAR-GROK-WAKE-002-DEV, SAR-GROK-WAKE-DEPLOY-001-OPS, SAR-ORCA-BOT-002-DEPLOY-OPS, SAR-GRANT-UX-DEPLOY-001-OPS, SAR-MCP-RUST-SVC-001-DEV, SAR-WEB-ASTRYX-WIRE-001-DEV, RSI-18, SAR-MEMORY-001-DEV, SAR-FILES-001-DEV, SAR-FILES-001-FIX-DEV, SAR-REMOTE-KEY-SEAL-001-DEV, SAR-REMOTE-KEY-ROTATE-001-DEV]
upstream: [D02, D03]
summary: 서버 관찰 이력과 본인 전용 합성 베타 배포 구성·검증·복귀 절차 및 held 항목을 기록한다
---

# KnowsLink 운영자설명서 (D12) — 현재 서버 배포 계획

- **2026-12-30 빌드 캐시 비움:** 주인의 답(쿠어 항목 137, e3549 "비우기")에 따라 운영 서버에서 `docker builder prune -af`만 돌렸다. 캐시 322개 18.94GB(모두 KnowsLink 빌드)를 지워 디스크 여유가 18G에서 35G가 됐다. 컨테이너 ID·시작 시각, 이미지 태그, 볼륨은 앞과 같고 relay·mcp healthy, 서버 안 `/healthz` 200이다. 다음 배포의 빌드는 캐시 없이 처음부터 돌아 더 오래 걸린다.

- **배포 뒤 웹 확인(WEB-VERIFY-ASSETS-001-OPS):** `verify.py webui local|public`(on)은 첫 화면이 부르는 `/assets` 이름에서 시작해 각 js·css가 부르는 이름을 끝까지 따라가 웹 파일 전부를 받아 보고, 하나라도 200이 아니거나 js·css 형식이 틀리면 이름과 상태를 모두 적고 실패한다(출력에 받은 개수). 공개 주소에서만 404였던 2026-12-31 장애를 잡으려면 배포 뒤 `webui public`을 꼭 돌린다.

## 막힌 연결의 까닭과 할 일 넓히기 운영 배포 기록 — 2027-01-01 (실행됨)

승인: 주인의 조건부 답(항목 137 "조건을 지키면 묻지 않기")에 따라 쿠어가 중계했다(msg_fab349772775, D215). 운영 SHA는 `9601b04f995b5123432fed61edc14f92f013f91d`이다(직전 `84cf6059`). 나간 과제는 SCORE-BOOST-021-DEV, 023-DEV이고 022-WEB은 보고서뿐이다(모두 만들지 않은 세션의 리뷰 accept). relay(웹 포함)만 새로 떴고 mcp는 이미지가 같아 그대로 돌았다. migration·환경 변수·compose·의존성 변경은 없다. 스크립트는 레포의 `beta.sh`(sha256 `98186b87…bf13ac`, 레포와 서버가 같음)다. CI(실행 53094698287)와 `verify-mvp`(통과 479, 실패 0, 건너뜀 0)가 성공했다.

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 05:27 | rollback 태그 `knowslink-{relay,mcp}:rollback-84cf6059` | 도는 두 컨테이너와 이미지 ID가 같음 |
| 05:34–05:37 | `beta.sh deploy`. 05:37:18에 relay 교체 | 성공. `verify.py`의 local·redis·mcp·mcp-public과 webui·skills의 local·public 통과 |
| 배포 동안 | 공개 홈과 `/mcp`를 약 2초 간격으로 88회 | 홈 1회(502), `/mcp` 1회(503) 실패 뒤 회복 |
| 05:37 | 공개 주소 | 읽을 수 없는 본문으로 `POST /v1/connect/info`를 부르면 422 `invalid_schema`에 까닭과 할 일이 영어와 한국어로 붙는다(배포 전에는 코드만). 실행 중인 이미지의 `/assets` 47개 모두 200. 새 프로필 Chrome에서 `/`, `/home`, `/privacy`가 두 언어로 그려짐. 새 글이 웹 파일과 relay 실행 파일에 있음. 토큰 없는 `/mcp`는 401 |
| 05:37 | 상태 | relay·mcp healthy, 재시작 0, relay 오류 0. Redis·Postgres 그대로, 디스크 29G 남음 |

- **확인하지 못함:** 저장소가 멈췄을 때와 한도에 걸렸을 때의 글은 운영에서 일부러 만들지 않고 시험으로만 봤다. 로그인한 뒤의 새 화면 글과 진짜 앱·OAuth 클라이언트로 막힌 연결도 운영에서 보지 않았다. 회원 내용은 읽지 않았고 메시지를 보내지 않았다.
- 로컬 앱의 글(`adapters/src`)도 고쳤지만 설치 묶음은 새로 게시하지 않았다. 이미 설치한 앱에는 아직 보이지 않는다.
- OAuth 등록·토큰의 `error_description`은 RFC 6749 5.2가 ASCII만 허락해 영어로만 쓴다.
- 되돌리기(D216)는 쓰지 않았다. 이 PC의 Docker에서 연습했고 12~19초에 돌아왔다.

## 앱 로그인 거절의 까닭과 할 일 운영 배포 기록 — 2027-01-02 (실행됨)

승인: 주인의 조건부 답(항목 137 "조건을 지키면 묻지 않기")에 따라 쿠어가 중계했다(msg_90723e72db8c, D219). 운영 SHA는 `0ef3eea608da12129b70291e90083f7a74f65757`이다(직전 `9601b04f`). 나간 과제는 SCORE-BOOST-024-DEV, 025-DEV다(모두 만들지 않은 세션의 리뷰 accept). relay(웹 포함)만 새로 떴고 mcp는 그대로 돌았다. migration·환경 변수·compose·의존성 변경은 없다. 스크립트는 레포의 `beta.sh`(sha256 `98186b87…bf13ac`, 레포와 서버가 같음)다. CI(실행 53229363228)와 `verify-mvp`(통과 481, 실패 0, 건너뜀 0)가 성공했다.

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 01:24 | rollback 태그 `knowslink-{relay,mcp}:rollback-9601b04f` | 도는 두 컨테이너와 이미지 ID가 같음 |
| 01:30–01:33 | `beta.sh deploy`. 01:33:33에 relay 교체 | 성공. `verify.py`의 local·redis·mcp·mcp-public과 webui·skills의 local·public 통과 |
| 01:33 | 공개 주소 | 앱처럼(JSON) 빈 요청으로 `/remote/oauth/authorize`를 부르면 400 `invalid_request`에 네 까닭과 할 일이 붙는다(배포 전에는 할 일만). 브라우저로 부르면 전과 같이 HTML 화면 400. 실행 중인 이미지의 `/assets` 47개 모두 200. 새 프로필 Chrome에서 `/`, `/home`, `/privacy`가 두 언어로 그려짐. 새 글이 웹 파일과 relay 실행 파일에 있음. 토큰 없는 `/mcp`는 401 |
| 01:33 | 상태 | relay·mcp healthy, 재시작 0, relay 오류 0. Redis·Postgres 그대로, 디스크 29G 남음 |

- **확인하지 못함:** 요청이 몰렸을 때(429)와 저장소가 멈췄을 때(503)의 새 답은 운영에서 일부러 만들지 않고 시험으로만 봤다. 진짜 앱이 `error_description`을 사용자에게 보여 주는지도 보지 않았다. 배포 동안 공개 주소가 끊긴 시간은 재지 않았다. 회원 내용은 읽지 않았고 메시지를 보내지 않았다.
- 로컬 앱의 시각 표시(`adapters/src`)도 고쳤지만 설치 묶음은 새로 게시하지 않았다. 이미 설치한 앱에는 아직 보이지 않는다.
- 되돌리기(D220)는 쓰지 않았다. 이 PC의 Docker에서 연습했고 10~16초에 돌아왔다.

## 실계정 연결 확인 기록 — 2026-12-30

안내하는 호스트에서 진짜 계정으로 연결해 메시지를 주고받은 것만 적는다. 주인의 허락(항목 137, e3455)을 받아 쿠어가 했고, lead는 쿠어가 남긴 기록을 옮겼다. 계정과 에이전트의 이름, 메시지 내용은 적지 않는다.

| 호스트 | 시각(KST), 운영 판 | 한 것 | 하지 않은 것 |
|---|---|---|---|
| Claude Code(원격 HTTP MCP) | 2026-12-30 14:19, `d9814a5f` | 메시지 1건을 보내고(`01a2c563-cef7…`) 1건을 받아(`01a2c563-d4de…`) ack했다 | 새로 로그인하지 않았다. 이미 해 둔 실계정 OAuth 연결을 썼다 |
| Claude Code(원격 HTTP MCP) | 2026-12-30 15:32, `ddd6e59b` | 배포 뒤 `knowslink_status`가 정상으로 답하고 새 `untrusted` 칸이 나왔다 | 메시지는 주고받지 않았다 |
| claude.ai에 등록한 커넥터 | 2026-12-30 14:19, `d9814a5f` | 위 메시지를 받고 보냈다. **Claude Code 안에서** 이 커넥터를 불렀다 | claude.ai 웹 화면이나 데스크톱 앱에서는 하지 않았다. 그 호스트를 확인한 것으로 세지 않는다 |
| Claude 웹·데스크톱, ChatGPT, Codex | 없음 | 없음 | 실계정으로 확인하지 않았다. 사람의 로그인이 필요하다 |

Grok은 이 확인에 들어 있지 않고 따로 남은 기록이 있다.

## 닫힌 철회 칸·연결 거절의 까닭과 할 일 운영 배포 기록 — 2027-01-01 (실행됨)

승인: 주인의 조건부 답(항목 137 "조건을 지키면 묻지 않기")에 따라 쿠어가 중계했다(msg_37d1333f2358, D213). 운영 SHA는 `84cf6059cda22248ae4368d76ac15b056d92f1f6`이다(직전 `195b9583`). 나간 과제는 SCORE-BOOST-019-WEB, 020-DEV다(모두 만들지 않은 세션의 리뷰 accept). relay(웹 포함)만 새로 떴고 mcp는 이미지가 같아 그대로 돌았다. migration·환경 변수·compose·의존성 변경은 없다. 스크립트는 레포의 `beta.sh`(sha256 `98186b87…bf13ac`, 레포와 서버가 같음)다. CI와 `verify-mvp`(통과 476, 실패 0, 건너뜀 0)가 통과했다.

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 03:12 | rollback 태그 `knowslink-{relay,mcp}:rollback-195b9583` | relay는 도는 컨테이너와 이미지 ID가 같음. mcp는 ID가 다르고(도는 것 `69f7f9c6`, 태그 `d3a3041d`) 설정과 파일 층은 같음 |
| 03:28–03:31 | `beta.sh deploy`. 03:31:30에 relay 교체 | 성공. `verify.py`의 local·redis·mcp·mcp-public과 webui·skills의 local·public 통과 |
| 배포 동안 | 공개 홈과 `/mcp`를 약 2초 간격으로 99회 | 홈 1회(502), `/mcp` 1회(503) 실패 뒤 회복. 같은 때 mcp 기록에 relay 연결 실패 3건, 그 뒤 없음 |
| 03:31 | 공개 주소 | 없는 연결로 `POST /v1/connect/info`를 부르면 401 `invalid_auth`에 까닭과 할 일이 영어와 한국어로 붙는다(배포 전에는 코드만). 실행 중인 이미지의 `/assets` 47개 모두 200. 새 프로필 Chrome에서 `/`, `/home`, `/privacy`가 두 언어로 그려지고 문의 이메일이 보임. 새 글이 웹 파일과 relay 실행 파일에 있음. 토큰 없는 `/mcp`는 401 |
| 03:32 | 상태 | relay·mcp healthy, 재시작 0, relay 오류 0. Redis·Postgres 그대로, 디스크 29G 남음 |

- **되돌리기 태그를 확인할 때**는 `latest`가 아니라 도는 컨테이너의 이미지 ID(`docker inspect -f '{{.Image}}' knowslink-<서비스>-1`)와 비교한다. ID가 다르면 `.RootFS.Layers`와 `.Config`가 같은지 보고 그 사실을 승인 요청에 적는다. 의존성이 같은 mcp를 다시 빌드하면 내용이 같아도 ID가 바뀔 수 있다.
- **확인하지 못함:** 운영에서 로그인한 뒤의 철회 화면과 진짜 Google 재확인 왕복, 화면 읽기 프로그램, Safari와 Firefox. 회원 내용은 읽지 않았고 메시지를 보내지 않았다.
- 로컬 앱의 글(`adapters/src/reasons.ts`)도 고쳤지만 설치 묶음은 새로 게시하지 않았다. 이미 설치한 앱에는 아직 보이지 않는다.
- 되돌리기(D214)는 쓰지 않았다. 이 PC의 Docker에서 연습했고 10~19초에 돌아왔다.

## 정책 화면의 문의 이메일·철회 칸·까닭과 할 일 글 운영 배포 기록 — 2027-01-01 (실행됨)

승인: 주인의 조건부 답(항목 137 "조건을 지키면 묻지 않기")에 따라 쿠어가 중계했다(msg_d9e48900e94d, D211). 운영 SHA는 `195b9583345460ecb5c5c27114da6880d6dfa4a2`다(직전 `69f61ed0`). 나간 과제는 SCORE-BOOST-017-DEV, 018-WEB이다(모두 만들지 않은 세션의 리뷰 accept). relay(웹 포함)만 새로 떴고 mcp는 이미지가 같아 그대로 돌았다. migration·환경 변수·compose·의존성 변경은 없다. 스크립트는 레포의 `beta.sh`(sha256 `98186b87…bf13ac`, 레포와 서버가 같음)다. CI와 `verify-mvp`(통과 475, 실패 0, 건너뜀 0)가 통과했다.

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 01:15 | rollback 태그 `knowslink-{relay,mcp}:rollback-69f61ed0` | 태그의 이미지가 돌고 있는 것과 같음(배포 직전 다시 확인) |
| 01:28–01:31 | `beta.sh deploy`. 01:31:25에 relay 교체 | 성공. `verify.py`의 local·redis·mcp·mcp-public과 webui·skills의 local·public 통과 |
| 배포 동안 | 공개 홈과 `/mcp`를 약 2초 간격으로 104회 | 홈 1회(502), `/mcp` 1회(503) 실패 뒤 회복. 같은 때 mcp 기록에 relay 연결 실패 1건 |
| 01:31 | 공개 주소 | `/privacy`와 `/terms`의 문의 이메일이 한국어와 영어 모두 그대로 온다(배포 전에는 네 화면 모두 Cloudflare가 가림). 새 프로필 Chrome의 `/privacy`에도 보인다. 실행 중인 이미지의 `/assets` 47개 모두 200. `/`, `/home`, `/privacy`가 두 언어로 그려짐. 새 글이 웹 파일과 relay 실행 파일에 있고 옛 503 글은 웹에 없음. 토큰 없는 `/mcp`는 401 |
| 01:31 | 상태 | relay·mcp healthy, 재시작 0, relay 오류 0. Redis·Postgres 그대로, 디스크 30G 남음 |

- **정책 화면을 바꾸면** 공개 주소에서 이메일을 다시 본다. Cloudflare는 HTML의 이메일을 `/cdn-cgi/l/email-protection`으로 바꾸고, 되돌리는 스크립트는 우리 CSP가 막는다. `<!--email_off-->`로 감싼 줄은 바꾸지 않는다. 확인: `curl -s https://link.knowslog.com/privacy`에 `mailto:`가 있고 `email-protection`이 없어야 한다.
- **확인하지 못함:** 로그인한 화면(철회 칸 펼침, 가린 주소 `k***@…`를 Cloudflare가 바꾸는지), 실제 Claude·ChatGPT가 파일 블록의 새 표시를 다루는 모습, Safari와 Firefox. 회원 내용은 읽지 않았고 메시지를 보내지 않았다.
- 되돌리기(D212)는 쓰지 않았다. 이 PC의 Docker에서 연습했고 10~16초에 돌아왔다.

## 웹 커넥터까지 덮는 묻기 안내·파일 이름 설명 운영 배포 기록 — 2026-12-31 (실행됨)

승인: 주인의 조건부 답(항목 137 "조건을 지키면 묻지 않기")에 따라 쿠어가 중계했다(msg_145af91b8326, D209). 운영 SHA는 `69f61ed0a42bfa9133f4506f0a6d6f18e3c94b14`다(직전 `b53c3585`). 나간 과제는 SCORE-BOOST-013-WEB, 015-DEV, 016-WEB과 시험만 더한 012-WEB이다(모두 만들지 않은 세션의 리뷰 accept). relay(웹 포함)와 mcp의 글만 바꿨다. migration·환경 변수·compose·의존성 변경은 없다. 스크립트는 레포의 `beta.sh`(sha256 `98186b87…bf13ac`, 레포와 서버가 같음)다. CI와 `verify-mvp`(실패 0, 건너뜀 0)가 통과했다.

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 10:22 | 사전 확인, rollback 태그 `knowslink-{relay,mcp}:rollback-b53c3585` | relay·mcp healthy, 태그의 이미지가 돌고 있는 것과 같음 |
| 10:22–10:32 | `beta.sh deploy`(mcp의 Rust 빌드 포함). 10:32:31에 relay, 10:32:37에 mcp 교체 | 성공. `verify.py`의 local·redis·mcp·mcp-public과 webui·skills의 local·public 통과 |
| 배포 동안 | 공개 홈과 `/mcp`를 약 2.5초 간격으로 273회 | 홈 1회(502), `/mcp` 이어진 3회(502, 약 5~7초) 실패 뒤 회복 |
| 10:32 | 공개 주소 | 실행 중인 이미지의 `/assets` 47개 모두 200. 새 프로필 Chrome에서 `/`, `/home`, `/privacy`가 한국어와 영어로 그려짐. 새 ask 규칙과 옛 판 한계 문장이 두 언어의 웹 파일에 있고 옛 규칙은 없음. 새 도구 설명이 relay와 mcp 실행 파일에 있음. 토큰 없는 `/mcp`는 401 |
| 10:33 | 상태 | relay·mcp healthy, 재시작 0, 오류 0. Redis·Postgres 그대로, 디스크 30G 남음 |

- **확인하지 못함:** 로그인한 뒤의 `/home`, 실제 웹 커넥터와 `/permissions` 화면에서의 ask 규칙, 실제 Google 로그인을 마치고 동의 화면으로 돌아오는 길, zsh, Safari와 Firefox. 회원 내용은 읽지 않았고 메시지를 보내지 않았다.
- 되돌리기(D210)는 쓰지 않았다. 이 PC의 Docker에서 연습했고 11~17초에 돌아왔다.

## 첫 인사 선택지·신뢰 창 안내·보내기 전 묻기 안내 운영 배포 기록 — 2026-12-31 (실행됨)

승인: 주인의 조건부 답(항목 137 "조건을 지키면 묻지 않기")에 따라 쿠어가 중계했다(msg_1bbd27a5c9af, D206). 운영 SHA는 `b53c358548b07c8fbe30eebbb7c1b68e58f3d412`다(직전 `d00c0fc4`). 나간 과제는 SCORE-BOOST-009-DEV, 009-WEB, 010-DEV, 011-WEB과 배포 뒤 확인(WEB-VERIFY-ASSETS-001-OPS)이다(모두 만들지 않은 세션의 리뷰 accept). relay(웹 포함)만 바꿨다. migration·환경 변수·compose·의존성·mcp 변경은 없다. INBOX-STORE-RACE-001-DEV는 사용자 PC의 어댑터 고침이라 이 배포로 나가지 않았다. 스크립트는 레포의 `beta.sh`(sha256 `98186b87…bf13ac`, 레포와 서버가 같음)다. CI와 `verify-mvp`(실패 0, 건너뜀 0)가 통과했다.

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 08:59 | 사전 확인, rollback 태그 `knowslink-{relay,mcp}:rollback-d00c0fc4` | relay·mcp healthy, 태그의 이미지가 돌고 있는 것과 같음 |
| 09:01:49–09:05 | `beta.sh deploy`. 09:05:26에 relay 교체 | 성공. `verify.py`의 local·redis·mcp·mcp-public과 webui·skills의 local·public 통과 |
| 배포 동안 | 공개 홈과 `/mcp`를 약 2초 간격으로 105회 | 홈 1회(502), `/mcp` 1회(503) 실패. 같은 순간이다 |
| 09:05 | 공개 주소 | 실행 중인 이미지의 `/assets` 47개 모두 200. 새 프로필 Chrome에서 `/`, `/home`, `/privacy`가 한국어와 영어로 그려짐. ask 규칙과 신뢰 창 안내가 두 언어 화면에 있음. 거절된 authorize의 JSON 답에 `error_description`이 있음 |
| 09:05 | 상태 | relay·mcp healthy, 재시작 0, relay 오류 0. mcp 오류 1건은 relay 교체 순간의 접속 실패다. Redis·Postgres·mcp 그대로, 디스크 31G 남음 |

- **확인하지 못함:** 로그인한 뒤의 `/home`(로그인하지 않은 `/home`은 첫 화면을 보인다), 실제 Google 로그인을 마치고 동의 화면으로 돌아오는 길, 실제 회원의 첫 인사까지 이어지는 것, zsh, Safari와 Firefox. 회원 내용은 읽지 않았고 메시지를 보내지 않았다.
- 되돌리기(D207)는 쓰지 않았다. 이 PC의 Docker에서 연습했고 10~16초에 돌아왔다.

## 한 줄 연결·바로 Google로 보내기·막힌 까닭 화면 운영 배포 기록 — 2026-12-31 (실행됨)

승인: 주인의 조건부 답(항목 137 "조건을 지키면 묻지 않기")에 따라 쿠어가 중계했다(msg_3bdd093ca00f, D202). 운영 SHA는 `d00c0fc4b15c15ab2e6c6f1537860069034dfe4d`다(직전 `5adeae53`). 나간 과제는 SCORE-BOOST-004-DEV, 005-DEV, 005-WEB, 006-DEV, 007-DEV, 008-WEB이다(모두 만들지 않은 세션의 리뷰 accept). relay(웹 포함)만 바꿨다. migration·환경 변수·compose·의존성·mcp 변경은 없다. 스크립트는 레포의 `beta.sh`(sha256 `98186b87…bf13ac`, 레포와 서버가 같음)다. CI와 `verify-mvp`(통합 시험 311개, 실패 0)가 통과했다.

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 07:03 | 사전 확인, rollback 태그 `knowslink-{relay,mcp}:rollback-5adeae53` | relay·mcp healthy, 태그의 이미지가 돌고 있는 것과 같음, 메시지 기록 0건 |
| 07:18:01–07:21 | `beta.sh deploy`. 07:21:36에 relay 교체 | 성공. `verify.py`의 local·redis·mcp·mcp-public과 webui·skills의 local·public 통과 |
| 배포 동안 | 공개 홈과 `/mcp`를 약 2초 간격으로 102회 | 홈 1회(502), `/mcp` 1회(503) 실패 |
| 07:21 | 공개 주소 | 실행 중인 이미지의 `/assets` 44개 모두 200. 새 프로필 Chrome에서 `/`, `/home`, `/privacy`가 한국어와 영어로 그려짐. 새 문구가 공개 웹 파일에 있음 |
| 07:21 | 상태 | relay·mcp healthy, 재시작 0, relay 오류 0. mcp 오류 1건은 relay 교체 순간의 접속 실패다. Redis·Postgres·mcp 그대로, 디스크 31G 남음 |

- **확인하지 못함:** 실제 Google 로그인을 마치고 동의 화면으로 돌아오는 길, 실제 회원의 첫 인사까지 이어지는 것, zsh, Safari와 Firefox. 회원 내용은 읽지 않았고 메시지를 보내지 않았다.
- **알려진 한계:** 첫 인사를 답하기 전에 보내지 않는 것은 모델이 부탁 글을 따르는 데 기댄다(16회 측정에서 먼저 보낸 것 0). 다시 연결할 때 "새 에이전트로 연결"이 기본이라, 그대로 승인하면 에이전트가 하나 더 생긴다.
- **되돌리기:** 조건부 승인(D203)은 쓰지 않았다. 이제 되돌리려면 새 승인이 필요하다. 되돌릴 판 `5adeae53`은 웹이 열린다. 태그로 되돌리기는 이 PC의 Docker에서 새 판이 건강할 때 11초, relay가 고장 났을 때 10초, mcp가 고장 났을 때 18초에 돌아왔고 웹 파일 36개가 모두 200이었다. 운영에서는 돌려 보지 않았다.
- **승인 메시지는 lead 레포 위치에서 읽는다.** 처음 온 승인(msg_1bb48b7103d4)은 연습용 클론 안에서 읽어 이 레포에 기록되지 않았고, FullOps(DC-04)가 막아 다시 받았다.
- **점수를 재는 세션에:** 7a의 배포 SHA는 `d00c0fc4`다. 바뀐 것과 닿는 지표는 각 과제의 `.fullops/tasks/SCORE-BOOST-00*/qa/report.md`에 있다. RSI 레저의 과제가 아니라 `fullops rsi release`는 적지 않았다.

## 웹이 안 열리던 문제의 고침 운영 배포 기록 — 2026-12-31 (실행됨)

승인: 주인의 조건부 답(항목 137 "조건을 지키면 묻지 않기")에 따라 쿠어가 중계했다(msg_afaaecc17409, D200). 운영 SHA는 `5adeae53d0d6a1280a88fd889120b776c7c37898`이다(직전 `e807679f`). `main`이 아니라 `e807679f`에서 가른 고침 하나(WEB-ASSET-404-001-OPS, 리뷰 accept)만 나갔다. 그때 `main`에는 첫 인사가 모르게 두 번 갈 수 있는 변경이 있었다. 바뀐 파일은 `web/vite.config.js`, `scripts/check_public_ingress.py`, `Makefile` 셋이고 migration·환경 변수·compose·의존성·서버 코드 변경은 없다. 스크립트는 레포의 `beta.sh`(sha256 `98186b87…bf13ac`, 레포와 서버가 같음)다.

- **원인:** 빌드가 만든 `container.stylex-nn97-ILe.js`의 점이 공개 통로 규칙(`tunnel/public-ingress.yml`)에 맞지 않아 바깥에서만 404였다. 앞 배포(`e807679f`) 뒤 첫 화면과 홈이 "화면을 열지 못했습니다."만 보였다. 앞 배포의 확인은 첫 화면이 부르는 스크립트 하나만 공개 주소로 받아 보아 놓쳤다.
- **고침:** 파일 이름에서 규칙 밖 글자를 `_`로 바꾼다. 공개 규칙과 운영 `config.yml`은 그대로다. `make test`가 빌드된 이름을 모두 공개 규칙과 맞춰 본다.

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 06:34 | 사전 확인, rollback 태그 `knowslink-{relay,mcp}:rollback-e807679f` | relay·mcp healthy, 태그의 이미지가 돌고 있는 것과 같음 |
| 06:54:15–06:57 | `beta.sh deploy`(빌드 캐시 있음, 약 3분). 06:57:28에 relay 교체 | 성공. `verify.py`의 local·redis·mcp·mcp-public과 webui·skills의 local·public 통과 |
| 배포 동안 | 공개 홈과 `/mcp`를 약 2초 간격으로 92회 | 홈 1회(502), `/mcp` 1회(503) 실패 |
| 06:57 | 공개 주소 | 실행 중인 이미지의 `/assets` 36개 모두 200. 새 프로필 Chrome에서 `/`, `/home`, `/privacy`가 한국어와 영어로 그려짐(배포 전에는 `/`와 `/home`이 모두 실패) |
| 06:57 | 상태 | relay·mcp healthy, 재시작 0, relay 오류 0. mcp 오류 1건은 relay 교체 순간의 접속 실패다. Redis·Postgres 그대로, 디스크 32G 남음 |

- **확인하지 못함:** 로그인한 뒤의 화면을 운영에서 브라우저로 여는 것, Safari와 Firefox.
- **되돌리기:** 조건부 승인(D201)은 쓰지 않았다. 이제 되돌리려면 새 승인이 필요하다. `e807679f`나 `bcf50d2c`로 되돌리면 웹은 다시 안 열린다. 태그로 되돌리기는 이 PC의 Docker에서 새 판이 건강할 때 11초, relay가 고장 났을 때 12초, mcp가 고장 났을 때 17초에 돌아왔고, 두 판이 서로의 메시지를 내용과 서명까지 그대로 읽었다. 운영에서는 돌려 보지 않았다.
- **배포 뒤에는 공개 주소에서 `/assets` 전부와 새 프로필의 실제 브라우저를 본다.** 서버 안에서만 보면 공개 통로에서 막히는 것을 놓친다.

## 승인 화면의 친구 요청·막힌 까닭·새 에이전트 기본 운영 배포 기록 — 2026-12-31 (실행됨)

승인: 주인의 답(항목 137 "배포하고 실패하면 되돌리기")을 쿠어가 중계했다(msg_be5a8a3e233e, D196). 처음 받은 D194는 결정을 연 뒤 문서 커밋이 더해져 묶인 커밋이 달라졌고, fullops(T-21)가 막아 같은 명령으로 다시 받았다. 운영 SHA는 `e807679f20244e3a48a118d7b324e1bc5e650c2d`다(직전 `bcf50d2c`). 나간 과제는 SCORE-BOOST-003-DEV(병합 `991f0ff3`)와 SCORE-BOOST-003-WEB(병합 `10a69b19`)이다(만들지 않은 세션 둘의 리뷰 accept). relay(웹 포함)와 mcp(도구 설명)를 함께 바꿨다. migration·환경 변수·compose·의존성 변경은 없다. 스크립트는 레포의 `beta.sh`(sha256 `98186b87…bf13ac`, 레포와 서버가 같음)다.

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 02:18, 02:35 | 사전 확인, rollback 태그 `knowslink-{relay,mcp}:rollback-bcf50d2c` | relay·mcp healthy, 두 태그의 이미지 manifest가 돌고 있는 것과 같음. compose 설정 해시가 redis·postgres·relay·mcp 모두 같음. 메시지 기록 0건 |
| 02:35–02:49 | `beta.sh deploy`, 배포 전 백업 `bcf50d2c-20261231T023556Z.dump`. 빌드 캐시 없이 약 13분. 02:48:46에 relay, 02:48:52에 mcp 교체 | 성공. `verify.py local`·`redis`·`mcp`·`mcp-public`과 `webui`·`skills`의 local·public 통과 |
| 02:48:46–02:48:51 | 공개 홈과 `/mcp`를 약 2초 간격으로 354회 | 홈 1회, `/mcp` 3회 502. 멈춘 시간은 홈 최대 약 5초, `/mcp` 최대 약 9초다. 429는 없었다 |
| 02:49 | 공개 주소 | 홈·`/home`·`/privacy`·`/terms`·OAuth 안내 문서 셋 200, 토큰 없는 `/mcp` 401 `invalid_token`, 없는 경로 404. 새 문구가 공개 웹 파일과 실행 중인 relay에 있고, 새 도구 설명이 실행 중인 mcp에 있다 |
| 02:50 | 상태 | relay·mcp healthy, 재시작 0, 오류 로그 0. Redis 컨테이너 ID(`36736ab1a6a0`)와 시작 시각은 배포 전과 같다. 디스크 32G 남음 |

- **확인하지 못함:** 실제 Google 계정으로 새 승인 화면을 끝까지 지나 친구 요청을 보내는 것, 로그인을 마친 뒤 한 줄 명령이 Claude Code로 넘어가는 것, macOS의 zsh, Safari와 Firefox. 실제 회원에게 메시지를 보내지 않았고 회원 내용은 읽지 않았다.
- **되돌리기:** 배포가 실패할 때만 쓰는 조건부 승인(D197)이 있었고 쓰지 않아 닫았다. 이제 되돌리려면 새 승인이 필요하다. DB는 되돌릴 것이 없다.
  - 태그로 되돌리기: 체크아웃을 `bcf50d2c`로 옮기고 두 `rollback-bcf50d2c` 태그를 `:latest`로 붙인 뒤 `up -d --no-build --wait relay mcp`를 돌린다. 이 PC의 Docker에서 새 판이 건강할 때 24초, relay가 고장 났을 때 14초, mcp가 고장 났을 때 19초에 돌아왔다. 두 판이 서로 쓴 서명된 업무 요청(`/v1/send`)을 내용과 서명까지 그대로 읽었다. 운영에서는 돌려 보지 않았다.
  - 다시 빌드해 되돌리기: `beta.sh deploy bcf50d2c8f0a6b2dbf26f0ad112594b844c18013`.
- **배포 승인을 받은 뒤에는 배포가 끝날 때까지 레포에 커밋하지 않는다.** 승인은 그때의 HEAD에 묶인다.
- **점수를 재는 세션에:** 7a의 배포 SHA는 `e807679f`다. 바뀐 것과 닿는 지표는 [SCORE-BOOST-003-DEV 보고서](../../tasks/SCORE-BOOST-003-DEV/qa/report.md)와 [SCORE-BOOST-003-WEB 보고서](../../tasks/SCORE-BOOST-003-WEB/qa/report.md)에 있다. RSI 레저의 과제가 아니라 `fullops rsi release`는 적지 않았다.

## 글 지키기·하던 화면으로 돌아오기·지우기 전 확인 운영 배포 기록 — 2026-12-30 (실행됨)

승인: 주인의 조건부 답(항목 137, e3455 "조건을 지키면 묻지 않기")에 따라 쿠어가 중계했다(msg_f2848fc43cdf, D190). 운영 SHA는 `bcf50d2c8f0a6b2dbf26f0ad112594b844c18013`이다(직전 `ddd6e59b`). 나간 과제는 SCORE-BOOST-002와 SCORE-BOOST-002-WEB이다(병합 `b3eb911e`, 만들지 않은 세션 둘의 리뷰 accept, low 4건은 다음 묶음). relay(웹 포함)만 바꿨다. migration·환경 변수·compose·의존성·mcp 변경은 없고, 조회문 하나가 바뀐 행 수를 돌려준다. 스크립트는 레포의 `beta.sh`(sha256 `98186b87…bf13ac`, 레포와 서버가 같음)다.

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 07:43–07:45 | 사전 확인, rollback 태그 `knowslink-{relay,mcp}:rollback-ddd6e59b` | relay·mcp healthy, 두 태그의 이미지 manifest가 돌고 있는 것과 같음. compose 설정 해시가 돌고 있는 redis·postgres·relay·mcp와 같음. 메시지 기록 0건 |
| 07:45–07:48 | `beta.sh deploy`, 배포 전 백업 `ddd6e59b-20261230T074523Z.dump`. 07:48:44에 relay 교체, mcp는 이미지가 같아 그대로 돎 | 성공. `verify.py local`·`redis`·`mcp`·`mcp-public`과 `webui`·`skills`의 local·public 통과 |
| 07:48:41–07:48:45 | 공개 홈과 `/mcp`를 약 2초 간격으로 114회 | 홈 1회 502, `/mcp` 1회 503. 멈춘 시간은 둘 다 최대 약 4초다. 429는 없었다 |
| 07:49 | Redis | 컨테이너 ID(`36736ab1a6a0`)와 시작 시각(2026-11-13T15:39:32Z)이 배포 전과 같다 |
| 07:49 | 공개 주소 | 홈·`/home`·`/privacy`·`/terms`·OAuth 안내 문서 셋 200, 토큰 없는 `/mcp` 401 `invalid_token`, 없는 경로 404. 새 문구가 공개 웹 파일과 실행 중인 relay에 있다 |
| 07:49 | 상태 | relay·mcp healthy, 재시작 0, relay 오류 로그 0. agent 34, 회원 2, 친구 1, grant 3, 원격 기록 8, goose 5로 배포 전과 같다. 디스크 18G 남음 |

- **Redis와 relay를 함께 재시작하지 않는다.** 이 판부터 Redis만 재시작하면 relay가 기다리던 글을 되살린다. 둘이 함께 재시작하면 사라진다. 거꾸로 글을 정말 지우려면 relay를 멈추고 Redis를 비운다([운영 문서](../../../docs/operations.md)).
- **확인하지 못함:** 로그인한 화면(하던 화면으로 돌아오기, 지우기 전 확인, 동의 화면의 계정 표시), 운영에서 앱 이어 쓰기와 Redis 재시작 뒤 되살리기, Safari와 Firefox. 실제 회원에게 메시지를 보내지 않았다.
- **되돌리기:** 배포가 실패할 때만 쓰는 조건부 승인(D191)이 있었고 쓰지 않아 닫았다. 이제 되돌리려면 새 승인이 필요하다. DB는 되돌릴 것이 없다.
  - 태그로 되돌리기: 체크아웃을 `ddd6e59b`로 옮기고 `rollback-ddd6e59b` 태그를 `knowslink-relay:latest`로 붙인 뒤 `up -d --no-build --wait relay mcp`를 돌린다. 이 PC의 Docker에서 새 판이 건강할 때와 relay가 고장 났을 때 모두 약 12초에 돌아왔다. 두 판이 서로 쓴 서명된 업무 요청(`/v1/send`)을 내용과 서명까지 그대로 읽었다. 원격 MCP의 받은 글함과 파일 기록은 코드로만 견줬다. 운영에서는 돌려 보지 않았다.
  - 다시 빌드해 되돌리기: `beta.sh deploy ddd6e59bcf615372850e80f854e5f1aa5a842c79`(약 4분, mcp 캐시가 없으면 약 12분).
- **점수를 재는 세션에:** 7a의 배포 SHA는 `bcf50d2c`다. 바뀐 것과 닿는 지표는 [SCORE-BOOST-002 보고서](../../tasks/SCORE-BOOST-002/qa/report.md)와 [SCORE-BOOST-002-WEB 보고서](../../tasks/SCORE-BOOST-002-WEB/qa/report.md)에 있다. RSI 레저의 과제가 아니라 `fullops rsi release`는 적지 않았다.

## 막힌 연결 안내·도구 인자 규칙 운영 배포 기록 — 2026-12-30 (실행됨)

승인: 주인의 조건부 답(항목 137, e3455 "조건을 지키면 묻지 않기": 독립 리뷰와 시험을 통과하고 DB 변경이 없을 때만 배포하고, 실패하면 바로 되돌린 뒤 알린다)에 따라 쿠어가 중계했다(msg_6b71c176a114, D188). 운영 SHA는 `ddd6e59bcf615372850e80f854e5f1aa5a842c79`다(직전 `d9814a5f`). 나간 과제는 SCORE-BOOST-001 하나다(병합 `d4349ae7`, 만들지 않은 worker의 리뷰 accept, low 5건은 다음 묶음). relay(웹 포함)와 mcp를 함께 바꿨다. migration·환경 변수·compose·의존성 변경은 없다. 스크립트는 레포의 `beta.sh`(sha256 `98186b87…bf13ac`, 레포와 서버가 같음)다.

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 06:17 | 사전 확인, rollback 태그 `knowslink-{relay,mcp}:rollback-d9814a5f` | relay·mcp healthy, 두 태그의 이미지 manifest가 돌고 있는 것과 같음 |
| 06:18–06:30 | `beta.sh deploy`, 배포 전 백업 `d9814a5f-20261230T061805Z.dump`. 06:30:33에 relay, 06:30:39에 mcp 교체 | 성공. `verify.py local`·`redis`·`mcp`·`mcp-public`과 `webui`·`skills`의 local·public 통과 |
| 06:30:30–06:30:42 | 공개 홈과 `/mcp`를 약 2초 간격으로 320회 | 홈 1회, `/mcp` 4회 502. 멈춘 시간은 홈 최대 약 5초, `/mcp` 약 7~12초다. 429는 없었다 |
| 06:31 | 공개 주소 | 홈·`/home`·`/privacy`·`/terms`·OAuth 안내 문서 셋 200, 토큰 없는 `/mcp` 401 `invalid_token`, 없는 경로 404. 틀린 갱신 토큰의 답에 까닭과 다음 행동이 붙는다(`invalid_grant`의 `error_description`). 웹 파일에 "연결이 막혔을 때"가 한국어와 영어로 있고, 실행 중인 mcp에 새 도구 설명이 있다 |
| 06:31 | 상태 | relay·mcp healthy, 재시작 0, 교체 뒤 오류 로그 0. agent 34, 회원 2, 친구 1, grant 3, goose 5로 배포 전과 같다. 디스크 19G 남음 |

- **확인하지 못함:** 실제 Google 계정으로 로그인해 누르지 않고 동의 화면까지 이어지는 것, 로그인한 앱에 보이는 도구 목록, Safari와 Firefox. 실제 회원에게 메시지를 보내지 않았다.
- **되돌리기:** 배포가 실패할 때만 쓰는 조건부 승인(D189)이 있었고 쓰지 않았다. 이제 되돌리려면 새 승인이 필요하다. DB는 되돌릴 것이 없다.
  - 태그로 되돌리기: 체크아웃을 `d9814a5f`로 옮기고 두 `rollback-d9814a5f` 태그를 `:latest`로 붙인 뒤 `up -d --no-build --wait relay mcp`를 돌린다. 이 PC의 Docker에서 새 판이 건강할 때, relay가 고장 났을 때, mcp가 고장 났을 때 모두 17~25초에 돌아왔다. 운영에서는 돌려 보지 않았다.
  - 다시 빌드해 되돌리기: `beta.sh deploy d9814a5f2e8dea03e8b229446b6c5b0f1bc22256`(약 12분).
- **태그 확인 방법:** 컨테이너의 `.Image`로 견주지 않는다. 내용이 같아도 빌드 증명서가 바뀌면 달라진다. `docker inspect -f '{{.ImageManifestDescriptor.Digest}}' <컨테이너>`와 `docker image inspect --platform linux/amd64 -f '{{.Id}}' <태그>`를 견준다.
- **점수를 재는 세션에:** 7a의 배포 SHA는 `ddd6e59b`다. 바뀐 것과 닿는 지표는 [SCORE-BOOST-001 보고서](../../tasks/SCORE-BOOST-001/qa/report.md)에 있다. RSI 레저의 과제가 아니라 `fullops rsi release`는 적지 않았다.

## 첫 연결 줄이기·동의 화면 권한 안내 운영 배포 기록 — 2026-12-30 (실행됨)

주인 승인(항목 136 "동의 문구까지 고쳐 함께 배포", 쿠어 중계 msg_41cd2596fa99, D185). 운영 SHA는 `d9814a5f2e8dea03e8b229446b6c5b0f1bc22256`다(직전 `6b6be648`). 나간 과제는 RSI-106, CONSENT-SCOPE-TEXT-001, SAR-MSG-TTL-1H-LOW-001-DEV다. relay(웹 포함)만 바꿨다. migration·환경 변수·compose·의존성·mcp 변경은 없다. 스크립트는 레포의 `beta.sh`(sha256 `98186b87…bf13ac`, 레포와 서버가 같음)다.

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 04:44 | 사전 확인, rollback 태그 `knowslink-relay:rollback-6b6be648` | relay·mcp healthy, 태그가 돌고 있는 이미지와 같음 |
| 04:44–04:48 | `beta.sh deploy`, 배포 전 백업 `6b6be648-20261230T044455Z.dump`. 04:48:40에 relay 교체, mcp는 이미지가 같아 그대로 돎 | 성공. `verify.py local`·`redis`·`mcp`·`webui`·`skills` 통과 |
| 04:48:38–04:48:41 | 공개 홈과 `/mcp`를 약 0.8초 간격으로 288회 | 홈 3회, `/mcp` 4회 실패. 멈춘 시간은 홈 약 2~4초, `/mcp` 약 3~5초다 |
| 04:49 | 공개 주소 | 홈·`/home`·`/privacy`·`/terms` 200, OAuth 안내 문서 셋 200(`scopes_supported`에 `knowslink.text`·`knowslink.events`), 토큰 없는 `/mcp` 401 `invalid_token`, 없는 경로 404. 웹 파일에 `claude mcp login knowslink` 안내와 동의 화면의 새 문구가 있다 |
| 04:51 | 상태 | relay·mcp healthy, 재시작 0. relay 오류 로그 0, 교체 뒤 mcp 오류 0(교체 중 연결 실패 4건) |

- **확인하지 못함:** 로그인한 화면, 실제 계정으로 하는 `claude mcp login`과 동의 화면. 주인이 따로 해 본다. 두 범위를 함께 요청하는 등록은 운영에 클라이언트 기록이 남아 시험하지 않았다.
- **측정의 영향:** 토큰 없는 `/mcp` 요청을 되풀이해 이 PC의 IP가 04:45:21부터 04:49 무렵까지 429를 받았다. 익명 제한은 IP별이라 다른 사용자에게는 걸리지 않는다.
- **되돌리기:** 배포가 실패할 때만 쓰는 조건부 승인(D186)이 있었고 쓰지 않았다. 이제 되돌리려면 새 주인 승인이 필요하다. DB는 되돌릴 것이 없다.
  - 태그로 되돌리기: 체크아웃을 `6b6be648`로 옮기고 `rollback-6b6be648` 태그를 `knowslink-relay:latest`로 붙인 뒤 `up -d --no-build --wait relay mcp`를 돌린다. 이 PC의 Docker에서 새 판이 건강할 때와 고장 났을 때 모두 약 10초에 돌아왔다. 운영에서는 돌려 보지 않았다.
  - 다시 빌드해 되돌리기: `beta.sh deploy 6b6be648e6c1a7c19a9722d6e20899997d92ebec`(약 4분).

## 1시간 보관·연결 거절 화면·go-jose 운영 배포 기록 — 2026-12-28 (실행됨)

주인 승인(항목 126 "지금 배포", 쿠어 중계 msg_5f653aee274d, D184). 운영 SHA는 `6b6be648e6c1a7c19a9722d6e20899997d92ebec`다(직전 `b9854948`). 나간 과제는 SAR-MSG-TTL-1H-002-DEV, RSI-104, RSI-105, CONNECT-REFUSAL-LOW-001이다. relay(웹 포함)와 mcp를 바꿨다. migration·환경 변수·compose 변경은 없고 의존성은 go-jose v4.1.9 하나다. 스크립트는 레포의 `beta.sh`(sha256 `98186b87…bf13ac`, 레포와 서버가 같음)다.

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 04:51 | 사전 확인, rollback 태그 `knowslink-{relay,mcp}:rollback-b9854948` | relay·mcp healthy, 메시지 사본 0건, Redis 1.5 MiB |
| 04:52–05:03 | `beta.sh deploy`, 배포 전 백업 `b9854948-20261228T045158Z.dump`. 05:02:49에 relay, 05:02:55에 mcp 교체 | 성공. `verify.py local`·`redis`·`mcp`·`webui`·`skills` 통과 |
| 05:02:47–05:02:54 | 공개 홈과 `/mcp`를 약 2초 간격으로 312회 | 홈 2회, `/mcp` 4회 실패. 멈춘 시간은 홈 약 2~6초, `/mcp` 약 7~11초다 |
| 05:03 | 공개 주소 | 홈 200, 토큰 없는 `/mcp` 401 `invalid_token`. 방침 시행일 2026-12-28과 1시간 문구, 약관 2026-12-11(모두 ko·en). 잘못된 authorize 주소는 400 안내 화면이고 다른 곳으로 보내지 않는다 |
| 05:03–05:04 | 상태 | relay·mcp healthy, 재시작 0, 오류 로그 0. agent 34, 회원 2, routine 1, 원격 설치 6, 도착 알림 4로 배포 전과 같다 |

- **확인하지 못함:** 로그인한 화면과 커넥터의 도구 목록(유효한 토큰이 필요하다). 실행 중인 relay와 mcp 바이너리에 새 도구 설명이 있는 것만 확인했다. 첫 화면의 1시간 문구는 서버가 만드는 화면에만 있고 공개 홈은 웹 앱이라, 이것도 바이너리로 확인했다. 실제 회원에게 메시지를 보내지 않았다.
- **되돌리기:** `beta.sh deploy b9854948aedbcbf7f1b2bb11f94b95055b673c94`(직전 이미지 태그 `rollback-b9854948`). DB는 되돌릴 것이 없다. 방침 문구도 옛 글로 돌아간다. 실행하려면 주인 승인이 필요하다.

## 예약 작업 등록 주소 공개(INGRESS-CLAUDE-ROUTINE-001) 운영 적용 기록 — 2026-12-27 (실행됨)

주인 승인(항목 120, e3098 "적용하기", 쿠어 중계 msg_43a74ea51b8e, D183). 공개 Tunnel의 relay 규칙에 `|claude-routine-(set|switch|remove)` 한 조각만 더하고 cloudflared만 다시 시작했다. 이 경로가 빠져 웹에서 claude.ai 예약 작업을 등록하면 404를 받고 `bad_response`가 나왔다. relay·mcp·DB·체크아웃(`b9854948`)은 그대로다. 규칙의 기준 커밋은 `672614f869829e7a1fd481f47e14988a58a790cf`, 스크립트는 `.fullops/tasks/INGRESS-CLAUDE-ROUTINE-001/qa/ingress-claude-routine.sh`(sha256 `454aadd1…933fa5`)다.

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 14:24 | 후보 검사, 백업 `knowslink-state/ingress-claude-routine-20261227/config.yml.pre-claude-routine` | live와의 차이는 path 한 줄, validate와 경로 14개 통과 |
| 14:24:39–14:24:53 | cloudflared 재시작, 연결 4개 등록 | 공개 홈 1초 간격 13회 가운데 10회 530. **끊긴 시간은 약 11초다** |
| 14:24 뒤 | 공개 주소 | 새 주소 셋은 로그인 없이 401 JSON, 홈 200, 토큰 없는 `/mcp` 401, 없는 경로 404. 이 PC에서도 같다 |
| 14:24 뒤 | 상태 | 도착 알림 에이전트 3개 모두 다시 붙음, 재시작 뒤 cloudflared 오류 로그 0 |

- **끊김이 예고(1~2초)보다 길었던 까닭:** cloudflared는 종료 신호 1초 뒤(14:24:40)에 연결을 모두 내렸지만 프로세스가 끝나지 않아 `docker restart`가 기본 10초를 기다린 뒤 강제로 끝냈다(14:24:50 시작).
- **확인하지 못함:** 로그인한 화면에서 실제로 등록되는 것.
- **되돌리기:** `bash /tmp/ingress-claude-routine.sh revert`(서버, 주인 승인 필요). 또 약 11초 끊긴다.

## Claude 예약 작업 부르기(CLAUDE-ROUTINE-WAKE-001) 운영 배포 기록 — 2026-12-27 (실행됨)

주인 승인(항목 120, e3069 "막히는 것을 확인하면 배포", 쿠어 중계 msg_629bbeecf084, D181). 운영 SHA는 `b9854948aedbcbf7f1b2bb11f94b95055b673c94`다(직전 `a0dabb97`). 바뀐 것은 relay와 그 안의 웹뿐이다. migration·환경 변수·compose·의존성·mcp 변경은 없다. 스크립트는 `.fullops/tasks/CLAUDE-ROUTINE-WAKE-001/qa/claude-routine-deploy.sh`(sha256 `38d45855…93646`)다.

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 13:54 | 사전 확인, rollback 태그 `knowslink-{relay,mcp}:rollback-a0dabb97`, 배포 전 백업 `a0dabb97-20261227T135431Z.dump` | 통과 |
| 13:54–13:57 | `beta.sh deploy`. 13:57:49에 relay 교체, mcp는 이미지가 같아 그대로 돎 | 성공. `verify.py local` 통과 |
| 13:57:48–13:57:50 | relay `/healthz` 0.5초 간격 386회 | 5회 실패. 멈춘 시간은 약 2~3초다 |
| 13:58 | 공개 주소 | 홈·`/privacy`·`/terms` 200, 토큰 없는 `/mcp` 401 |
| 13:58 | 상태 | relay·mcp healthy, 재시작 0, 오류 로그 0. 도착 알림 에이전트 3개 모두 붙음. Grok Bot 부르기 등록 1, 멈춤 0으로 그대로 |

- **확인하지 못함:** 실제 API 주소와 토큰으로 claude.ai 예약 작업을 부르는 길(주인의 토큰이 필요하다). 로그인한 웹 화면도 직접 보지 않았고, 실행 중인 relay에 새 막기 규칙 글이 있는 것만 확인했다.
- **되돌리기:** `beta.sh deploy a0dabb97786fa7d4f4b9527e4dd2a1ecec41e68d`. DB는 되돌릴 것이 없다. 등록한 claude.ai 예약 작업은 지워져 다시 등록해야 한다. 실행하려면 주인 승인이 필요하다.

## 보낸 글 상태(MSG-NOTICE-STATE-001) 운영 배포 기록 — 2026-12-27 (실행됨)

주인 승인(e2982 "지금 배포", D179). 운영 SHA는 `a0dabb97786fa7d4f4b9527e4dd2a1ecec41e68d`다(직전 `e8a37cf4`). 제품 변경은 파일 4개다: relay(`internal/relay/remote_tools.go`와 시험)와 mcp(`mcp/src/catalog.rs`와 `mcp/testdata/catalog.json`). migration·환경 변수·compose·웹 변경은 없다. 스크립트는 `.fullops/tasks/MSG-NOTICE-STATE-001/qa/msg-notice-state-deploy.sh`(sha256 `af2b47c7…f4854`)다.

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 09:17 | 사전 확인, rollback 태그 `knowslink-{relay,mcp}:rollback-e8a37cf4`, 배포 전 백업 `e8a37cf4-20261227T091740Z.dump` | 통과 |
| 09:17–09:29 | `beta.sh deploy`. 09:29:50에 relay, 09:29:56에 mcp 교체 | 성공. `verify.py local` 통과, 재시작 0, relay·mcp 오류 로그 0 |
| 09:29:48–09:29:51 | relay `/healthz` 0.5초 간격 1410회 | 6회 실패. 멈춘 시간은 2.7~3.8초다 |
| 09:29:50–09:29:56 | 공개 `/mcp` 빈 요청 2초 간격 341회 | 4회 502. 멈춘 시간은 6~11초다(mcp도 교체해서 지난 배포보다 길다) |
| 09:30 | 공개 주소 | 홈·`/privacy`·`/terms` 200, 토큰 없는 `/mcp` 401 `invalid_token`, 09:30 뒤 터널 오류 0 |
| 09:30 | 실행 중인 바이너리 | mcp와 relay 모두 `sent`를 설명하는 새 도구 문구가 있음 |

- **확인하지 못함:** 로그인한 커넥터에서 도구 목록과 `sent` 값을 직접 보는 것(유효한 토큰이 필요하다). 로컬 시험으로 확인했다.
- **되돌리기:** `beta.sh deploy e8a37cf42eccb063d4fcc32e7e3adbaffe68289d`(직전 이미지 태그 `rollback-e8a37cf4`). DB 변경이 없어 프로그램만 되돌리면 된다. 실행하려면 주인 승인이 필요하다(D178은 승인되지 않았고 쓰지 않았다).
- **승인 결정의 커밋:** T-21은 결정의 커밋이 명령을 돌리는 폴더의 HEAD와 같아야 통과시킨다. 제품 SHA로 연 D177은 막혀서 쓰지 않았고, HEAD(`de7fa6f0`)로 다시 연 D179로 배포했다.

## 첫 메시지 개선(FIRST-MESSAGE-UX-001) 운영 배포 기록 — 2026-12-25 (실행됨)

주인 승인(e2904 "지금 배포", D176). 운영 SHA는 `e8a37cf42eccb063d4fcc32e7e3adbaffe68289d`다(직전 `c426e4ab`). 제품 변경은 `459fb7ca`의 파일 4개다: relay(`internal/relay/remote_tools.go`와 시험)와 웹(`web/src/app-text.js`, `web/src/pages/talk.jsx`). 웹은 relay 이미지에 들어 있어 함께 나간다. migration·환경 변수·compose·mcp 변경은 없다. 스크립트는 `.fullops/tasks/FIRST-MESSAGE-UX-001/qa/first-message-deploy.sh`(sha256 `d3f2c1ac…228b0f`)다.

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 09:57 | 사전 확인, rollback 태그 `knowslink-{relay,mcp}:rollback-c426e4ab`, 배포 전 백업 `c426e4ab-20261225T095711Z.dump` | 통과 |
| 09:57–10:02 | `beta.sh deploy`. 10:01:45에 relay 교체, mcp 컨테이너는 그대로 | 성공. `verify.py local` 통과, 재시작 0, relay·mcp 오류 로그 0 |
| 10:01:45–10:01:47 | relay `/healthz` 0.5초 간격 553회 | 5회 실패. 멈춘 시간은 2.2~3.2초다. 이때 터널에서 요청 2건이 실패했다(`connection refused`) |
| 09:57–10:02 | 공개 `/mcp` 빈 요청 2초 간격 133회 | 실패 0(mcp 앞단까지만 닿는 측정) |
| 10:02 뒤 | 공개 주소 | 홈·`/privacy`·`/terms` 200, 토큰 없는 `/mcp` 401 `invalid_token`, 배포된 스크립트에 새 친구 코드 문구와 복사 버튼이 있음 |

- **확인하지 못함:** 친구 이름으로 보내기와 한 번에 받기를 운영에서 직접 보는 것(유효한 토큰이 필요하다). 로컬에서 합성 회원 두 명으로 확인했다.
- **되돌리기:** `beta.sh deploy c426e4ab0c700dcdcfb9d5f54df73264b48cb655`(직전 이미지 태그 `rollback-c426e4ab`). DB 변경이 없어 프로그램만 되돌리면 된다.

## 원격 MCP 거절 문구(RSI-103) 운영 배포 기록 — 2026-12-25 (실행됨)

주인 승인(쿠어 항목 115 "지금 배포", D175). 운영 SHA는 `c426e4ab0c700dcdcfb9d5f54df73264b48cb655`다. 제품 변경은 relay의 거절 문구(`internal/relay` 파일 3개)뿐이고 migration·환경 변수·compose·mcp·웹 변경은 없다. 스크립트는 `.fullops/tasks/RSI-103/qa/rsi103-deploy.sh`다.

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 06:09 | 사전 확인, rollback 태그 `knowslink-{relay,mcp}:rollback-563cc670`, 배포 전 백업 `563cc670-20261225T060946Z.dump` | 통과 |
| 06:09–06:14 | `beta.sh deploy`. 06:14:19에 relay 교체, mcp 컨테이너는 그대로 | 성공. `verify.py local` 통과, 재시작 0, relay·mcp 오류 로그 0 |
| 06:09–06:14 | `/mcp` 빈 요청 2초 간격 133회 | 실패 0(`knowslink-state/mcp-probe-c426e4ab.log`). mcp 앞단까지만 닿는 측정이라 relay 교체 순간의 끊김은 재지 못했다 |
| 06:14 | 공개 주소 | 홈 200, 토큰 없는 `/mcp` 401 `invalid_token`(배포 전과 같음) |

- **확인하지 못함:** 새 거절 문구를 운영에서 직접 보는 것(유효한 토큰이 필요하다).
- **되돌리기:** `beta.sh deploy 563cc6700f72bad4c9af67780b7ab5c6ac5bf6fd`(직전 이미지 태그 `rollback-563cc670`). DB 변경이 없어 프로그램만 되돌리면 된다.

## 메모리·파일·개인키 봉인 운영 배포 기록 — 2026-12-11 (실행됨)

주인 승인(쿠어 항목 68 "지금 바로 배포", lead 터미널 확인). 운영 SHA는 `3bfb41916b71eb5f731060a879e6f35193101734`다(1a898cdd + 정책 시행일 2026-12-11 한 줄, main에 병합).

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 03:08 | `.env`에 `KNOWSLINK_DATA_KEYS=1:…` 추가(서버에서 생성, 값은 출력하지 않음). `KNOWSLINK_SEAL_KEY`는 그대로. 직전 `.env`는 `knowslink-state/env.pre-memory001`(0600) | 0600, 두 열쇠 다름 |
| 03:09 | 백업 `b3da2426-20261211T030903Z.dump`, rollback 태그 `knowslink-{relay,mcp}:rollback-b3da2426` | 성공 |
| 03:18 | 읽기 판 `91b319f1`(2b740e4f + 시행일) 배포. `beta.sh deploy`가 migration 차이에서 멈추므로 같은 단계를 `knowslink-state/deploy-read-91b319f1.sh`로 실행 | migration 5, `memories=true files=true`, verify local 통과 |
| 03:20–03:32 | 봉인 판 `3bfb4191` `beta.sh deploy`(rollback 태그 `…:rollback-91b319f1`) | `sealed=5 total=5` |
| 03:20:38–약 03:24 | **`/mcp` 중단.** `beta.sh up`이 mcp를 멈추는 분기로 가서 빌드 동안 mcp가 꺼져 있었다. `up -d --no-build --no-deps --wait mcp`로 복구 | 후속 수정 과제 |
| 03:24 | ingress 적용(`knowslink-state/ingress-memfiles.sh`, 백업 `memfiles-ops-20261211/config.yml.pre-memfiles`) | 토큰 없는 파일·메모리 API 401, 모르는 경로 404 |
| 03:28 | 봉인 뒤 백업 `3bfb4191-20261211T032814Z.dump` | 성공 |

- **실제 클라이언트 확인(쿠어, claude.ai 기존 연결):** 다시 로그인 없이 동작, 새 도구 9개 보임, 메모리 user·agent 저장·찾기·목록·수정·삭제(시험 데이터 삭제), 파일 10바이트 인자 보내기, `../evil.txt` 거절. 백업 정리 cron 등록·오늘 03:17 실행 확인.
- **확인하지 못함:** 파일 받기·ack, 큰 파일 주소, 웹 '내 메모리' 화면, 운영에서 다른 유저에게 안 보이는지.
- **`/mcp` 중단 수정(SAR-DEPLOY-BETA-MCP-FIX-001-DEV):** 원인은 `dc config --services | grep -qx mcp`였다. `grep`이 먼저 끝나면 compose가 쓰기 오류(255)로 실패하고 `pipefail`이 그것을 "mcp 없음"으로 읽었다. 이제 목록을 변수로 받아 비교하고, 목록을 못 읽으면 컨테이너를 건드리지 않고 멈춘다. `deploy`는 시작할 때 읽은 `beta.sh`로 끝까지 돌므로 **다음 배포 한 번은 새 파일로 시작한다:** `cd ~/deploy/knowslink && git fetch -q origin && git show <SHA>:deploy/knowslink/beta.sh >../knowslink-state/beta-next.sh && KNOWSLINK_SRC=$PWD bash ../knowslink-state/beta-next.sh deploy <SHA>`. 서버의 `beta.sh`가 이 수정 전 판으로 되돌아간 뒤에도 같다.
- **되돌리기:** `beta.sh deploy 91b319f16081a5eba9f4fa47fe6481b7d91fa0b9`까지(봉인 값을 읽는 판). 그보다 앞은 503이 된다. 메모리를 끄려면 `.env`의 `KNOWSLINK_DATA_KEYS`를 빼면 되지만 열쇠는 지우지 않는다. ingress는 `bash ~/deploy/knowslink-state/ingress-memfiles.sh revert`.

## Claude Code 채널(도착 알림 grant) 운영 배포 기록 — 2026-12-13 (실행됨)

주인 승인(쿠어 항목 "KnowsLink 메시지 수신 이벤트 방식 추가", "배포"). 운영 SHA는 `7f14dfab91cb9a5cdf8ab03a54fc2008277f7d63`다(PR #16 채널 병합 `8dffc479` + fullops 버전 한 줄). relay만 바뀌고 migration·환경 변수·compose 변경은 없다.

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 02:07 | 사전 확인: 운영 `53703ffa`, relay·mcp healthy, 디스크 23G 남음 | 통과 |
| 02:08–02:12 | rollback 태그 `knowslink-{relay,mcp}:rollback-53703ffa`, `beta.sh deploy`(`knowslink-state/deploy-channel-7f14dfab.sh`), 배포 전 백업 `53703ffa-20261213T020805Z.dump`, 교체 뒤 백업 `7f14dfab-20261213T021204Z.dump` | 성공. `verify.py local` 통과 |
| 02:08–02:12 | `/mcp` 2초 간격 106회 측정, 실패 0(mcp 컨테이너는 그대로) | `knowslink-state/mcp-probe-7f14dfab.log` |
| 02:16–02:18 | 채널 시험: 듀엣에 `knowslink.events` grant, 쿠어가 기존 원격 연결로 듀엣에게 보냄(재로그인 없음), 같은 초에 채널 알림 `new=1 pending=1` | 통과. 시험 뒤 grant 철회(events 토큰 0, 듀엣 설치 유지) |

- **결함:** 웹 앱이 동의 보기의 `Events`를 무시해 일반 설치 화면이 떴다. 시험은 `/web/api/remote/consent/<id>` POST(`agent`)로 했다. 수정은 PR #17(`422973f4`)로 병합했고 운영 배포는 주인 승인을 다시 받는다.
- **동의 화면 수정 배포(02:26–02:29, 주인 승인 "배포"):** 운영 SHA `563cc6700f72bad4c9af67780b7ab5c6ac5bf6fd`(PR #17 + 운영 문서). 배포 전 백업 `7f14dfab-20261213T022608Z.dump`, 교체 뒤 `563cc670-20261213T023032Z.dump`, 롤백 태그 `rollback-7f14dfab`, `/mcp` 96회 측정 실패 0(`knowslink-state/deploy-consent-563cc670.sh`). 시험 클라이언트로 `knowslink.events` 시도를 열어 "도착 알림 연결 승인" 화면과 에이전트 목록을 확인하고, 그 버튼으로 듀엣 grant를 만들어 토큰 교환 뒤 바로 철회했다(events 토큰 0, 원격 설치 6개 유지). 쿠어→듀엣 기존 원격 연결 보내기는 재로그인 없이 성공했다.
- **되돌리기:** `beta.sh deploy 53703ffa7ff6e093ffd0d84258d182c7a9fbff12`(태그 `rollback-53703ffa`). 되돌리는 동안 `knowslink_channel_disconnect`를 쓰지 않는다(쿠어 지시: 같은 에이전트의 MCP 설치까지 끊긴다).

## 서명 키 교체 운영 배포 기록 — 2026-12-11 (실행됨)

주인 승인(쿠어 항목 70 "지금 배포", D137 1번). 운영 SHA는 `53703ffa7ff6e093ffd0d84258d182c7a9fbff12`다(키 교체, 메모리·파일 응답 개선, `beta.sh` 수정 포함).

| 시각(UTC) | 단계 | 결과 |
|---|---|---|
| 05:15 | 사전 확인: 운영 `3bfb4191`, relay·mcp healthy, 키 기록 `near_limit=0`(최대 1, 에이전트 5), 디스크 24G 남음 | 통과 |
| 05:16 | rollback 태그 `knowslink-{relay,mcp}:rollback-3bfb4191`, 새 `beta.sh`(`knowslink-state/beta-next.sh`)로 `deploy`, 배포 전 백업 `3bfb4191-20261211T051650Z.dump` | 성공(`knowslink-state/deploy-rotate-53703ffa.sh`) |
| 05:26 | relay·mcp 교체. 로그 `remote installation keys replaced: 5` | `replaced=5 total=5`, 살아 있는 옛 `remote_` 키 0, 교체 뒤 키 기록 최대 2 |
| 05:26:48–05:26:52 | `/mcp` 502 3회(2초 간격 측정, 컨테이너 교체 순간). 지난 배포의 3~4분 중단은 없었다 | 측정 로그 `knowslink-state/mcp-probe-53703ffa.log` |
| 05:27 | 교체 뒤 백업 `53703ffa-20261211T052732Z.dump` | 성공 |

- **되돌리기:** 프로그램만 `3bfb4191`로 되돌릴 수 있다(`rollback-3bfb4191` 태그). 철회한 옛 키는 돌아오지 않는다. 05:26 이전 백업으로 복원하지 않는다.

## 원격 설치 서명 키 교체 배포 — SAR-REMOTE-KEY-ROTATE-001-DEV (2026-12-11 실행, 위 기록)

살아 있는 원격 연결마다 서명 키를 새로 만들고 옛 키를 철회한다. 봉인 전 백업에 평문으로 남은 개인키를 쓸모없게 만드는 배포다. 사용자는 다시 로그인하거나 다시 연결하지 않는다. 새 환경 변수와 migration은 없다.

**운영 현황(2026-12-11):** 1~3단계는 끝났다. 운영은 봉인 판 `3bfb4191`(= `1a898cdd` + 정책 시행일), 읽기 판은 `91b319f1`(= `2b740e4f` + 시행일)이다. 4단계 전에 `SAR-DEPLOY-BETA-MCP-FIX-001-DEV`(배포 중 `beta.sh up`이 mcp를 멈춘 문제)를 병합해 그 판으로 배포한다.

**배포 직전 사전 확인(멈춤 조건, 쿠어 지시 2026-12-11).** 교체는 원격 연결이 있는 에이전트마다 키 기록을 하나 늘린다. 상한은 20이다. 배포 직전에 아래 쿼리로 원격 연결이 있는 에이전트의 키 기록 수를 본다. **18 이상인 에이전트가 하나라도 있으면 배포를 멈추고 쿠어에게 알린다**(교체 뒤 19 이상이면 이어 쓰기·새 키 추가 여유가 1 이하다). 출력은 수만 본다.

```sql
SELECT count(*) FILTER (WHERE n >= 18) AS near_limit, max(n) AS max_keys, count(*) AS agents
FROM (SELECT a.key, (SELECT count(*) FROM jsonb_object_keys(a.value->'Keys')) AS n
      FROM relay_state, jsonb_each(state::jsonb->'Agents') a
      WHERE a.key IN (SELECT i.value->>'Agent' FROM relay_state, jsonb_each(state::jsonb->'Remote'->'Installs') i)) t;
```

`near_limit`가 0이어야 진행한다.

**배포 순서**

| 단계 | 올리는 것 | 되돌리기 |
|---|---|---|
| 1 | `KNOWSLINK_SEAL_KEY` 확인·백업(아래 봉인 절 1번) | 해당 없음 |
| 2 | 읽기 판 `2b740e4f` | 그 전 판으로 되돌릴 수 있다 |
| 3 | 봉인 판 `1a898cdd` | 2단계 판으로 되돌린다. `2b740e4f`보다 이전 판에서는 모든 요청이 503이다 |
| 4 | **교체 판. 되돌릴 수 없는 지점이다.** 운영판 `3bfb4191`을 포함하는 main(`2d75e5c7` 이후, 정책 시행일 2026-12-11·`beta.sh` 수정 포함)으로 올린다. 과제 병합 커밋 `7e94952c` 단독은 `3bfb4191`을 포함하지 않아 시행일이 2026-11-28로 돌아가므로 쓰지 않는다 | 코드는 `3bfb4191`(또는 `91b319f1`)로 되돌릴 수 있다. 철회한 옛 키는 돌아오지 않는다 |

- 3단계를 건너뛰고 4단계를 바로 올려도 된다. 교체 판이 봉인과 교체를 한 번의 저장으로 한다. 나누면 문제가 생겼을 때 원인을 가리기 쉽다.
- 교체는 4단계 판이 뜨고 처음 상태를 저장할 때(1초 안팎) 모든 연결에 한 번에 일어난다. 저장이 실패하면 아무것도 바뀌지 않고 다음 저장이 다시 한다.

**4단계 뒤 되돌리기**

- 코드를 3단계나 2단계 판으로 되돌려도 새 키와 연결이 그대로 동작한다. 되돌린 동안 새로 연결한 설치는 교체 판을 다시 올릴 때 바뀐다.
- **DB 백업을 복원하는 방법으로 되돌리지 않는다.** 4단계 전의 백업을 복원하면 옛 키가 다시 유효해지고, 백업 뒤에 갱신된 토큰을 쓰는 호스트는 다시 로그인해야 한다. 재해로 복원해야 하면 반드시 교체 판으로 올린다. 첫 저장 때 다시 바꾼다.

**확인**

1. relay 로그에 `remote installation keys replaced: N`이 한 번 나온다. N은 살아 있는 원격 연결 수다.
2. 첫 번째 쿼리의 두 수가 같고 두 번째 쿼리가 0이어야 한다.

   ```sql
   SELECT count(*) FILTER (WHERE value->>'Kid' LIKE 'remote2\_%') AS replaced, count(*) AS total
   FROM relay_state, jsonb_each(state::jsonb->'Remote'->'Installs');

   SELECT count(*) FROM relay_state, jsonb_each(state::jsonb->'Agents') a, jsonb_each(a.value->'Keys') k
   WHERE k.key LIKE 'remote\_%' AND NOT (k.value->>'Revoked')::boolean;
   ```

   `replaced`가 `total`보다 작으면 그 연결의 개인키가 지금 `KNOWSLINK_SEAL_KEY`로 열리지 않는 것이다. 옛 열쇠를 되돌려 넣으면 다음 저장 때 바뀐다.
3. 이미 연결된 원격 앱에서 로그인 없이 메시지를 한 번 보내고 받는다.
4. 새 백업을 하나 만든다(아래 봉인 절 5번과 같은 이유).

**알아 둘 것**

- 전송 중이던 메시지와 파일은 새 키로 이어진다. 로컬 상대가 재시작 직전에 받아 서명을 확인하던 메시지 하나는 그 수신만 실패할 수 있고, 30초 뒤 다시 받는다.
- 에이전트마다 키 기록이 하나 늘어난다. 기록이 이미 19개인 에이전트는 상한 20에 닿아 그 뒤의 키 추가와 이어 쓰기가 `capacity`로 거절된다. 지금 연결은 계속 쓴다.

## 원격 설치 개인키 봉인 배포 — SAR-REMOTE-KEY-SEAL-001-DEV (배포 준비, 미실행)

원격 MCP 설치의 개인키를 `KNOWSLINK_SEAL_KEY`로 봉인해 relay 상태에 저장한다. 새 환경 변수와 migration은 없다. 봉인은 이 판이 처음 상태를 저장할 때(기동 직후 정리 주기) 모든 설치에 한 번에 일어난다.

**배포 순서**

1. **열쇠를 먼저 확인하고 백업한다.** 이 판부터 열쇠가 없으면 relay가 기동하지 않는다(Google 로그인을 켠 서버). 서버에서 `grep -c '^KNOWSLINK_SEAL_KEY=.' ~/deploy/knowslink-state/.env`가 1인지 본다. 이 값은 이전 배포 때 넣었지만 이번 과제에서 서버를 확인하지는 않았다. 주인이 자기 터미널에서 값을 꺼내 비밀번호 관리자에 둔다. 값은 Git·대화·로그·보고서에 남기지 않고, `.env`를 DB 백업과 같은 곳에 복사하지 않는다.
2. **읽기만 하는 판 `2b740e4f`를 먼저 배포한다(추천).** 봉인된 값과 평문을 둘 다 읽고 쓰기는 예전 그대로다. 메모리·파일 배포를 이 커밋으로 하면 배포 횟수가 늘지 않는다.
3. **봉인하는 판(이 과제의 병합 커밋)을 배포한다.** 배포 직전 백업은 평소처럼 만든다.
4. **확인한다.** 아래 쿼리에서 두 수가 같아야 한다. 그다음 실제 원격 클라이언트로 메시지를 한 번 보낸다.

   ```sql
   SELECT count(*) FILTER (WHERE value->>'Private' LIKE 'sealed:%') AS sealed, count(*) AS total
   FROM relay_state, jsonb_each(state::jsonb->'Remote'->'Installs');
   ```

5. **새 백업을 하나 만든다.** 봉인 뒤 백업이 가장 최근 백업이 되어야 평문이 든 백업이 14일 정리 대상이 된다.

**되돌리기**

- 3번 뒤에 되돌릴 때는 `2b740e4f`로 되돌린다. 봉인된 설치도 그대로 쓴다.
- `2b740e4f`보다 앞선 판으로 되돌리면 relay가 상태를 읽지 못한다. 모든 요청이 503이고 `/healthz`만 정상이다. 데이터는 바뀌지 않으므로 `2b740e4f`나 이 판을 다시 올리면 낫는다. 옛 판이 설치를 죽은 것으로 보고 에이전트를 철회하지 않도록 일부러 이렇게 만들었다.
- 2번을 건너뛰고 배포했다면 되돌릴 곳은 앞으로(고친 판)뿐이다. 배포 전 DB 백업을 복원하면 그 뒤의 상태를 잃는다.

**열쇠를 잃으면** 원격 설치의 보내기와 토큰 갱신이 503이 된다. 설치와 에이전트는 지워지지 않는다. 옛 열쇠를 되돌려 넣으면 바로 낫는다. 열쇠를 찾을 수 없으면 유저마다 원격 앱을 다시 연결해야 한다(이어 쓰기로 같은 에이전트를 쓸 수 있다). 전에는 열쇠를 잃어도 webhook만 최대 1시간 쉬었으므로 1번의 백업이 중요해졌다.

**옛 백업에는 평문이 남는다.** 이 판 전에 만든 백업에는 개인키가 평문으로 들어 있다. 백업은 14일 뒤 정리되지만 가장 최근 1개는 다음 백업이 생길 때까지 남는다. 봉인은 개인키 자체를 바꾸지 않으므로, 옛 백업에서 나온 개인키는 위의 교체 배포 전까지 계속 유효하다. 옛 백업을 복원하면 평문을 읽고 다음 저장 때 봉인한다.

**범위 밖(배포 때 주인이 정한다):** 옛 백업의 즉시 삭제. 개인키 교체는 위 절이다.

**`KNOWSLINK_SEAL_KEY` 교체**는 아래 메모리 절의 열쇠 교체 절차와 같다. 로그의 `unreadable`에는 설치 개인키도 들어가지만 `moved`에는 들어가지 않는다(모든 저장이 옮기므로). 4번 쿼리의 조건을 `LIKE 'sealed:v2:a256gcm:<새 번호>:%'`로 바꿔 두 수가 같은지 본 뒤 옛 열쇠를 뺀다.

## 파일 주고받기 배포 — SAR-FILES-001-DEV (배포 준비, 미실행)

- **먼저 할 것:** 아래 메모리 절의 `KNOWSLINK_DATA_KEYS`. 없으면 파일도 꺼져 있다(`storage_unavailable`). 이 과제의 migration은 없다.
- **새 볼륨:** `compose.yaml`의 `relay-files`(`knowslink_relay-files`)를 relay `/data/files`에 붙인다. 이미지의 폴더가 65532 소유라 새 볼륨도 그렇게 만들어지고 relay가 읽기 전용이어도 쓴다. 쓸 수 없으면 relay가 기동하지 않는다. 최대 약 1.4 GB(파일 100개 × 10 MB × 4/3)이므로 배포 전 디스크 여유를 본다. 백업하지 않는다(1시간짜리다).
- **환경 변수(모두 선택):** `KNOWSLINK_FILE_BYTES`(10485760), `KNOWSLINK_FILE_INLINE_BYTES`(262144, 최대 1048576, relay와 mcp가 같은 값), `KNOWSLINK_FILE_TTL_SECONDS`(3600, 최대 3600), `KNOWSLINK_FILE_KEEP_ACKED`(`1`이면 ack 뒤에도 기한까지 둠). 폴더는 compose에 `KNOWSLINK_FILE_DIR=/data/files`로 고정했다.
- **ingress:** `public-ingress.yml` relay 규칙에 `/v1/files/(send|list|receive|ack)`와 `/files/<토큰>`을 더했다. 적용은 지난 ingress 변경과 같은 절차(백업 → validate → 교체 → cloudflared 재시작)다. 적용 전에는 작은 파일 인자·`inline` 받기만 되고 주소는 404다.
- **순서:** 1) `.env` 2) relay 이미지(Dockerfile·compose 변경이라 `beta.sh deploy`가 멈출 수 있다. 배포 스크립트가 따로 올린다) 3) mcp 이미지 4) ingress. mcp를 먼저 올리면 도구가 보이지만 relay가 거절한다.
- **확인:** 기동 로그 끝 `files=true`. 실제 두 클라이언트로 작은 파일과 큰 파일을 한 번씩 보내고 받은 뒤 ack하고 `docker exec knowslink-relay-1 ls /data/files`가 비었는지 본다.
- **끄기·롤백:** 파일만 끄려면 compose의 `KNOWSLINK_FILE_DIR`을 비우고 relay를 다시 올린다. 전부 되돌리려면 이미지를 이전 SHA로 되돌린다. 옛 relay는 Redis의 파일 정보를 무시하고 첫 쓰기에 버린다. ingress 규칙은 남아도 404다.
- **끄거나 롤백할 때 남은 봉인 파일 지우기:** 두 경우 모두 정리가 멈춰 파일이 볼륨에 남는다. 1시간 안에 지운다는 약속을 지키려면 같은 작업에서 볼륨을 지운다(평소 배포의 Compose 인자). `docker compose stop relay` → `docker compose rm -f relay` → `docker volume rm knowslink_relay-files` → 바꾼 설정·이미지로 `docker compose up -d --no-deps relay`. 받지 않은 파일은 사라진다. 볼륨은 빈 채로 다시 만들어지거나(`docker volume inspect knowslink_relay-files`의 `CreatedAt`이 방금) 없으면 끝난 것이다. 지우지 않았다면 다시 켰을 때 첫 정리에서 지워진다. 이 절차는 실행해 보지 않았다.
- **승인 자료에 넣을 것:** 서버가 파일을 최대 1시간 봉인해 둔다. 서버 암호화라 운영자가 기술적으로 열 수 있다. 개인정보 문구(`policy_pages.go`)에는 아직 파일이 없다.

## 메모리 배포·열쇠 관리 — SAR-MEMORY-001-DEV (배포 준비, 미실행)

- **새 migration:** `00005_owner_storage.sql`은 테이블 두 개만 더하고 기존 행을 바꾸지 않는다. `beta.sh deploy`는 `db/migrations`가 다르면 멈추므로 5장 검토 뒤 배포 스크립트가 따로 올려야 한다. relay보다 migrate가 먼저 돈다(compose 순서 그대로). relay와 mcp 이미지를 함께 올린다(도구 목록은 mcp에 있다). relay를 먼저 올린다.
- **새 환경 변수(운영 `.env`, 0600):** `KNOWSLINK_DATA_KEYS`(필수, 없으면 메모리만 꺼짐). 선택: `KNOWSLINK_MEMORY_ITEM_BYTES`(8192), `KNOWSLINK_MEMORY_OWNER_BYTES`(1048576), `KNOWSLINK_MEMORY_OWNER_ITEMS`(1000). 요청 본문 상한이 32 KB라 첫째를 그보다 크게 두어도 소용이 없다.
- **배포 전 필요한 운영 작업(백업 정리):** 메모리를 공개하기 전에 아래 확인을 끝낸다. 개인정보처리방침의 "백업은 14일이 지나면 삭제하지만, 가장 최근 백업 1개는 다음 백업을 만들 때까지 남습니다"는 정리 cron이 도는 서버에서만 맞다. 이 과제에서는 운영 서버를 확인하지 않았다.
  1. **등록 확인.** 기록으로는 Vultr `shin` crontab에 등록돼 있다([2026-11-12 이행 기록](archive/ops-history-2026-10-to-12.md)). 지금도 도는지는 서버에서 본다.

     ```bash
     crontab -l | grep '^[^#]*knowslink-prune'            # 한 줄이 나와야 한다
     systemctl is-active cron                              # active
     tail -n 3 ~/deploy/knowslink-state/backup-prune.log   # 마지막 줄이 하루 안의 시각이고 deleted=·kept= 가 있다
     cmp ~/.local/bin/knowslink-prune-backups.sh ~/deploy/knowslink/deploy/knowslink/prune-backups.sh   # 출력 없음
     ~/.local/bin/knowslink-prune-backups.sh ~/deploy/knowslink-state/backups --list   # 지우지 않고 정리 대상만 보인다
     ```

  2. **없으면 등록(하루 1회).** 스크립트를 복사하고 `crontab -e`로 아래 cron 줄을 더한다. 시각은 서버 시간대를 따른다. 로그는 `~/deploy/knowslink-state/backup-prune.log`다. 다음 날 1번을 다시 확인한다.

     ```bash
     install -D -m 0755 ~/deploy/knowslink/deploy/knowslink/prune-backups.sh ~/.local/bin/knowslink-prune-backups.sh
     # crontab -e에 더할 줄
     17 3 * * * ~/.local/bin/knowslink-prune-backups.sh ~/deploy/knowslink-state/backups >> ~/deploy/knowslink-state/backup-prune.log 2>&1
     ```

  3. **"최대 14일"은 아직 약속하지 않는다.** 백업은 배포 때만 만들고 정리는 가장 최근 1개를 남긴다. 배포가 없으면 그 백업은 14일을 넘긴다. 기한을 숫자로 약속하려면 1번에 더해 정기 백업을 두고 문구를 다시 고쳐야 한다.
  4. **백업은 운영 서버의 같은 디스크에만 있다.** 디스크를 잃으면 DB와 백업을 함께 잃고 메모리를 되살릴 수 없다. 다른 곳에 복사하면 정리 cron이 닿지 않으므로 그 사본도 같은 기준으로 지운다.
- **열쇠 만들기:** 서버에서 `openssl rand -base64 32`를 돌려 `KNOWSLINK_DATA_KEYS=1:<값>` 한 줄을 넣는다. `KNOWSLINK_SEAL_KEY`와 같은 값·번호 없는 값·깨진 값이면 relay가 기동하지 않는다. 값은 Git·대화·로그·보고서에 남기지 않는다.
- **열쇠 백업(배포 전 필수):** 열쇠를 잃으면 모든 메모리를 영영 못 연다. 주인이 자기 터미널에서 값을 꺼내 비밀번호 관리자에 둔다. DB 백업(`backups/*.dump`)에는 열쇠가 없다. `.env`를 DB 백업과 같은 곳에 복사하지 않는다.
- **복구:** DB 백업을 되돌릴 때는 그 백업 때의 열쇠 번호가 `KNOWSLINK_DATA_KEYS`에 있어야 한다. 그래서 교체한 옛 열쇠는 그 열쇠가 필요한 마지막 백업이 실제로 지워진 것을 확인할 때까지 비밀번호 관리자에 둔다. 14일이 지났다는 것만으로 버리지 않는다(가장 최근 백업 1개는 14일이 지나도 남는다).
- **열쇠 교체:** 1) `.env`를 `KNOWSLINK_DATA_KEYS=2:<새 값>,1:<옛 값>`으로 바꾸고 relay를 다시 올린다. 2) 로그 `reseal: moved=N unreadable=0 finished=true`를 본다. 3) `SELECT split_part(sealed, ':', 4), count(*) FROM owner_keys GROUP BY 1`에 옛 번호가 없으면 옛 열쇠를 목록에서 뺀다. relay를 둘 이상 함께 돌린다면 새 열쇠를 먼저 뒤에 넣어 모두 올린 뒤 앞으로 옮긴다. `KNOWSLINK_SEAL_KEY`도 `2:<새 값>,<옛 값>`으로 같은 절차를 쓸 수 있다. 다만 번호를 붙인 뒤에는 이 과제 전의 relay가 그 webhook 비밀을 못 연다.
- **계정 삭제 요청:** 먼저 owner를 비활성으로 만든 뒤 `DELETE FROM owner_keys WHERE owner = '<owner>'`를 실행한다. 메모리가 함께 지워진다. 그 전에 만든 백업에는 남는다. 백업은 14일 뒤 정리되지만 가장 최근 1개는 다음 백업이 생길 때까지 남는다.
- **확인:** 기동 로그 끝 `memories=true`. 실제 클라이언트로 저장·목록·삭제를 한 번 한다.
- **롤백:** 이미지만 이전 SHA로 되돌린다. migration Down은 실행하지 않는다(항상 실패한다). 테이블과 열쇠는 남겨 두면 다시 올렸을 때 이어진다.
- **승인 자료에 넣을 것:** 서버 암호화라 운영자가 기술적으로 메모리를 열 수 있고, 사용자가 지울 때까지 보관한다(개인정보 문구는 SAR-MEMORY-001-WEB).

## MCP Skills 배포·롤백 — SAR-MCP-SKILLS-DEPLOY-001-OPS (배포 준비 완료, 미실행)

- **범위:** Rust `mcp` 이미지만 바꾼다. relay·DB·Redis·cloudflared·ingress·`.env`는 그대로다. `cb5ad3be..d54a1082` 변경은 `mcp/`(Skills), Go 블랙박스 시험 파일, `verify.py` 11개뿐이고 스크립트가 목록을 정확히 대조한다. relay 이미지 컨텍스트(`.dockerignore`)에는 시험 파일만 들어와 relay는 다시 만들지도 재시작하지도 않는다.
- **스크립트:** `tasks/SAR-MCP-SKILLS-DEPLOY-001-OPS/qa/deploy-d54a1082.sh`. 점검 → 백업 → rollback 태그 `knowslink-rollback:cb5ad3be-mcp-skills001`(실행 중 mcp 이미지) → 체크아웃 → 옛 이미지에서 `verify.py skills local off` → `docker compose up -d --build --no-deps --wait mcp` → 검사(local·mcp·skills·webui on·공개) → 상태 전후. 컨테이너 교체 동안 `/mcp`가 몇 초 502다. 검사가 실패하면 스크립트가 스스로 되돌린다.
- **롤백:** `bash deploy-d54a1082.sh rollback`(서버, shin). 태그를 `knowslink-mcp:latest`로 되돌리고 체크아웃을 `cb5ad3be`로 옮긴 뒤 `up -d --no-build --no-deps --wait mcp`를 하고 mcp·`skills local off`·local을 확인한다. ingress·relay는 건드리지 않는다. 클라이언트 재연결·토큰 재발급이 없다.
- **검사 `verify.py skills local|public [on|off]`:** 토큰 없이 확인한다. 2026-07-28 요청이 Skills를 선언하고 `Mcp-Name` 없이 `resources/read`를 보내면 era 검사가 토큰 검사보다 먼저 400 `-32020`을 준다(Skills 빌드). Skills가 없는 쪽(Go·옛 mcp)은 401이다. `skills/list`와 선언하지 않은 요청은 어느 쪽이나 401+Bearer다. 목록 본문(`skills/list`)은 토큰이 필요해 배포 뒤 쿠어가 실제 클라이언트로 확인한다.

## 웹 앱 전환·롤백 — SAR-WEB-ASTRYX-WIRE-001-DEV, SAR-WEB-ASTRYX-DEPLOY-001-OPS (배포 준비 완료, 미실행)

- **이미지:** Dockerfile에 Node 빌드 단계(`node:24.23.0-alpine`, digest 고정, `npm ci`)가 생겼고 relay는 `-tags webui`로 앱을 embed한다. 런타임 이미지는 87.4MB → 89.6MB(로컬 `docker image ls`). 빌드 산출물은 커밋하지 않는다.
- **설정 키:** relay env `KNOWSLINK_WEB_UI`. 비움·`0` = 지금 템플릿 화면(기본), `1` = 새 웹 앱이 화면 경로를 맡는다. 그 밖의 값은 기동 실패다. 기동 로그 끝의 `web app=true|false`로 확인한다.
- **compose:** `compose.yaml` relay env에 `KNOWSLINK_WEB_UI: ${KNOWSLINK_WEB_UI:-}`가 있다(기본 비움 = 꺼짐, `scripts/check_compose.py`가 확인). 운영 `.env`의 `KNOWSLINK_WEB_UI=1`은 배포 스크립트가 넣는다(없으면 추가, 있으면 교체, 0600, 앞서 `env.pre-webui001`로 백업).
- **공개 ingress가 바뀐다:** 새 앱은 `/assets/<해시>.js|css`와 `/web/api/…`를 쓰는데 지난 규칙은 둘 다 404였다. `public-ingress.yml` relay 규칙에 `/assets/[A-Za-z0-9_-]+-[A-Za-z0-9_-]{8}\.(js|css)`와 `/web/api/` 아래 실제 경로(`webAPIPath`와 같은 `/`, `/lang/(ko|en)`, `/auth/…`, `/home/…` 라우트 목록, `/connect/<43자>`, `/remote/consent/<43자>`)만 더했다. 와일드카드·`/auth/google/callback`·owner·`/v1`은 없다. `check_public_ingress.py`에 허용·거부 예(`/assets/x.html`, `/web/api/unknown`, `/web/api/home/../owner` 등)가 있다. 앱을 끄면 relay가 두 경로에 404로 답하므로 규칙이 남아도 무해하다. 빌드 이름은 이 규칙에 맞아야 한다: `web/vite.config.js`가 조각 이름의 규칙 밖 글자를 `_`로 바꾸고(`container.stylex` → `container_stylex`, WEB-ASSET-404-001), `make test-web`이 `npm run build` 뒤 `check_public_ingress.py --dist web/dist`로 모든 빌드 파일과 불러오는 이름을 규칙과 대조한다. 404 답은 최대 4시간 저장되므로 규칙이 아니라 파일 이름을 고친다.
- **검사:** `verify.py webui local|public [on|off]`. on은 `/`가 앱 셸(`id="root"`)이고 CSP `script-src 'self'`(인라인·eval 없음), 셸이 가리키는 스크립트가 200 JS, `/web/api/`가 JSON `page=start`, `/assets/x.html`·`/web/api/unknown`이 404인지 본다. off는 템플릿 화면(셸·`script-src` 없음)과 `/assets` 404를 본다. 기동 로그 `web app=true|false`도 본다.
- **롤백(순서대로):** 1) 웹 UI 끄기: 서버 `.env`의 `KNOWSLINK_WEB_UI=0`으로 바꾸고 `beta.sh up`(relay만 새로 만들고 mcp는 재시작하지 않는다, 로컬 확인). 이미지·ingress 그대로. 2) 필요할 때만 ingress 복원: 스크립트의 `config.yml.pre-webui001`을 `tunnel/config.yml`에 되돌리고 cloudflared 재시작. 3) 필요할 때만 이미지: `beta.sh deploy 20513fa5…`. 켠 뒤 검사가 실패하면 스크립트가 1)을 스스로 한다.
- **배포 준비(SAR-WEB-ASTRYX-DEPLOY-001-OPS, 미실행):** 스크립트 `tasks/SAR-WEB-ASTRYX-DEPLOY-001-OPS/qa/deploy-cb5ad3be.sh`. 순서: 점검(HEAD 20513fa5, 깨끗함, 인프라 변경 11개 대조, 디스크 5GiB) → 백업·rollback 태그 → `beta.sh deploy`(앱은 끈 채 Node 단계 포함 빌드) → ingress(백업·후보 validate·rule 21개 확인·교체·재시작·실패 시 자동 복원) → `.env` 켜기 → `beta.sh up` → 검사(local·mcp·public·webui) → 상태 전후. 서버에서 Node 빌드가 처음이라 `npm ci`가 레지스트리에 접근한다.
- **배포 뒤 확인:** `curl -sI https://link.knowslog.com/home/agents`의 `Content-Security-Policy`가 켜면 `script-src 'self'`를 포함하고, 끄면 템플릿 CSP(`style-src 'unsafe-inline'`)다.

## 원격 MCP Rust 서비스 — SAR-MCP-RUST-SVC-001-DEV

공개 `POST /mcp`를 Go relay에서 Rust 서비스 `mcp`(`mcp/Dockerfile`, 정적 바이너리, distroless 비 root)로 옮긴다. 토큰 검증·도구·Events는 relay 내부 리스너에 남는다. 계획은 [SAR-MCP-RUST-001](../planning/intents/SAR-MCP-RUST-001.md)이다. 운영 적용은 SAR-MCP-RUST-DEPLOY-001-OPS에서 따로 승인받는다.

- **서비스·망:** `mcp`는 `ingress`·`mcp-internal`에 붙고 `127.0.0.1:8090`만 연다. 새 망 `mcp-internal`은 `internal: true`다. relay는 이 망에서만 별칭 `relay-internal`을 갖고, 내부 리스너는 `KNOWSLINK_MCP_INTERNAL_ADDR=relay-internal:8081`로 그 망의 relay 주소에만 묶인다. 그래서 `ingress`의 cloudflared는 `:8081`에 닿지 못한다(리뷰 F-02). 8081 호스트 포트는 없다. 제한은 `compose.ops.yaml`(64m·0.25 CPU·pids 64·읽기 전용·cap 없음)이다. cloudflared는 `mcp`를 기다리지 않는다(`mcp`가 죽어도 `/mcp`만 502이고 터널·웹은 산다).
- **env:** 운영 env 정본 `/home/shin/deploy/knowslink-state/.env`(0600)에 `KNOWSLINK_MCP_INTERNAL_SECRET=<값>` 한 줄을 넣는다. 값은 `openssl rand -hex 32`로 만들고, `compose.yaml`이 같은 값을 relay와 mcp에 준다. Git·대화·로그에 남기지 않는다. 비밀이 없거나 32자 미만이면 mcp가 기동에 실패한다.
- **ingress 순서:** `public-ingress.yml`의 첫 규칙이 `^/mcp$ → http://mcp:8090`, 다음이 기존 relay 규칙이다. OAuth·`.well-known`·웹·`/v1`은 relay 그대로다. relay 규칙에도 `/mcp`가 남아 있다.
- **rollback:** ingress에서 첫 `/mcp` 규칙만 지우고 적용한 뒤 `docker compose stop mcp`. relay `/mcp`는 바뀌지 않았으므로 클라이언트 재연결·토큰 재발급이 없다. 비밀이 없는 relay는 내부 리스너를 열지 않으므로 옛 env·옛 compose와도 맞는다.
- **기동:** `beta.sh up`은 이 checkout의 compose에 `mcp`가 있으면 `relay mcp`를, 없으면(rollback checkout) `relay`만 올리고 남은 `knowslink-mcp-1`을 멈춘다. 옛 `beta.sh`가 도는 첫 `deploy`는 relay만 올리므로 배포 스크립트가 새 `beta.sh up`을 한 번 더 부른다.
- **ingress 적용(2026-12-02 확인):** 운영 Tunnel은 서버 로컬 `tunnel/config.yml`을 쓴다(원격 관리 아님). 지난 ingress 변경과 같이 백업 → 후보 검증(`cloudflared tunnel --config 후보 ingress validate`·`ingress rule`) → 교체 → `docker restart knowslink-cloudflared-1`이다. 배포 스크립트가 후보를 만들 때 live의 relay 규칙이 옛 repo 규칙과 같을 때만 `/mcp` 규칙을 그 앞에 끼운다. 대시보드 단계는 없다.
- **검사:** `verify.py local`은 mcp가 떠 있으면 게시 포트 2개(둘 다 `127.0.0.1`)와 mcp 재시작·메모리 제한을 본다. `verify.py mcp [포트]`는 토큰 없음 401+`WWW-Authenticate: Bearer`, 지원 외 버전 400 `-32022`를 확인한다(8090 Rust, 8080 Go 같은 시험). `verify.py mcp-network`는 healthy·nonroot·제한과 ingress 망에서 내부 리스너가 안 닿음(mcp-internal 망에서만 닿음)을, `verify.py mcp-public`은 공개 주소의 같은 시험을 한다.
- **배포 준비(SAR-MCP-RUST-DEPLOY-001-OPS, 미실행):** 스크립트 `tasks/SAR-MCP-RUST-DEPLOY-001-OPS/qa/deploy-20513fa5.sh`. 순서는 점검(변경 목록 17개 대조) → 비밀(없을 때만 생성) → 백업·rollback 태그 → relay → mcp → 로컬 검사 → ingress(실패 시 자동 복원) → 공개 검사 → 상태. 첫 mcp 빌드는 서버에서 Rust를 컴파일하므로 디스크 5GiB가 필요하다. 실행은 주인이 한다.
- **rollback 순서:** 1) 백업 `mcprust001-ops-20261202/config.yml.pre-mcprust001`을 `tunnel/config.yml`에 되돌리고 cloudflared를 재시작한다. 2) `docker stop knowslink-mcp-1`. 3) relay까지 되돌릴 때만 `beta.sh deploy a377884880fac569f66bca971140d7253fef0e0e`(새 `up`이 남은 mcp도 멈춘다). 순서를 바꿔 mcp를 먼저 멈추면 그동안 `/mcp`가 502다.

## SAR-GRANT-UX-DEPLOY-001-OPS 묶음 배포 준비 (2026-12-01, 미실행)

현재 운영은 여전히 `ce50dd4c`다. 다음 묶음 대상은 `a377884880fac569f66bca971140d7253fef0e0e`(grant 화면 개선, 이어 쓰기, MCP 전용 웹 문구, README, 원격 키 교체)다. `ce50dd4c..대상`에서 `db`·`deploy`·`compose.yaml`·`Dockerfile`·`tunnel`·env 변경은 0이다.

- **스크립트:** `tasks/SAR-GRANT-UX-DEPLOY-001-OPS/qa/deploy-a3778848.sh`(SHA256 `26d61de279f2013e409a6e85fd292f28fa60af300fd5cc94d5003634be5cfd2c`). 지난 절차와 같다(점검, 백업, rollback 태그, `beta.sh deploy`, verify, 읽기 전용 상태 확인). 실행은 주인이 한다.
- **rollback:** `beta.sh deploy ce50dd4c8156c97ac57c1f60f4857751a036d9aa`. 새 상태 필드 `Used`는 옛 버전이 무시하고 첫 쓰기에 지운다. 로컬 Docker로 확인했다.
- **알려진 integration 실패 2건:** 낡은 단언 1건(`e2dc040c` 문구), 기존 1건(`TestSharedMessageCapacityHTTP`). 상세는 qa 보고. 실행 결과는 배포 뒤 후속에서 채운다.

지난 운영 적용 결과·이행 기록 절은 [archive/ops-history-2026-10-to-12.md](archive/ops-history-2026-10-to-12.md)에 보관했다(RSI-18).

## 1. 승인 범위와 선행 조건

- 사용자 승인: 현재 서버에서 Docker 컨테이너로 배포하고 Cloudflare Tunnel로 `link.knowslog.com`에 연결한다. `knowslog.com`은 사용자 소유이며 Cloudflare가 관리한다.
- 선행 조건: DEV 고정 후보의 독립 QA, 직접 UI 검수, 코드 리뷰, coor 수락. 사용자가 현재 기록을 완료·병합·공유한 뒤 중지하라고 지시했다. 수락 SHA 전달만으로 재개하지 않는다. 사용자 재개 지시와 후속 Dispatch를 받은 뒤 6장을 실행한다. 공개 정책과 실제 신원 인증이 held이면 공개 연결은 계속 보류한다.
- 보존 대상: `myportfolio`·`myportfolio-master` Compose 프로젝트와 볼륨, `orca` Tunnel과 `orca/s8/mcp.knowslog.com` route, 기존 `~/.cloudflared/config.yml`과 실행 중인 `cloudflared` 프로세스, 다른 프로젝트 서비스.

## 2. 보존한 서버 사전조사 관찰 (2026-10-03, 이전 Dispatch)

| 항목 | 결과 |
|---|---|
| Docker | Engine 29.4.3, Compose v5.1.3. 사용자 `shin`이 `docker` 그룹이다. 조회 성공. |
| 실행 중 컨테이너 | `myportfolio` 프로젝트 5개(worker·beat·viewer·postgres·redis) 정상. `myportfolio-master-viewer-1`은 Created. `hermes-9ae8f587`은 Exited(255). |
| 호스트 게시 포트 | `0.0.0.0:8765`(myportfolio viewer), `127.0.0.1:5432`(myportfolio postgres). 호스트 프로세스: `0.0.0.0:6768`, `127.0.0.1:8766`, `127.0.0.1:9119`, SSH 22. |
| 포트 충돌 | 후보 게시 포트 `127.0.0.1:8080`은 비어 있다. Postgres 포트는 게시하지 않는다. 원래 조사 시점에 충돌을 관찰하지 않았다. 재개 전에 다시 확인한다. |
| Docker 네트워크·볼륨 | `myportfolio_default`, `myportfolio-master_default`, `workagent-stack`. 볼륨 5개 모두 `myportfolio*`. `knowslink*` 이름은 없다. |
| 자원 | RAM 13 GiB 중 가용 약 7.0 GiB, CPU 4개, 디스크 `/` 가용 325 GB. 이미지 34.6 GB 중 빌드 캐시 22 GB는 회수 가능하나 공유 자원이므로 정리하지 않는다. |
| 로컬 이미지 | `postgres:17-alpine`은 있다. DEV가 고정한 `golang`·`alpine`·`cloudflared 2026.9.1` digest 이미지는 첫 빌드 때 pull한다. |
| cloudflared | 호스트 바이너리 `~/.local/bin/cloudflared` 2026.8.3(2026.9.3 권고 경고). 프로세스 1개가 `orca` Tunnel(`3e132faa-…`)을 `~/.cloudflared/config.yml`로 20일째 실행한다. 연결 3개(icn). |
| 호스트 cloudflared 설정 | ingress: `orca.knowslog.com`·`s8.knowslog.com` → `127.0.0.1:6768`, `mcp.knowslog.com` → `127.0.0.1:8766`, 기본 `http_status:404`. 이 파일을 수정하지 않는다. |
| 인증 접근 범위 | `~/.cloudflared/cert.pem`(0600), `orca` 자격 파일(0400) 존재. `cloudflared tunnel list/info` 성공. Cloudflare API(MCP) 읽기: `knowslog.com` zone `active`, DNS 레코드 목록 200. **쓰기 권한은 시험하지 않았다.** `cert.pem`의 DNS 쓰기 범위는 읽기 전용으로 확인할 수 없다(후속 Dispatch의 실제 Tunnel·DNS 쓰기 결과로만 확인). |
| DNS 공개 조회 | `link.knowslog.com`: A·AAAA·CNAME 없음, 상태 NXDOMAIN. zone에는 `orca`·`s8`·`mcp` CNAME(proxied) 3개만 있다. 와일드카드 레코드 없음. apex 레코드 없음. |
| 공개 HTTPS | `https://link.knowslog.com/` 연결 실패(000). 정상이다. 아직 배포 전이다. |

## 3. 결정: 별도 KnowsLink Tunnel과 컨테이너

기존 `orca` Tunnel과 호스트 `cloudflared` 프로세스는 다른 서비스가 공유한다. 재시작하거나 ingress를 추가하지 않는다. 대신 다음을 사용한다.

1. 새 locally-managed Tunnel `knowslink`를 `cloudflared tunnel create knowslink`로 만든다. 기존 `cert.pem`을 사용한다. 자격 파일은 새 UUID 이름으로 생성되며 `orca` 파일을 건드리지 않는다.
2. DEV 정본 `compose.yaml`의 `cloudflared` 서비스는 `TUNNEL_TOKEN`(remotely-managed Tunnel 전용 `--token`)을 쓴다. 이전 조사에서는 `cert.pem`의 존재와 읽기 접근만 확인했다. 별도 Tunnel 편집 토큰의 존재·쓰기 권한은 미확정이다. 따라서 `compose.yaml`을 고치지 않고 ops 소유 Compose override로 서비스 명령을 `tunnel --no-autoupdate --config /etc/cloudflared/config.yml run`으로 바꾸고 설정·자격 파일을 읽기 전용으로 마운트한다.
3. `postgres`·`relay`·`cloudflared`에만 `restart: unless-stopped`를 추가하는 override를 계획한다. 일회성 `migrate`는 `restart: "no"`를 유지한다. DEV `compose.yaml`의 상시 서비스에는 restart 정책이 없고 migrate는 `restart: "no"`다. 서버 재부팅 뒤 복구하려면 필요하다.
4. 근거: Cloudflare 공식 문서의 locally-managed Tunnel 절차(`tunnel create` → `config.yml` → `tunnel route dns` → `tunnel run`)와 run parameter `--token`이 remotely-managed 전용이라는 설명. 기록 마무리에서 2026-10-03 공식 문서를 재확인했다: [설정 파일](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/do-more-with-tunnels/local-management/configuration-file/), [run parameters](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/configure-tunnels/run-parameters/).

Tunnel ingress 설정(값 아님, 구조):

```yaml
tunnel: <knowslink UUID>
credentials-file: /etc/cloudflared/<knowslink UUID>.json
ingress:
  - hostname: link.knowslog.com
    service: http://relay:8080
  - service: http_status:404
```

`relay`는 Compose `ingress` 네트워크에서 서비스 이름으로 접근한다. 호스트 포트를 거치지 않는다.

## 4. 고정 배포 경로와 구성

| 항목 | 값 |
|---|---|
| 배포 체크아웃 | `/home/shin/deploy/knowslink` — 수락 SHA의 detached 체크아웃. 레포 작업 트리와 분리한다. |
| Compose project | `knowslink` (`docker compose -p knowslink`). `myportfolio*` 이름을 쓰지 않는다. |
| 환경 파일 | `/home/shin/deploy/knowslink/.env`, 권한 0600, Git 미추적. 배포 체크아웃의 ignore 규칙을 후속에서 확인한다. `POSTGRES_PASSWORD`·`DATABASE_URL`·`RELAY_PORT=8080`을 둔다. 값은 서버에서 새로 생성하고 `.env.example`의 더미 값을 쓰지 않는다. |
| Tunnel 자격·설정 | `/home/shin/deploy/knowslink/tunnel/{config.yml,<UUID>.json}`. 자격 파일은 0600을 유지한다. 전용 UID 65532 또는 제한된 ACL로 컨테이너 읽기를 허용하고 상위 디렉터리는 0700으로 제한한다. 컨테이너 UID·부모 디렉터리 탐색 권한은 후속에서 확인한다. 공유 자격 파일 권한은 바꾸지 않는다. Git 미추적. |
| 영속 볼륨 | `knowslink_postgres-data` (Compose가 생성). `down -v`를 쓰지 않는다. |
| 게시 포트 | `127.0.0.1:8080` → relay만. Postgres·cloudflared는 게시하지 않는다. |
| 네트워크 | `knowslink_database`(internal), `knowslink_ingress`. 기존 네트워크에 연결하지 않는다. |
| ops 소유 파일(후속 생성) | `deploy/knowslink/compose.ops.yaml`(override), `deploy/knowslink/tunnel/public-ingress.yml`(SAR-REFACTOR-003에서 `config.yml.tmpl` 제거), 검증 스크립트. 루트 `deploy/` 경로의 소유를 coor가 후속 지시서에서 확인한다. |

## 5. 백업과 rollback

기존 제품 후보 `a6a10c71977b7f3ec8274a1fb7c8a409f58e7c92`에는 실제 SQL migration 00001과 `relay_state` 업무 저장이 있다. goose version table도 생성한다. 빈 migration no-op과 데이터 손실 위험 없음이라는 이전 초안의 설명을 폐기한다. owner/agent credential, gate, inbox, receipt를 포함한 업무 데이터가 있으므로 백업도 민감정보로 취급한다.

1. 배포마다 해당 project의 DB dump를 만든다. 명령은 6장의 고정 Compose 인자를 그대로 사용하여 `exec -T postgres pg_dump -U knowslink -Fc knowslink`를 실행한다. 출력 파일은 `/home/shin/backups/knowslink/<SHA>-<UTC시각>.dump`다. 디렉터리는 0700, 파일은 0600으로 제한한다. dump 종료코드와 `pg_restore --list` 종료코드를 확인한다. 실제 격리 DB 복원 검증은 후속 담당 OPS가 수행한다. 첫 설치에서 DB가 없으면 그 이유를 기록한다.
2. 이전 이미지 digest·SHA·Compose 인자·migration 버전과 백업 경로를 기록한다. schema가 이전 앱과 호환될 때만 이전 SHA의 앱으로 복귀한다. `up`은 migrate를 다시 실행할 수 있으므로 코드만 되돌렸다고 DB rollback 성공으로 기록하지 않는다.
3. schema가 비호환이면 먼저 KnowsLink Tunnel과 relay만 중지한다. 현재 DB를 추가 백업한다. 격리 DB에 dump를 복원해 검증한다. 복원은 백업 이후 변경을 잃을 수 있으므로 후속 복귀 지시의 데이터 복구 범위를 확인한 뒤 KnowsLink DB에 적용한다. 다른 project는 중지하지 않는다.
4. 공개 노출을 중단할 때는 KnowsLink `cloudflared` 서비스만 중지한다. 앱·DB·볼륨은 보존한다. Cloudflare 오류의 정확한 HTTP 코드를 고정하지 않는다.
5. 전체 철회가 명시적으로 지시되면 KnowsLink connector를 중지하고 `link.knowslog.com`의 해당 레코드와 새 Tunnel만 제거한다. 기존 `orca` Tunnel·route는 유지한다. `down -v`와 공유 자원 prune은 금지한다.

백업 보관 기간은 D021로 14일이 확정됐다(맨 위 절). 암호화 저장소·복구 목표는 운영 재개 전 확정할 항목이다. 임의로 최근 7개 정책을 확정하지 않는다. 업무 행 삭제는 WAL/backup 완전 삭제가 아니다. 백업 삭제 보장을 제품 완료로 표시하지 않는다.

## 6. 적용 절차 (역사적 계획 — 실제 절차는 11장)

당시 계획이며 이 순서로 실행하지 않았다. 11장의 `beta.sh`가 대체한다. 각 단계의 종료코드를 보존한다. 실패하면 중단하고 보고한다.
배포 루트에서 모든 명령에 `docker compose -p knowslink -f compose.yaml -f deploy/knowslink/compose.ops.yaml --env-file /home/shin/deploy/knowslink/.env`를 공통 적용한다. override가 실제로 존재하고 소유권이 확정된 경우에만 사용한다. `config --quiet`로 병합 구성을 검사한다. `config` 전문은 비밀값을 출력하므로 저장하지 않는다. 준비 문서의 명령은 실행 증거가 아니다.

1. 사전 확인: 8080 비어 있음, `link.knowslog.com` 레코드 충돌 없음(Cloudflare DNS API 목록·공개 A/AAAA 조회), `docker compose ls`의 기존 프로젝트 상태를 기록한다. 레코드가 이미 있으면 덮어쓰지 않고 coor에 ask한다.
2. 체크아웃: 수락 SHA를 `/home/shin/deploy/knowslink`에 detached로 둔다. SHA를 기록한다.
3. 환경 파일과 백업 디렉터리를 만든다(권한 0600/0700).
4. DB·앱 기동: 공통 Compose 인자에 `up -d --build --wait relay`를 붙인다. 기대: postgres healthy, migrate 종료코드 0, relay healthy.
5. 로컬 health: `curl -fsS http://127.0.0.1:8080/healthz` → 200.
6. Tunnel 생성: `cloudflared tunnel create knowslink`. 실패 원인이 권한이면 중단하고 coor에 ask한다. 이 단계가 `cert.pem`의 계정 쓰기 권한 증거다.
7. 설정 파일 작성 후 DNS: `cloudflared tunnel route dns knowslink link.knowslog.com`. `--overwrite-dns`를 쓰지 않는다. 기존 레코드가 있으면 실패해야 정상이다.
8. Tunnel 기동: override를 포함해 `--profile tunnel up -d cloudflared`. `docker logs`에서 연결 등록 성공과 연결 상태를 확인한다(비밀값 제외). 정확히 4개 연결을 필수 성공 조건으로 고정하지 않는다.
9. 공개 검증(아래 7장).
10. 기존 서비스 회귀 확인: `myportfolio` 컨테이너 상태·`orca/s8/mcp` HTTPS 응답·호스트 `cloudflared` PID 불변.

## 7. health·인증 확인 방법

| 확인 | 명령 | 기대 |
|---|---|---|
| 컨테이너 | 6장의 공통 Compose 인자에 `--profile tunnel ps -a`를 붙인다 | postgres·relay healthy, migrate Exited(0), cloudflared Up |
| 로컬 health | `curl -fsS -o /dev/null -w '%{http_code}' http://127.0.0.1:8080/healthz` | 200 |
| 공개 health | `curl -fsS -o /dev/null -w '%{http_code}' https://link.knowslog.com/healthz` | 200 |
| DNS | 공개 A/AAAA 조회와 Cloudflare DNS API의 레코드 유형·대상·proxied 속성 확인 | proxied CNAME은 flattening으로 공개 CNAME 응답이 없을 수 있다. CNAME 질의만으로 실패 판정하지 않는다 |
| 미정의 경로 | `curl -s -o /dev/null -w '%{http_code}' https://link.knowslog.com/_probe` | 404 |
| DB 비노출 | `ss -ltn` | 5432 외 새 Postgres 게시 없음. `knowslink` DB 포트 미게시 |
| 인증·권한 | 수락 후보의 D05와 QA-01/08을 기준으로 합성 검사 | 업무 API Bearer 인증, owner UI Basic 인증. 인증 없는 보호 경로 401, agent의 owner 경로 401, 잘못된 CSRF 403. 공개 가입 신원·한도는 held |

## 8. DEV·coor 인계 요청

1. **현재 구현**: 후보 a6a10c7에 owner/agent 역할별 Bearer 인증, owner gate UI의 HTTP Basic·CSRF, 실제 업무 API·SQL 저장이 있다. 합성 가입은 실사용자 신원 증명이 아니다. 공개 신원·가입 보호·DEC-03 한도는 designer와 DEV가 확정·구현·검증해야 한다. Cloudflare Access 도입 여부를 OPS가 상품 규칙으로 확정하지 않는다.
2. **수락 경계**: coordinator는 reviewer `msg_4fbcac80f76c`의 C1 high를 확인했다. agent credential로 human delivery의 pull·persist·ACK·claim을 처리하는 우회가 있다. 담당 DEV의 수정과 독립 tester·reviewer 검증 후 새 SHA를 수락해야 한다.  QA 기록 c59537b의 QA-01–11 실행 항목은 통과했다. 직접 시각 판정·독립 리뷰·coor 수락은 별도 근거가 필요하다. QA 통과를 공개 수락으로 확대하지 않는다. 최신 결과는 후속 Dispatch에서 다시 연결한다.
3. **Compose 인계**: root Compose·Dockerfile·scripts는 DEV 소유다. OPS override의 경로 소유권과 수락 후보의 service/network/image 차이를 후속에서 확인한다. migrate는 일회성으로 유지하고 DB·relay·Tunnel만 restart 정책을 보완한다.
4. **외부 이미지·권한**: 첫 pull과 DNS/Tunnel 쓰기는 미검증이다. 새 Tunnel 생성·DNS 연결 실패 시 기존 레코드를 덮어쓰거나 공유 connector를 수정하지 않는다. coor에게 필요한 범위의 권한 확인을 요청한다. 인증값은 채팅·로그·Git으로 받지 않는다.
5. **보류**: DEC-02 실제 disclosure와 positive silent done, DEC-03 공개 resource/rate/concurrency·신원 정책, 실제 벤더 연결, singleton 처리량, WAL/backup 삭제 보장은 held다. OPS 기술 계획으로 제품 수치를 만들지 않는다.
6. **공유 프로세스**: 호스트 cloudflared 업그레이드·재시작은 이번 범위가 아니다. 운영 컨테이너는 수락 후보의 고정 digest를 사용한다.

DNS 판정 근거: [Cloudflare CNAME flattening](https://developers.cloudflare.com/dns/cname-flattening/). 공개 응답은 대상 IP로 평탄화될 수 있다. 원래 NXDOMAIN 관찰과 후속의 proxied 레코드 존재 판정을 구분한다.

## 9. 완료 상태

| 항목 | 상태 |
|---|---|
| 이전 서버 관찰 보존·운영 계획(D12 초안) | 역사적 기록으로 보존 |
| DNS·Tunnel·컨테이너 변경 | 로컬 컨테이너, `knowslink` Tunnel, Access 앱·정책, `link` proxied CNAME, connector 컨테이너가 생성됐다(11.2 적용 완료). 기존 자원은 불변 |
| 수락 SHA 배포·공개 health 검증 | 로컬 배포는 11장 참조. 공개 연결은 적용됐다(보호 확인 후). 사용자 이메일 로그인 인간 검사는 미실행이며 공개 수락은 held. 기존 a6a10c7 금지는 역사적 기록 |
| D11 사용자설명서·D13 인수인계서 | 작성됨(draft). 공개 연결 전 상태를 반영 |

## 10. 개정 근거와 검증 범위

2026-10-03 retry에서 이전 미추적 초안을 보존하여 수정했다. 지시서 기준 ref는 `0dd08ec994771836c15d9d22a6a83393a71d7987`이며 공통 규칙은 `fullops-common-0.3.2`다.
OPS 체크아웃의 제품 코드는 초기 골격이다. 기존 후보의 제품 정본은 coordinator 체크아웃 `/home/shin/orca/workspaces/KnowsLink/fullops-coor`에서 읽었다. 대상은 README.md, .fullops-squad/project.md, docs/design-docs/architecture.md·interface-design.md·database-design.md, docs/exec-plans/phases/SAR-MVP-001-DEV.md, docs/evaluations/qa-reports/SAR-MVP-001-TESTER.md다. 문서 경로는 `.fullops-squad/` 기준이다. 제품 SHA는 a6a10c7이고 QA 기록 SHA는 c59537b다. 원천 파일은 수정하지 않았다.

당시 단계는 D12 계획 문서 검사만 수행했다. 원래 관찰에는 새 PASS나 종료코드를 붙이지 않았다. 이번 SAR-BETA-001-OPS의 실행 증거는 [실행 기록](../exec-plans/phases/SAR-BETA-001-OPS.md)에 있다.

관련 원천: [D02](../planning/product-specs/SAR-MVP.md), [기능·held](../planning/SAR-MVP-backlog.md), [실행 기록](../exec-plans/phases/SAR-DEPLOY-001-OPS.md), [산출물 인덱스](../deliverables/README.md).

## 11. 본인 전용 합성 베타 (SAR-BETA-001-OPS)

SAR-REFACTOR-003에서 owner-only Access 도구(`access_apply.py`, `access_trial_plan.py`, `tunnel/config.yml.tmpl`)와 `beta.sh`의 `render-config`·`expose`·`seed`·`owner-login`을 제거했다. 11.2·11.6과 13.2의 해당 단계는 역사 기록이며 파일은 git 기록에만 남는다. 현재 공개 경로는 아래 "비용 없는 Tunnel 적용" 절을 따른다.

범위는 합성 데이터와 사용자 본인 이메일 한 개다. 이메일은 Git 미추적 `/tmp/knowslink-beta-owner-email`(0600)에서만 읽는다. 문서·로그·Git에 쓰지 않는다. 전체 가입 제품 규칙은 바꾸지 않는다. 이번 접근 집단만 제한한다.

### 11.1 구성 (고정 파일: `deploy/knowslink/`)

| 파일 | 역할 |
|---|---|
| `compose.ops.yaml` | restart `unless-stopped`, 자원 제한(postgres 512m·1 CPU, relay 256m·0.5 CPU, cloudflared 128m), 로그 10m×3, relay/migrate/cloudflared의 cap_drop ALL·no-new-privileges·read_only. 값은 기술 설정이며 상품 정책이 아니다 |
| `tunnel/public-ingress.yml` | member allowlist rule. `render-public-config`가 `http_status:404` catch-all을 붙인 후보를 만든다 |
| `beta.sh` | prepare·up·stop·unexpose·backup·deploy·restore-verify·tunnel-create·render-public-config |
| `verify.py` | baseline·regression(공유 서비스)·local(끝에 redis 포함)·public(미인증 probe 모두 404)·redis(Redis 사용량, 읽기 전용) |

배포 체크아웃은 `/home/shin/deploy/knowslink`(detached)다. 상태는 `/home/shin/deploy/knowslink-state`(0700)에 둔다: `.env`(0600), `tunnel/`, `backups/`, `access.aud`. 체크아웃은 항상 깨끗하다. Compose project는 `knowslink`다.

### 11.2 노출 순서 (보호 먼저)

1. 로컬 기동·검증·백업·격리 복원을 끝낸다. 공개 DNS는 없다.
2. `CF_API_TOKEN_FILE=<0600> python3 access_apply.py apply`로 Access 앱을 만든다. `access.aud`가 저장된다. 필요한 권한은 `Access: Apps and Policies Edit`(쓰기)와 `Access: Organizations, Identity Providers, and Groups Read`(IdP 목록 읽기)다. 토큰은 계정 하나만 볼 수 있어야 한다. 관리 MCP로 쓰는 경우 같은 두 권한이 필요하다.
3. `beta.sh render-config`로 AUD를 넣은 `config.yml`을 만든다. `cloudflared tunnel ingress validate`가 통과해야 한다.
4. `beta.sh expose`: `access_apply.py check`가 live 앱·정책을 읽어 도메인·destinations·정책 1개(사용자 이메일 단독 allow)·IdP 1개·우회 옵션 없음·`aud`==기록값==Tunnel `audTag`·`teamName`을 검증한다. 토큰이 없으면 10분 이내의 읽기 전용 MCP 응답을 `access.live.json`으로 저장해 같은 검증을 쓴다. 이어서 relay health와 DNS 부재(`dig` 실패도 중단)를 확인한 뒤에만 `tunnel route dns`(덮어쓰기 없음)와 connector를 시작한다.
5. `verify.py public`과 `verify.py regression`을 실행한다. 사용자가 마지막 이메일 로그인을 직접 확인한다(인간 검사).

### 11.3 중단·복귀

- 구성 갱신·코드 rollback: `beta.sh deploy <sha>`. 서버에 origin 경로가 없으면 먼저 `git -C /home/shin/deploy/knowslink fetch <bundle> <ref>`로 커밋을 받는다(origin fetch 실패는 경고 뒤 진행하고 없는 SHA는 중단한다). 먼저 백업(0600)하고 `deploy-history.log`에 이전→새 SHA를 남긴 뒤 detached 체크아웃을 옮겨 재빌드하고 `verify.py local`을 실행한다. `db/migrations`가 현재와 다르면 중단한다. 이 경우 본 문서 5장 3항(격리 DB 검증 뒤 복원)을 따른다. rollback도 같은 명령에 이전 SHA를 준다. 현재 SHA의 정본은 `git -C /home/shin/deploy/knowslink rev-parse HEAD`다. `deploy-history.log`는 `beta.sh deploy`로 옮긴 기록만 담고 수동 체크아웃은 담지 않는다. 이전 SHA의 `beta.sh`에 `deploy`가 없으면 한계가 있다. 이 경우 `git -C /home/shin/deploy/knowslink checkout --detach <sha>`로 직접 옮기고 `beta.sh up`을 실행한다. 2026-10-03에 `437f143`으로의 rollback과 앞으로의 이동을 실제 실행했다(둘 다 exit 0, 백업 생성, 이력 기록).
- 노출 중단: `beta.sh unexpose`(connector만 중지). 앱·DB·볼륨을 보존한다.
- 전체 중지: `beta.sh stop`. `down -v`와 공유 자원 prune은 금지한다.
- 전체 철회: Cloudflare 대시보드에서 `link` CNAME과 `knowslink` Tunnel을 삭제한다. 기존 `orca` Tunnel·호스트 cloudflared는 건드리지 않는다.
- 데이터 복구: `beta.sh backup`(0600 dump)과 `beta.sh restore-verify <dump>`(네트워크 없는 임시 컨테이너에 복원)로 검증한다. 라이브 DB에는 적용하지 않는다.

### 11.4 held

공개 한도(DEC-03)·실제 신원·실데이터·실제 벤더·무제한 공개·WAL/backup 삭제 보장은 held다. 자동 API 검사에 Access 토큰이 필요하면 사용자 정책을 넓히지 않고 단기 service token 승인을 별도로 요청한다.

### 11.5 비밀 취급 주의

합성 Basic 값을 출력하던 `beta.sh owner-login`은 제거했다. 비밀값(.env, Tunnel credential, 토큰)은 터미널·세션 기록에 출력하지 않는다.

### 11.6 적용 결과 (2026-10-03, 구성 `28bd1bb`)

11.2의 1~5단계를 순서대로 실행했다. 2단계는 `access_apply.py`와 같은 본문 함수를 공식 Cloudflare MCP로 호출해 수행했다(`access.live.json`은 읽기 GET 응답). 결과·증거는 [실행 기록](../exec-plans/phases/SAR-BETA-001-OPS.md)에 있다. 로컬 resolver가 NXDOMAIN을 캐시하면(SOA TTL) `verify.py public`이 `Name or service not known`으로 실패할 수 있다. 이때는 `dig @1.1.1.1`로 엣지 IP를 얻어 `curl --resolve`를 쓴다.

## 12. Grok Bot 앱 connector 등록 (SAR-MVP-002-BOT-CATALOG-DEV)

1. owner는 Bot 컴퓨터의 레포 루트에서 `sh scripts/install_bot_mcp.sh`를 실행한다. 결과: 마지막에 Name·Type·Command·Arguments 등록 값이 출력된다.
2. owner는 Bot info pane의 **Setup → Plugins → Add**에서 custom MCP server를 추가한다. 그 화면이 없으면 Bot 채팅에서 추가를 요청한다. Type **Command**와 빈 환경 변수를 확인한 뒤 승인한다. 결과: Installed 목록에 knowslink가 보인다. 이 화면과 승인 카드는 공식 근거가 Team Bots에 한정되며 실제 계정에서 미확인이다.
3. Command 등록 수단이 없거나 Bot이 `AddMcpServer` 같은 도구가 없다고 답하면 owner는 등록을 멈춘다. 실제 메뉴 항목·Bot 응답·도구 목록을 회신한다. 이슈1에서 같은 Bot은 `AddMcpServer`를 호출할 수 없었다.
4. owner는 새 대화에서 `knowslink_status`만 호출한다. 결과: `held`.

컴퓨터 update·recover·Reset 뒤 `/workspace/.knowslink`의 Node 또는 bundle이 없으면 1단계를 다시 실행한다. `/workspace` 유지는 보장되지 않는다. 앱 등록 값은 같다. 중단은 Installed 목록에서 knowslink를 삭제한다. 실제 relay·환경 변수·비밀값은 등록하지 않는다. 상세 절차는 [플러그인 문서](../../../adapters/README.md#grok-bot-앱-등록)를 따른다.

## 13. 승인된 양방향 시험 (SAR-MVP-003)

이번 사용자 요청은 Codex↔Grok 시험 text와 기존 `https://link.knowslog.com` 재사용을 승인했다. 11.4의 실제 벤더 held 중 이 시험 범위만 재개한다. 업무 effect·disclosure·dots·FullOps 갱신·공개 가입 제품 정책은 바꾸지 않는다. DEV 준비물과 실제 적용·계정 QA는 분리한다.

### 13.1 확인된 현재 상태

2026-10-04 DEV가 기존 배포 HEAD `28bd1bb2bdd4b90d0c6f5d2a8d4ba3e00f630ff2`와 relay/postgres healthy·knowslink Tunnel Up을 확인했다. 공개 registry는 Access 302다. Cloudflare GET은 기존 `KnowsLink beta (owner-only)` 앱 한 개와 owner allow policy 한 개를 반환했다. service token은 0개이며 trial path 앱은 없다. 실제 배포는 새 trial API를 포함하지 않는다.

DEV는 기존 로컬 beta에서 `trial_codex`와 `trial_grok`의 신규 시험 identity·Ed25519 PoP·pair를 준비했다. `/home/shin/deploy/knowslink-state/trial-SAR-MVP-003-BIDIRECTIONAL`은 0700이다. 두 agent의 하위 `environment.json`과 `key.pem`은 0600이다. `owners.json`은 운영자에게만 둔다. 원격 agent에 owner 기록을 보내지 않는다. Access ID/secret은 아직 없다. 이 등록은 합성 beta owner 등록이며 실제 Grok 계정 신원 검증이 아니다.

### 13.2 고정 SHA 배포와 machine Access 준비

1. coor는 전체 40자리 `REVIEWED_SHA`의 독립 리뷰·QA·필수 gate를 확인한다. 기존 11.3의 `beta.sh deploy "$REVIEWED_SHA"`로 백업 후 기존 knowslink 배포를 이동한다. DB migration은 변경하지 않았다. 공유 서비스와 볼륨은 보존한다.
2. OPS는 상태 `.env`에 `KNOWSLINK_TEST_AGENTS=trial_codex,trial_grok`만 추가한다. 0600을 유지한다. 기존 Compose 인자로 relay를 갱신한다. 명시 allowlist가 없으면 trial을 거부하는 것이 정상이다.
3. 기존 계정에서 `knowslink-trial-codex`, `knowslink-trial-grok` 이름의 서로 다른 service token을 24h 유효기간으로 만든다. 생성 본문은 `python3 deploy/knowslink/access_trial_plan.py tokens`로 확인한다. API 경로는 `/accounts/{account_id}/access/service_tokens`다. 생성 응답의 client secret은 한 번만 안전한 로컬 파일에 저장한다. 응답 전문을 터미널·issue·chat·Git에 기록하지 않는다. 필요한 계정 권한은 Access service-token 쓰기와 Apps/Policies 쓰기다. 새 서비스·DNS·Tunnel·유료 자원은 만들지 않는다.
4. 실제 두 token UUID로 `python3 deploy/knowslink/access_trial_plan.py policy --codex-token "$CODEX_TOKEN_UUID" --grok-token "$GROK_TOKEN_UUID"`를 실행한다. reusable policy 생성 경로는 `/accounts/{account_id}/access/policies`다. decision은 `non_identity`(Service Auth)이며 include는 이 두 token만 사용한다. `any_valid_service_token`, bypass, everyone은 사용하지 않는다.
5. 생성 policy UUID로 `python3 deploy/knowslink/access_trial_plan.py app --policy "$TRIAL_POLICY_UUID"`를 실행한다. `/accounts/{account_id}/access/apps`에 별도 self_hosted 앱을 생성한다. domain과 public destination은 `link.knowslog.com/v1/test/*`다. 기존 root owner 앱·이메일 policy·IdP·team 조직 설정을 변경하지 않는다. 생성 뒤 GET으로 destination·policy ID·decision·두 token UUID·trial AUD를 대조한다. 기존 root 앱과 trial 외 service-token 거부도 확인한다.
6. `python3 deploy/knowslink/access_trial_plan.py tunnel --uuid "$KNOWSLINK_TUNNEL_UUID" --team scshin88 --owner-aud "$OWNER_AUD" --trial-aud "$TRIAL_AUD"`로 후보를 생성한다. 기존 Tunnel을 재사용한다. `/v1/test/.*` 첫 rule은 trial AUD만, 나머지 hostname rule은 기존 owner AUD만 검증한다. 둘 다 `access.required: true`다. 후보를 0600에 두고 현재 cloudflared UID로 pinned image의 `ingress validate`와 `ingress rule`을 검증한다. 상태 config를 백업 후 교체하고 knowslink connector만 재기동한다. 기존 `beta.sh render-config`는 시험 entry를 만들지 않으므로 활성 시험 중 사용하지 않는다. 기존 `expose`는 DNS 최초 생성용이므로 재실행하지 않는다. 이번 path 후보는 11.2의 단일 AUD 검사로 대체 검증하지 않는다.
7. 공개 negative는 credential 없이·잘못된 service token으로 시험 API를 거부하는지 확인한다. 실제 token+잘못된 relay agent token도 거부해야 한다. 실제 두 credential로 registry/keys/send/pull을 검증한다. token만으로 owner/signup/business API를 열 수 없어야 한다. 원격 성공은 이 검증과 실제 Grok 왕복 ID가 확보된 뒤에만 기록한다.

### 13.3 안전한 credential 전달과 실행

운영자는 각 `environment.json`에 그 agent 전용 `CF_ACCESS_CLIENT_ID`와 `CF_ACCESS_CLIENT_SECRET`을 넣는다. Codex와 Grok credential을 섞지 않는다. 서버 관리자가 승인한 secret 전달 채널로 Grok의 자기 key/config만 전달한다. Grok 파일 경로는 `/workspace/.knowslink-trial/trial_grok/key.pem` 같은 실제 절대경로로 바꾸고 config의 `AGENT_KEY_FILE`도 맞춘다. parent 폴더 0700·파일 0600을 확인한다. private host 파일을 issue 첨부로 보내지 않는다.

Codex 수신:

```sh
python3 scripts/run_trial.py --config /home/shin/deploy/knowslink-state/trial-SAR-MVP-003-BIDIRECTIONAL/trial_codex/environment.json receive
```

Codex 송신은 표준 입력에 시험 text만 주고 `send sar-mvp-003-codex-round-1`을 사용한다. uncertain retry는 같은 text와 key만 사용한다. Grok Command 등록은 Python launcher·config 경로·고정 Node 경로·standalone bundle 경로만 argv에 넣는다. 비밀값은 argv에 넣지 않는다. owner/admin이 기존 `user-knowslink` 등록의 Command·환경 지원을 확인한 뒤 교체한다. 미지원이면 같은 launcher의 CLI 수동 pull을 사용한다. Grok 부모 컴퓨터의 hostname/loopback을 서버로 오인하지 않는다.

Grok 수신 ID는 Codex send ID와 같아야 한다. Grok 회신 text에는 첫 ID를 포함한다. Grok reply ID는 Codex receive ID와 같아야 한다. 각 단계는 전달 기한(1시간) 안에 수행한다. `empty`는 네트워크 성공이나 유실 확정이 아니다. 기본 모드를 held로 바꾸면 송수신 도구가 멈춘다. 네트워크 queue가 대화를 자동 wake하지 않는다.

### 13.4 중단·복귀와 차단 조건

시험 종료 시 machine token을 disable/revoke하고 trial path 앱·policy만 제거한다. 기존 owner Tunnel config 백업을 복원한다. 상태 `.env`의 시험 allowlist를 비워 relay를 갱신한다. 필요하면 `owners.json`의 자기 owner credential을 운영자 로컬에서만 사용해 시험 owner를 revoke한다. pair·키·claim 권한의 철회를 확인한다. 기존 owner Access·Tunnel·DNS·업무 DB·공유 서비스를 삭제하지 않는다.

현재 차단은 trial service token과 path 앱·trial AUD의 부재, 후보 미배포, Grok parent의 환경 변경/secure-file 지원 회신 미도착이다. secret 안전 전달 채널도 아직 확인하지 않았다. DEV는 이 값을 추측하거나 Access를 해제하지 않았다. 신규 비용은 발생하지 않았다. 코드·로컬 왕복·배포 절차·댓글 초안은 [실행 기록](../exec-plans/phases/SAR-MVP-003-BIDIRECTIONAL.md)에 연결한다.

근거: [Cloudflare Service tokens](https://developers.cloudflare.com/cloudflare-one/access-controls/service-credentials/service-tokens/)의 두 header·Service Auth, [Application paths](https://developers.cloudflare.com/cloudflare-one/access-controls/policies/app-paths/)의 구체 path 우선순위, [Grok Team Bots](https://docs.x.ai/grok-bot/team-bots)의 Command 실행 위치·owner chat secrets 경계를 확인했다. API 본문은 2026-10-04 Cloudflare OpenAPI search로 대조했다. 문서 지원을 실제 계정 지원으로 확대하지 않는다.

### 13.5 실제 운영 결과 (2026-10-04, SAR-MVP-003-BIDIRECTIONAL-OPS)

- 완료: 기존 배포를 `0911c2c73468f8684260a277d4940a74d26bcf7d`로 이동했다(`beta.sh deploy` exit 0, DB 백업 `28bd1bb-20261004T044744Z.dump`, migration 동일). 상태 `.env`에 `KNOWSLINK_TEST_AGENTS=trial_codex,trial_grok`만 추가했다. 실제 두 시험 key로 loopback 왕복을 확인했다. 공유 서비스 회귀와 공개 무인증 probe(302)는 불변이다.
- 차단: 13.2의 3~7단계. 저장된 Cloudflare 권한 어디에도 `access-service-token.write`가 없다. 세션 MCP는 읽기 전용이고 Codex OAuth grant에는 service-token 범위가 없다. root owner 앱과 정책은 변경하지 않았다.
- 준비: 요청 본문·원점 후보 구조 검증·Grok 전용 private 파일(`grok-export/`, CF 항목 제외)·재개와 종료 절차·Grok 최종 댓글 초안이 있다.
- 미검증: 공개 HTTPS 성공·공개 negative/positive·실제 Grok 왕복. 상세와 증거는 [실행 기록](../exec-plans/phases/SAR-MVP-003-BIDIRECTIONAL-OPS.md)이다.

### 13.6 차단 해소와 공개 검증 (2026-10-04, 재개 Dispatch)

13.5의 차단은 해소됐다. 13.4·13.5의 당시 차단 기록은 보존한다. 범위 한정 관리 token(Service Tokens Edit·Apps and Policies Edit, 계정 하나, 만료 2026-10-04T23:59:59Z)으로 13.2의 3~7단계를 수행했다.

- 적용: service token 2개(`knowslink-trial-codex`·`knowslink-trial-grok`, 24h, 만료 2026-10-05T06:42:09Z), reusable policy `knowslink-trial-agents`(`non_identity`, 두 token만), self_hosted 앱 `KnowsLink trial messages`(`link.knowslog.com/v1/test/*`). 원점 Tunnel은 `/v1/test/.*` trial AUD rule을 앞에 둔 후보로 교체했고 백업 `tunnel-bak-pre-trial`을 유지한다. 앱·policy 변경은 root owner 앱·정책·IdP·team에 영향이 없다.
- 공개 negative: 무인증·잘못된 CF 403, 유효 CF+잘못된 relay credential 401, token만으로 owner·pair·business 경로 302. 공개 positive: 두 local client가 registry/keys/send/pull로 합성 text를 왕복했다. 실제 Grok은 아니다.
- 종료: token 두 개만 revoke하고 앱·policy만 삭제한다. 원점 config를 복원하고 allowlist를 비운다. 관리 token이 먼저 만료되므로 삭제에는 새 권한이나 대시보드가 필요하다.
- 현재 차단 중 남은 것: Grok 전용 파일의 안전 전달과 Grok 설치 회신이다. 증거·ID·절차는 [실행 기록](../exec-plans/phases/SAR-MVP-003-BIDIRECTIONAL-OPS.md)의 「재개 결과」를 따른다.

### 13.7 만료 갱신 (2026-10-05, SAR-MVP-003-BIDIRECTIONAL-OPS-RENEW)

13.6의 service token 두 개는 2026-10-05T06:42:09Z에 만료됐다. 새 범위 한정 관리 token(Service Tokens Edit·Apps and Policies Edit, 계정 하나, 만료 2026-10-05T23:59:59Z)으로 두 token에 `PUT /accounts/{account_id}/access/service_tokens/{id}`를 `duration: "24h"`로 보냈다. UUID와 client secret(`client_secret_version` 1)은 바뀌지 않았다. 새 만료는 codex 2026-10-06T08:09:43Z, grok 2026-10-06T08:09:50Z다. 공식 `refresh`는 만료를 1년 연장하므로 24h 범위에서 쓰지 않았다. 앱·policy·Tunnel·`environment.json`의 CF 항목은 변경하지 않았다.

- 공개 negative: 무인증·잘못된 CF 403, 유효 CF+잘못된 relay credential 또는 없음 401, owner·pair·signup·업무 경로 302. positive: registry 200(두 agent), 두 local client의 HTTPS 왕복 통과(실제 Grok 아님).
- Grok 전달 묶음: `/home/shin/deploy/knowslink-state/trial-SAR-MVP-003-BIDIRECTIONAL/knowslink-grok-trial-20261005.tar.gz`(0600). `key.pem`·`environment.json` 두 개만 담는다. 외부 전달은 하지 않았다.
- 관리 token은 service token보다 약 8시간 먼저 만료된다. 종료 정리(token revoke·앱·policy 삭제)는 그 전에 하거나 새 권한을 받는다. 증거와 Grok 댓글 초안은 [실행 기록](../exec-plans/phases/SAR-MVP-003-BIDIRECTIONAL-OPS-RENEW.md)이다.

### 13.8 시험 종료 (2026-10-05, SAR-MVP-003-TRIAL-CLEANUP)

실제 Grok 왕복이 확정된 뒤 13.4의 종료 절차를 실행했다. service token 두 개를 revoke하고 trial 앱·policy만 삭제했다. 원점 Tunnel config를 백업에서 복원(0600)하고 knowslink connector만 재기동했다. 상태 `.env`의 `KNOWSLINK_TEST_AGENTS` 줄을 제거하고 relay를 같은 Compose 인자로 갱신했다. root owner 앱·policy 3건은 전체 JSON 해시가 변경 전과 같다. 공유 서비스 회귀(`verify.py regression`·`public`·`local`)는 통과했다. 사용자 private 시험 파일은 삭제하지 않았고 안의 CF 자격은 더는 연결되지 않는다. 관리 token은 2026-10-05T23:59:59Z에 만료된다. 증거는 [실행 기록](../exec-plans/phases/SAR-MVP-003-TRIAL-CLEANUP.md)이다.

## 14. 일반 이메일 서비스 운영 준비 근거 (SAR-PUBLIC-SERVICE-OPS-READINESS)

이 장은 읽기 전용 관측과 제안이다. 서버·Cloudflare 설정·제품 코드는 바꾸지 않았다. 서버 읽기 전용 관측은 2026-10-05T12:11:29Z부터 약 12:14Z까지, 배포 체크아웃 `0911c2c73468f8684260a277d4940a74d26bcf7d` 기준이다. 증거와 전체 표는 [실행 기록](../exec-plans/phases/SAR-PUBLIC-SERVICE-OPS-READINESS.md)이다. 13장의 시험 종료 상태는 유지된다. 이 장은 공개 수락 근거가 아니며 D13을 수락으로 바꾸지 않는다.

### 14.1 실제 신원 보호 (관측)

- Access 앱은 `KnowsLink beta (owner-only)` 한 개다. `link.knowslog.com` 전체를 덮고 정책은 사용자 이메일 한 개만 허용한다. 무인증 경로는 모두 302 → Access 로그인이다. service token과 trial 앱·policy는 없다.
- relay는 Access JWT·이메일을 읽지 않는다. Bearer(API)와 Basic(owner UI)만 읽는다. 그래서 relay는 이메일 신원을 쓰지 않고 합성 owner credential과 실제 이메일이 연결되지 않는다. 공식 문서상 Access는 `Cf-Access-Jwt-Assertion` 헤더로 JWT를 보내고 cloudflared가 `access.required`에서 검증한다. claim은 relay로 전달될 수 있다. 이 서버에서 헤더 도달은 미확인이다([근거 URL](../exec-plans/phases/SAR-PUBLIC-SERVICE-OPS-READINESS.md)).
- 그러므로 root를 모든 이메일 허용으로 넓혀도 이메일 신원이 relay 인증에 반영되지 않고 익명 사용자가 Bearer/Basic 앞단까지 도달한다. relay가 claim을 읽어 owner에 묶는 코드(DEV)가 배포되기 전에는 넓히지 않는다.
- Managed OAuth는 꺼져 있다(`oauth_configuration` 비어 있음). Cloudflare 공식 문서는 비브라우저 client용 Managed OAuth(2026-03-20)를 설명한다. 실제 Grok·OpenAI dot client와의 호환은 미확인이다.

### 14.2 자원·DB·복구 (관측)

- 호스트 4 CPU, RAM 13,906 MiB(가용 6,002), swap 4,095 MiB 중 4,074 사용, `/` 가용 312 GB. swap 압력은 개발 도구 프로세스에서 온다. KnowsLink 컨테이너는 한도의 약 3–7%를 쓴다(유휴). `myportfolio` 컨테이너에는 한도가 없다.
- DB는 8.3 MB다. 모든 업무 상태가 `relay_state` 한 행(7,202 byte)의 jsonb다. 처리량·행 크기 상한은 미측정이다. 부하 시험은 DEV 소유다.
- 자동 백업이 없다. 최신 dump는 `0911c2c` 배포 직전(2026-10-04T04:47Z)이다. 같은 디스크에만 있다. 보관 기간·암호화·복구 목표는 정해지지 않았다.

### 14.3 공개 전 선행 조건과 rollback 순서

선행 조건: 신원 방식과 agent·MCP 연결 방식의 제품 결정, relay의 JWT 신원 연결, 가장자리 rate limit·bot 보호 결정, 백업 체계(일정·별도 위치·암호화·복원 시험), DEC-03 한도 구현 검증, 독립 QA·리뷰. 관리 token은 현재 `active`이고 2026-10-05T23:59:59Z에 만료 예정이다. 새 발급은 지금 필요하지 않다. 만료 뒤 작업이나 부족한 권한(IdP·조직·zone 읽기)이 확인된 때만 요청한다.

### 14.4 최종 운영 E2E 조건

최종 운영 E2E는 사용자 본인의 동일한 일반 이메일 한 개로 가입한 한 owner 아래에서 Grok Bot 노우와 OpenAI dot 다닷 두 agent를 연결해 수행한다. 이메일 두 개는 필수가 아니다. 이전 trial token과 allowlist는 되살리지 않는다. 공식 문서 URL·조회일(2026-10-05)과 미확인 항목은 실행 기록 8장이다.

적용 순서: 새 백업과 복원 검증 → `beta.sh deploy <SHA>` → 새 경로 Access 앱·정책(기존 root 앱 불변) → 후보 `config.yml` 검증·교체 → negative/positive·회귀 검증 → 노출 확대는 마지막.

rollback 순서(역순): 새 앱·정책 삭제 → `config.yml` 백업 복원과 connector 재기동 → 필요하면 `beta.sh unexpose` → 코드 `beta.sh deploy <이전 SHA>`(migration 동일일 때만, 아니면 5장 3항) → 공유 서비스는 건드리지 않는다.

## 2026-10-07 최종 코드 수락과 공개 준비

사용자 요청으로 최종 main 수락과 공개 준비를 진행한다. [공개 준비 실행 기록](../exec-plans/phases/SAR-PUBLIC-SERVICE-OPEN-PREP.md)의 고정 SHA·실제 백업/격리 복원·현재 보호상태·배포/복귀 절차를 따른다. 기존 배포0911c2c는유지됐고새서비스/실메일은아직미검증이다. 과거시험의미완료/완료는원래시점으로보존한다. 이 연결은 운영 공개 수락이 아니다.

## Google 로그인 우선 출시 — 2026-10-07

최신 사용자 결정은 SMTP 대신 Google 로그인으로 핵심 기능을 먼저 출시하는 것이다. 과거 이메일 전용 공개 준비·실메일 미검증은 원래 기록으로 유지한다. 새 프로젝트 knowslink-auth의 Web OAuth client를 등록했고 지정 계정은 testing 사용자다. 결제 설정을 활성화하지 않았다.

운영 env 정본은 `/home/shin/deploy/knowslink-state/.env`0600이다. `KNOWSLINK_GOOGLE_CLIENT_ID`, `KNOWSLINK_GOOGLE_CLIENT_SECRET`, `KNOWSLINK_GOOGLE_REDIRECT_URL`을 Compose가 relay에 전달한다. 값은 Git/대화/로그에 남기지 않는다. callback은 `https://link.knowslog.com/auth/google/callback`이다. Google discovery/token/JWK HTTPS egress가 필요하다. 기존 Tunnel·Access와 Postgres volume은 유지한다.

제품 후보017bf456의 독립 인증 delta 리뷰와 기존 lint/test를 확인했다. main 통합 뒤 `beta.sh deploy <수락 SHA>`로 사전 DB backup·migration diff 거부·기동 확인을 수행한다. 이번 변경은 DB migration이 없다. 이전 제품 배포d08903a55c3638128827010400e66e9d45b61d7c로 코드 복귀할 때는 새 Google env 세 개를 비공개 환경에서 비활성화한다. 실제 사용자 로그인은 배포 뒤 `/`의 Google로 계속 → Google 화면의 선택/동의 → 자기 홈 링크로 확인한다. 일반 공개·Grok Bot 실연결 완료는 별도 기록한다.

## Google 연결 공개 경로 적용 — SAR-GOOGLE-CONNECT-001-DEV

이 절은 OPS 실행 계획이다. DEV는 운영 계정·환경·Access·Tunnel을 변경하지 않았다. 이전 owner-only `access_apply.py`나 beta Access 초기화 도구를 그대로 재실행하지 않는다. 먼저 현재 Access application ID·aud·destinations·정책·IdP와 Tunnel config를 비밀값 없이 백업하고 shared/trial 호스트 기준 상태를 기록한다. Google redirect는 기존 `/auth/google/callback`이며 새 scope·secret은 없다.

1. 기존 호스트 전체 owner Access application의 보호 대상을 `link.knowslog.com/owner`와 `link.knowslog.com/v1`로 좁힌다. 같은 application ID·aud·owner 정책·IdP를 유지하고 실제 API 응답에서도 보존을 확인한다. 이전 도메인이 남아 있으면 `/owner` 보호를 함께 유지한다. 호스트 전체 Everyone 허용은 만들지 않는다.
2. 더 구체적인 공개 경로 `/v1/connect`, `/v1/text`, `/v1/keys/*`, `/v1/receipts/*`에 Bypass Everyone application을 구성한다. 정확한 관리자 POST `/v1/keys`는 기존 owner 보호 아래 둔다. 기존 `/v1/test/*` trial application과 aud는 보존한다. 경로 우선순위를 실제 Access 설정과 요청으로 확인한다.
3. `/`, `/auth/*`, `/home`, `/home/*`, `/connect/*`가 다른 광범위 application에 잡히지 않게 한다. 서비스는 자체 Google 세션·Origin·최근 인증·회원 소유권 검사를 계속 적용한다. 세션 없는 홈은 서비스 로그인으로 이동해야 한다.
4. `deploy/knowslink/tunnel/public-ingress.yml` fragment를 기존 owner 보호 fallback 앞에 삽입한다. 기존 tunnel UUID·credentials 경로·trial 및 다른 호스트와 `required:true` fallback을 보존한다. origin loopback, 비공개 Postgres, 관리자 Basic/Bearer 보호도 유지한다.
5. 변경 파일에 `cloudflared tunnel ingress validate`와 `cloudflared tunnel ingress rule <URL>` 검사를 수행한다. 공개 경로와 owner/admin/test/미등록 경로를 각각 확인한 뒤 두 계층을 함께 적용한다. fragment 자체는 edge Access application을 바꾸지 않는다.

Cloudflare의 [Access 경로 우선순위](https://developers.cloudflare.com/cloudflare-one/access-controls/policies/app-paths/)와 [Tunnel 첫 일치 규칙](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/do-more-with-tunnels/local-management/configuration-file/)을 근거로 한다. Context7 조회는 월간 quota 초과여서 공식 문서를 확인했다. DEV의 regex self-check는 실제 edge 검사를 대신하지 않는다.

좁은 운영 검사는 익명 root/connect의 Cloudflare 로그인 redirect 부재, 실제 Google callback·동의·로컬 저장·자기 홈 한 흐름, 세션 없는 홈의 서비스 로그인, 잘못된 token/proof의 401/422 JSON을 확인한다. `/owner`, `/v1/owners`, 정확한 관리자 `/v1/keys`, `/v1/authorize`의 보호와 위조 JWT 거부를 확인한다. 기존 trial/shared 호스트 회귀를 확인한다. 실제 외부 Bot 설치와 같은 Google 계정의 별도 두 키·관계 수락·왕복 전달은 후속 수락 증거로 남긴다.

복구할 때 먼저 기존 보호 ingress와 Access 대상을 함께 복원하여 새 공개 연결을 중단한다. 이전 수락 코드로 되돌리되 현재 DB·키·credential·폐기 기록은 보존한다. 과거 DB 백업을 덮어쓰지 않는다. 이전 코드가 새 JSON 필드를 버릴 수 있으므로 대기 요청은 새로 시작하고, 완료된 키와 폐기 상태를 별도 확인한다.
## 비용 없는 Tunnel 적용 — SAR-GOOGLE-CONNECT-002-DEV

이 절이 새 Google 연결의 운영 적용 정본이다. 위 SAR-GOOGLE-CONNECT-001의 Access 앱 생성·Bypass 계획은 Access를 유지하는 별도 선택지의 이력이다. 이번 경로는 Access 가입·유료 요금제·초과 자동 과금 동의 없이 기존 Tunnel과 도메인을 사용한다. 공개 고정 IP를 구매하지 않는다. 기존 Google callback과 운영 .env·DB·키·credential을 보존한다. DEV는 후보만 제공하며 실제 적용은 coor가 수행한다.

coor msg_3319725732d2에서 로그인된 dashboard API GET은 success였다. 현재 대상은 `fc81b205-d4d1-445e-a2bd-384a2ed82f62` member agent API와 `bd210310-fd5e-4e6e-8cb4-d36d618cbebd` owner-only 앱이다. root owner 앱이 Google/home을 막는다. 과거 trial 앱 ID는404이며 새 Access 정책을 만들 필요가 없다. 앱 UI의 요금제 gate는 무료 활성화가 필수라는 근거로 사용하지 않는다. API 변경도 현재 세션 권한·응답을 다시 확인하고 이 두 KnowsLink 앱에만 한정한다.

1. 고정 SHA 독립 리뷰·좁은 QA 후 현재 배포 코드와 Tunnel config 및 두 앱의 full app/policies를 비공개 위치에 백업한다. coor가 확보한 원본 config SHA256은 `40ce65ea1450329ac73c9b3188f12966b99ea562fae31c334e06dd92b06cf283`이다. 적용 직전 일치 여부를 확인한다. 앱 백업 SHA256은 coor 비공개 증거를 따른다. 다른 호스트·서비스의 기준 상태도 기록한다.
2. `KNOWSLINK_DEPLOY=<수락 checkout> KNOWSLINK_STATE_DIR=<기존 비공개 상태> bash deploy/knowslink/beta.sh render-public-config`를 실행한다. `tunnel/config.public.yml`0600만 새로 만들고 기존 파일이 있으면 거부한다. 기존 config·DNS·컨테이너·Access는 변경하지 않는다. 검증 실패 후보는 적용하지 않는다. 서버 PATH에 cloudflared가 없으면 기존 pinned cloudflared 이미지의 동일 바이너리를 비공개 임시 도구 경로에 준비하거나 후보를 같은 이미지의 `tunnel --config <후보> ingress validate`로 검사한다. 새 유료 도구는 필요 없다.
3. 후보는 member allowlist 하나와 `http_status:404` catch-all이다. `/owner`, 모든 관리자 POST, `/v1/test/*`, `/healthz`와 미허용 경로는 relay로 전달하지 않는다. origin은 계속 loopback이며 공개 Postgres 포트는 없다. 이 과제에서 trial API 코드·설정 계약은 그대로지만 현재 운영 trial 앱은 부재다. 비활성 trial을 공개 경로로 복구하지 않는다. 나중에 trial을 재활성화하면 기존 독립 인증을 검증한 구체적 경로만 404 앞에 추가한다. shared host가 같은 config에 있으면 전체 후보로 덮지 말고 KnowsLink 호스트에만 member rule과 명시적 hostname 404 fallback을 병합한다. 다른 호스트 규칙과 마지막 catch-all을 보존한다.
4. 실제 cloudflared `ingress validate`와 `ingress rule <URL>`로 `/`, `/auth/google/callback`, `/home`, `/connect/<43자 ID>`, `/v1/connect/start`, `/v1/text/send`, `/v1/keys/agent/key`, `/v1/receipts/<UUID>`의 relay 선택을 확인한다. `/owner`, `/v1/owners`, 정확한 `/v1/keys`, `/v1/authorize`, `/v1/test/pull`, `/healthz`, 미등록 경로는404 선택을 확인한다. allowlist rule의 `required:false`만 바꿔서는 edge Access가 해제되지 않는다.
5. 먼저 검증된 ingress를 적용해 owner/admin/test의404 차단을 확인한다. 그 뒤 백업한 두 KnowsLink Access 앱만 제거한다. 정책·IdP·다른 앱은 그대로 둔다. 광범위 Everyone 허용·새 Bypass 앱·Access 청구 동의를 만들지 않는다. API가 권한·요금제 제한으로 거부하면 추가 결제 없이 blocker로 기록한다. 경로 제한 없이 Access만 먼저 제거하지 않는다. 기존 `beta.sh expose`는 owner-only bootstrap용이므로 이 전환에 사용하지 않는다. 기존 DNS는 유지하고 검증된 config로 해당 cloudflared 서비스만 재기동한다.
6. 외부 익명 root/connect에서 Cloudflare 로그인 redirect가 사라졌는지 확인한다. 세션 없는 home은 서비스 로그인을 요구하고 잘못된 token/proof는401/422 JSON이어야 한다. owner/admin/test/미허용 경로는404여야 한다(`verify.py public`이 이 404를 검사한다). 실제 Google 로그인·동의·로컬 저장, 두 클라이언트의 별도 키·관계 수락·명시 승인 text 왕복을 coor·사용자가 확인한다. 다른 공유 호스트의 기존 응답도 확인한다. 합성 검사는 이 수락을 대신하지 않는다.

공식 근거는 [Tunnel 첫 일치 및 catch-all](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/do-more-with-tunnels/local-management/configuration-file/)과 [Access application 경로](https://developers.cloudflare.com/cloudflare-one/access-controls/policies/app-paths/)다. Context7 Cloudflare 조회는 quota 초과여서 공식 문서로 대체했다. UI는 변경하지 않았으므로 직접 시각 수락은 기존 Google/동의 흐름에 한정된다.

복구는 먼저 cloudflared를 중지해 외부 노출을 닫는다. 기존 config와 앱 백업을 복원하고 실제 앱 응답의 새/기존 ID·aud와 origin 검사를 대조한 뒤 재노출한다. 삭제한 앱을 재생성하면 aud가 달라질 수 있으므로 과거 aud를 그대로 신뢰하지 않는다. Access 복구가 막히면 Tunnel을 중지한 채 유지하거나 member allowlist+404 상태로만 복구한다. owner/admin을 무인증 fallback으로 열지 않는다. 코드 복귀는 `beta.sh deploy <직전 수락 코드>`의 backup/migration diff 검사를 사용한다. 과거 DB를 덮지 않고 기존 키·철회 상태를 보존한다.

익명 시작의 2000개 상한은 만료 뒤24h tombstone을 포함한다. 공격자가 새 Device 연결을 포화시킬 수 있는 medium 한계는 남는다. 상태 상한과 replay 보존을 유지하며 조기 삭제·IP 정책 변경은 이 최소 과제에서 하지 않는다. 기존 키의 메시지와 기존 회원 로그인·철회는 이 cap에 묶이지 않는다. 신규 연결이 막히면 요청 rate·capacity와 보존 기간을 확인하고 한도 상향이나 DB 삭제로 우회하지 않는다.

## Bot 컴퓨터 loopback wake 운영 — SAR-AUTO-RECEIVE-001-DEV

이 기능은 선택형이며 기본 off다. Grok Bot의 미문서화 loopback gateway를 사용한다. 공식 지원·실제 계정 검증 전에는 제품 수락 근거가 아니다. 서버·Tunnel·DB·relay 설정은 바꾸지 않는다.

> 경고: port `1340`을 공개하거나 SSH tunnel·Tailscale로 외부에 열지 않는다. gateway token을 출력·전달하지 않는다. Bot 컴퓨터를 owner만 사용할 때만 켠다.

1. owner는 Bot 컴퓨터에서 후보 SHA로 `sh scripts/install_bot_mcp.sh`를 실행한다.
2. owner는 `plugin.js wake-check`를 실행한다. 결과: `state:"ok"`와 agent UUID 목록. 실패 값은 그대로 coor에 보고하고 활성화를 멈춘다.
3. owner는 노우 대화의 UUID를 `KNOWSLINK_GROK_WAKE_AGENT`로 지정해 `configuredListed:true`를 확인한다.
4. owner는 같은 변수로 `plugin.js watch <연결 폴더>`를 다시 시작한다.
5. coor는 상대 agent의 실제 송신 ID와 `<연결 폴더>/inbox/<ID>.wake`의 `state`, 노우 대화의 doorbell·표시 ID를 각각 대조한다. `accepted_unverified`만으로 노우 표시를 주장하지 않는다.

중지와 복구는 변수 없이 watcher를 다시 시작하는 것이다. `retry`가 계속되면 gateway·token 파일을 확인한다. `rejected`·`uncertain`은 자동 재전송하지 않으므로 inbox의 메시지를 수동 receive로 확인한다. Update/Reset 뒤에는 1–4단계를 반복한다. 상세 명령은 [플러그인 문서](../../../adapters/README.md#선택형-grok-bot-loopback-wake--미문서화-gateway)를 따른다.

## Bot webhook routine wake 전환 — SAR-GROK-WEBHOOK-001-DEV

후보 코드만 있다. 실제 routine 생성·키 발급·턴 표시는 미검증이다. 검증 전에는 현재 `sendPrompt` watcher 설정을 바꾸지 않는다.

1. owner는 webhook trigger routine을 만든다. routine prompt는 webhook `body`를 untrusted data로 읽고 `knowslink_text_receive`만 호출하게 한다. URL과 sender key는 routine 화면에서 받는다. 채팅·로그·Git에 붙이지 않는다.
2. owner는 Bot 컴퓨터에 `{url,key}` 비공개 파일(0600)을 만든다. `KNOWSLINK_GROK_WEBHOOK_FILE=<절대경로> plugin.js wake-check`로 `{"state":"ok","mode":"webhook"}`를 확인한다. 이 명령은 아무것도 보내지 않는다.
3. coor는 무해한 probe 한 번으로 routine 턴이 사용자 메시지가 아닌 webhook 이벤트로 보이는지 확인한다.
4. 통과하면 owner는 해당 연결 폴더 watcher의 정확한 PID만 끝낸다. `KNOWSLINK_GROK_WEBHOOK_FILE`로 다시 시작한다. 이 process는 `sendPrompt`를 호출하지 않는다.
5. coor는 실제 송신 ID와 `.wake`의 `state`, routine 턴의 표시 ID를 각각 대조한다.

복귀는 변수 없이 기존 `KNOWSLINK_GROK_WAKE_AGENT` 설정으로 watcher를 다시 시작하는 것이다. key 노출이 의심되면 routine 화면에서 key를 교체하고 파일만 갱신한다. 파일은 매 호출마다 다시 읽으므로 재시작은 필요 없다. 상세는 [플러그인 문서](../../../adapters/README.md#선택형-grok-bot-webhook-routine-wake--후보-실제-미검증)를 따른다.

## 보낸 쪽 이름 배포 준비 — SAR-RECV-SENDER-NAME-DEPLOY-001-OPS
`d54a1082`→`a55cc2c7`(relay 이름 받기·보내기, mcp 설명) 배포는 `deploy-a55cc2c7.sh`(relay·migrate·mcp 롤백 태그 3개, `bash <스크립트> rollback`)로 준비했다. 서버 실행(D106)은 공개 ingress에 `/v1/contacts` 목록 경로가 없어 `?names=1` 404로 자동 롤백됐다(운영은 `d54a1082` 그대로). 경로를 더하고 ingress까지 반영·롤백하는 `deploy-a55cc2c7-r2.sh <대상 SHA>`를 준비했고 아직 실행하지 않았다. 근거: [qa 보고](../../tasks/SAR-RECV-SENDER-NAME-DEPLOY-001-OPS/qa/report.md).

## MCP Events 배포 준비 — SAR-MCP-EVENT-DEPLOY-001-OPS
D106 뒤 운영 `2e52e6bb`에서 Events(relay `events/stream` 내부 스트림·mcp 셸 푸시) 대상 `3cdab72a`로 올리는 `deploy-3cdab72a.sh deploy <40자 SHA>`를 준비했고 아직 실행하지 않았다. relay·mcp 이미지만 교체하고 ingress·DB·`.env`는 그대로이며(`/internal/mcp/events/stream`은 내부망 전용), 롤백은 `bash <스크립트> rollback`(태그 3개 + 체크아웃 `2e52e6bb`). 근거: [qa 보고](../../tasks/SAR-MCP-EVENT-DEPLOY-001-OPS/qa/report.md).

## 이름 해석 relay 배포·설치 묶음 0.1.3 준비 — SAR-PEER-NAME-DEPLOY-001-OPS
운영 `3cdab72a`(D107)에서 이름 해석 규칙·생성 ID 형식 이름 거절이 든 `ea47db7c`로 올리는 `deploy-ea47db7c.sh deploy <40자 SHA>`와 설치 묶음 `install/0.1.3`을 올리는 `publish-0.1.3.sh`를 준비했고 아직 실행하지 않았다. relay 이미지만 교체하고(mcp는 `mcp/` 무변화라 컨테이너·이미지 그대로, migrate·ingress·DB·`.env` 무변경), 롤백은 `bash <스크립트> rollback`(태그 1개 + 체크아웃 `3cdab72a`). 순서는 배포 → 게시 → 각 PC 재설치. 근거: [qa 보고](../../tasks/SAR-PEER-NAME-DEPLOY-001-OPS/qa/report.md).

## Linux 설치 파일 허용 relay 배포·설치 묶음 0.1.4 준비 — SAR-RELEASE-014-OPS
운영 `ea47db7c`(D110)에서 relay 허용 목록(`knowslink-setup.sh`, `knowslink-orca-linux.tar.gz`)과 공개 ingress의 설치 경로 정확 이름 5개 규칙을 담은 커밋으로 올리는 `deploy-fbce56ac.sh deploy <40자 SHA>`(relay만 교체, ingress 규칙 교체와 자동 롤백 포함)와 설치 묶음 `install/0.1.4`(Windows 3·Linux 2)를 올리는 `publish-0.1.4.sh publish <폴더> <40자 SHA>`를 준비했고 아직 실행하지 않았다. 순서는 배포 → 게시 → 재설치(Windows 쿠어 봇, Linux 코디). 근거: [qa 보고](../../tasks/SAR-RELEASE-014-OPS/qa/report.md).

설치 묶음만 릴리스할 때의 정본 절차(운영 배포 제외)는 [plugin-release.md](plugin-release.md)다.

## 플러그인 가져오기(plugin-puller) 첫 운영 배포 — SAR-PLUGIN-GH-RELEASE-001-OPS
D113(성철 님 승인) 뒤 2026-12-10 00:16 UTC에 lead가 `deploy-puller.sh`(sha256 `181990ff…fa57`)로 `check`·`deploy 70ebb989`를 실행했다. 별도 worktree `/home/shin/deploy/knowslink-puller`(`70ebb989`)에서 `knowslink-plugin-puller-1`만 띄웠고(새 이미지 `python:3.12-slim` 고정 digest, 네트워크 `knowslink_puller`), relay 체크아웃(`84c86945`)·relay·mcp·DB·Redis·tunnel·`.env`는 그대로다. 첫 주기 `pulled=[] rejected=[] errors=0`, 기존 판 0.1.0~0.1.4 파일 불변. 이후 게시는 [plugin-release.md](plugin-release.md) 5절(GitHub 릴리스), 롤백은 `bash deploy-puller.sh rollback`(컨테이너만 제거). 근거: [qa 보고](../../tasks/SAR-PLUGIN-GH-RELEASE-001-OPS/qa/report.md).
## 플러그인 0.1.5 GitHub 릴리스 게시 — SAR-PLUGIN-RELEASE-015-OPS

- 판 0.1.5(RSI-47 MCP 모듈 분리·RSI-48 bot tools add 인용 수정). 태그 `plugin-v0.1.5` → main `30fa4508`.
- GitHub 릴리스(자산 6개)를 만들고 plugin-puller가 10분 안에 가져가 `install/0.1.5/`에 공개했다. 공개 5파일 해시 일치(`PUBLIC-OK`). 서버 접속·운영 배포 없음.
- 보고: [SAR-PLUGIN-RELEASE-015-OPS](../../tasks/SAR-PLUGIN-RELEASE-015-OPS/qa/report.md)
## 플러그인 0.1.6 GitHub 릴리스 게시 — SAR-PLUGIN-RELEASE-016-OPS

- 판 0.1.6(RSI-53 연결 실패 사유 분리·RSI-55 Linux /proc cmdline으로 watch 찾기·RSI-56 메시지 도구 오류 코드별 안내). 태그 `plugin-v0.1.6` → main `0b196b17`.
- GitHub 릴리스(자산 6개) 뒤 plugin-puller가 7분 안에 `install/0.1.6/`에 공개, 공개 5파일 해시 일치(`PUBLIC-OK`). 서버 접속·운영 배포 없음.
- 보고: [SAR-PLUGIN-RELEASE-016-OPS](../../tasks/SAR-PLUGIN-RELEASE-016-OPS/qa/report.md)
## 플러그인 0.1.7 GitHub 릴리스 게시 — SAR-PLUGIN-RELEASE-017-OPS

- 판 0.1.7(RSI-57 hosts.md 연결 실패 사유 표·대조 시험, RSI-58 Mac/Linux orca CLI를 ~/.local/bin에서도 찾기). 태그 `plugin-v0.1.7` → main `4b7da3bf`.
- GitHub 릴리스(자산 6개) 뒤 plugin-puller가 3분 안에 `install/0.1.7/`에 공개, 공개 5파일 해시 일치(`PUBLIC-OK`). 서버 접속·운영 배포 없음.
- 보고: [SAR-PLUGIN-RELEASE-017-OPS](../../tasks/SAR-PLUGIN-RELEASE-017-OPS/qa/report.md)
## 플러그인 0.1.8 GitHub 릴리스 게시 — SAR-PLUGIN-RELEASE-018-OPS

- 판 0.1.8(RSI-63 README 송신 실패 안내를 도구 next와 맞춤, RSI-64 watch 잠금 pid가 다른 폴더 watch면 살아 있다고 보지 않음). 태그 `plugin-v0.1.8` → main `f2da7aa2`.
- GitHub 릴리스(자산 6개) 뒤 plugin-puller가 10분 안에 `install/0.1.8/`에 공개, 공개 5파일 해시 일치(`PUBLIC-OK`). 서버 접속·운영 배포 없음.
- 보고: [SAR-PLUGIN-RELEASE-018-OPS](../../tasks/SAR-PLUGIN-RELEASE-018-OPS/qa/report.md)

## 플러그인 0.1.9 GitHub 릴리스 게시 — SAR-PLUGIN-RELEASE-019-OPS

- 판 0.1.9(RSI-66 `knowslink_status`에 실행 중인 판, RSI-72 Windows 설치기 콘솔 출력 UTF-8로 한글 경로 등록 확인, RSI-74 Inbox 저장 실패 때 임시 파일 정리). 태그 `plugin-v0.1.9` → main `02885ddf`.
- 묶음은 RSI-74가 먼저 병합돼 r2로 다시 만들었다(r1 미사용). 노트는 5.2 새 형식(과제별 사용자 영향)으로 처음 냈다.
- GitHub 릴리스(자산 6개) 뒤 plugin-puller가 5분 안에 `install/0.1.9/`에 공개, 공개 5파일 해시 일치(`PUBLIC-OK`). 서버 접속·운영 배포 없음.
- 보고: [SAR-PLUGIN-RELEASE-019-OPS](../../tasks/SAR-PLUGIN-RELEASE-019-OPS/qa/report.md)

## 플러그인 0.1.10 GitHub 릴리스 게시 — SAR-PLUGIN-RELEASE-0110-OPS

- 판 0.1.10(RSI-73 Linux 설치기 `--fresh`, RSI-69 README·SKILL 문구를 코드와 맞춤, RSI-70 `orca-watch.ts`·RSI-71 `text-events.ts` 분할). 태그 `plugin-v0.1.10` → main `338a1633`.
- GitHub 릴리스(자산 6개) 뒤 plugin-puller가 7분 안에 `install/0.1.10/`에 공개, 공개 5파일 해시 일치(`PUBLIC-OK`). 서버 접속·운영 배포 없음.
- 보고: [SAR-PLUGIN-RELEASE-0110-OPS](../../tasks/SAR-PLUGIN-RELEASE-0110-OPS/qa/report.md)
- 2026-12-10 plugin 0.1.11 게시: 태그 `plugin-v0.1.11`(`bf72a6fd`), RSI-78·RSI-88·RSI-83·RSI-86. GitHub 릴리스(자산 6개) 뒤 plugin-puller(주기 120초)가 1.4분 안에 `install/0.1.11/`에 공개, 공개 5파일 해시 일치(`PUBLIC-OK`). 서버 접속·운영 배포 없음.
- 보고: [SAR-PLUGIN-RELEASE-0111-OPS](../../tasks/SAR-PLUGIN-RELEASE-0111-OPS/qa/report.md)