---
title: ops-history-2026-10-to-12
status: draft
updated: 2026-12-10
owner: ops
tasks: [RSI-18]
summary: ops-guide.md(D12)에서 옮긴 지난 운영 적용 결과 절 보관
---

# ops-history-2026-10-to-12

[ops-guide.md](../ops-guide.md)에서 그대로 옮긴 지난 운영 적용 결과 절이다(RSI-18). 링크 경로만 이 위치 기준으로 고쳤다.

## SAR-ORCA-BOT-002-DEPLOY-OPS 운영 적용 결과 (2026-11-30)

현재 운영 제품은 `ce50dd4c8156c97ac57c1f60f4857751a036d9aa`다. 직전 `c284e81c`에서 `beta.sh deploy`했다(2026-11-30T12:08Z, relay 기동 12:11:29Z = 21:11 KST). `orca.answer.v1` 선택 필드 `choice`, 원격 도구 설명, routine 카운터·lease 수정이 들어갔다. 마이그레이션은 없고 `.env`·Tunnel·DNS·방화벽·Redis 설정은 바꾸지 않았다. 근거는 [검증 보고](../../../tasks/SAR-ORCA-BOT-002-DEPLOY-OPS/qa/report.md)다.

- **백업:** `backups/c284e81c-20261130T120838Z.dump`(11945 bytes, SHA256 `69d51e58e2c02d5f4169051bf98629180ae729901edb769ca56be01ebad35881`).
- **rollback(미실행):** `beta.sh deploy c284e81c522dc5df528094ecd4f473942b1d4cd3`. 태그는 `knowslink-rollback:c284e81c-{relay,migrate}-orcabot002`. 새 코드에서 routine을 해제한 뒤에는 그대로 쓰지 않는다(이전 코드의 내 에이전트 화면이 깨진다).
- **실행 주체:** 주인이 직접 실행했다(D091).
- **상태 확인(전후 동일):** agent 2개 미철회, grant 3개, routine 1건(key 봉인, broken 0), Events 구독 0·평문 secret 0. 지난 절의 미확인 항목은 이것으로 확인했다.
- **미확인:** 배포 뒤 새 routine 알림, 실제 decision → answer.

## SAR-GROK-WAKE-DEPLOY-001-OPS 운영 적용 결과 (2026-11-29)

당시 운영 제품은 `c284e81c522dc5df528094ecd4f473942b1d4cd3`였다. 직전 `65a752fe`에서 `beta.sh deploy`했다(2026-11-28T16:22Z, relay 기동 16:25:24Z = 11-29 01:25 KST). Grok Bot routine wake와 웹 등록 화면이 들어갔다. 마이그레이션은 없고 `.env`·Tunnel·DNS·방화벽·Redis 설정은 바꾸지 않았다. 근거는 [검증 보고](../../../tasks/SAR-GROK-WAKE-DEPLOY-001-OPS/qa/report.md)다.

- **백업:** `backups/65a752fe-20261128T162245Z.dump`(12716 bytes, SHA256 `6b276a4f298cb2f348959d3748a94b1b6875059fcdb5ab7d8d9b1848cfb96ed8`).
- **rollback(미실행):** `beta.sh deploy 65a752fe2e88e0da1cbf1a844cb0000c51595295`. 태그는 `knowslink-rollback:65a752fe-{relay,migrate}-grokwakedeploy001`. routine 등록은 버려진다.
- **실행 주체:** agent 세션의 배포 ssh가 auto mode 분류기에 거부됐다. 주인이 스크립트 sha256을 대조한 뒤 직접 실행했다.
- **실제 알림:** 11-29 01:26 KST에 1회 확인했다(Grok Bot 진술, lead 전달).
- **미확인:** 배포 뒤 agent·grant·평문 DB 재확인, routine key 봉인 저장. 확인 SQL은 검증 보고에 있다.

## SAR-GROK-WAKE-002-DEV Grok Bot routine wake 배포와 확인 (2026-11-28, 2026-11-29 운영 적용)

relay가 원격 connector agent의 text 대기 때 주인의 Grok Bot routine webhook을 부른다. 계약은 [D05](../../design-docs/interface-design.md)·[D07](../../design-docs/database-design.md), 사용 절차는 [README](../../../../README.md#grok-bot-도착-알림-routine-wake)다.

- **배포:** 새 env·DB migration·Tunnel·방화벽 변경이 없다. `KNOWSLINK_SEAL_KEY`는 `65a752fe`부터 운영 `.env`에 있다. 평소 순서로 배포한다.
- **기동 확인:** 로그의 `events webhook configured=true`는 routine wake도 켜졌다는 뜻이다. `false`면 등록 폼 대신 안내가 보이고 배달하지 않는다. Google 로그인(remote origin)이 없으면 Events와 함께 돌지 않는다.
- **주인 확인 항목(2026-11-29 알림 1회 확인, 위 절):** (1) 웹 **내 에이전트 → Grok Bot 도착 알림**에서 원격 Grok agent에 routine을 등록한다. (2) 다른 agent에서 시험 text 한 건을 보내 Grok 채팅에 도착 알림 턴이 생기고 routine run이 `knowslink_receive`를 부르는지 본다. 화면의 마지막 성공 시각도 대조한다.
- **같은 agent 중복 금지:** 로컬 watcher의 `KNOWSLINK_GROK_WEBHOOK_FILE`과 같은 routine을 함께 쓰면 한 도착이 두 번 울릴 수 있다. 하나만 남긴다.
- **장애 판별:** 화면이 '다시 등록 필요'면 routine이 401·403·404·410을 돌려줬거나 봉인 key가 열리지 않은 것이다. Grok Bot에서 routine·key를 확인하고 다시 등록한다. 429는 그 시간 창 끝까지 쉬고 저절로 재개한다.
- **되돌리기:** 이전 코드는 저장된 등록(`Remote.Routines`)을 버린다. 다시 배포하면 주인이 다시 등록해야 한다. 메시지는 잃지 않는다.

## SAR-EVENTS-DEPLOY-001-OPS 운영 적용 결과 (2026-11-28)

당시 운영 제품은 `65a752fe2e88e0da1cbf1a844cb0000c51595295`였다. 직전 `d3670f2f`에서 `beta.sh deploy`했다(11:05:49Z, relay 기동 11:08:14Z). Redis 바이트 상한과 Events secret 봉인이 들어갔다. `.env`에 `KNOWSLINK_SEAL_KEY` 한 줄을 더했다(450→514 bytes, 0600, 값 길이 44). 마이그레이션은 없고 Tunnel·DNS·방화벽·Redis 설정은 바꾸지 않았다. 근거는 [검증 보고](../../../tasks/SAR-EVENTS-DEPLOY-001-OPS/qa/report.md)다.

- **백업:** `backups/d3670f2f-20261128T110546Z.dump`(12846 bytes, SHA256 `691d66b292d8cba400dede667d9f5a19914254e576df3727a0565d76e976442b`). 이전 env는 `eventsdeploy001-20261128/env.pre-eventsdeploy001`(0600, 키 없음).
- **rollback(미실행):** `beta.sh deploy d3670f2fa3c85a8d320542055188296948aa783b`. 태그는 `knowslink-rollback:d3670f2f-{relay,migrate}-eventsdeploy001`. 키 줄은 남겨도 이전 코드가 읽지 않는다.
- **키 위치:** 서버 `/home/shin/deploy/knowslink-state/.env`의 `KNOWSLINK_SEAL_KEY` 줄 하나뿐이다. 서버 밖 사본은 없고 DB 백업에도 들어 있지 않다.
- **키 백업 절차(추천, 주인 몫, 미실행):** 주인이 자기 터미널(agent 세션·`!` 입력 아님)에서 `ssh shin@64.176.237.173 "grep '^KNOWSLINK_SEAL_KEY=' /home/shin/deploy/knowslink-state/.env"`를 실행해 그 줄을 이미 쓰는 비밀번호 관리자에 넣는다. 복원은 같은 줄을 `.env`(0600)에 다시 넣고 `beta.sh up`이다.
- **평문 확인:** 배포 직후까지 Events 구독 0건, 평문 0건이다. 1시간 뒤(12:09Z 이후) 확인은 미확인이며 절차는 검증 보고에 있다.
- **이행 확인 SQL:** 위 절 4번 예시는 `OldSecret`을 보지 않는다. `OldSecret`까지 세는 읽기 전용 쿼리는 [state-check.sh](../../../tasks/SAR-EVENTS-DEPLOY-001-OPS/qa/state-check.sh)다.

## SAR-EVENTS-SECRET-001-DEV Events secret 봉인 키와 이행 (2026-11-28)

Events webhook secret을 `KNOWSLINK_SEAL_KEY`로 봉인해 저장한다. 설계는 [D07](../../design-docs/database-design.md)·[D05](../../design-docs/interface-design.md), 검증은 [QA 보고](../../../tasks/SAR-EVENTS-SECRET-001-DEV/qa/report.md)다. **키 없이 배포하면 Dots의 다음 구독 갱신이 거절된다.** 반드시 키를 먼저 넣는다.

1. 서버에서 키를 만든다: `openssl rand -base64 32`. 값을 운영 env 정본 `/home/shin/deploy/knowslink-state/.env`(0600)에 `KNOWSLINK_SEAL_KEY=<값>` 한 줄로 넣는다. 값은 Git·대화·로그에 남기지 않는다. 이전 env는 0600으로 보관한다. `compose.yaml`이 relay에 전달한다.
2. 평소 순서(백업·rollback 태그·relay up)로 배포한다. DB migration은 없다.
3. 기동 로그에 `events webhook configured=true`가 있는지 본다. `false`면 키가 전달되지 않은 것이다. 잘못된 값은 기동 실패(`KNOWSLINK_SEAL_KEY must be base64 of 32 bytes`)다.
4. 이행 확인(배포 약 1시간 뒤): 상태 JSON의 구독 `Secret`이 모두 `sealed:v1:`로 시작하고 `whsec_`가 없어야 한다. 값 자체는 출력하지 않는다. 예: `SELECT count(*) FILTER (WHERE v->>'Secret' LIKE 'whsec_%') AS plain, count(*) AS total FROM relay_state, json_each(state->'Remote'->'Subscriptions') AS s(k, v);`(`state`는 json 열이다). 구독이 사라졌으면 Dots가 다음 갱신에서 다시 만든다.
- **키 분실·교체:** 저장된 봉인 값이 열리지 않아 구독이 지워진다. Dots의 다음 갱신이 새 구독을 만들 때까지(최대 1시간) Events가 쉰다. 메시지는 잃지 않는다.
- **되돌리기:** 이전 이미지로 코드만 되돌리면 봉인 값을 서명 secret으로 읽지 못해 서명이 실패한다. 되돌린 뒤 Dots 구독을 다시 만들거나 1시간 TTL로 정리되기를 기다린다.

## SAR-REDIS-CAP-001-DEV Redis 메시지 바이트 상한과 관측 (2026-11-28)

relay가 Redis 메시지 사본 한 개를 32 MiB, 보내는 owner 하나를 6 MiB로 묶는다. commit 중 사본 2개라 정점은 `maxmemory` 128 MiB의 약 51%(기본 1.5 MiB 포함)이고, commit 사이에는 약 26%다. 넘으면 그 owner(전체가 넘으면 모두)의 새 발송만 `capacity`(429)다. 수신·ACK·정리는 막지 않는다. Redis 설정은 바꾸지 않는다. 설계와 계산은 [D07](../../design-docs/database-design.md)·[QA 보고](../../../tasks/SAR-REDIS-CAP-001-DEV/qa/report.md)다.

- **관측:** 서버에서 `python3 deploy/knowslink/verify.py redis`. `INFO memory`의 `used_memory`·`maxmemory`·`maxmemory_policy`만 읽고 `redis used_memory 1.5 MiB / maxmemory 128 MiB (1%)`처럼 출력한다. `verify.py local`(배포 때 `beta.sh deploy`가 실행)도 끝에 같은 검사를 한다.
- **경고 기준:** 40% 이상이면 stderr에 `WARNING`을 쓰고 통과한다. commit 사이 정상 최대(26%)를 넘었다는 뜻이다: 지우지 못한 이전 사본(`retire` 실패, TTL 1시간 뒤 사라짐)이나 예산이 가득 찬 순간이다. 75% 이상이거나 `maxmemory`가 0, 정책이 `noeviction`이 아니면 실패(종료 1)다. 쓰기 거부(`unavailable`)가 가깝다.
- **대응:** 경고가 이어지면 `redis-cli --scan --pattern 'knowslink:messages:*'` 키 수를 본다(정상 1개, commit 중 2개). 여러 개면 relay 로그의 Redis 오류를 확인한다. `maxmemory` 상향은 필요하지 않다(추천: 현행 유지).

## SAR-MCP-DEPLOY-001-OPS 운영 적용 결과 (2026-11-28)

당시 운영 제품은 `d3670f2fa3c85a8d320542055188296948aa783b`였다. 직전 `8272fb91`에서 `beta.sh deploy`했다(08:50:17Z). 원격 `/mcp` 2026-07-28 dual-era, 자기 agent 사이 메시지 1시간 보관·owner별 미배달 20건 상한, 개인정보 방침 개정(시행 2026-11-28, 2026-12-28 변경 고지)이 들어갔다. 마이그레이션은 없고 Tunnel·DNS·`.env`·방화벽·Redis 설정은 바꾸지 않았다. 근거는 [검증 보고](../../../tasks/SAR-MCP-DEPLOY-001-OPS/qa/report.md)다.

- **백업:** `backups/8272fb91-20261128T085016Z.dump`(12714 bytes, SHA256 `57d7b7dc07935bece249f70b5f29e91a2c162eab47b40b367a7a18c26f064c43`).
- **rollback(미실행):** `beta.sh deploy 8272fb911e1a0cf660e80390b7e6ef4ba32e2e3c`. 태그는 `knowslink-rollback:8272fb91-{relay,migrate}-mcpdeploy001`. 3590초 TTL adapter를 설치한 뒤에는 이전 relay가 그 발송을 `ttl_too_long`으로 거부한다.
- **Redis 관측:** `maxmemory` 128 MiB, `noeviction`, 사용 1.5 MiB(컨테이너 한도 192 MiB). 자기 agent 사이 원문의 이론 최악(32 KiB 기준 member 1명 약 150 MiB, 전체 약 750 MiB)은 이를 넘는다. 넘으면 발송이 `unavailable`이 된다. 확인: `docker exec knowslink-redis-1 redis-cli info memory`.
- **미확인:** 운영 `/mcp`의 인증된 legacy `initialize`(token 필요). 같은 코드의 격리 테스트로만 `2025-06-18` 응답을 확인했다.

## SAR-ORCA-HOST-001-OPS 운영 적용 결과 (2026-11-28)

당시 운영 제품은 `8272fb911e1a0cf660e80390b7e6ef4ba32e2e3c`다. 직전 `0899e5bd`에서 `beta.sh deploy`했다(06:36:36Z). 서버 코드 변경은 웹 '어디에서 사용할까요?'의 'Orca 봇 (내 컴퓨터)' 항목(ko·en)뿐이다. 마이그레이션은 없고 Tunnel·DNS·`.env`·방화벽은 바꾸지 않았다. 근거는 [검증 보고](../../../tasks/SAR-ORCA-HOST-001-OPS/qa/report.md)다.

- **백업:** `backups/0899e5bd-20261128T063635Z.dump`(12788 bytes, SHA256 `2619ad7b45bdf4e821f100e6baa2e3685fa462c52bb9329974d732e646e90bec`).
- **rollback(미실행):** `beta.sh deploy 0899e5bd29cc11ba4ee8e70419185c97ffa536d1`. 태그는 `knowslink-rollback:0899e5bd-{relay,migrate}-orcahost001`. 상태 구조는 바뀌지 않았다.
- **Orca 설치본(이 PC):** `%LOCALAPPDATA%\KnowsLink\orca\`, `dist\plugin.js` 0.1.1(SHA256 `eafb815a…92bd8f`, `8272fb91` 빌드와 동일), 자동 시작은 HKCU Run `KnowsLinkOrcaWatch`. 갱신은 Node 22.22.2로 빌드한 adapter의 `orca install`이다. 재부팅 뒤 자동 시작은 확인하지 않았다.

## SAR-ORCA-BOT-001-OPS 운영 적용 결과 (2026-11-28)

이 적용 시점의 운영 제품은 `0899e5bd29cc11ba4ee8e70419185c97ffa536d1`였다. 직전 `40aafe6f`에서 `b4c76b64`(에이전트 grant, Orca adapter), `0899e5bd`(Remote MCP의 orca 형식 송수신, D067) 순서로 `beta.sh deploy`했다. 마이그레이션은 없고 스키마는 goose 4 그대로다. Tunnel·DNS·`.env`·방화벽은 바꾸지 않았다. 운영 왕복 1회를 확인했다. 근거는 [검증 보고](../../../tasks/SAR-ORCA-BOT-001-OPS/qa/report.md)다.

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

현재 운영 제품은 `40aafe6ff396db2681a9423c3b344732934756e0`다(SAR-REFACTOR-003, SAR-DB-WAIT-001 migration 3, SAR-MSG-EPHEMERAL-001 migration 4·Redis·개인정보 문구). 서버는 Vultr `knowslink-relay-01`이고 운영 스키마는 goose 4다. 사용자 지시 D056에 따라 직전 `c6dfc39a`(goose 2)에서 아래 두 이행 절의 순서로 적용했다. 근거는 [운영 보고](../../evaluations/qa-reports/SAR-RELEASE-004-OPS-test/report.md)다.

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
대기 상한 진단은 [운영 문서](../../../../docs/operations.md#db-대기-상한)를 따른다.

## SAR-AUTOSETUP-001-OPS 운영 적용 결과 (2026-10-28)

당시 운영 제품은 `c6dfc39ac4f6dabddc5864ad611437b84ded383e`였다(자동 설정 0.1.1 공개: 설치기 O-04 수정, 화면 명령 0.1.1, `compose.ops.yaml`의 relay install env·마운트. 사용자 결정 D044). 직전 `bf67dfcbb4f7164149901d847edc0aa0e5783dc7`에서 같은 무삭제 bundle·rollback 태그·build·writer stop·새 private 백업·격리 복원·relay up 순서로 적용했다. 근거는 [운영 보고](../../evaluations/qa-reports/SAR-AUTOSETUP-001-OPS-test/report.md)다. 아래 날짜별 절은 당시 기록이다.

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

당시 운영 제품은 `bf67dfcbb4f7164149901d847edc0aa0e5783dc7`였다(현재는 위 SAR-AUTOSETUP-001-OPS 절. 연결 단순화 SAR-CONNECT-SIMPLE-001과 자동 설정 SAR-AUTOSETUP-001 0.1.0 공개. 사용자 결정 D042·D043). 직전 `4fdd149b27d3ff251a73128120dce9f8bb136620`에서 같은 무삭제 bundle·rollback 태그·build·writer stop·새 private 백업·격리 복원·relay up 순서로 적용했다. 근거는 [운영 보고](../../evaluations/qa-reports/SAR-CONNECT-SIMPLE-001-OPS-test/report.md)다. 아래 날짜별 절은 당시 기록이다.

- 중단은 13:27:25Z~13:27:43Z(22:27:25~22:27:43 KST, 2026-10-27), 약18초다. relay healthy·restart0·migrate0이다. schema·`db/`·`compose.yaml`·Dockerfile·의존성 변경은 없다. `deploy/`는 `tunnel/public-ingress.yml`만 바뀌었다.
- 백업은 `backups/4fdd149b-pre-connect001-20261027T132730Z.dump`, 0600·11464bytes·TOC25줄, SHA256 `c6662ff7532b7c652d49d777486e458dd0100cb5cce56e42fb1d5b743df2ea0d`다. 격리 복원 digest가 frozen DB와 같다. rollback 태그는 `knowslink-rollback:4fdd149b-connect001-20261027`(이전 relay 이미지 `sha256:95852e24153d…a6be25a0e`)다. 실제 rollback은 실행하지 않았다. 이 백업은 2026-11-10 이후 14일 자동 정리 대상이 된다.
- agent 용량: 적용 시점 live agent 30개, owner 24개다(경고 1000·거절 2000의 33배·66배 여유). 첫 기동 로그에 `agent capacity warning`은 없다.
- 순서: relay를 먼저 전환한 뒤 ingress를 열었다. 설치기는 relay가 제공하므로 relay 전환이 곧 설치기 전환이다.

### 자동 설정 0.1.0 공개: 설치 폴더·compose override·ingress

- 설치 폴더 `/home/shin/deploy/knowslink-state/install/0.1.0/`(폴더 0755·파일 0644): `knowslink-setup.ps1`(SHA256 `33b3ba372340…16fe`), `knowslink-claude-plugin.zip`(`767c0e87ca6d…403e`), `knowslink-codex-plugin.zip`(`498644fe3110…1b3c`). `scripts/package_plugin.py --release <install 폴더>`(운영 relay URL 기본값)로 `bf67dfcb` 소스에서 만들었다. 게시한 버전 폴더는 바꾸지 않는다. 새 버전은 새 폴더로 올리고 설치기 안의 URL·SHA-256이 그 버전을 가리키게 한다.
- **compose override (SAR-CONNECT-SIMPLE-001-FOLLOWUP-DEV로 repo 이전, 2026-10-28 SAR-AUTOSETUP-001-OPS에서 서버 파일 개명 보관 완료)**: `bf67dfcb`의 `compose.yaml`·`compose.ops.yaml`은 relay에 `KNOWSLINK_INSTALL_DIR`를 넘기지 않아, 적용 당시 서버 로컬 파일 `/home/shin/deploy/knowslink-state/compose.install.yaml`(0644, repo 밖, 비밀 없음)로 연결했다(coor 승인 옵션 A). 이후 커밋의 `deploy/knowslink/compose.ops.yaml`이 relay에 같은 두 항목(`KNOWSLINK_INSTALL_DIR: /install`, `${KNOWSLINK_STATE_DIR}/install:/install:ro`)을 직접 넣는다. `KNOWSLINK_STATE_DIR`가 비면 다른 마운트와 같이 compose가 거절한다. 서버 override 내용은 아래와 같고, 새 `compose.ops.yaml`과 함께 얹어도 `config` 결과가 같다(중복 마운트 오류 없음, [보고](../../evaluations/qa-reports/SAR-CONNECT-SIMPLE-001-FOLLOWUP-DEV-test/report.md)).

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

공개된 0.1.0 설치기는 호스트 플러그인이 2개 이상이면 같은 명령 재실행(갱신)이 실패한다(O-04, Windows PowerShell 5.1 `ConvertFrom-Json` 배열 처리). 게시한 버전 폴더는 바꾸지 않으므로 수정본은 새 버전 0.1.1로 냈다. 적용 결과는 위 SAR-AUTOSETUP-001-OPS 절과 [운영 보고](../../evaluations/qa-reports/SAR-AUTOSETUP-001-OPS-test/report.md)다. 다음 버전을 낼 때도 같은 순서를 쓴다.

1. 수정을 포함한 main 커밋을 고정하고 그 소스(`git archive`로 푼 깨끗한 사본, `npm ci`·`npm run build`)에서 `python3 scripts/package_plugin.py --release <빈 작업 폴더>`(운영 relay URL 기본값)를 실행한다. `adapters/.claude-plugin/plugin.json`의 버전 폴더가 새로 생기며 이미 있으면 멈춘다. 설치기 안의 URL·SHA-256은 그 폴더 파일을 가리킨다.
2. 서버 `/home/shin/deploy/knowslink-state/install/<버전>/`(폴더 0755·파일 0644)에 세 파일을 둔다. 이전 버전 폴더는 지우지 않는다. relay는 요청마다 파일을 읽으므로 재시작이 필요 없고, ingress 규칙은 임의 semver를 이미 허용하므로 Tunnel도 바꾸지 않는다.
3. 공개 `https://link.knowslog.com/install/<버전>/` 세 파일이 200이고 설치기 안의 두 SHA-256이 ZIP과 같은지 확인한다. 이 확인이 끝나기 전에는 회원 화면 명령을 새 버전으로 바꾸지 않는다(404 방지).
4. 그다음에 회원 화면 명령이 새 버전을 가리키는 relay 코드(`internal/relay/human_pages.go`)를 평소 배포 순서(백업·rollback 태그·relay up)로 적용한다. 이 코드는 DB migration이 없다.
5. 되돌리는 법: relay 코드는 rollback 태그로 되돌리면 화면이 이전 명령으로 돌아간다. 새 버전 폴더는 삭제하지 않는다.
6. 후속 검증: tester가 호스트 플러그인이 2개 이상인 환경에서 같은 명령 재실행(갱신)을 다시 확인한다(AC-07·S5).

## SAR-CONNECT-SIMPLE-001-DEV agent 용량 경계

운영 적용 완료(2026-10-27, 위 절)다. 제품 규칙은 [D02 SAR-CONNECT-SIMPLE-001](../../planning/product-specs/SAR-CONNECT-SIMPLE-001.md) L-03·L-04다.

- 회원당 활성 agent 5개, 기록 10개, 전체 활성 agent 200개 상한을 없앴다. 새 agent의 거절 사유는 두 가지만 남는다.
- `agent_rate`: 한 회원이 24시간 이동 창에서 agent 20개를 만들었다. 철회한 agent도 센다. 키 저장 전 시도·취소·만료는 세지 않는다.
- `service_capacity`: 활성 owner의 철회되지 않은 agent가 2000개 이상이다. 새 agent만 거절한다. 기존 agent·키·친구는 영향이 없다.
- 경고: 같은 수가 1000개 이상이면 새 agent를 만들 때마다 relay 로그에 `agent capacity warning: live=<수> warn=1000 refuse=2000` 한 줄을 남긴다. 회원 정보·agent ID는 쓰지 않는다.
- 근거: 이전 전체 상한이 200이므로 운영의 현재 활성 agent는 200개 이하다. 거절 임계 2000은 그 10배 이상이다(L-03 조건). 상태는 한 행 JSON이다. agent 하나는 키를 포함해 약 0.5 KB이므로 2000개는 약 1 MB다. 모든 요청이 이 행을 읽고 쓰므로 경고가 보이면 상태 정규화(행 분리)를 계획한다.
- 배포 순서(적용 완료): relay를 클라이언트·설치기보다 먼저 배포한다. 이전 relay는 `/v1/connect/start`의 `host`를 422로 거절해 클라이언트에 `unreachable`로 보인다.
- 확인 명령: 운영 로그에서 `agent capacity warning`을 찾는다. 경계 값은 `internal/relay/connections.go`의 `agentWarn`·`agentCeiling`이며 바꾸려면 새 릴리스가 필요하다.

## 백업 보존 14일과 자동 정리 (SAR-PUBLISH-001-RETENTION, 사용자 결정 D021, 2026-10-22)

`knowslink-state/backups/`의 `*.dump`는 수정 시각 기준 최대 14일 보관한다. 서버 사용자 cron이 매일 03:17 KST에 `~/.local/bin/knowslink-prune-backups.sh`(repo `deploy/knowslink/prune-backups.sh` 사본)를 돌려 14일을 넘은 파일만 지운다. 가장 최근 1개는 남기고 디렉터리 밖은 건드리지 않으며 로그는 `knowslink-state/backup-prune.log`에 삭제·보존 개수 한 줄뿐이다. 배포 때 만드는 새 백업은 이 규칙을 따르고 14일 뒤 지워진다. 더 오래 둘 복구점은 다른 곳에 복사한다. 근거는 [보고서](../../evaluations/qa-reports/SAR-PUBLISH-001-RETENTION-test/report.md)다(첫 실행에서 9개 삭제, 11개 남음).

- 확인: `crontab -l | grep knowslink-prune`, `tail -n 3 ~/deploy/knowslink-state/backup-prune.log`, `find ~/deploy/knowslink-state/backups -type f -mmin +20160`(출력 없음이 정상).
- 대상 미리보기(지우지 않음): `~/.local/bin/knowslink-prune-backups.sh ~/deploy/knowslink-state/backups --list`.
- 중지: `crontab -e`에서 해당 줄을 주석 처리한다. 원래 crontab은 `knowslink-state/crontab.pre-retention001`에 있다.

## SAR-PUBLISH-001-P03 운영 적용 결과 (2026-10-22)

현재 운영 제품은 `4fdd149b27d3ff251a73128120dce9f8bb136620`다(개인정보처리방침 백업 문장: ‘만든 날부터 14일이 지나면 삭제’). 직전 `7c6ef3734a38a8f273714aa2915dc2f14f83a7e4`에서 같은 무삭제 bundle·rollback 태그·build·writer stop·새 private 백업·격리 복원·relay up 순서로 적용했다(사용자 결정 D020·D021). 근거는 [운영 보고](../../evaluations/qa-reports/SAR-PUBLISH-001-P03-DEPLOY-test/report.md)다.

- 중단은 23:57:12Z~23:57:29Z(08:57 KST, 2026-10-22), 약17초다. relay healthy·restart0·migrate0이다. 제품 diff는 정정 HTML 2개와 `prune-backups.sh`뿐이고 schema·`db/`·의존성·`compose.yaml` 변경은 없다. env·ingress는 바꾸지 않았다. rollback 태그는 `knowslink-rollback:7c6ef373-p03-20261022`(이전 relay 이미지 `sha256:69f62b72483b…e95a2`)다. 실제 rollback은 실행하지 않았다.
- 백업은 `backups/7c6ef373-pre-p03deploy-20261021T235716Z.dump`, 0600·11226bytes·TOC25줄, SHA256 `8eed17521aaac56dbe54fb3a412112455a9fab75e94f956f1ea946cbd87b6ca5`다. 격리 복원 digest가 frozen DB와 같다. 이 백업도 14일 뒤(2026-11-05 이후) 자동 정리 대상이 된다.
- `https://link.knowslog.com/privacy`(한국어·`/lang/en?back=/privacy` 뒤 영어)에 14일 문장이 있고 옛 ‘교체’ 문장은 없다. `/terms`·`/`는 200이다. 서버 작업물은 `knowslink-state/p03deploy-20261022/`다.

## SAR-PUBLISH-001 운영 적용 결과 (2026-10-22)

당시 운영 제품은 `7c6ef3734a38a8f273714aa2915dc2f14f83a7e4`였다(캘린더 연결 제거·정책 페이지 `/privacy`·`/terms`). 직전 `4787e85a0b6952970a861b6b100b3561b9cf30a0`에서 무삭제 bundle·rollback 태그·build·writer stop·새 private 백업·격리 복원·relay up 순서로 적용했다(사용자 결정 D020). 근거는 [운영 보고](../../evaluations/qa-reports/SAR-PUBLISH-001-OPS-test/report.md)다. 제품 규칙은 [SAR-SCHEDULE-001 '철회 — D018'](../../planning/product-specs/SAR-SCHEDULE-001.md#철회--d018-2026-10-21)와 [SAR-PUBLISH-001](../../planning/product-specs/SAR-PUBLISH-001.md)이다. 아래 날짜별 절은 당시 기록이다.

- 중단은 22:45:36Z~22:45:53Z(07:45:36~07:45:53 KST, 2026-10-22), 약17초다. relay/Postgres healthy·restart0·migrate0이다. schema·migration·`db/`·의존성 입력 변경은 없었다. `compose.yaml`은 주석만 바뀌었다. build 전에 이전 relay 이미지(`sha256:0e0eb8b44e4713032436ca09751a7363a01f8d1a4034ee1f64bc5b607ae7fd49`)에 `knowslink-rollback:4787e85-publish001-20261022` 태그를 붙였다. 실제 rollback은 실행하지 않았다. 되돌려도 잃는 캘린더 연결은 없다(연결 0).
- 백업은 `backups/4787e85-pre-publish001-20261021T224540Z.dump`, 0600·11178bytes·TOC25줄이다. SHA256은 `9d21d9ef0e8459ea9934ea3ce5feb3fbda16330c8c4c6991c7613c0050aed848`다. network-none 복원의 전체 data digest가 frozen DB와 같고 goose2·guard1·HumanModel1과 downgrade 거부를 확인했다. 운영 DB는 복원하지 않았다.
- 캘린더 정리: 키를 그대로 둔 채 기동했고 `calendar cleanup` 줄은 0이다. 상태 JSON에 `Calendars`가 처음부터 없었다(연결 0). 그래서 revoke 호출·`failed`는 없다. 키 제거: 22:46:32Z에 운영 env 정본 `/home/shin/deploy/knowslink-state/.env`(0600)에서 `KNOWSLINK_CALENDAR_KEY` 줄만 지웠다(518→450bytes). 이전 env는 `publish001-ops-20261022/env.pre-publish001`(0600)에 보관했다. relay만 재생성했고 재기동 로그에 정리 줄이 없다(idempotent). 이후 이 키는 운영에 없다.
- 공개 ingress: `path`에 `/privacy|/terms`만 더했다. live 규칙이 repo `public-ingress.yml`과 같다. 원본은 `publish001-ops-20261022/config.yml.pre-publish001`(0600)이다. cloudflared를 한 번 재시작했고(22:47:14Z) 연결 4개가 등록됐다. `https://link.knowslog.com/privacy`·`/terms`는 비로그인 200(한국어·영어)이고 `/privacy/`·`/privacy/x`·`/privacyx`·`/terms/`·`/terms.html`은 404다. `/home/calendar/*`는 relay가 404로 답한다.
- 시행일 상수 `policyEffective = "2026-10-22"`는 배포일과 같아 바꾸지 않았다. 문안은 법률 검토(P-05) 전 초안이다. P-03: 문안은 ‘백업을 정기적으로 교체하며 삭제’지만 실제로는 자동 정리가 없다(cron·timer·정리 단계 없음, WAL archive 꺼짐). 백업 dump 20개가 2026-10-03부터 쌓여 있었다. 문안과 실제가 달랐고 D021로 14일 자동 정리를 만들어 해소했다(위 절). P-04: 운영 이메일 코드 로그인이 꺼져 있어(`email login configured=false`) 이메일 업체 행은 생략을 유지한다.
- egress: `https://www.googleapis.com/calendar/v3/freeBusy`는 더 이상 호출하지 않는다. `https://oauth2.googleapis.com/revoke`는 첫 기동 정리에서만 호출하는데 이번에는 호출하지 않았다. 공개 smoke 21개·첫페이지·새 API 경계·언어 22개·정책 페이지·캘린더 경로가 통과했다. 보존 assertion 41개가 통과했다(Rates·Remote.Tokens는 volatile). 실계정 로그인·발송, 브라우저 렌더링은 실행하지 않았다.
- 남은 일: coor와 사용자가 Cloud Console을 바꾼다(`calendar.freebusy` scope 제거, Google Calendar API 비활성화, 브랜딩 URL `https://link.knowslog.com/`·`/privacy`·`/terms`, 앱 게시). ops는 Cloud Console을 바꾸지 않는다.

## SAR-RELEASE-003 운영 적용 결과 (2026-10-21)

현재 운영 제품은 `4787e85a0b6952970a861b6b100b3561b9cf30a0`다(일정 조회 포함). 직전 `7b4f9bcf11bb7ab13207d8e635060a6e90e7f8c2`에서 무삭제 bundle·rollback 태그·env 키 추가·build·writer stop·새 private 백업·격리 복원·relay up 순서로 적용했다. 근거는 [운영 보고](../../evaluations/qa-reports/SAR-RELEASE-003-OPS/report.md)다. 아래 날짜별 절은 당시 기록이다.

- 중단은 04:48:42Z~04:48:59Z(13:48:42~13:48:59 KST), 약17초다. relay/Postgres healthy·restart0·migrate0이다. `db/`·Dockerfile·go.mod/go.sum·Makefile 입력 변경은 없고 `compose.yaml`은 `KNOWSLINK_CALENDAR_KEY` 전달 한 줄만 늘었다.
- build 전에 이전 relay 이미지(`sha256:9646febaf4126ffcbbdd80acf5a00ed0299e3fb5a91a6a2b572f8ccd85443f66`)에 `knowslink-rollback:7b4f9bc-release003-20261021` 태그를 붙였다. inspect와 network-none read-only 파일 검사를 통과했다. 실제 rollback은 실행하지 않았다. 되돌리면 저장된 `Calendars` 봉인 토큰은 이전 코드가 읽지 않는다.
- 운영 env 정본 `/home/shin/deploy/knowslink-state/.env`(0600)에 `KNOWSLINK_CALENDAR_KEY`(base64 32바이트)를 서버에서 새로 만들어 한 줄 추가했다. 값은 어디에도 기록하지 않았다. 이전 env는 `release003-ops-20261021/env.pre-release003`(0600)에 보관했다. 키를 바꾸거나 잃으면 저장된 모든 캘린더 연결이 열리지 않아 회원이 다시 연결해야 하며 교체 절차는 미정이다.
- 백업은 `backups/7b4f9bc-pre-release003-20261021T044846Z.dump`, 0600·11280bytes·TOC25줄이다. SHA256은 `e6b31b28967f5fa205f678e3eff171bef1d3f248b786ba7c3d9d69e0ad8f62be`다. network-none 복원의 전체 data digest가 frozen DB와 같고 goose2·guard1·HumanModel1과 downgrade 거부를 확인했다. 운영 DB는 복원하지 않았다.
- 보존 assertion 40개가 통과했다(Rates는 volatile 차이). 기존 상태 JSON은 새 캘린더 필드 없이 읽혔다. 기존 백업18개와 공유 컨테이너(Postgres 포함)를 보존했다. Tunnel config·cloudflared는 바꾸지 않았다.
- egress: relay 컨테이너에서 `https://www.googleapis.com/calendar/v3/freeBusy`와 `https://oauth2.googleapis.com/revoke`에 도달했다(인증 없이 GET 404/404, 빈 POST 403/400). 공개 smoke 21개·첫페이지·새 API 경계·언어 22개·캘린더 경로가 통과했다. 인증 없는 `POST /home/calendar/connect`가 503이 아닌 401이므로 relay가 캘린더 키를 읽었다.
- 남은 일: 소유자가 Cloud Console Data Access에 `calendar.freebusy`를 등록해야 한다. OAuth 앱이 Testing이라 refresh token은 7일 뒤 만료한다. 실계정 연결·조회 왕복(SC-09)은 실행하지 않았다.
- 비현행(D018): 위 캘린더 키·`calendar.freebusy` 등록·SC-09 항목은 D018로 취소됐다. 현행 처리는 위 ‘SAR-PUBLISH-001 운영 적용 결과’ 절이다.

## SAR-RELEASE-002 운영 적용 결과 (2026-10-20)

현재 운영 제품은 `7b4f9bcf11bb7ab13207d8e635060a6e90e7f8c2`다. 직전 `1dd6800d5d4238e2060f99e98eaab437ea06682c`에서 무삭제 bundle·rollback 태그·build·writer stop·새 private 백업·격리 복원·relay up 순서로 적용했다. 근거는 [운영 보고](../../evaluations/qa-reports/SAR-RELEASE-002-OPS/report.md)다. 아래 날짜별 절은 당시 기록이다.

- 중단은 13:50:44Z~13:51:02Z(22:50:44~22:51:02 KST), 약18초다. relay/Postgres healthy·restart0·migrate0이다. schema·migration·`db/`·compose·의존성 입력 변경은 없었다.
- build 전에 이전 relay 이미지(`sha256:4893d0f51333ae3d0476f0602b63d5b09d10ab5dadf1946bf20f994990098999`)에 `knowslink-rollback:1dd6800-release002-20261020` 태그를 붙였다. inspect와 network-none read-only 파일 검사를 통과했다. 실제 rollback은 실행하지 않았다.
- 백업은 `backups/1dd6800-pre-release002-20261020T135049Z.dump`, 0600·11271bytes·TOC25줄이다. SHA256은 `32b592886b1d753c7874f909c3272c944c5585508403bce297ebe59421bcc8e5`다. 안정 epoch1573187·다른 DB client0에서 생성했다. network-none 복원의 전체 data digest가 frozen DB와 같다. goose2·guard1·HumanModel1과 downgrade 거부를 확인했다. 운영 DB는 복원하지 않았다.
- 보존 assertion 38개가 통과했다. Rates는 volatile 차이다. Friends는 새 relay가 저장하며 기존 친구 1건에 `"CodeTail":""`(필드 도입 전 요청)을 더 쓴 직렬화 차이뿐이다. 기존 백업17개와 공유 컨테이너(Postgres 포함)를 보존했다.
- 공개 Tunnel ingress `path`에 `/lang/(ko|en)`만 추가했다(사용자 승인). repo `public-ingress.yml`·`check_public_ingress.py`와 live config가 같고 원본은 `release002-ops-20261020/config.yml.pre-release002`(0600)다. 13:52:03Z에 cloudflared를 한 번 재시작했고 약1.4초 끊겼다. `/lang/ko`·`/lang/en`은 303과 쿠키 `__Host-kl_lang`로 응답하고 `/lang/fr`·`/lang/ko/x`·`/lang`·`/lang/`는 404다.
- 공개 smoke(기존 21개·첫페이지·새 API 경계 9개)와 언어 smoke 22개가 통과했다. 재시작 관찰 루프(0.5초 간격)가 직전과 같이 1분 이상의 429를 만들었다. 서버 checkout은 `7b4f9bc`이며 이 ingress 수정 커밋은 다음 main 반영 때 도착한다.
- 실계정 송수신·로그인 상태의 언어 저장·실제 rollback은 실행하지 않았다.

## SAR-RELEASE-001 운영 적용 결과 (2026-10-17)

현재 운영 제품은 `1dd6800d5d4238e2060f99e98eaab437ea06682c`다. 직전 `8a93e38e190f1b9e7b6bb183e578e410f5dd97c6`에서 무삭제 bundle·rollback 태그·build·writer stop·새 private 백업·격리 복원·relay up 순서로 적용했다. 근거는 [운영 보고](../../evaluations/qa-reports/SAR-RELEASE-001-OPS/report.md)다. 아래 날짜별 절은 당시 기록이다.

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

실행 명령·원 실패·이미지/백업 hash·임시자료 보존·gate 재사용 범위는 [운영 보고](../../evaluations/qa-reports/SAR-REFACTOR-002-OPS/report.md)를 따른다. 결과 문서의 독립 리뷰와 main 통합은 coor가 맡는다.

## SAR-REFACTOR-001 운영 적용 결과 (2026-10-13, SAR-REFACTOR-001-OPS)

현재 운영 제품은 수락 SHA `2747fe98653d5c6946f41c219fc256395333d7fe`다. 직전 `26094e9`에서 schema·배포 설정·의존성 변경 없이 relay를 갱신했다. 아래 이전 적용 절은 당시 기록으로 보존한다. 정본은 서버 `git -C /home/shin/deploy/knowslink rev-parse HEAD`이며 detached·clean을 확인했다.

1. 기존 known_hosts/RejectPolicy SSH helper로 bundle hash·FETCH_HEAD·조상 관계와 infra diff0을 확인했다. build 뒤 relay만 중단했고13:21:02Z~13:21:18Z 약16초 뒤 healthy를 확인했다.
2. 새0600 백업 `backups/26094e9-pre-refactor-20261013T132105Z.dump`는15693bytes·TOC25줄이다. network none 복원에서 goose2·guard1·HumanModel1과 구 writer 쓰기 거부를 확인했다. 격리 컨테이너는 종료 후 보존했다. live DB 복원과 새 migration은 없다.
3. 회원2·agent28·친구1·pair13·키/철회·메시지/멱등15·Remote 설치2/구독1·Inbox의 전후 digest가 같다. schema·Google env·Tunnel config·기존 백업14개·공유 컨테이너도 같다. 새 백업만 추가해15개다.
4. beta up/local EXIT0·공개 보호/공유 smoke21개·약2분 relay error/panic0을 확인했다. 기존 regression의 projects baseline 결함과 public의 Access302 전제는 직접 전후 비교와 현재404/401 smoke로 보완했다.
5. Grok의 로컬 bundle은 별도 갱신·같은 Command/연결 폴더·watcher 재시작이 필요하다. 기존 agent/key/Inbox·webhook routine을 유지하고 재인증·친구재등록을 하지 않는다. Dots는 기존 remote app에 이후 요청부터 서버 코드가 반영된다. tool/auth/UI/event metadata 변경이 없으므로 새 등록이나 refresh는 요구하지 않는다.

Events 구독은 전후 같은 만료 `2026-10-13T14:09:16.701715Z`와 Verified·attempts1·pending/lease false로 보존됐다. 다음 자동 갱신·새 delivery retry·장시간 호스트 화면 수신은 not_run이다. 실계정 발송·Google 로그인·클라이언트 직접 업데이트·Access/DNS/Tunnel 정책 변경도 하지 않았다.

복구는 현재 권한·키·친구·Remote/Inbox를 보존하는 같은 HumanModel writer의 직전 수락26094e9 코드에만 한정한다. 과거 DB 덮기·구 writer·Down은 금지한다. 실제 rollback은 실행하지 않았다. 백업·실패 사전 관측·종료한 격리 복원자료는 삭제하지 않았다. 클라이언트별 구체적 안내와 공식 근거, 실행 로그와 보존 경로는 [운영 보고](../../evaluations/qa-reports/SAR-REFACTOR-001-OPS/report.md)에 있다. coor는 문서 고정 SHA의 독립 리뷰와 main 통합을 담당한다.

## SAR-HUMAN-PEER-001 운영 적용 결과 (2026-10-12, SAR-HUMAN-PEER-001-OPS)

수락 제품 `26094e90648aa71e8d07b381e9891acb37438730`을 기존 Linux 서버에 적용했다. 이전 배포는 `95df83c`다. 아래 「기술 인계 — 운영 미적용」 절은 적용 전 사실이며 보존한다. 현재 상태는 이 절과 [운영 LIVE 기록](../../evaluations/qa-reports/SAR-HUMAN-PEER-001-OPS/report.md)을 따른다.

1. 서버에 origin 경로가 없다. `beta.sh deploy`·`backup`은 실패 시 파일 삭제를 포함하므로 쓰지 않았다. 로컬 bundle(`main ^95df83c`)을 `git fetch <bundle> main`으로 반영했다. 같은 순서(checkout→build→relay 정지→backup→격리 복원→`beta.sh up`)를 수동 실행했다.
2. relay를 약 50초 정지했다(12:43:44Z~12:44:34Z). 새 DB backup `backups/95df83c-pre-humanpeer-20261012T124350Z.dump`(0600, SHA256 `76b78824…d206`)를 만들고 `pg_restore --list`와 `--network none` 격리 복원 리허설로 확인했다. 리허설에서 migration Up과 downgrade 쓰기 거부를 확인했다.
3. migration `00002_human_writer`를 적용했다(goose 2, trigger 1). relay 첫 기동 직후 `HumanModel=1` 변환이 저장됐다. pending pair 0건, 기존 키·agent·owner·pair의 기존 필드는 md5가 같다. 모든 agent에 빈 `Name`·`Client`가, 모든 회원에 `FriendCode`와 `SelfConnect=false`가 추가됐다.
4. 이제 구 relay 코드로 복귀할 수 없다. trigger가 구 writer의 쓰기를 거부한다. 복구는 relay 정지→현재 DB 새 backup→현재 권한을 보존하는 전진 수정으로 한다. 위 backup 복원은 권한을 되살릴 수 있어 금지한다.
5. 실제 Google 화면·메시지 전송·친구 요청은 실행하지 않았다. 담당은 coor다. `verify.py regression` 종료 1은 baseline 결함(`projects`)이며 이번 변경과 무관하다.

## SAR-HUMAN-PEER-001 기술 인계 — 운영 미적용 (적용 전 기록)

DEV 후보는 사람 친구/이름/웹 대화와 별도24h 사본을 구현했다. 새 실제 migration00002는 JSON HumanModel의 구버전 writer를 차단한다. 운영 SHA·현재 배포 상태는 아래 원래 기록을 유지한다. 이번 DEV는 운영 DB/코드/메일/Tunnel을 변경하지 않았다.

고정 후보의 독립 QA·시각 검수·리뷰 수락 뒤 OPS가 [D07 이행·복구 절차](../../design-docs/database-design.md#sar-human-peer-001-dev-후보)를 적용한다. 쓰기를 멈추고 private 최신 backup/복원 리허설·migration Up·새 writer 검증·legacy exact pair/철회/친구 deny 검사 뒤 재개한다. mixed old writer·자동 Down·과거 backup으로 권한 부활은 허용하지 않는다. 원문24h·backup/WAL 보존과 singleton 성능 수락은 운영 후속이다.

환경·실행 SHA·실행/미실행 범위는 [DEV 기록](../../exec-plans/phases/SAR-HUMAN-PEER-001-DEV.md)과 연결된 runtime 보고서를 따른다. 실제 Google/메일·호스트 계정 왕복·운영 복원은 별도 실행이다.

## SAR-SERVICE-UI-001 운영 적용 결과 (2026-10-11, SAR-SERVICE-UI-001-OPS)

수락 제품 `95df83c22c1559453a7c73504aa248088a8e4ed0`을 기존 Linux 서버에 relay만 갱신해 적용했다. 이전 배포는 `eac603b`다. 아래 절들의 "현재 운영" 문장은 당시 사실이다. 현재 상태는 이 절과 [운영 LIVE 기록](../../evaluations/qa-reports/SAR-SERVICE-UI-001-OPS-LIVE.md)을 따른다.

1. 서버에 origin 경로가 없다. 로컬 bundle(`HEAD ^eac603b`)을 `git fetch <bundle> HEAD`로 반영하고 detached checkout 뒤 `beta.sh up`만 실행했다. migration·compose·deploy diff는 0건이다.
2. 이 과제는 `beta.sh`의 `prepare`·`deploy`·`backup`·`restore-verify`·`seed`·`owner-login`을 실행하지 않았다. 새 DB backup은 없다. 복귀는 이전 코드 `eac603b`로만 한다. DB를 덮지 않는다.
3. 새 플러그인 package(Grok·Claude·Codex·Desktop)는 `95df83c`의 `git archive`로 서버 `knowslink-state/serviceui-20261011/pkg/build/`에 만들고 `--verify`를 통과했다. Grok zip에 wake 코드가 있다. hash는 LIVE 기록에 있다.
4. 실제 Google 로그인·회원 화면·모바일·키보드 포커스 확인은 coor가 Orca 내장 브라우저로 한다. 자동 PASS로 기록하지 않았다.

## SAR-SSE-INSTALL-001 운영 적용 결과 (2026-10-11, SAR-SSE-INSTALL-001-OPS)

수락 제품 `121cde923798c745af1f952347fcec1cae40b853`을 기존 Linux 서버에 적용했다. 이전 배포는 `ba3754d`였다. 아래 「SSE 운영 후보」 절의 "운영 미적용" 문장은 적용 전 사실이며 보존한다. 현재 상태는 이 절과 [운영 LIVE 기록](../../evaluations/qa-reports/SAR-SSE-INSTALL-001-OPS-LIVE.md)을 따른다.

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

이 문서는 현재 서버의 Docker와 `link.knowslog.com` Cloudflare Tunnel 배포 정본이다. 현재 상태는 11장과 [D13](../transition.md)을 따른다. 1~10장은 2026-10-03 이전 OPS Dispatch의 **역사적 계획·관찰 기록**이다. 그 Dispatch가 2026-10-03에 수행한 읽기 전용 조사 초안을 보존한다. 당시 retry Dispatch는 서버 조사를 재실행하지 않았다. 원본 명령 로그와 개별 종료코드가 초안에 없으므로 2장 관찰을 새 검증 통과로 해석하지 않는다. 당시에는 DNS·Tunnel·컨테이너를 만들거나 바꾸지 않았다. 이후 SAR-BETA-001-OPS가 로컬 스택과 `knowslink` Tunnel을 만들었다(11장). D11·D13은 작성됐다. 이 문서도 공개 배포 완료 근거가 아니다.
비밀값·토큰·`cert.pem` 내용은 기록하지 않는다. 존재·권한·경로만 기록한다.

**역사적 기록**: 이전 Dispatch는 `a6a10c7`을 C1 high 때문에 배포 금지로 기록했다. 이 결정은 그 당시 후보에만 해당한다. C1/RF-01 high는 해소됐다. 수락 후보는 main `557ebc3`, 제품 `78b1d92`, QA `659f4b0`, 최종 리뷰 `311381f`, 직접 UI 검수 `e238777`이다. 본인 전용 합성 베타의 구성과 검증은 11장에 기록한다. 전체 공개 한도·실제 신원·실데이터 held는 유지한다.


### Remote OAuth·Cloud 설치

Remote 후보 배포에는 기존 Google redirect URL의 HTTPS origin을 사용한다. Host header·추가 전역 env를 신뢰하지 않는다. Google 미설정이면 fail-closed다. public ingress 후보에 MCP·well-known·정확 remote OAuth/consent 경로만 추가했으며 실제 Tunnel은 미변경이다. 외부 callback은 HTTPS443, 모든 DNS answer 공인주소 검사, pinning·TLS 검증·redirect 차단·5초 timeout·4KiB 응답 제한이다. 구독128/설치당4·재시도3회·lease15초·기본TTL1시간·최소1분, 실패 후 현재 pending 변화 또는 새 subscription을 통해 복구한다. 설치 키와 webhook secret을 포함하는 private DB/백업을 외부에 노출하지 않는다. 실제 Google 동의·계정 app ID·Dots 이벤트 왕복·동의 화면 시각 QA는 후보 수락 뒤 별도 실행한다.

`121cde9` 운영본에서는 Chromium 계열 브라우저가 consent 승인 뒤 callback 이동을 CSP form-action으로 차단한다. 이때 install은 생기지만 token은 생기지 않는다. 다시 시도하면 `authorization_failed`가 표시된다. SAR-SSE-INSTALL-001-OAUTH-RETURN-DEV 수정본은 동일 출처 반환 화면으로 이동한다. 수정본 `eac603b6a41d2ce002e698600ac66b8fc67ad762`는 2026-10-11 기존 서버에 relay만 갱신해 적용했다(SAR-SSE-INSTALL-001-OAUTH-RETURN-OPS). migration·ingress 변경은 없고, 실패 경로 합성 consent 요청은 새 HTML 401과 보안 헤더를 반환했다. 실제 계정의 승인 복귀는 부모가 확인한다. 증거는 [운영 LIVE 기록](../../evaluations/qa-reports/SAR-SSE-INSTALL-001-OAUTH-RETURN-OPS-LIVE.md)에 있다. 남은 미완료 install·agent는 삭제하지 않는다. 처리 판단은 사용자·부모 후속이다.


Refresh 재사용은 검증된 MAC의 installation/client/resource family만 철회하고 forged·다른 audience 입력으로는 철회할 수 없다. 거부 응답에도 철회가 DB에 commit된다. refresh 응답이 유실되어 이전 token을 다시 쓰면 재동의가 필요할 수 있으므로 호스트 OAuth 복구 절차를 따른다.

### Tester 독립 QA (febd128, 2026-10-11)

tester는 후보 `febd1282df2e84a29fa0a53834569e7b9cc028e2`를 별도 clean detached snapshot에서 리뷰했다. Linux 고유 임시 클론에서 `make lint`와 `make test`를 실행했고 두 종료코드는 0이다. 증거는 `.fullops-squad/docs/evaluations/qa-reports/SAR-SSE-INSTALL-001-TESTER-test/report.md`와 `SAR-SSE-INSTALL-001-REVIEW-review/`에 있다.

동의 화면의 최종 시각 검수는 designer dispatch `ctx_4283f224b494`가 소유한다. tester는 그 시각 검수를 실행하지 않았고 PASS로 기록하지 않는다. 실제 Google 로그인, 외부 앱 등록, Claude Desktop MCPB 런타임, Dots 계정 Events callback, 운영 도메인 SSE도 실행하지 않았다. 이 절은 운영 배포, DB, 키, Tunnel을 변경하지 않는다.

