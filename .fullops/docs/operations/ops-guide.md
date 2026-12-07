---
id: D12
title: 운영자설명서
status: draft
updated: 2026-12-02
owner: dev
tasks: [SAR-MCP-SKILLS-DEPLOY-001-OPS, SAR-WEB-ASTRYX-DEPLOY-001-OPS, SAR-MCP-RUST-DEPLOY-001-OPS, SAR-PUBLISH-001-OPS, SAR-DEPLOY-001-OPS, SAR-BETA-001-OPS, SAR-MVP-002-BOT-CATALOG-DEV, SAR-MVP-002-BOT-CATALOG-DEV-FIX, SAR-MVP-003-BIDIRECTIONAL, SAR-MVP-003-BIDIRECTIONAL-OPS, SAR-MVP-003-BIDIRECTIONAL-OPS-RENEW, SAR-PUBLIC-SERVICE-OPS-READINESS, SAR-PUBLIC-SERVICE-OPEN-PREP, SAR-GOOGLE-CONNECT-001-DEV, SAR-GOOGLE-CONNECT-002-DEV, SAR-AUTO-RECEIVE-001-DEV, SAR-SSE-INSTALL-001-DEV, SAR-SSE-INSTALL-001-TESTER, SAR-SSE-INSTALL-001-OPS, SAR-SSE-INSTALL-001-OAUTH-RETURN-DEV, SAR-SSE-INSTALL-001-OAUTH-RETURN-OPS, SAR-GROK-WEBHOOK-001-DEV, SAR-SERVICE-UI-001-OPS, SAR-HUMAN-PEER-001-DEV, SAR-HUMAN-PEER-001-OPS, SAR-REFACTOR-001-OPS, SAR-REFACTOR-002-OPS, SAR-RELEASE-001-OPS, SAR-RELEASE-002-OPS, SAR-RELEASE-003-OPS, SAR-PUBLISH-001-DEV, SAR-PUBLISH-001-RETENTION, SAR-PUBLISH-001-P03-DEPLOY, SAR-CONNECT-SIMPLE-001-DEV, SAR-CONNECT-SIMPLE-001-FIX-DEV, SAR-CONNECT-SIMPLE-001-OPS, SAR-CONNECT-SIMPLE-001-FOLLOWUP-DEV, SAR-AUTOSETUP-001-O04-DEV, SAR-AUTOSETUP-001-OPS, SAR-DB-WAIT-001, SAR-MSG-EPHEMERAL-001, SAR-VULTR-MIGRATE-001, SAR-RELEASE-004-OPS, SAR-ORCA-BOT-001-OPS, SAR-ORCA-HOST-001-OPS, SAR-MCP-DEPLOY-001-OPS, SAR-REDIS-CAP-001-DEV, SAR-EVENTS-SECRET-001-DEV, SAR-EVENTS-DEPLOY-001-OPS, SAR-GROK-WAKE-002-DEV, SAR-GROK-WAKE-DEPLOY-001-OPS, SAR-ORCA-BOT-002-DEPLOY-OPS, SAR-GRANT-UX-DEPLOY-001-OPS, SAR-MCP-RUST-SVC-001-DEV, SAR-WEB-ASTRYX-WIRE-001-DEV]
upstream: [D02, D03]
summary: 서버 관찰 이력과 본인 전용 합성 베타 배포 구성·검증·복귀 절차 및 held 항목을 기록한다
---

# KnowsLink 운영자설명서 (D12) — 현재 서버 배포 계획

## MCP Skills 배포·롤백 — SAR-MCP-SKILLS-DEPLOY-001-OPS (배포 준비 완료, 미실행)

- **범위:** Rust `mcp` 이미지만 바꾼다. relay·DB·Redis·cloudflared·ingress·`.env`는 그대로다. `cb5ad3be..d54a1082` 변경은 `mcp/`(Skills), Go 블랙박스 시험 파일, `verify.py` 11개뿐이고 스크립트가 목록을 정확히 대조한다. relay 이미지 컨텍스트(`.dockerignore`)에는 시험 파일만 들어와 relay는 다시 만들지도 재시작하지도 않는다.
- **스크립트:** `tasks/SAR-MCP-SKILLS-DEPLOY-001-OPS/qa/deploy-d54a1082.sh`. 점검 → 백업 → rollback 태그 `knowslink-rollback:cb5ad3be-mcp-skills001`(실행 중 mcp 이미지) → 체크아웃 → 옛 이미지에서 `verify.py skills local off` → `docker compose up -d --build --no-deps --wait mcp` → 검사(local·mcp·skills·webui on·공개) → 상태 전후. 컨테이너 교체 동안 `/mcp`가 몇 초 502다. 검사가 실패하면 스크립트가 스스로 되돌린다.
- **롤백:** `bash deploy-d54a1082.sh rollback`(서버, shin). 태그를 `knowslink-mcp:latest`로 되돌리고 체크아웃을 `cb5ad3be`로 옮긴 뒤 `up -d --no-build --no-deps --wait mcp`를 하고 mcp·`skills local off`·local을 확인한다. ingress·relay는 건드리지 않는다. 클라이언트 재연결·토큰 재발급이 없다.
- **검사 `verify.py skills local|public [on|off]`:** 토큰 없이 확인한다. 2026-07-28 요청이 Skills를 선언하고 `Mcp-Name` 없이 `resources/read`를 보내면 era 검사가 토큰 검사보다 먼저 400 `-32020`을 준다(Skills 빌드). Skills가 없는 쪽(Go·옛 mcp)은 401이다. `skills/list`와 선언하지 않은 요청은 어느 쪽이나 401+Bearer다. 목록 본문(`skills/list`)은 토큰이 필요해 배포 뒤 쿠어가 실제 클라이언트로 확인한다.

## 웹 앱 전환·롤백 — SAR-WEB-ASTRYX-WIRE-001-DEV, SAR-WEB-ASTRYX-DEPLOY-001-OPS (배포 준비 완료, 미실행)

- **이미지:** Dockerfile에 Node 빌드 단계(`node:24.23.0-alpine`, digest 고정, `npm ci`)가 생겼고 relay는 `-tags webui`로 앱을 embed한다. 런타임 이미지는 87.4MB → 89.6MB(로컬 `docker image ls`). 빌드 산출물은 커밋하지 않는다.
- **설정 키:** relay env `KNOWSLINK_WEB_UI`. 비움·`0` = 지금 템플릿 화면(기본), `1` = 새 웹 앱이 화면 경로를 맡는다. 그 밖의 값은 기동 실패다. 기동 로그 끝의 `web app=true|false`로 확인한다.
- **compose:** `compose.yaml` relay env에 `KNOWSLINK_WEB_UI: ${KNOWSLINK_WEB_UI:-}`가 있다(기본 비움 = 꺼짐, `scripts/check_compose.py`가 확인). 운영 `.env`의 `KNOWSLINK_WEB_UI=1`은 배포 스크립트가 넣는다(없으면 추가, 있으면 교체, 0600, 앞서 `env.pre-webui001`로 백업).
- **공개 ingress가 바뀐다:** 새 앱은 `/assets/<해시>.js|css`와 `/web/api/…`를 쓰는데 지난 규칙은 둘 다 404였다. `public-ingress.yml` relay 규칙에 `/assets/[A-Za-z0-9_-]+-[A-Za-z0-9_-]{8}\.(js|css)`와 `/web/api/` 아래 실제 경로(`webAPIPath`와 같은 `/`, `/lang/(ko|en)`, `/auth/…`, `/home/…` 라우트 목록, `/connect/<43자>`, `/remote/consent/<43자>`)만 더했다. 와일드카드·`/auth/google/callback`·owner·`/v1`은 없다. `check_public_ingress.py`에 허용·거부 예(`/assets/x.html`, `/web/api/unknown`, `/web/api/home/../owner` 등)가 있다. 앱을 끄면 relay가 두 경로에 404로 답하므로 규칙이 남아도 무해하다.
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

## SAR-ORCA-BOT-002-DEPLOY-OPS 운영 적용 결과 (2026-11-30)

현재 운영 제품은 `ce50dd4c8156c97ac57c1f60f4857751a036d9aa`다. 직전 `c284e81c`에서 `beta.sh deploy`했다(2026-11-30T12:08Z, relay 기동 12:11:29Z = 21:11 KST). `orca.answer.v1` 선택 필드 `choice`, 원격 도구 설명, routine 카운터·lease 수정이 들어갔다. 마이그레이션은 없고 `.env`·Tunnel·DNS·방화벽·Redis 설정은 바꾸지 않았다. 근거는 [검증 보고](../../tasks/SAR-ORCA-BOT-002-DEPLOY-OPS/qa/report.md)다.

- **백업:** `backups/c284e81c-20261130T120838Z.dump`(11945 bytes, SHA256 `69d51e58e2c02d5f4169051bf98629180ae729901edb769ca56be01ebad35881`).
- **rollback(미실행):** `beta.sh deploy c284e81c522dc5df528094ecd4f473942b1d4cd3`. 태그는 `knowslink-rollback:c284e81c-{relay,migrate}-orcabot002`. 새 코드에서 routine을 해제한 뒤에는 그대로 쓰지 않는다(이전 코드의 내 에이전트 화면이 깨진다).
- **실행 주체:** 주인이 직접 실행했다(D091).
- **상태 확인(전후 동일):** agent 2개 미철회, grant 3개, routine 1건(key 봉인, broken 0), Events 구독 0·평문 secret 0. 지난 절의 미확인 항목은 이것으로 확인했다.
- **미확인:** 배포 뒤 새 routine 알림, 실제 decision → answer.

## SAR-GROK-WAKE-DEPLOY-001-OPS 운영 적용 결과 (2026-11-29)

당시 운영 제품은 `c284e81c522dc5df528094ecd4f473942b1d4cd3`였다. 직전 `65a752fe`에서 `beta.sh deploy`했다(2026-11-28T16:22Z, relay 기동 16:25:24Z = 11-29 01:25 KST). Grok Bot routine wake와 웹 등록 화면이 들어갔다. 마이그레이션은 없고 `.env`·Tunnel·DNS·방화벽·Redis 설정은 바꾸지 않았다. 근거는 [검증 보고](../../tasks/SAR-GROK-WAKE-DEPLOY-001-OPS/qa/report.md)다.

- **백업:** `backups/65a752fe-20261128T162245Z.dump`(12716 bytes, SHA256 `6b276a4f298cb2f348959d3748a94b1b6875059fcdb5ab7d8d9b1848cfb96ed8`).
- **rollback(미실행):** `beta.sh deploy 65a752fe2e88e0da1cbf1a844cb0000c51595295`. 태그는 `knowslink-rollback:65a752fe-{relay,migrate}-grokwakedeploy001`. routine 등록은 버려진다.
- **실행 주체:** agent 세션의 배포 ssh가 auto mode 분류기에 거부됐다. 주인이 스크립트 sha256을 대조한 뒤 직접 실행했다.
- **실제 알림:** 11-29 01:26 KST에 1회 확인했다(Grok Bot 진술, lead 전달).
- **미확인:** 배포 뒤 agent·grant·평문 DB 재확인, routine key 봉인 저장. 확인 SQL은 검증 보고에 있다.

## SAR-GROK-WAKE-002-DEV Grok Bot routine wake 배포와 확인 (2026-11-28, 2026-11-29 운영 적용)

relay가 원격 connector agent의 text 대기 때 주인의 Grok Bot routine webhook을 부른다. 계약은 [D05](../design-docs/interface-design.md)·[D07](../design-docs/database-design.md), 사용 절차는 [README](../../../README.md#grok-bot-도착-알림-routine-wake)다.

- **배포:** 새 env·DB migration·Tunnel·방화벽 변경이 없다. `KNOWSLINK_SEAL_KEY`는 `65a752fe`부터 운영 `.env`에 있다. 평소 순서로 배포한다.
- **기동 확인:** 로그의 `events webhook configured=true`는 routine wake도 켜졌다는 뜻이다. `false`면 등록 폼 대신 안내가 보이고 배달하지 않는다. Google 로그인(remote origin)이 없으면 Events와 함께 돌지 않는다.
- **주인 확인 항목(2026-11-29 알림 1회 확인, 위 절):** (1) 웹 **내 에이전트 → Grok Bot 도착 알림**에서 원격 Grok agent에 routine을 등록한다. (2) 다른 agent에서 시험 text 한 건을 보내 Grok 채팅에 도착 알림 턴이 생기고 routine run이 `knowslink_receive`를 부르는지 본다. 화면의 마지막 성공 시각도 대조한다.
- **같은 agent 중복 금지:** 로컬 watcher의 `KNOWSLINK_GROK_WEBHOOK_FILE`과 같은 routine을 함께 쓰면 한 도착이 두 번 울릴 수 있다. 하나만 남긴다.
- **장애 판별:** 화면이 '다시 등록 필요'면 routine이 401·403·404·410을 돌려줬거나 봉인 key가 열리지 않은 것이다. Grok Bot에서 routine·key를 확인하고 다시 등록한다. 429는 그 시간 창 끝까지 쉬고 저절로 재개한다.
- **되돌리기:** 이전 코드는 저장된 등록(`Remote.Routines`)을 버린다. 다시 배포하면 주인이 다시 등록해야 한다. 메시지는 잃지 않는다.

## SAR-EVENTS-DEPLOY-001-OPS 운영 적용 결과 (2026-11-28)

당시 운영 제품은 `65a752fe2e88e0da1cbf1a844cb0000c51595295`였다. 직전 `d3670f2f`에서 `beta.sh deploy`했다(11:05:49Z, relay 기동 11:08:14Z). Redis 바이트 상한과 Events secret 봉인이 들어갔다. `.env`에 `KNOWSLINK_SEAL_KEY` 한 줄을 더했다(450→514 bytes, 0600, 값 길이 44). 마이그레이션은 없고 Tunnel·DNS·방화벽·Redis 설정은 바꾸지 않았다. 근거는 [검증 보고](../../tasks/SAR-EVENTS-DEPLOY-001-OPS/qa/report.md)다.

- **백업:** `backups/d3670f2f-20261128T110546Z.dump`(12846 bytes, SHA256 `691d66b292d8cba400dede667d9f5a19914254e576df3727a0565d76e976442b`). 이전 env는 `eventsdeploy001-20261128/env.pre-eventsdeploy001`(0600, 키 없음).
- **rollback(미실행):** `beta.sh deploy d3670f2fa3c85a8d320542055188296948aa783b`. 태그는 `knowslink-rollback:d3670f2f-{relay,migrate}-eventsdeploy001`. 키 줄은 남겨도 이전 코드가 읽지 않는다.
- **키 위치:** 서버 `/home/shin/deploy/knowslink-state/.env`의 `KNOWSLINK_SEAL_KEY` 줄 하나뿐이다. 서버 밖 사본은 없고 DB 백업에도 들어 있지 않다.
- **키 백업 절차(추천, 주인 몫, 미실행):** 주인이 자기 터미널(agent 세션·`!` 입력 아님)에서 `ssh shin@64.176.237.173 "grep '^KNOWSLINK_SEAL_KEY=' /home/shin/deploy/knowslink-state/.env"`를 실행해 그 줄을 이미 쓰는 비밀번호 관리자에 넣는다. 복원은 같은 줄을 `.env`(0600)에 다시 넣고 `beta.sh up`이다.
- **평문 확인:** 배포 직후까지 Events 구독 0건, 평문 0건이다. 1시간 뒤(12:09Z 이후) 확인은 미확인이며 절차는 검증 보고에 있다.
- **이행 확인 SQL:** 위 절 4번 예시는 `OldSecret`을 보지 않는다. `OldSecret`까지 세는 읽기 전용 쿼리는 [state-check.sh](../../tasks/SAR-EVENTS-DEPLOY-001-OPS/qa/state-check.sh)다.

## SAR-EVENTS-SECRET-001-DEV Events secret 봉인 키와 이행 (2026-11-28)

Events webhook secret을 `KNOWSLINK_SEAL_KEY`로 봉인해 저장한다. 설계는 [D07](../design-docs/database-design.md)·[D05](../design-docs/interface-design.md), 검증은 [QA 보고](../../tasks/SAR-EVENTS-SECRET-001-DEV/qa/report.md)다. **키 없이 배포하면 Dots의 다음 구독 갱신이 거절된다.** 반드시 키를 먼저 넣는다.

1. 서버에서 키를 만든다: `openssl rand -base64 32`. 값을 운영 env 정본 `/home/shin/deploy/knowslink-state/.env`(0600)에 `KNOWSLINK_SEAL_KEY=<값>` 한 줄로 넣는다. 값은 Git·대화·로그에 남기지 않는다. 이전 env는 0600으로 보관한다. `compose.yaml`이 relay에 전달한다.
2. 평소 순서(백업·rollback 태그·relay up)로 배포한다. DB migration은 없다.
3. 기동 로그에 `events webhook configured=true`가 있는지 본다. `false`면 키가 전달되지 않은 것이다. 잘못된 값은 기동 실패(`KNOWSLINK_SEAL_KEY must be base64 of 32 bytes`)다.
4. 이행 확인(배포 약 1시간 뒤): 상태 JSON의 구독 `Secret`이 모두 `sealed:v1:`로 시작하고 `whsec_`가 없어야 한다. 값 자체는 출력하지 않는다. 예: `SELECT count(*) FILTER (WHERE v->>'Secret' LIKE 'whsec_%') AS plain, count(*) AS total FROM relay_state, json_each(state->'Remote'->'Subscriptions') AS s(k, v);`(`state`는 json 열이다). 구독이 사라졌으면 Dots가 다음 갱신에서 다시 만든다.
- **키 분실·교체:** 저장된 봉인 값이 열리지 않아 구독이 지워진다. Dots의 다음 갱신이 새 구독을 만들 때까지(최대 1시간) Events가 쉰다. 메시지는 잃지 않는다.
- **되돌리기:** 이전 이미지로 코드만 되돌리면 봉인 값을 서명 secret으로 읽지 못해 서명이 실패한다. 되돌린 뒤 Dots 구독을 다시 만들거나 1시간 TTL로 정리되기를 기다린다.

## SAR-REDIS-CAP-001-DEV Redis 메시지 바이트 상한과 관측 (2026-11-28)

relay가 Redis 메시지 사본 한 개를 32 MiB, 보내는 owner 하나를 6 MiB로 묶는다. commit 중 사본 2개라 정점은 `maxmemory` 128 MiB의 약 51%(기본 1.5 MiB 포함)이고, commit 사이에는 약 26%다. 넘으면 그 owner(전체가 넘으면 모두)의 새 발송만 `capacity`(429)다. 수신·ACK·정리는 막지 않는다. Redis 설정은 바꾸지 않는다. 설계와 계산은 [D07](../design-docs/database-design.md)·[QA 보고](../../tasks/SAR-REDIS-CAP-001-DEV/qa/report.md)다.

- **관측:** 서버에서 `python3 deploy/knowslink/verify.py redis`. `INFO memory`의 `used_memory`·`maxmemory`·`maxmemory_policy`만 읽고 `redis used_memory 1.5 MiB / maxmemory 128 MiB (1%)`처럼 출력한다. `verify.py local`(배포 때 `beta.sh deploy`가 실행)도 끝에 같은 검사를 한다.
- **경고 기준:** 40% 이상이면 stderr에 `WARNING`을 쓰고 통과한다. commit 사이 정상 최대(26%)를 넘었다는 뜻이다: 지우지 못한 이전 사본(`retire` 실패, TTL 1시간 뒤 사라짐)이나 예산이 가득 찬 순간이다. 75% 이상이거나 `maxmemory`가 0, 정책이 `noeviction`이 아니면 실패(종료 1)다. 쓰기 거부(`unavailable`)가 가깝다.
- **대응:** 경고가 이어지면 `redis-cli --scan --pattern 'knowslink:messages:*'` 키 수를 본다(정상 1개, commit 중 2개). 여러 개면 relay 로그의 Redis 오류를 확인한다. `maxmemory` 상향은 필요하지 않다(추천: 현행 유지).

## SAR-MCP-DEPLOY-001-OPS 운영 적용 결과 (2026-11-28)

당시 운영 제품은 `d3670f2fa3c85a8d320542055188296948aa783b`였다. 직전 `8272fb91`에서 `beta.sh deploy`했다(08:50:17Z). 원격 `/mcp` 2026-07-28 dual-era, 자기 agent 사이 메시지 1시간 보관·owner별 미배달 20건 상한, 개인정보 방침 개정(시행 2026-11-28, 2026-12-28 변경 고지)이 들어갔다. 마이그레이션은 없고 Tunnel·DNS·`.env`·방화벽·Redis 설정은 바꾸지 않았다. 근거는 [검증 보고](../../tasks/SAR-MCP-DEPLOY-001-OPS/qa/report.md)다.

- **백업:** `backups/8272fb91-20261128T085016Z.dump`(12714 bytes, SHA256 `57d7b7dc07935bece249f70b5f29e91a2c162eab47b40b367a7a18c26f064c43`).
- **rollback(미실행):** `beta.sh deploy 8272fb911e1a0cf660e80390b7e6ef4ba32e2e3c`. 태그는 `knowslink-rollback:8272fb91-{relay,migrate}-mcpdeploy001`. 3590초 TTL adapter를 설치한 뒤에는 이전 relay가 그 발송을 `ttl_too_long`으로 거부한다.
- **Redis 관측:** `maxmemory` 128 MiB, `noeviction`, 사용 1.5 MiB(컨테이너 한도 192 MiB). 자기 agent 사이 원문의 이론 최악(32 KiB 기준 member 1명 약 150 MiB, 전체 약 750 MiB)은 이를 넘는다. 넘으면 발송이 `unavailable`이 된다. 확인: `docker exec knowslink-redis-1 redis-cli info memory`.
- **미확인:** 운영 `/mcp`의 인증된 legacy `initialize`(token 필요). 같은 코드의 격리 테스트로만 `2025-06-18` 응답을 확인했다.

## SAR-ORCA-HOST-001-OPS 운영 적용 결과 (2026-11-28)

당시 운영 제품은 `8272fb911e1a0cf660e80390b7e6ef4ba32e2e3c`다. 직전 `0899e5bd`에서 `beta.sh deploy`했다(06:36:36Z). 서버 코드 변경은 웹 '어디에서 사용할까요?'의 'Orca 봇 (내 컴퓨터)' 항목(ko·en)뿐이다. 마이그레이션은 없고 Tunnel·DNS·`.env`·방화벽은 바꾸지 않았다. 근거는 [검증 보고](../../tasks/SAR-ORCA-HOST-001-OPS/qa/report.md)다.

- **백업:** `backups/0899e5bd-20261128T063635Z.dump`(12788 bytes, SHA256 `2619ad7b45bdf4e821f100e6baa2e3685fa462c52bb9329974d732e646e90bec`).
- **rollback(미실행):** `beta.sh deploy 0899e5bd29cc11ba4ee8e70419185c97ffa536d1`. 태그는 `knowslink-rollback:0899e5bd-{relay,migrate}-orcahost001`. 상태 구조는 바뀌지 않았다.
- **Orca 설치본(이 PC):** `%LOCALAPPDATA%\KnowsLink\orca\`, `dist\plugin.js` 0.1.1(SHA256 `eafb815a…92bd8f`, `8272fb91` 빌드와 동일), 자동 시작은 HKCU Run `KnowsLinkOrcaWatch`. 갱신은 Node 22.22.2로 빌드한 adapter의 `orca install`이다. 재부팅 뒤 자동 시작은 확인하지 않았다.

## SAR-ORCA-BOT-001-OPS 운영 적용 결과 (2026-11-28)

이 적용 시점의 운영 제품은 `0899e5bd29cc11ba4ee8e70419185c97ffa536d1`였다. 직전 `40aafe6f`에서 `b4c76b64`(에이전트 grant, Orca adapter), `0899e5bd`(Remote MCP의 orca 형식 송수신, D067) 순서로 `beta.sh deploy`했다. 마이그레이션은 없고 스키마는 goose 4 그대로다. Tunnel·DNS·`.env`·방화벽은 바꾸지 않았다. 운영 왕복 1회를 확인했다. 근거는 [검증 보고](../../tasks/SAR-ORCA-BOT-001-OPS/qa/report.md)다.

- **백업:** `backups/40aafe6f-20261128T014719Z.dump`(11300 bytes, SHA256 `0d3d88b125440d43a5fb09224fcbbe365ad9bbb1cb030db4870734dda7100f8b`), `backups/b4c76b64-20261128T024511Z.dump`(11826 bytes, SHA256 `9cf79c755427380c57c0c2957d7e119a0996555bf4d0277a891fac0ef3ca7dc5`).
- **rollback(미실행):** 직전 코드는 `beta.sh deploy b4c76b646f315178852ce56650685ca64a4a343e`다. 태그는 `knowslink-rollback:{40aafe6f-{relay,migrate}-orcabot001,b4c76b64-{relay,migrate}-grokinstall001}`. `40aafe6f`까지 되돌리면 grant가 사라질 수 있다.
- **agent:** Orca `쿠어` `agent_5513ec51367fed3748903d`(폴더 `%LOCALAPPDATA%\KnowsLink\orca-agent-20261128`), `Grok Bot` `agent_2b73608560c8ba6e8c3d06`(Remote HTTPS `https://link.knowslog.com/mcp`, D066).
- **grant 3개:** Grok→쿠어 `orca.task.v1`·`orca.answer.v1`, 쿠어→Grok `orca.decision.v1`. 만료 2026-12-28T05:08Z이므로 그 전에 웹 "내 에이전트"에서 갱신한다.
- **배포 순서(grant):** 받는 쪽 Orca adapter(watch·설치본)를 `kind`를 아는 버전으로 먼저 갱신한 뒤 grant를 만든다. 이전 adapter는 `kind` envelope를 버려 만료까지 재전달이 반복된다. `orca.answer.v1`의 `choice`(SAR-ORCA-BOT-002)는 relay 배포만으로 켜지며 마이그레이션이 없다.
- **grant 생성·철회:** Google 재인증 후 5분 안에만 저장된다. "로그인 다시 확인"을 누르고 만든 뒤 목록의 줄 수를 확인한다. 재인증 없이 제출하면 '오류' 화면만 뜨고 바뀌지 않는다.
- **수신기:** Orca 터미널에서 `node <ops worktree>\adapters\dist\plugin.js orca watch %LOCALAPPDATA%\KnowsLink\orca-agent-20261128 --bot 쿠어`. PC를 다시 켜면 다시 띄운다. ops worktree의 build를 쓰므로 그 worktree를 지우면 수신기와 도어벨의 `receive` 명령이 깨진다.
- **agent를 철회한 경우:** 그 폴더는 다시 쓸 수 없다. 새 폴더에 `orca setup-connect`하고 수신기를 다시 띄운 뒤 grant를 새로 만든다. Remote(Grok) 쪽은 connector를 다시 추가한다.
- **메시지:** relay 보존은 최대 1시간이다.

## SAR-RELEASE-004-OPS 운영 적용 결과 (2026-11-14)

현재 운영 제품은 `40aafe6ff396db2681a9423c3b344732934756e0`다(SAR-REFACTOR-003, SAR-DB-WAIT-001 migration 3, SAR-MSG-EPHEMERAL-001 migration 4·Redis·개인정보 문구). 서버는 Vultr `knowslink-relay-01`이고 운영 스키마는 goose 4다. 사용자 지시 D056에 따라 직전 `c6dfc39a`(goose 2)에서 아래 두 이행 절의 순서로 적용했다. 근거는 [운영 보고](../evaluations/qa-reports/SAR-RELEASE-004-OPS-test/report.md)다.

- **중단:** 15:39:19.5Z~15:39:47.3Z(2026-11-14 00:39:19~00:39:47 KST), 약 28초다. 그 전 1차 시도는 복사한 `beta.sh`의 `SRC` 계산 실패로 백업 전에 멈췄다. 원래 relay·cloudflared를 바로 다시 띄웠다(15:38:44Z~15:38:54Z, 약 10초, DB 변경 없음).
- **이행 전 백업:** `backups/c6dfc39a-20261113T153921Z.dump`, 0600·11411 bytes·TOC 25줄, SHA256 `eef7815f179c0d19d281580fa7b7362e75ec1c4673e1cf31ffc375bd92a32e03`, `message_state_rows=1`. `Messages`·`Idempotency`·설치 Inbox는 빈 값이었다.
- **격리 리허설:** 같은 dump를 network-none Postgres에 복원하고 대상 이미지의 migrate를 같은 network namespace에서 실행했다. goose 4, `state` json·lz4, `human_model=1`, guard 1, 메시지 키·Inbox 0, 보존 키 14개와 Inbox를 뺀 `Remote`가 `jsonb`로 같고 downgrade UPDATE가 거부됐다.
- **적용:** detached `40aafe6f` 뒤 `beta.sh up`. 빌드는 미리 만든 캐시로 9초다. Redis healthy 뒤 migrate가 Up을 적용했고 relay가 healthy다. Postgres는 재생성하지 않았다.
- **확인:** goose 4, guard 1, 압축 `l`/`lz4`, 메시지 키 행 0. Redis `save` 빈 값·`appendonly no`·`noeviction`·`maxmemory` 128 MiB, 포트 미게시, `used_memory` 1.43 MiB, 키 0개. `verify.py local`·`public` 통과. 공개 `/`·`/privacy`(새 Redis 문구)·`/terms`·OAuth metadata·`/install/0.1.1/knowslink-setup.ps1` 200, 무인증 MCP 401, `/healthz`·`/owner` 404. Tunnel 연결 4개. relay error 0줄.
- **이행 직후 백업:** `backups/40aafe6f-20261113T154024Z.dump`, 0600·11454 bytes·TOC 25줄, SHA256 `2f0f8a5b8f801cfdcfd6827d5becc385c951b948a88d08fe65ce93d2bd3974a3`, `message_state_rows=0`, restore-verify `state_type=json human_model=1`. 이제 이행 전 dump는 14일 정리 대상이다.
- **실측 크기:** `relay_state` 행 10773→8894 bytes(`pg_column_size`), 텍스트 21851→19971 bytes, 표 전체 901120→155648 bytes. `VACUUM FULL`은 하지 않았다.
- **Redis 한도 여유(리뷰 medium 2):** 이행 직전 메시지 부분은 0 bytes(이전 24시간 보관 창에서 남은 메시지 없음)다. 128 MiB에서 기본 1.43 MiB를 빼면 약 126.6 MiB이고, commit 중 사본 2개를 쥐므로 메시지 기록은 약 63 MiB까지 담는다. 현재 여유는 사실상 100%다. 축소 쓰기가 막히는 결함 자체는 dev 후속으로 남는다. 감시는 `docker exec knowslink-redis-1 redis-cli INFO memory | grep '^used_memory:'`로 한다.
- **rollback 태그:** `knowslink-rollback:c6dfc39a-relay-release004-20261113`(`sha256:ac0be3e45268…f468a`), `knowslink-rollback:c6dfc39a-migrate-release004-20261113`. migration 3 뒤에는 코드 전용 복귀가 불가능해 기록용이다. 복귀 제약은 아래 두 이행 절을 따른다. 실제 rollback은 실행하지 않았다.
- **보존:** 기존 백업·볼륨·이미지, `.env`, Tunnel 설정, DNS·방화벽, 홈서버, 다른 project는 바꾸지 않았다. 서버 작업 폴더는 `knowslink-state/release004-20261113/`(0700)다.
- **SSH:** 이 PC의 첫 접속에서 host key ED25519 `SHA256:3InoMmjs4Pcs7TEkhvW98vWAiQLh/FfQNzpGE+O5xSs`를 `accept-new`로 등록했다. Mac 쪽 값과 대조는 후속이다.
- **스크립트 주의:** `ssh host 'bash -s' <<EOF`로 여러 명령을 보내면 `docker compose exec`가 남은 heredoc을 stdin으로 읽어 스크립트가 조용히 끝난다. 서버에 파일로 올려 실행하거나 `exec`에 `</dev/null`을 붙인다. 복사한 `beta.sh`는 git 밖에서 `KNOWSLINK_SRC`가 필요하다.
- 미실행: 실계정 로그인·메시지 왕복(tester 후속), host key 대조.

## SAR-MSG-EPHEMERAL-001 메시지 휘발 저장 이행 (2026-11-14 운영 적용)

이 순서로 2026-11-14에 운영에 적용했다(위 SAR-RELEASE-004-OPS 절, 운영 goose 4). 대상 서버는 Vultr `knowslink-relay-01`이고 경로·compose 호출은 아래 SAR-VULTR-MIGRATE-001 절을 따른다. 2 GB 서버에서 한도 합은 relay 256 MB·Postgres 512 MB·Redis 192 MB·cloudflared 128 MB다. 선행으로 SAR-DB-WAIT-001(migration 3)이 같은 이행에 포함되거나 먼저 적용되어야 한다.

- `beta.sh deploy`는 migration 변경을 거부하므로 쓰지 않는다. KnowsLink `cloudflared`·`relay`만 멈춘다. 다른 project는 건드리지 않는다.
- `beta.sh backup`으로 이행 전 dump를 만든다. 이 dump에는 메시지가 들어 있다. 출력의 `message_state_rows`(이행 전 1)를 기록한다.
- 같은 dump를 격리 DB에 복원하고 migration 3·4를 먼저 적용해 본다. 상태에 `Messages`·`Idempotency`·설치 `Inbox`가 없고 회원·agent·친구·`human_model`이 같은지 `state::jsonb`로 비교한다.
- 대상 SHA로 detached checkout 후 `beta.sh up`. Redis가 healthy가 된 뒤 `migrate`가 Up을 적용하고 relay가 뜬다.
- 확인: goose 4, `select count(*) from relay_state where state::jsonb ?| array['Messages','Idempotency']` = 0, `redis-cli CONFIG GET save|appendonly|maxmemory-policy` = 빈 값·`no`·`noeviction`, `/healthz` 200, Redis 포트 미게시.
- 지운 tuple을 디스크에서 줄이려면 쓰기 중단 상태에서 `VACUUM (FULL) relay_state`를 실행한다(선택). WAL 파일은 checkpoint 뒤 재사용된다.
- 이행 직후 새 `beta.sh backup`을 한 번 더 만든다(`message_state_rows=0`). `prune-backups.sh`는 가장 최근 dump 1개를 남기므로, 새 dump가 없으면 이행 전 dump가 14일 뒤에도 지워지지 않는다.
- 이전 백업: Vultr와 홈서버 cron의 `prune-backups.sh`(D021)는 수정 시각 14일이 지난 `*.dump`를 매일 지운다. 이행 전 dump는 만든 날부터 최대 14일(+cron 주기 1일) 남는다. 홈서버에 남긴 `c6dfc39a-pre-vultr-20261112T124516Z.dump`와 그 이전 dump도 메시지를 담고 있으며, 홈서버에 새 dump가 생기지 않으면 가장 최근 1개는 지워지지 않는다. 삭제 여부의 별도 판단은 사용자 결정 대상이다.
- 복귀 제약: 이전 SHA는 메시지를 다시 Postgres에 쓴다(D051 위반). 기본은 전진 수정이다. Redis를 멈추면 relay는 `unavailable`이고 health 503이다.

## SAR-VULTR-MIGRATE-001 운영 서버 Vultr 이전 (2026-11-12)

사용자 지시(2026-11-12)로 운영 relay를 홈서버에서 Vultr로 옮겼다. 제품은 그대로 `c6dfc39a`다. migration 3은 적용하지 않았다(goose 2 유지).

- **서버:** Vultr `knowslink-relay-01`(instance `cee8b9fa-3360-44af-ad17-9777f31a6089`), `vc2-1c-2gb`, `icn`, Ubuntu 24.04, IP `64.176.237.173`. Docker 29.9.3, Compose v5.7.1. 운영 사용자는 `shin`(uid 1001, docker 그룹)이다. root는 키 로그인만 허용하고 비밀번호 로그인은 끈다.
- **방화벽:** Vultr firewall group `41dfe0c5-514d-4afd-9c3b-f99777c80b07`은 관리 IP 한 곳의 TCP 22만 허용한다. 공개 포트는 없다. 공개 경로는 outbound Cloudflare Tunnel뿐이다. 관리 IP가 바뀌면 이 규칙을 먼저 고친다.
- **경로:** 홈서버와 같은 `/home/shin/deploy/knowslink`(GitHub에서 clone, detached `c6dfc39a`)와 `/home/shin/deploy/knowslink-state`(0700)다. state에는 `.env`·`tunnel.uuid`·`tunnel/`(config·자격 0600)·`install/`(0.1.0, 0.1.1)·`backups/`만 옮겼다. 해시가 홈서버와 같다.
- **도메인:** 같은 named tunnel 자격을 옮겼으므로 DNS는 바꾸지 않았다. 홈서버 cloudflared를 먼저 멈춘 뒤 Vultr cloudflared를 기동했다. Tunnel 연결 4개가 `icn05`·`icn06`에 등록됐다.
- **중단:** 12:45:16Z~12:45:50Z(21:45:16~21:45:50 KST), 약35초다.
- **백업:** `backups/c6dfc39a-pre-vultr-20261112T124516Z.dump`, 0600, 11311 bytes, TOC 25줄, SHA256 `c20a2b291f1e1eeb22a4677cd2b670f204d5b9246b523e31797d9e9fccba3a3b`. 홈서버와 Vultr 양쪽에 있다. writer 정지 뒤에 만들었다.
- **복원 대조:** 빈 Vultr DB에 `pg_restore --exit-on-error`로 복원했다. `relay_state` 1행, goose 2, `md5(data::text)` `1d3484d6…aab7`, public 테이블 2개가 홈서버 정지 시점 값과 같다. 별도 network-none 리허설은 하지 않았다. 대상 DB가 internal network이고 트래픽 전이었기 때문이다.
- **검증:** `verify.py local` 통과(health 200, unknown 404, owner/api 401, loopback-only relay, private Postgres, limits, 0600/0700). 공개 `/`·`/privacy`·`/terms`·OAuth metadata 200, `/install/0.1.1/knowslink-setup.ps1` 200, 무인증 MCP initialize 401, `/healthz`·`/owner` 404다. 실계정 로그인·메시지 발송은 하지 않았다.
- **홈서버:** `knowslink` project의 relay·cloudflared·postgres를 `docker stop`으로 멈췄다. 볼륨 `knowslink_postgres-data`, 이미지, rollback 태그, state는 삭제하지 않았다. restart 정책은 `unless-stopped`라 재부팅해도 다시 뜨지 않는다. 다른 project는 건드리지 않았다.
- **백업 정리 cron:** Vultr `shin` crontab에 `17 3 * * *` `knowslink-prune-backups.sh`를 등록했다. 홈서버 cron은 그대로 남아 있다.
- **rollback:** Vultr에서 `cloudflared`를 먼저 멈춘다. 그 뒤 홈서버에서 `docker start knowslink-postgres-1 knowslink-relay-1 knowslink-cloudflared-1`을 실행한다. 컷오버 뒤 Vultr에 쓴 내용은 홈서버로 옮겨지지 않는다. 그 내용이 필요하면 Vultr에서 새 dump를 만들어 홈서버에 복원한다. 두 cloudflared를 동시에 실행하지 않는다.

Vultr에서 compose를 호출하는 방법:

```sh
cd /home/shin/deploy/knowslink
export KNOWSLINK_STATE_DIR=$HOME/deploy/knowslink-state KNOWSLINK_UID=$(id -u) KNOWSLINK_GID=$(id -g)
docker compose -p knowslink -f compose.yaml -f deploy/knowslink/compose.ops.yaml --env-file $KNOWSLINK_STATE_DIR/.env --profile tunnel ps
```

`verify.py regression`·`baseline`은 홈서버 공유 서비스를 전제로 한다. 따라서 Vultr에서는 쓰지 않는다. `local`과 `public`만 쓴다.

## SAR-DB-WAIT-001 저장 형식 이행 (2026-11-14 운영 적용)

migration 3은 `relay_state.data`(jsonb)를 `state`(json, lz4)로 바꾼다. 이 순서로 2026-11-14에 migration 4와 함께 운영에 적용했다(위 SAR-RELEASE-004-OPS 절).

- `beta.sh deploy`는 migration 변경을 거부하므로 쓰지 않는다. 아래 순서를 수동으로 실행한다. 다른 project는 건드리지 않는다.
- 쓰기를 중단한다. KnowsLink `cloudflared`와 `relay`만 중지하고 Postgres는 유지한다. 구 writer와 새 writer를 함께 돌리지 않는다.
- `beta.sh backup`으로 이행 전 dump를 만들고 hash·크기를 기록한다. `beta.sh restore-verify <dump>`의 `state_type=jsonb`, `human_model=none`을 확인한다.
- 같은 dump를 격리 DB에 복원하고 migration 3을 먼저 적용해 본다. `state_type=json`, 행 수, `human_model`, 상태 내용(`state::jsonb` 비교)을 확인한다.
- 대상 SHA로 detached checkout 후 `beta.sh up`을 실행한다. `migrate`가 Up을 적용한다. 적용 중 `ACCESS EXCLUSIVE` lock을 쥔다.
- goose 3, guard 1, `pg_column_compression(state)`=`lz4`, health, 인증 거부를 확인하고 트래픽을 재개한다. 상태가 작아 압축 이득이 없으면 이 값은 NULL일 수 있다.

복귀 제약: 구 SHA는 `data` 컬럼이 없어 SQL 오류로 멈춘다(쓰기 손상 없음). Down은 실패 고정이다. 이행 후 쓰기가 있으면 이행 전 dump로 돌아갈 때 철회·키를 포함한 변경을 잃으므로 기본은 전진 수정이다.
운영 SQL 변경: `data->>'HumanModel'`은 `human_model`로, 전체 상태 digest는 `state`로 바꾼다. `json`은 원문 텍스트라 이행 전후 비교는 `::jsonb`로 한다.
대기 상한 진단은 [운영 문서](../../../docs/operations.md#db-대기-상한)를 따른다.

## SAR-AUTOSETUP-001-OPS 운영 적용 결과 (2026-10-28)

당시 운영 제품은 `c6dfc39ac4f6dabddc5864ad611437b84ded383e`였다(자동 설정 0.1.1 공개: 설치기 O-04 수정, 화면 명령 0.1.1, `compose.ops.yaml`의 relay install env·마운트. 사용자 결정 D044). 직전 `bf67dfcbb4f7164149901d847edc0aa0e5783dc7`에서 같은 무삭제 bundle·rollback 태그·build·writer stop·새 private 백업·격리 복원·relay up 순서로 적용했다. 근거는 [운영 보고](../evaluations/qa-reports/SAR-AUTOSETUP-001-OPS-test/report.md)다. 아래 날짜별 절은 당시 기록이다.

- 중단은 13:19:00Z~13:19:18Z(22:19:00~22:19:18 KST, 2026-10-28), 약18초다. relay healthy·restart0·migrate0이다. schema·`db/`·`compose.yaml`·Dockerfile·Go 의존성 변경은 없다. 전환 5분 뒤 error/panic 0이다.
- 백업은 `backups/bf67dfcb-pre-autosetup011-20261028T131905Z.dump`, 0600·12571bytes·TOC25줄, SHA256 `000989324dcad1d8937ba91084bab9b443212e4f3cd1564f89df02ee209aa233`다. 격리 복원 digest가 frozen DB와 같다. rollback 태그는 `knowslink-rollback:bf67dfcb-autosetup011-20261028`(이전 relay 이미지 `sha256:ff7b47e0a997…e954d630`)다. 실제 rollback은 실행하지 않았다. 이 백업은 2026-11-11 이후 14일 자동 정리 대상이 된다.
- **자동 설정 0.1.1 공개**: 서버 `/home/shin/deploy/knowslink-state/install/0.1.1/`(폴더 0755·파일 0644)에 `knowslink-setup.ps1`(SHA256 `c4d6825dd551…4dfe`), `knowslink-claude-plugin.zip`(`06b64bc2c2ed…b0b`), `knowslink-codex-plugin.zip`(`0eacd83ba3dc…14ae`)를 두었다. `c6dfc39a` 소스에서 `scripts/package_plugin.py --release`(운영 relay URL 기본값)로 만들었다. 공개 `https://link.knowslog.com/install/0.1.1/*` 세 파일이 200이고 설치기 안의 두 ZIP SHA-256이 ZIP과 같다. `install/0.1.0/`은 그대로 200이다(삭제하지 않는다). 회원 화면 명령(`use=claude`)은 `install/0.1.1/`을 가리킨다(실행 중 relay 바이너리에서 확인). 0.1.0 설치 사용자는 0.1.1 명령을 한 번 실행해 갱신한다(에이전트·키·친구 유지). 옛 0.1.0 명령은 플러그인이 여러 개인 환경에서 첫 설치도 실패한다(O-05). 근거: relay는 요청마다 파일을 읽어 재시작 없이 새 버전을 낸다. Tunnel 규칙은 임의 semver를 이미 허용해 바꾸지 않았다.
- **서버 override 대체 완료**: `c6dfc39a`의 `compose.ops.yaml`이 relay에 `KNOWSLINK_INSTALL_DIR: /install`과 `${KNOWSLINK_STATE_DIR}/install:/install:ro`를 직접 넣는다. override 없는 `config`와 있는 `config`가 같음을 확인한 뒤 13:20:40Z에 서버 `knowslink-state/compose.install.yaml`을 `compose.install.yaml.retired`로 개명했다(삭제하지 않음). `up -d --no-build --wait relay`는 relay를 재생성하지 않았다(컨테이너 ID·시작 시각 같음). 이후 `/install/0.1.0/`·`/install/0.1.1/` 모두 200이다.
- **compose 호출 규칙(현행)**: 서버 checkout이 `c6dfc39a` 이후이면 override 없이 두 파일만 쓴다. `beta.sh`의 `dc`도 같은 두 파일이므로 `beta.sh up`·`deploy`가 만드는 relay에도 install 마운트가 들어간다.

```sh
cd /home/shin/deploy/knowslink
export KNOWSLINK_STATE_DIR=/home/shin/deploy/knowslink-state KNOWSLINK_UID=$(id -u) KNOWSLINK_GID=$(id -g)
docker compose -p knowslink -f compose.yaml -f deploy/knowslink/compose.ops.yaml --env-file /home/shin/deploy/knowslink-state/.env <명령>
```

- **예외(되돌릴 때만)**: 서버 checkout을 `bf67dfcb` 이하로 되돌리면 그 커밋의 `compose.ops.yaml`에는 install 항목이 없다. 그때는 `compose.install.yaml.retired`를 `compose.install.yaml`로 되돌리고 세 번째 `-f /home/shin/deploy/knowslink-state/compose.install.yaml`을 얹어야 `/install`이 유지된다. 빠지면 `/install`이 404가 된다(회원 기능은 그대로).
- **relay 코드 rollback(c6dfc39a→bf67dfcb)**: writer(relay) 중단 → 새 백업 → 서버 checkout을 `bf67dfcb`로 → `docker tag knowslink-rollback:bf67dfcb-autosetup011-20261028 knowslink-relay:latest` → 위 예외의 override를 얹어 `up -d --no-build --wait relay`. schema·migration 변경이 없어 코드 전용 복귀다. 영향: 회원 화면 명령이 0.1.0으로 돌아간다. `/install/0.1.1/` 폴더는 지우지 않는다. 과거 DB 덮기·Down·삭제 정리는 금지한다.
- 미실행: 실계정 로그인·발송, 회원 화면 렌더링, 설치기를 사용자 PC에서 실행하는 실세션 QA(tester 과제, AC-07·S5), 실제 rollback.

## SAR-CONNECT-SIMPLE-001-OPS 운영 적용 결과 (2026-10-27)

당시 운영 제품은 `bf67dfcbb4f7164149901d847edc0aa0e5783dc7`였다(현재는 위 SAR-AUTOSETUP-001-OPS 절. 연결 단순화 SAR-CONNECT-SIMPLE-001과 자동 설정 SAR-AUTOSETUP-001 0.1.0 공개. 사용자 결정 D042·D043). 직전 `4fdd149b27d3ff251a73128120dce9f8bb136620`에서 같은 무삭제 bundle·rollback 태그·build·writer stop·새 private 백업·격리 복원·relay up 순서로 적용했다. 근거는 [운영 보고](../evaluations/qa-reports/SAR-CONNECT-SIMPLE-001-OPS-test/report.md)다. 아래 날짜별 절은 당시 기록이다.

- 중단은 13:27:25Z~13:27:43Z(22:27:25~22:27:43 KST, 2026-10-27), 약18초다. relay healthy·restart0·migrate0이다. schema·`db/`·`compose.yaml`·Dockerfile·의존성 변경은 없다. `deploy/`는 `tunnel/public-ingress.yml`만 바뀌었다.
- 백업은 `backups/4fdd149b-pre-connect001-20261027T132730Z.dump`, 0600·11464bytes·TOC25줄, SHA256 `c6662ff7532b7c652d49d777486e458dd0100cb5cce56e42fb1d5b743df2ea0d`다. 격리 복원 digest가 frozen DB와 같다. rollback 태그는 `knowslink-rollback:4fdd149b-connect001-20261027`(이전 relay 이미지 `sha256:95852e24153d…a6be25a0e`)다. 실제 rollback은 실행하지 않았다. 이 백업은 2026-11-10 이후 14일 자동 정리 대상이 된다.
- agent 용량: 적용 시점 live agent 30개, owner 24개다(경고 1000·거절 2000의 33배·66배 여유). 첫 기동 로그에 `agent capacity warning`은 없다.
- 순서: relay를 먼저 전환한 뒤 ingress를 열었다. 설치기는 relay가 제공하므로 relay 전환이 곧 설치기 전환이다.

### 자동 설정 0.1.0 공개: 설치 폴더·compose override·ingress

- 설치 폴더 `/home/shin/deploy/knowslink-state/install/0.1.0/`(폴더 0755·파일 0644): `knowslink-setup.ps1`(SHA256 `33b3ba372340…16fe`), `knowslink-claude-plugin.zip`(`767c0e87ca6d…403e`), `knowslink-codex-plugin.zip`(`498644fe3110…1b3c`). `scripts/package_plugin.py --release <install 폴더>`(운영 relay URL 기본값)로 `bf67dfcb` 소스에서 만들었다. 게시한 버전 폴더는 바꾸지 않는다. 새 버전은 새 폴더로 올리고 설치기 안의 URL·SHA-256이 그 버전을 가리키게 한다.
- **compose override (SAR-CONNECT-SIMPLE-001-FOLLOWUP-DEV로 repo 이전, 2026-10-28 SAR-AUTOSETUP-001-OPS에서 서버 파일 개명 보관 완료)**: `bf67dfcb`의 `compose.yaml`·`compose.ops.yaml`은 relay에 `KNOWSLINK_INSTALL_DIR`를 넘기지 않아, 적용 당시 서버 로컬 파일 `/home/shin/deploy/knowslink-state/compose.install.yaml`(0644, repo 밖, 비밀 없음)로 연결했다(coor 승인 옵션 A). 이후 커밋의 `deploy/knowslink/compose.ops.yaml`이 relay에 같은 두 항목(`KNOWSLINK_INSTALL_DIR: /install`, `${KNOWSLINK_STATE_DIR}/install:/install:ro`)을 직접 넣는다. `KNOWSLINK_STATE_DIR`가 비면 다른 마운트와 같이 compose가 거절한다. 서버 override 내용은 아래와 같고, 새 `compose.ops.yaml`과 함께 얹어도 `config` 결과가 같다(중복 마운트 오류 없음, [보고](../evaluations/qa-reports/SAR-CONNECT-SIMPLE-001-FOLLOWUP-DEV-test/report.md)).

```yaml
services:
  relay:
    environment:
      KNOWSLINK_INSTALL_DIR: /install
    volumes:
      - /home/shin/deploy/knowslink-state/install:/install:ro
```

- **compose 호출 규칙(2026-10-28부터 위 절의 현행 규칙이 우선)**: 서버 checkout이 이 변경을 포함한 커밋이면 override 없이 두 파일만 쓴다. `beta.sh`의 `dc`도 같은 두 파일을 쓰므로 `beta.sh up`·`deploy`가 만드는 relay에도 install 마운트가 들어간다(`beta.sh` 수정 불필요). 서버 checkout이 아직 `bf67dfcb` 이하이면 override를 세 번째 `-f`로 계속 얹는다. 빠지면 `/install`이 404가 된다(회원 기능은 그대로).

```sh
cd /home/shin/deploy/knowslink
export KNOWSLINK_STATE_DIR=/home/shin/deploy/knowslink-state KNOWSLINK_UID=$(id -u) KNOWSLINK_GID=$(id -g)
docker compose -p knowslink -f compose.yaml -f deploy/knowslink/compose.ops.yaml --env-file /home/shin/deploy/knowslink-state/.env <명령>
# bf67dfcb 이하 checkout만: -f /home/shin/deploy/knowslink-state/compose.install.yaml 을 compose.ops.yaml 뒤에 더한다
```

- **override 제거 절차(2026-10-28 SAR-AUTOSETUP-001-OPS에서 실행 완료, 결과는 위 절)**: (1) 이 변경을 포함한 커밋으로 평소 배포 순서(백업·rollback 태그·relay up)를 마친다. 배포 중에는 override를 계속 얹는다. (2) 새 checkout에서 override 없는 `config relay`와 override를 얹은 `config relay`를 파일에 저장하지 않고 `diff <(…) <(…) >/dev/null && echo SAME`으로 비교하고(`config` 전문은 비밀값을 포함한다), `config relay | grep -E 'KNOWSLINK_INSTALL_DIR|target: /install|read_only: true'`로 `KNOWSLINK_INSTALL_DIR: /install`과 `target: /install`·`read_only: true`가 있는지 본다. (3) 결과가 같으면 relay 재생성 없이 `compose.install.yaml`을 `compose.install.yaml.retired`로 이름만 바꾼다(삭제하지 않는다). 컨테이너 정의가 같으므로 `up -d --no-build --wait relay`를 해도 재생성되지 않아야 한다(재생성되면 relay가 약 20초 끊기므로 배포 창에서만 실행). (4) 확인: `docker inspect knowslink-relay-1 --format '{{json .Mounts}}'`에 `/install` RO 바인드, 공개 `https://link.knowslog.com/install/0.1.0/knowslink-setup.ps1` 200. 되돌리는 법: `.retired`를 원래 이름으로 돌리고 위 규칙에 세 번째 `-f`를 다시 얹는다.

- **공개 ingress**: 공개 Tunnel `path` 정규식에 `|/install/[0-9]+\.[0-9]+\.[0-9]+/knowslink-[a-z0-9-]+\.(ps1|zip)` 한 대안만 더했다(repo `public-ingress.yml`과 같음, 반영 전후 `scripts/check_public_ingress.py` 통과). 원본은 `connect001-ops-20261027/config.yml.pre-connect001`(0600)이다. 13:28:19Z에 cloudflared를 한 번 재시작했고 약1초 끊겼다. 공개 `https://link.knowslog.com/install/0.1.0/knowslink-setup.ps1`은 200 `text/plain; charset=utf-8`, ZIP 2개는 200 `application/zip`이고 다른 이름·버전·하위 경로는 404다. 서버 `connect001-ops-20261027/`는 작업물(0700)이다.
- **되돌리는 법**(공개 중단만): 설치 파일 공개를 멈추려면 `config.yml.pre-connect001`을 `tunnel/config.yml`로 되돌리고 cloudflared를 재시작한다(규칙 한 대안이 빠져 `/install`이 다시 404). relay 쪽은 `bf67dfcb` 이하 checkout에서 `compose.install.yaml`을 빼고 relay를 다시 띄우면 변수·마운트가 사라진다. 이후 커밋에서는 `compose.ops.yaml`에서 두 항목을 빼는 새 릴리스가 필요하다. 설치 폴더 파일은 삭제하지 않고 둔다.
- **relay 코드 rollback**: writer(relay) 중단 → 새 백업 → 서버 checkout을 `4fdd149b`로 → `docker tag knowslink-rollback:4fdd149b-connect001-20261027 knowslink-relay:latest` → 위 규칙의 `up -d --no-build --wait relay`. schema·migration 변경이 없어 코드 전용 복귀다. `bf67dfcb` 이하로 되돌릴 때는 `compose.install.yaml`(또는 `.retired`를 되살린 파일)을 세 번째 `-f`로 얹어야 `/install`이 유지된다. 영향: 이전 relay는 `/v1/connect/start`의 `host`를 `invalid_schema`(422)로 거절해 새 클라이언트가 `unreachable`로 보이고, `/install`은 200을 못 줄 수 있다(404). 과거 DB 덮기·Down·삭제 정리는 금지한다.
- 미실행: 실계정 로그인·발송, 설치기를 사용자 PC에서 실행하는 실세션 QA(CS-AC-18, 자동 설정 실세션 QA는 tester 과제), 실제 rollback.

### 자동 설정 0.1.1 교체 (O-04 수정, SAR-AUTOSETUP-001-O04-DEV, 2026-10-28 적용 완료)

공개된 0.1.0 설치기는 호스트 플러그인이 2개 이상이면 같은 명령 재실행(갱신)이 실패한다(O-04, Windows PowerShell 5.1 `ConvertFrom-Json` 배열 처리). 게시한 버전 폴더는 바꾸지 않으므로 수정본은 새 버전 0.1.1로 냈다. 적용 결과는 위 SAR-AUTOSETUP-001-OPS 절과 [운영 보고](../evaluations/qa-reports/SAR-AUTOSETUP-001-OPS-test/report.md)다. 다음 버전을 낼 때도 같은 순서를 쓴다.

1. 수정을 포함한 main 커밋을 고정하고 그 소스(`git archive`로 푼 깨끗한 사본, `npm ci`·`npm run build`)에서 `python3 scripts/package_plugin.py --release <빈 작업 폴더>`(운영 relay URL 기본값)를 실행한다. `adapters/.claude-plugin/plugin.json`의 버전 폴더가 새로 생기며 이미 있으면 멈춘다. 설치기 안의 URL·SHA-256은 그 폴더 파일을 가리킨다.
2. 서버 `/home/shin/deploy/knowslink-state/install/<버전>/`(폴더 0755·파일 0644)에 세 파일을 둔다. 이전 버전 폴더는 지우지 않는다. relay는 요청마다 파일을 읽으므로 재시작이 필요 없고, ingress 규칙은 임의 semver를 이미 허용하므로 Tunnel도 바꾸지 않는다.
3. 공개 `https://link.knowslog.com/install/<버전>/` 세 파일이 200이고 설치기 안의 두 SHA-256이 ZIP과 같은지 확인한다. 이 확인이 끝나기 전에는 회원 화면 명령을 새 버전으로 바꾸지 않는다(404 방지).
4. 그다음에 회원 화면 명령이 새 버전을 가리키는 relay 코드(`internal/relay/human_pages.go`)를 평소 배포 순서(백업·rollback 태그·relay up)로 적용한다. 이 코드는 DB migration이 없다.
5. 되돌리는 법: relay 코드는 rollback 태그로 되돌리면 화면이 이전 명령으로 돌아간다. 새 버전 폴더는 삭제하지 않는다.
6. 후속 검증: tester가 호스트 플러그인이 2개 이상인 환경에서 같은 명령 재실행(갱신)을 다시 확인한다(AC-07·S5).

## SAR-CONNECT-SIMPLE-001-DEV agent 용량 경계

운영 적용 완료(2026-10-27, 위 절)다. 제품 규칙은 [D02 SAR-CONNECT-SIMPLE-001](../planning/product-specs/SAR-CONNECT-SIMPLE-001.md) L-03·L-04다.

- 회원당 활성 agent 5개, 기록 10개, 전체 활성 agent 200개 상한을 없앴다. 새 agent의 거절 사유는 두 가지만 남는다.
- `agent_rate`: 한 회원이 24시간 이동 창에서 agent 20개를 만들었다. 철회한 agent도 센다. 키 저장 전 시도·취소·만료는 세지 않는다.
- `service_capacity`: 활성 owner의 철회되지 않은 agent가 2000개 이상이다. 새 agent만 거절한다. 기존 agent·키·친구는 영향이 없다.
- 경고: 같은 수가 1000개 이상이면 새 agent를 만들 때마다 relay 로그에 `agent capacity warning: live=<수> warn=1000 refuse=2000` 한 줄을 남긴다. 회원 정보·agent ID는 쓰지 않는다.
- 근거: 이전 전체 상한이 200이므로 운영의 현재 활성 agent는 200개 이하다. 거절 임계 2000은 그 10배 이상이다(L-03 조건). 상태는 한 행 JSON이다. agent 하나는 키를 포함해 약 0.5 KB이므로 2000개는 약 1 MB다. 모든 요청이 이 행을 읽고 쓰므로 경고가 보이면 상태 정규화(행 분리)를 계획한다.
- 배포 순서(적용 완료): relay를 클라이언트·설치기보다 먼저 배포한다. 이전 relay는 `/v1/connect/start`의 `host`를 422로 거절해 클라이언트에 `unreachable`로 보인다.
- 확인 명령: 운영 로그에서 `agent capacity warning`을 찾는다. 경계 값은 `internal/relay/connections.go`의 `agentWarn`·`agentCeiling`이며 바꾸려면 새 릴리스가 필요하다.

## 백업 보존 14일과 자동 정리 (SAR-PUBLISH-001-RETENTION, 사용자 결정 D021, 2026-10-22)

`knowslink-state/backups/`의 `*.dump`는 수정 시각 기준 최대 14일 보관한다. 서버 사용자 cron이 매일 03:17 KST에 `~/.local/bin/knowslink-prune-backups.sh`(repo `deploy/knowslink/prune-backups.sh` 사본)를 돌려 14일을 넘은 파일만 지운다. 가장 최근 1개는 남기고 디렉터리 밖은 건드리지 않으며 로그는 `knowslink-state/backup-prune.log`에 삭제·보존 개수 한 줄뿐이다. 배포 때 만드는 새 백업은 이 규칙을 따르고 14일 뒤 지워진다. 더 오래 둘 복구점은 다른 곳에 복사한다. 근거는 [보고서](../evaluations/qa-reports/SAR-PUBLISH-001-RETENTION-test/report.md)다(첫 실행에서 9개 삭제, 11개 남음).

- 확인: `crontab -l | grep knowslink-prune`, `tail -n 3 ~/deploy/knowslink-state/backup-prune.log`, `find ~/deploy/knowslink-state/backups -type f -mmin +20160`(출력 없음이 정상).
- 대상 미리보기(지우지 않음): `~/.local/bin/knowslink-prune-backups.sh ~/deploy/knowslink-state/backups --list`.
- 중지: `crontab -e`에서 해당 줄을 주석 처리한다. 원래 crontab은 `knowslink-state/crontab.pre-retention001`에 있다.

## SAR-PUBLISH-001-P03 운영 적용 결과 (2026-10-22)

현재 운영 제품은 `4fdd149b27d3ff251a73128120dce9f8bb136620`다(개인정보처리방침 백업 문장: ‘만든 날부터 14일이 지나면 삭제’). 직전 `7c6ef3734a38a8f273714aa2915dc2f14f83a7e4`에서 같은 무삭제 bundle·rollback 태그·build·writer stop·새 private 백업·격리 복원·relay up 순서로 적용했다(사용자 결정 D020·D021). 근거는 [운영 보고](../evaluations/qa-reports/SAR-PUBLISH-001-P03-DEPLOY-test/report.md)다.

- 중단은 23:57:12Z~23:57:29Z(08:57 KST, 2026-10-22), 약17초다. relay healthy·restart0·migrate0이다. 제품 diff는 정정 HTML 2개와 `prune-backups.sh`뿐이고 schema·`db/`·의존성·`compose.yaml` 변경은 없다. env·ingress는 바꾸지 않았다. rollback 태그는 `knowslink-rollback:7c6ef373-p03-20261022`(이전 relay 이미지 `sha256:69f62b72483b…e95a2`)다. 실제 rollback은 실행하지 않았다.
- 백업은 `backups/7c6ef373-pre-p03deploy-20261021T235716Z.dump`, 0600·11226bytes·TOC25줄, SHA256 `8eed17521aaac56dbe54fb3a412112455a9fab75e94f956f1ea946cbd87b6ca5`다. 격리 복원 digest가 frozen DB와 같다. 이 백업도 14일 뒤(2026-11-05 이후) 자동 정리 대상이 된다.
- `https://link.knowslog.com/privacy`(한국어·`/lang/en?back=/privacy` 뒤 영어)에 14일 문장이 있고 옛 ‘교체’ 문장은 없다. `/terms`·`/`는 200이다. 서버 작업물은 `knowslink-state/p03deploy-20261022/`다.

## SAR-PUBLISH-001 운영 적용 결과 (2026-10-22)

당시 운영 제품은 `7c6ef3734a38a8f273714aa2915dc2f14f83a7e4`였다(캘린더 연결 제거·정책 페이지 `/privacy`·`/terms`). 직전 `4787e85a0b6952970a861b6b100b3561b9cf30a0`에서 무삭제 bundle·rollback 태그·build·writer stop·새 private 백업·격리 복원·relay up 순서로 적용했다(사용자 결정 D020). 근거는 [운영 보고](../evaluations/qa-reports/SAR-PUBLISH-001-OPS-test/report.md)다. 제품 규칙은 [SAR-SCHEDULE-001 '철회 — D018'](../planning/product-specs/SAR-SCHEDULE-001.md#철회--d018-2026-10-21)와 [SAR-PUBLISH-001](../planning/product-specs/SAR-PUBLISH-001.md)이다. 아래 날짜별 절은 당시 기록이다.

- 중단은 22:45:36Z~22:45:53Z(07:45:36~07:45:53 KST, 2026-10-22), 약17초다. relay/Postgres healthy·restart0·migrate0이다. schema·migration·`db/`·의존성 입력 변경은 없었다. `compose.yaml`은 주석만 바뀌었다. build 전에 이전 relay 이미지(`sha256:0e0eb8b44e4713032436ca09751a7363a01f8d1a4034ee1f64bc5b607ae7fd49`)에 `knowslink-rollback:4787e85-publish001-20261022` 태그를 붙였다. 실제 rollback은 실행하지 않았다. 되돌려도 잃는 캘린더 연결은 없다(연결 0).
- 백업은 `backups/4787e85-pre-publish001-20261021T224540Z.dump`, 0600·11178bytes·TOC25줄이다. SHA256은 `9d21d9ef0e8459ea9934ea3ce5feb3fbda16330c8c4c6991c7613c0050aed848`다. network-none 복원의 전체 data digest가 frozen DB와 같고 goose2·guard1·HumanModel1과 downgrade 거부를 확인했다. 운영 DB는 복원하지 않았다.
- 캘린더 정리: 키를 그대로 둔 채 기동했고 `calendar cleanup` 줄은 0이다. 상태 JSON에 `Calendars`가 처음부터 없었다(연결 0). 그래서 revoke 호출·`failed`는 없다. 키 제거: 22:46:32Z에 운영 env 정본 `/home/shin/deploy/knowslink-state/.env`(0600)에서 `KNOWSLINK_CALENDAR_KEY` 줄만 지웠다(518→450bytes). 이전 env는 `publish001-ops-20261022/env.pre-publish001`(0600)에 보관했다. relay만 재생성했고 재기동 로그에 정리 줄이 없다(idempotent). 이후 이 키는 운영에 없다.
- 공개 ingress: `path`에 `/privacy|/terms`만 더했다. live 규칙이 repo `public-ingress.yml`과 같다. 원본은 `publish001-ops-20261022/config.yml.pre-publish001`(0600)이다. cloudflared를 한 번 재시작했고(22:47:14Z) 연결 4개가 등록됐다. `https://link.knowslog.com/privacy`·`/terms`는 비로그인 200(한국어·영어)이고 `/privacy/`·`/privacy/x`·`/privacyx`·`/terms/`·`/terms.html`은 404다. `/home/calendar/*`는 relay가 404로 답한다.
- 시행일 상수 `policyEffective = "2026-10-22"`는 배포일과 같아 바꾸지 않았다. 문안은 법률 검토(P-05) 전 초안이다. P-03: 문안은 ‘백업을 정기적으로 교체하며 삭제’지만 실제로는 자동 정리가 없다(cron·timer·정리 단계 없음, WAL archive 꺼짐). 백업 dump 20개가 2026-10-03부터 쌓여 있었다. 문안과 실제가 달랐고 D021로 14일 자동 정리를 만들어 해소했다(위 절). P-04: 운영 이메일 코드 로그인이 꺼져 있어(`email login configured=false`) 이메일 업체 행은 생략을 유지한다.
- egress: `https://www.googleapis.com/calendar/v3/freeBusy`는 더 이상 호출하지 않는다. `https://oauth2.googleapis.com/revoke`는 첫 기동 정리에서만 호출하는데 이번에는 호출하지 않았다. 공개 smoke 21개·첫페이지·새 API 경계·언어 22개·정책 페이지·캘린더 경로가 통과했다. 보존 assertion 41개가 통과했다(Rates·Remote.Tokens는 volatile). 실계정 로그인·발송, 브라우저 렌더링은 실행하지 않았다.
- 남은 일: coor와 사용자가 Cloud Console을 바꾼다(`calendar.freebusy` scope 제거, Google Calendar API 비활성화, 브랜딩 URL `https://link.knowslog.com/`·`/privacy`·`/terms`, 앱 게시). ops는 Cloud Console을 바꾸지 않는다.

## SAR-RELEASE-003 운영 적용 결과 (2026-10-21)

현재 운영 제품은 `4787e85a0b6952970a861b6b100b3561b9cf30a0`다(일정 조회 포함). 직전 `7b4f9bcf11bb7ab13207d8e635060a6e90e7f8c2`에서 무삭제 bundle·rollback 태그·env 키 추가·build·writer stop·새 private 백업·격리 복원·relay up 순서로 적용했다. 근거는 [운영 보고](../evaluations/qa-reports/SAR-RELEASE-003-OPS/report.md)다. 아래 날짜별 절은 당시 기록이다.

- 중단은 04:48:42Z~04:48:59Z(13:48:42~13:48:59 KST), 약17초다. relay/Postgres healthy·restart0·migrate0이다. `db/`·Dockerfile·go.mod/go.sum·Makefile 입력 변경은 없고 `compose.yaml`은 `KNOWSLINK_CALENDAR_KEY` 전달 한 줄만 늘었다.
- build 전에 이전 relay 이미지(`sha256:9646febaf4126ffcbbdd80acf5a00ed0299e3fb5a91a6a2b572f8ccd85443f66`)에 `knowslink-rollback:7b4f9bc-release003-20261021` 태그를 붙였다. inspect와 network-none read-only 파일 검사를 통과했다. 실제 rollback은 실행하지 않았다. 되돌리면 저장된 `Calendars` 봉인 토큰은 이전 코드가 읽지 않는다.
- 운영 env 정본 `/home/shin/deploy/knowslink-state/.env`(0600)에 `KNOWSLINK_CALENDAR_KEY`(base64 32바이트)를 서버에서 새로 만들어 한 줄 추가했다. 값은 어디에도 기록하지 않았다. 이전 env는 `release003-ops-20261021/env.pre-release003`(0600)에 보관했다. 키를 바꾸거나 잃으면 저장된 모든 캘린더 연결이 열리지 않아 회원이 다시 연결해야 하며 교체 절차는 미정이다.
- 백업은 `backups/7b4f9bc-pre-release003-20261021T044846Z.dump`, 0600·11280bytes·TOC25줄이다. SHA256은 `e6b31b28967f5fa205f678e3eff171bef1d3f248b786ba7c3d9d69e0ad8f62be`다. network-none 복원의 전체 data digest가 frozen DB와 같고 goose2·guard1·HumanModel1과 downgrade 거부를 확인했다. 운영 DB는 복원하지 않았다.
- 보존 assertion 40개가 통과했다(Rates는 volatile 차이). 기존 상태 JSON은 새 캘린더 필드 없이 읽혔다. 기존 백업18개와 공유 컨테이너(Postgres 포함)를 보존했다. Tunnel config·cloudflared는 바꾸지 않았다.
- egress: relay 컨테이너에서 `https://www.googleapis.com/calendar/v3/freeBusy`와 `https://oauth2.googleapis.com/revoke`에 도달했다(인증 없이 GET 404/404, 빈 POST 403/400). 공개 smoke 21개·첫페이지·새 API 경계·언어 22개·캘린더 경로가 통과했다. 인증 없는 `POST /home/calendar/connect`가 503이 아닌 401이므로 relay가 캘린더 키를 읽었다.
- 남은 일: 소유자가 Cloud Console Data Access에 `calendar.freebusy`를 등록해야 한다. OAuth 앱이 Testing이라 refresh token은 7일 뒤 만료한다. 실계정 연결·조회 왕복(SC-09)은 실행하지 않았다.
- 비현행(D018): 위 캘린더 키·`calendar.freebusy` 등록·SC-09 항목은 D018로 취소됐다. 현행 처리는 위 ‘SAR-PUBLISH-001 운영 적용 결과’ 절이다.

## SAR-RELEASE-002 운영 적용 결과 (2026-10-20)

현재 운영 제품은 `7b4f9bcf11bb7ab13207d8e635060a6e90e7f8c2`다. 직전 `1dd6800d5d4238e2060f99e98eaab437ea06682c`에서 무삭제 bundle·rollback 태그·build·writer stop·새 private 백업·격리 복원·relay up 순서로 적용했다. 근거는 [운영 보고](../evaluations/qa-reports/SAR-RELEASE-002-OPS/report.md)다. 아래 날짜별 절은 당시 기록이다.

- 중단은 13:50:44Z~13:51:02Z(22:50:44~22:51:02 KST), 약18초다. relay/Postgres healthy·restart0·migrate0이다. schema·migration·`db/`·compose·의존성 입력 변경은 없었다.
- build 전에 이전 relay 이미지(`sha256:4893d0f51333ae3d0476f0602b63d5b09d10ab5dadf1946bf20f994990098999`)에 `knowslink-rollback:1dd6800-release002-20261020` 태그를 붙였다. inspect와 network-none read-only 파일 검사를 통과했다. 실제 rollback은 실행하지 않았다.
- 백업은 `backups/1dd6800-pre-release002-20261020T135049Z.dump`, 0600·11271bytes·TOC25줄이다. SHA256은 `32b592886b1d753c7874f909c3272c944c5585508403bce297ebe59421bcc8e5`다. 안정 epoch1573187·다른 DB client0에서 생성했다. network-none 복원의 전체 data digest가 frozen DB와 같다. goose2·guard1·HumanModel1과 downgrade 거부를 확인했다. 운영 DB는 복원하지 않았다.
- 보존 assertion 38개가 통과했다. Rates는 volatile 차이다. Friends는 새 relay가 저장하며 기존 친구 1건에 `"CodeTail":""`(필드 도입 전 요청)을 더 쓴 직렬화 차이뿐이다. 기존 백업17개와 공유 컨테이너(Postgres 포함)를 보존했다.
- 공개 Tunnel ingress `path`에 `/lang/(ko|en)`만 추가했다(사용자 승인). repo `public-ingress.yml`·`check_public_ingress.py`와 live config가 같고 원본은 `release002-ops-20261020/config.yml.pre-release002`(0600)다. 13:52:03Z에 cloudflared를 한 번 재시작했고 약1.4초 끊겼다. `/lang/ko`·`/lang/en`은 303과 쿠키 `__Host-kl_lang`로 응답하고 `/lang/fr`·`/lang/ko/x`·`/lang`·`/lang/`는 404다.
- 공개 smoke(기존 21개·첫페이지·새 API 경계 9개)와 언어 smoke 22개가 통과했다. 재시작 관찰 루프(0.5초 간격)가 직전과 같이 1분 이상의 429를 만들었다. 서버 checkout은 `7b4f9bc`이며 이 ingress 수정 커밋은 다음 main 반영 때 도착한다.
- 실계정 송수신·로그인 상태의 언어 저장·실제 rollback은 실행하지 않았다.

## SAR-RELEASE-001 운영 적용 결과 (2026-10-17)

현재 운영 제품은 `1dd6800d5d4238e2060f99e98eaab437ea06682c`다. 직전 `8a93e38e190f1b9e7b6bb183e578e410f5dd97c6`에서 무삭제 bundle·rollback 태그·build·writer stop·새 private 백업·격리 복원·relay up 순서로 적용했다. 근거는 [운영 보고](../evaluations/qa-reports/SAR-RELEASE-001-OPS/report.md)다. 아래 날짜별 절은 당시 기록이다.

- 중단은 09:37:48Z~09:38:09Z(18:37:48~18:38:09 KST), 약21초다. relay/Postgres healthy·restart0·migrate0이다. schema·migration·`db/`·`deploy/` 입력 변경은 없었다.
- build 전에 이전 relay 이미지(`sha256:482d3197fe7ca26eef7918a2061feede01bd5199dfd8be37af5f46c4e381343d`)에 `knowslink-rollback:8a93e38-release001-20261017` 태그를 붙였다. inspect와 network-none read-only 파일 검사를 통과했다. 실제 rollback은 실행하지 않았다.
- 백업은 `backups/8a93e38-pre-release001-20261017T093752Z.dump`, 0600·11104bytes·TOC25줄이다. SHA256은 `8498f8ebfce0f57dab69b9ad2ac64198f978176eafefe4beb23d7cca89ea3452`다. 안정 epoch1297596·다른 DB client0에서 생성했다. network-none 복원의 전체 data digest가 frozen DB와 같다. goose2·guard1·HumanModel1과 downgrade 거부를 확인했다. 운영 DB는 복원하지 않았다.
- 보존 assertion 38개가 통과했다. Rates만 volatile 차이다. 기존 백업16개와 공유 컨테이너(Postgres 포함)를 보존했다.
- 공개 smoke 21개와 새 첫페이지 검사가 통과했다. 새 API `GET /v1/contacts/{agent}`·`POST /v1/text/seen`은 처음에 공개 주소에서 404였다. 공개 ingress `path` 정규식에 두 경로가 없었다.
- 사용자 승인으로 repo `public-ingress.yml`·`check_public_ingress.py`와 live Tunnel config.yml에 두 경로만 추가했다. 원본은 `release001-ops-20261017/config.yml.pre-release001`(0600)에 백업했다. 09:44:36Z에 cloudflared를 재시작했고 약2초 끊겼다. 이후 두 경로는 무인증 401이고 이웃 경로(`/v1/contacts`·`/v1/contacts/a/b`·`/v1/text/seen/extra`)는 404다.
- 서버 checkout은 `1dd6800`이다. 이 ingress 수정 커밋은 다음 main 반영 때 서버 checkout에 도착한다. live config와 repo 규칙은 같다.
- 실계정 송수신·인증 성공 경로·실제 rollback은 실행하지 않았다.

## SAR-REFACTOR-002 운영 적용 결과 (2026-10-14)

현재 운영 제품은 `8a93e38e190f1b9e7b6bb183e578e410f5dd97c6`다. 직전 `2747fe98653d5c6946f41c219fc256395333d7fe`에서 무삭제 bundle·build·writer stop·새 private 백업·격리 복원·relay up 순서로 적용했다. 아래 날짜별 절은 당시 기록이다.

- 중단 관측은 11:30:57Z~11:31:13Z(20:30:57~20:31:13 KST), 약16초다. detached·clean·relay/Postgres healthy·restart0을 확인했다. schema·migration·배포 설정·의존성 변경은 없다.
- 백업은 `backups/2747fe9-pre-refactor002-20261014T113101Z.dump`, 0600·20039bytes·TOC25줄이다. 안정 epoch1001476·다른 DB client0에서 생성했다. network-none 복원의 전체 data digest가 frozen DB와 같다. goose2·guard1·HumanModel1과 downgrade 쓰기 거부를 확인했다. 실제 운영 DB는 복원하지 않았다.
- 회원2·agent28·친구1·pair13·메시지/멱등11·Remote 설치2·구독1·Inbox0의 전후 digest가 같다. Rates만 요청 검사·시간 정리에 따라 달라졌다. 기존 백업15개와 공유 컨테이너31개·Google/Tunnel 설정·credential 파일 권한을 보존했다.
- 공개 보호·metadata·공유 smoke21개와 보존 assertion33개가 통과했다. 기동 약3분 뒤 relay error/panic0·Tunnel error0이다. Events 구독 만료11:55:42.375744Z·Verified10:55:42.375744Z를 보존했다. 향후 갱신·호스트 화면 성공을 의미하지 않는다.
- 전환 후 이전 image 주소 조회가 종료1이었다. 삭제 명령은 실행하지 않았다. 같은 직전 SHA의 별도 archive에서 `knowslink-rollback:2747fe9-refactor002-20261014`를 만들었다. 이미지 ID는 `sha256:12f1313a1460997710d727eb543eebdf9b4dee5b8f8ffdc01dc25d50442bc72a`다. 원 이미지 동일성·실제 rollback 성공은 미확인이다. 다음 배포는 build 전에 고유 rollback 태그를 고정하고 조회를 확인한다.

복구는 writer 중단·현재 DB 새 백업 뒤 같은 writer의 검토된 코드/복구 후보로만 한다. 과거 DB 덮기·Down·삭제 정리는 금지한다. Grok Inbox 수정은 같은 prefix·연결 폴더·key·routine을 보존한 로컬 bundle/MCP/watcher 갱신이 필요하다. Dots 서버 수정은 기존 Remote 연결의 다음 요청부터 적용된다. 새 연결·계정 발송은 실행하지 않았다.

실행 명령·원 실패·이미지/백업 hash·임시자료 보존·gate 재사용 범위는 [운영 보고](../evaluations/qa-reports/SAR-REFACTOR-002-OPS/report.md)를 따른다. 결과 문서의 독립 리뷰와 main 통합은 coor가 맡는다.

## SAR-REFACTOR-001 운영 적용 결과 (2026-10-13, SAR-REFACTOR-001-OPS)

현재 운영 제품은 수락 SHA `2747fe98653d5c6946f41c219fc256395333d7fe`다. 직전 `26094e9`에서 schema·배포 설정·의존성 변경 없이 relay를 갱신했다. 아래 이전 적용 절은 당시 기록으로 보존한다. 정본은 서버 `git -C /home/shin/deploy/knowslink rev-parse HEAD`이며 detached·clean을 확인했다.

1. 기존 known_hosts/RejectPolicy SSH helper로 bundle hash·FETCH_HEAD·조상 관계와 infra diff0을 확인했다. build 뒤 relay만 중단했고13:21:02Z~13:21:18Z 약16초 뒤 healthy를 확인했다.
2. 새0600 백업 `backups/26094e9-pre-refactor-20261013T132105Z.dump`는15693bytes·TOC25줄이다. network none 복원에서 goose2·guard1·HumanModel1과 구 writer 쓰기 거부를 확인했다. 격리 컨테이너는 종료 후 보존했다. live DB 복원과 새 migration은 없다.
3. 회원2·agent28·친구1·pair13·키/철회·메시지/멱등15·Remote 설치2/구독1·Inbox의 전후 digest가 같다. schema·Google env·Tunnel config·기존 백업14개·공유 컨테이너도 같다. 새 백업만 추가해15개다.
4. beta up/local EXIT0·공개 보호/공유 smoke21개·약2분 relay error/panic0을 확인했다. 기존 regression의 projects baseline 결함과 public의 Access302 전제는 직접 전후 비교와 현재404/401 smoke로 보완했다.
5. Grok의 로컬 bundle은 별도 갱신·같은 Command/연결 폴더·watcher 재시작이 필요하다. 기존 agent/key/Inbox·webhook routine을 유지하고 재인증·친구재등록을 하지 않는다. Dots는 기존 remote app에 이후 요청부터 서버 코드가 반영된다. tool/auth/UI/event metadata 변경이 없으므로 새 등록이나 refresh는 요구하지 않는다.

Events 구독은 전후 같은 만료 `2026-10-13T14:09:16.701715Z`와 Verified·attempts1·pending/lease false로 보존됐다. 다음 자동 갱신·새 delivery retry·장시간 호스트 화면 수신은 not_run이다. 실계정 발송·Google 로그인·클라이언트 직접 업데이트·Access/DNS/Tunnel 정책 변경도 하지 않았다.

복구는 현재 권한·키·친구·Remote/Inbox를 보존하는 같은 HumanModel writer의 직전 수락26094e9 코드에만 한정한다. 과거 DB 덮기·구 writer·Down은 금지한다. 실제 rollback은 실행하지 않았다. 백업·실패 사전 관측·종료한 격리 복원자료는 삭제하지 않았다. 클라이언트별 구체적 안내와 공식 근거, 실행 로그와 보존 경로는 [운영 보고](../evaluations/qa-reports/SAR-REFACTOR-001-OPS/report.md)에 있다. coor는 문서 고정 SHA의 독립 리뷰와 main 통합을 담당한다.

## SAR-HUMAN-PEER-001 운영 적용 결과 (2026-10-12, SAR-HUMAN-PEER-001-OPS)

수락 제품 `26094e90648aa71e8d07b381e9891acb37438730`을 기존 Linux 서버에 적용했다. 이전 배포는 `95df83c`다. 아래 「기술 인계 — 운영 미적용」 절은 적용 전 사실이며 보존한다. 현재 상태는 이 절과 [운영 LIVE 기록](../evaluations/qa-reports/SAR-HUMAN-PEER-001-OPS/report.md)을 따른다.

1. 서버에 origin 경로가 없다. `beta.sh deploy`·`backup`은 실패 시 파일 삭제를 포함하므로 쓰지 않았다. 로컬 bundle(`main ^95df83c`)을 `git fetch <bundle> main`으로 반영했다. 같은 순서(checkout→build→relay 정지→backup→격리 복원→`beta.sh up`)를 수동 실행했다.
2. relay를 약 50초 정지했다(12:43:44Z~12:44:34Z). 새 DB backup `backups/95df83c-pre-humanpeer-20261012T124350Z.dump`(0600, SHA256 `76b78824…d206`)를 만들고 `pg_restore --list`와 `--network none` 격리 복원 리허설로 확인했다. 리허설에서 migration Up과 downgrade 쓰기 거부를 확인했다.
3. migration `00002_human_writer`를 적용했다(goose 2, trigger 1). relay 첫 기동 직후 `HumanModel=1` 변환이 저장됐다. pending pair 0건, 기존 키·agent·owner·pair의 기존 필드는 md5가 같다. 모든 agent에 빈 `Name`·`Client`가, 모든 회원에 `FriendCode`와 `SelfConnect=false`가 추가됐다.
4. 이제 구 relay 코드로 복귀할 수 없다. trigger가 구 writer의 쓰기를 거부한다. 복구는 relay 정지→현재 DB 새 backup→현재 권한을 보존하는 전진 수정으로 한다. 위 backup 복원은 권한을 되살릴 수 있어 금지한다.
5. 실제 Google 화면·메시지 전송·친구 요청은 실행하지 않았다. 담당은 coor다. `verify.py regression` 종료 1은 baseline 결함(`projects`)이며 이번 변경과 무관하다.

## SAR-HUMAN-PEER-001 기술 인계 — 운영 미적용 (적용 전 기록)

DEV 후보는 사람 친구/이름/웹 대화와 별도24h 사본을 구현했다. 새 실제 migration00002는 JSON HumanModel의 구버전 writer를 차단한다. 운영 SHA·현재 배포 상태는 아래 원래 기록을 유지한다. 이번 DEV는 운영 DB/코드/메일/Tunnel을 변경하지 않았다.

고정 후보의 독립 QA·시각 검수·리뷰 수락 뒤 OPS가 [D07 이행·복구 절차](../design-docs/database-design.md#sar-human-peer-001-dev-후보)를 적용한다. 쓰기를 멈추고 private 최신 backup/복원 리허설·migration Up·새 writer 검증·legacy exact pair/철회/친구 deny 검사 뒤 재개한다. mixed old writer·자동 Down·과거 backup으로 권한 부활은 허용하지 않는다. 원문24h·backup/WAL 보존과 singleton 성능 수락은 운영 후속이다.

환경·실행 SHA·실행/미실행 범위는 [DEV 기록](../exec-plans/phases/SAR-HUMAN-PEER-001-DEV.md)과 연결된 runtime 보고서를 따른다. 실제 Google/메일·호스트 계정 왕복·운영 복원은 별도 실행이다.

## SAR-SERVICE-UI-001 운영 적용 결과 (2026-10-11, SAR-SERVICE-UI-001-OPS)

수락 제품 `95df83c22c1559453a7c73504aa248088a8e4ed0`을 기존 Linux 서버에 relay만 갱신해 적용했다. 이전 배포는 `eac603b`다. 아래 절들의 "현재 운영" 문장은 당시 사실이다. 현재 상태는 이 절과 [운영 LIVE 기록](../evaluations/qa-reports/SAR-SERVICE-UI-001-OPS-LIVE.md)을 따른다.

1. 서버에 origin 경로가 없다. 로컬 bundle(`HEAD ^eac603b`)을 `git fetch <bundle> HEAD`로 반영하고 detached checkout 뒤 `beta.sh up`만 실행했다. migration·compose·deploy diff는 0건이다.
2. 이 과제는 `beta.sh`의 `prepare`·`deploy`·`backup`·`restore-verify`·`seed`·`owner-login`을 실행하지 않았다. 새 DB backup은 없다. 복귀는 이전 코드 `eac603b`로만 한다. DB를 덮지 않는다.
3. 새 플러그인 package(Grok·Claude·Codex·Desktop)는 `95df83c`의 `git archive`로 서버 `knowslink-state/serviceui-20261011/pkg/build/`에 만들고 `--verify`를 통과했다. Grok zip에 wake 코드가 있다. hash는 LIVE 기록에 있다.
4. 실제 Google 로그인·회원 화면·모바일·키보드 포커스 확인은 coor가 Orca 내장 브라우저로 한다. 자동 PASS로 기록하지 않았다.

## SAR-SSE-INSTALL-001 운영 적용 결과 (2026-10-11, SAR-SSE-INSTALL-001-OPS)

수락 제품 `121cde923798c745af1f952347fcec1cae40b853`을 기존 Linux 서버에 적용했다. 이전 배포는 `ba3754d`였다. 아래 「SSE 운영 후보」 절의 "운영 미적용" 문장은 적용 전 사실이며 보존한다. 현재 상태는 이 절과 [운영 LIVE 기록](../evaluations/qa-reports/SAR-SSE-INSTALL-001-OPS-LIVE.md)을 따른다.

1. 기존 origin 경로가 서버에 없었다. `beta.sh deploy` 대신 로컬 bundle(`^ba3754d HEAD`)을 `git fetch <bundle>`로 반영했다. migration diff 없음, detached checkout, `beta.sh up`으로 relay만 재생성했다.
2. DB backup `backups/ba3754d-pre-sse-20261011T033643Z.dump`(0600)을 만들고 `pg_restore --list`로 확인했다. 복구하지 않았다.
3. `deploy/knowslink/tunnel/public-ingress.yml` 후보를 적용했다. `/v1/text/events`, `/mcp`, OAuth well-known, 정확한 `/remote/oauth/*`, `/remote/consent/<43자>`만 추가했다. owner·admin·test·healthz는 404를 유지한다. 원본 config는 `tunnel/config.pre-sse-20261011.yml`에 있다. 복구는 이 파일을 `config.yml`에 덮고 KnowsLink cloudflared만 재시작한다.
4. DB·`.env`·Tunnel credential·Google 설정·다른 서비스는 변경하지 않았다. 증거는 LIVE 기록의 보존 표다.
5. 인증된 SSE stream·실제 Google consent·Remote OAuth 등록·Dots Events는 실행하지 않았다. 사용자·부모가 실제 계정으로 확인한다. 무인증 거부와 query credential 거부는 운영 도메인에서 확인했다.

## SAR-SSE-INSTALL-001 SSE 운영 후보

이 절은 후보 적용 안내다. DEV는 현재 운영 배포·DB·키·관계·Tunnel을 변경하지 않는다. 고정 SHA 독립 리뷰·tester QA 뒤 coor/ops가 적용한다. 기존 ingress allowlist의 `/v1/text/(send|pull|persist|ack)`에 `events`를 추가한 후보를 제공한다. 기존 Google/owner/admin/trial 경계와 hostname·404 fallback을 보존한다. `check_public_ingress.py`와 실제 pinned cloudflared validate/rule로 자기 후보를 검사한 뒤 활성화한다.

SSE는 Bearer header만 사용하며 URL query credential을 거부한다. raw Authorization·응답 본문을 access log에 넣지 않는다. 서버는 shared 전체16/agent당2 stream·55초 수명·65초 crash admission·15초 heartbeat를 적용한다. 전용 LISTEN DB connection이 최대16개 추가되므로 DB 연결 예산에 반영한다. 일반 HTTP pool/16신규·4정리 budget은 stream 동안 점유하지 않는다. callback/webhook Events와 SSE는 서로 다른 경로다.

실제 domain에서는 자기 agent 연결·빈 ready/arrival·다른 agent 차단·철회·끊김·재연결·pending 복구를 확인한다. Bot 왕복은 메시지ID·Inbox·receipt·실제 host 관찰을 대조한다. 운영 적용 전에 원문·token 없는 증거 형식을 정한다. 설치·Google 수동 동의·host turn은 DEV 합성 검사의 통과로 대체하지 않는다.

복구는 새 SSE 연결을 닫고 local receive mode를 poll로 돌린 뒤 수락 코드를 사용한다. DB·기존 키·철회·관계 상태를 과거 backup으로 덮지 않는다. 이전 코드가 새 JSON field를 버리는 특성을 먼저 확인한다. 신규 유료 서비스·Access 가입·결제 동의는 필요하지 않다.

이 문서는 현재 서버의 Docker와 `link.knowslog.com` Cloudflare Tunnel 배포 정본이다. 현재 상태는 11장과 [D13](transition.md)을 따른다. 1~10장은 2026-10-03 이전 OPS Dispatch의 **역사적 계획·관찰 기록**이다. 그 Dispatch가 2026-10-03에 수행한 읽기 전용 조사 초안을 보존한다. 당시 retry Dispatch는 서버 조사를 재실행하지 않았다. 원본 명령 로그와 개별 종료코드가 초안에 없으므로 2장 관찰을 새 검증 통과로 해석하지 않는다. 당시에는 DNS·Tunnel·컨테이너를 만들거나 바꾸지 않았다. 이후 SAR-BETA-001-OPS가 로컬 스택과 `knowslink` Tunnel을 만들었다(11장). D11·D13은 작성됐다. 이 문서도 공개 배포 완료 근거가 아니다.
비밀값·토큰·`cert.pem` 내용은 기록하지 않는다. 존재·권한·경로만 기록한다.

**역사적 기록**: 이전 Dispatch는 `a6a10c7`을 C1 high 때문에 배포 금지로 기록했다. 이 결정은 그 당시 후보에만 해당한다. C1/RF-01 high는 해소됐다. 수락 후보는 main `557ebc3`, 제품 `78b1d92`, QA `659f4b0`, 최종 리뷰 `311381f`, 직접 UI 검수 `e238777`이다. 본인 전용 합성 베타의 구성과 검증은 11장에 기록한다. 전체 공개 한도·실제 신원·실데이터 held는 유지한다.


### Remote OAuth·Cloud 설치

Remote 후보 배포에는 기존 Google redirect URL의 HTTPS origin을 사용한다. Host header·추가 전역 env를 신뢰하지 않는다. Google 미설정이면 fail-closed다. public ingress 후보에 MCP·well-known·정확 remote OAuth/consent 경로만 추가했으며 실제 Tunnel은 미변경이다. 외부 callback은 HTTPS443, 모든 DNS answer 공인주소 검사, pinning·TLS 검증·redirect 차단·5초 timeout·4KiB 응답 제한이다. 구독128/설치당4·재시도3회·lease15초·기본TTL1시간·최소1분, 실패 후 현재 pending 변화 또는 새 subscription을 통해 복구한다. 설치 키와 webhook secret을 포함하는 private DB/백업을 외부에 노출하지 않는다. 실제 Google 동의·계정 app ID·Dots 이벤트 왕복·동의 화면 시각 QA는 후보 수락 뒤 별도 실행한다.

`121cde9` 운영본에서는 Chromium 계열 브라우저가 consent 승인 뒤 callback 이동을 CSP form-action으로 차단한다. 이때 install은 생기지만 token은 생기지 않는다. 다시 시도하면 `authorization_failed`가 표시된다. SAR-SSE-INSTALL-001-OAUTH-RETURN-DEV 수정본은 동일 출처 반환 화면으로 이동한다. 수정본 `eac603b6a41d2ce002e698600ac66b8fc67ad762`는 2026-10-11 기존 서버에 relay만 갱신해 적용했다(SAR-SSE-INSTALL-001-OAUTH-RETURN-OPS). migration·ingress 변경은 없고, 실패 경로 합성 consent 요청은 새 HTML 401과 보안 헤더를 반환했다. 실제 계정의 승인 복귀는 부모가 확인한다. 증거는 [운영 LIVE 기록](../evaluations/qa-reports/SAR-SSE-INSTALL-001-OAUTH-RETURN-OPS-LIVE.md)에 있다. 남은 미완료 install·agent는 삭제하지 않는다. 처리 판단은 사용자·부모 후속이다.


Refresh 재사용은 검증된 MAC의 installation/client/resource family만 철회하고 forged·다른 audience 입력으로는 철회할 수 없다. 거부 응답에도 철회가 DB에 commit된다. refresh 응답이 유실되어 이전 token을 다시 쓰면 재동의가 필요할 수 있으므로 호스트 OAuth 복구 절차를 따른다.

### Tester 독립 QA (febd128, 2026-10-11)

tester는 후보 `febd1282df2e84a29fa0a53834569e7b9cc028e2`를 별도 clean detached snapshot에서 리뷰했다. Linux 고유 임시 클론에서 `make lint`와 `make test`를 실행했고 두 종료코드는 0이다. 증거는 `.fullops-squad/docs/evaluations/qa-reports/SAR-SSE-INSTALL-001-TESTER-test/report.md`와 `SAR-SSE-INSTALL-001-REVIEW-review/`에 있다.

동의 화면의 최종 시각 검수는 designer dispatch `ctx_4283f224b494`가 소유한다. tester는 그 시각 검수를 실행하지 않았고 PASS로 기록하지 않는다. 실제 Google 로그인, 외부 앱 등록, Claude Desktop MCPB 런타임, Dots 계정 Events callback, 운영 도메인 SSE도 실행하지 않았다. 이 절은 운영 배포, DB, 키, Tunnel을 변경하지 않는다.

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

Grok 수신 ID는 Codex send ID와 같아야 한다. Grok 회신 text에는 첫 ID를 포함한다. Grok reply ID는 Codex receive ID와 같아야 한다. 각 단계는 그 쌍의 전달 기한(자기 agent 사이 1시간, 그 밖 180초) 안에 수행한다. `empty`는 네트워크 성공이나 유실 확정이 아니다. 기본 모드를 held로 바꾸면 송수신 도구가 멈춘다. 네트워크 queue가 대화를 자동 wake하지 않는다.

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

## 도착 digest relay 배포 — SAR-ARRIVAL-DIGEST-DEPLOY-001-OPS
2026-12-07 주인 승인(item 34)으로 운영 `5e146356`을 `8b5d97cc`(PR #11: `X-Knowslink-Arrival: queue` 헤더를 보낸 클라이언트만 arrival 프레임에 대기 집합 digest)로 올렸다. `deploy-8b5d97cc.sh`를 실행했고 exit 0이었다. relay 이미지만 교체했고 mcp·DB·ingress·`.env`는 그대로다. 롤백은 `bash /tmp/deploy-8b5d97cc.sh rollback`(태그 `knowslink-rollback:5e146356-relay-arrival001`)이다. 근거: [배포 기록](../../tasks/SAR-ARRIVAL-DIGEST-DEPLOY-001-OPS/qa/report.md).
