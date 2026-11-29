---
title: SAR-GROK-WAKE-DEPLOY-001-OPS 검증 보고
status: review
updated: 2026-11-29
owner: ops
tasks: [SAR-GROK-WAKE-DEPLOY-001-OPS]
summary: "c284e81c를 운영에 배포해 verify와 기동 로그를 확인했고 routine 실제 알림 1회를 확인했다. 배포 뒤 DB 재확인은 미실행이다"
---

# SAR-GROK-WAKE-DEPLOY-001-OPS 검증 보고

## 결과 요약

**배포 완료, 복귀 없음.** 배포 뒤 운영 DB의 agent·grant·평문 재확인은 **미실행**이다.

| 완료 기준 | 값 |
|---|---|
| 배포 SHA | `c284e81c522dc5df528094ecd4f473942b1d4cd3`(직전 `65a752fe2e88e0da1cbf1a844cb0000c51595295`) |
| relay 기동 | 2026-11-28T16:25:24Z(11-29 01:25 KST), healthy, restart 0, `error` 줄 0 |
| 백업(배포 전) | `backups/65a752fe-20261128T162245Z.dump`, 0600, 12716 bytes, SHA256 `6b276a4f298cb2f348959d3748a94b1b6875059fcdb5ab7d8d9b1848cfb96ed8` |
| 백업(`beta.sh deploy`) | `backups/65a752fe-20261128T162247Z.dump`, 0600, 12716 bytes, SHA256 `db540bb97591818a3490ccddf4daf6a8d93a3b3dcd04b97a700a170ef2a5f47a` |
| rollback 태그 | `knowslink-rollback:65a752fe-relay-grokwakedeploy001`(`sha256:a7bfb842088f…`), `…-migrate-grokwakedeploy001`(`sha256:3faabc709bc6…`) |

## 실행 주체

이 worker의 배포 ssh는 Claude Code auto mode 분류기가 거부했다(`[Destructive or Unwanted Actions]`). 우회하지 않았다. 주인이 lead 세션에서 서버 `/tmp` 스크립트의 sha256이 ops 사본(`77bed3e759ec3f9cc5ecb3dd56d0c495855b6976c49b61306bfa9796e3c3fe31`)과 같은지 확인한 뒤 직접 실행했다(exit 0, lead 전달). 전체 출력은 [deploy.log](deploy.log), 스크립트는 [deploy-c284e81c.sh](deploy-c284e81c.sh)다.

## 배포 전 확인

- `git diff 65a752fe c284e81c`: `db/`·`deploy/`·`compose.yaml`·`Dockerfile`·`tunnel/` 변경 없음, 새 env 없음.
- 읽기 전용 점검 [state-check.sh](state-check.sh), 2026-11-28T16:02:36Z(worker 실행):

```text
head=65a752fe2e88e0da1cbf1a844cb0000c51595295
dirty_lines=0
env mode=600 bytes=514
seal_key_lines=1
relay_error_lines=0
relay_restarts=0
agent agent_2b73608560c8ba6e8c3d06 revoked=false   (Grok Bot)
agent agent_5513ec51367fed3748903d revoked=false   (쿠어)
grant Grok Bot -> 쿠어  orca.answer.v1    만료 2026-12-28T05:08:54Z
grant 쿠어 -> Grok Bot  orca.decision.v1  만료 2026-12-28T05:08:56Z
grant Grok Bot -> 쿠어  orca.task.v1      만료 2026-12-28T05:08:40Z
routines total=0
subscriptions total=0 plain=0 sealed=0 empty=0
state_whsec_strings=0
```

grant 줄의 agent ID는 이름으로 바꿔 적었다.

## verify 발췌

```text
local checks ok: health 200, unknown 404, owner/api 401, loopback-only relay, private Postgres, limits, 0600/0700
unauthenticated /healthz False -> 404
unauthenticated /owner False -> 404
unauthenticated /v1/registry False -> 404
unauthenticated /healthz True -> 404
unauthenticated /healthz True -> 404
redis used_memory 1.5 MiB / maxmemory 128 MiB (1%)
relay_error_lines=0
relay_restarts=0
head=c284e81c522dc5df528094ecd4f473942b1d4cd3
```

공개(`https://link.knowslog.com`, 2026-11-29T13:01–13:02Z, worker 실행): `/`·`/privacy`·`/terms`·OAuth metadata 2개 200, `/home` 303, `/healthz`·`/owner` 404, token 없는 `POST /mcp`(`initialize`) 401.

## 기동 로그

```text
2026/11/28 16:25:24 relay starting; vendor effects and disclosure disabled; email login configured=false; google login configured=true; synthetic signup=false; events webhook configured=true
```

`events webhook configured=true`는 routine wake도 켜졌다는 뜻이다(D12).

## routine 등록 화면과 실제 알림

- 실행 중 container의 relay binary 문자열 수: `Grok Bot 도착 알림` 2, `/home/routine-set` 1, `/home/routine-remove` 1.
- 배포 뒤 쿠어가 웹에서 routine 1건을 등록했다. 화면 표시는 'URL 끝 21ec / 정상'이다(쿠어 보고, lead 전달).
- **routine 실제 알림 1회 확인됨(01:26 KST, run 성공, receive 확인, Grok Bot 진술).** 쿠어→Grok Bot `orca.decision.v1`이 트리거였다. 웹 '마지막 성공 오늘 오전 1:26'(relay가 2xx를 받음)과 Grok Run history의 run도 보고됐다. 이 decision은 주인이 답하지 않아 02:26에 만료됐다. 모두 lead 전달이며 worker가 직접 보지 않았다.

## agent·grant, routine 수, 평문 secret

| 항목 | 배포 전(16:02Z) | 배포 뒤 |
|---|---|---|
| 쿠어·Grok Bot agent | 2개, 철회 없음 | DB 재확인 미실행 |
| grant | 3개 | DB 재확인 미실행. decision 발송 성공 보고로 1개 동작을 추정 |
| routine 등록 | 0건 | DB 재확인 미실행. 배포 뒤 웹에서 1건 등록(보고) |
| Events 평문 secret | 0건(구독 0건) | DB 재확인 미실행 |
| routine key 저장 형식 | 해당 없음 | **미확인**(봉인 저장은 코드·테스트 근거만) |

배포 전 점검은 직전 배포(11:08Z)에서 1시간 넘게 지난 시점이라, SAR-EVENTS-DEPLOY-001-OPS의 미확인 '1시간 뒤 평문 확인'도 평문 0건으로 닫는다. 구독이 0건이라 봉인 저장 자체는 여전히 운영에서 관찰되지 않았다.

배포 뒤 재확인은 lead 지시로 생략했다(운영 ssh가 다시 거부되기 때문).

### 남은 읽기 전용 확인(추천, 주인 몫)

주인이 자기 터미널의 Git Bash에서 실행한다. 값은 출력하지 않는다. `plain=0`이면 통과다.

```bash
ssh shin@64.176.237.173 'docker exec -i -e PGOPTIONS="-c default_transaction_read_only=on" knowslink-postgres-1 psql -U knowslink -At -F " "' <<'SQL'
with s as (select coalesce(to_jsonb(r)->'state', to_jsonb(r)->'data') j from relay_state r),
     w as (select e.value v from s, jsonb_each(case when jsonb_typeof(s.j->'Remote'->'Routines')='object'
                                                   then s.j->'Remote'->'Routines' else '{}'::jsonb end) e)
select 'routines total=' || count(*),
       'sealed=' || count(*) filter (where v->>'Key' like 'sealed:v1:%'),
       'plain=' || count(*) filter (where coalesce(v->>'Key','') not like 'sealed:v1:%'),
       'broken=' || count(*) filter (where v->>'Broken'='true') from w;
SQL
```

## rollback(미실행)

`bash /home/shin/deploy/knowslink/deploy/knowslink/beta.sh deploy 65a752fe2e88e0da1cbf1a844cb0000c51595295`. 이전 코드는 저장된 routine 등록을 버린다. 다시 배포하면 주인이 다시 등록해야 한다.

## 못 한 것·남긴 것

- 배포 뒤 DB의 agent·grant·routine 수·평문 재확인, routine key 봉인 확인, 로그인 상태의 등록 화면 직접 확인, rollback 실행.
- 서버 `/tmp/state-check.sh`, `/tmp/deploy-c284e81c.sh`는 남겼다(비밀 없음).
