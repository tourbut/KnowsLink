---
title: SAR-ARRIVAL-DIGEST-DEPLOY-001-OPS relay 배포 기록
status: review
updated: 2026-12-08
owner: ops
tasks: [SAR-ARRIVAL-DIGEST-DEPLOY-001-OPS]
summary: "운영 relay 5e146356 → 8b5d97cc 교체, 확인 통과, 롤백 없음"
---

# SAR-ARRIVAL-DIGEST-DEPLOY-001-OPS relay 배포 기록

## 대상
- 운영 `5e1463565109abfdf780b24724708209f9f8325c`(D111) → `8b5d97cc2f54045ac9466ce63e40d9d9b062dd19`(main, PR #11 병합).
- `.fullops/` 밖 변경 10개: relay Go 3(`text_events.go`, 시험 2), `orca-plugin/` 7(이미지에 들어가지 않음).
- mcp·db/migrations·compose·Dockerfile·go.mod·deploy·ingress는 diff가 없어 그대로다. relay 이미지만 교체했다.
- 스크립트: [deploy-8b5d97cc.sh](deploy-8b5d97cc.sh), sha256 `b28e4f8fcf46e6b08cccea53659d60d68ee2f90d2ddd468eb45e87f522213ed4`.
  - 앞 relay 전용 스크립트(`SAR-PEER-NAME-DEPLOY-001-OPS/qa/deploy-ea47db7c.sh`)에서 OLD·태그·작업 폴더·변경 목록만 바꿨다.
  - 서버에서 같은 sha256을 확인했다.

## 배포 전 (2026-12-07 14:59Z)
- 서버 HEAD는 `5e146356`이었고 체크아웃은 깨끗했다. 컨테이너 5개(relay, mcp, redis, cloudflared, postgres)가 모두 running이었고, 재시작은 relay 0, mcp 0이었다.
- relay 이미지는 `sha256:1ff36250…b4eb579`, mcp 이미지는 `sha256:1fcaeac8…4384ac`였다.
- 디스크 여유는 28 GiB, 가용 메모리는 1282 MiB였다.
- DB 백업은 `5e146356-20261207T145930Z.dump`(13339 B, 0600, sha256 `21b6ecb5…470fd8`)다.
- 롤백 태그 `knowslink-rollback:5e146356-relay-arrival001`을 만들었다. 직전 relay 이미지 `sha256:1ff36250…b4eb579`와 같은 이미지다.
- 운영 상태 점검은 `arrival001-ops-20261207/state.before`에 남겼다.
- 이 PC에서 쿠어 자격으로 `/v1/text/events`를 읽기 전용으로 열었다. 메시지는 보내지 않았다. 헤더가 있을 때와 없을 때 모두 `event: ready` / `data: {}`였다(대기열 비어 있음).

## 배포 (15:00Z~15:02Z, exit 0, 182초)
- relay만 빌드하고 교체했다(`up --no-deps --no-build`).
- 확인 결과:
  - local 검사 통과: health 200, owner/api 401, loopback-only, 사설 Postgres, limits.
  - mcp-network·mcp 8090·8080 통과. skills·webui는 local과 public 모두 on이다.
  - 무토큰 `events/stream`은 local 8090·8080과 public 모두 401 + Bearer challenge이고, 스트림이 열리지 않는다.
  - 무토큰 `contacts?names=1`은 401, public `/internal/mcp/*`는 404다.
- 배포 뒤 relay 이미지는 `sha256:b1dce969…a2c354`이고, mcp 이미지는 그대로다.
- relay 오류 줄 0, mcp 오류 줄 0. 재시작은 relay·mcp·cloudflared 모두 0이다.
- mcp·postgres·redis·cloudflared는 컨테이너 id와 시작 시각이 그대로다. ingress 파일도 그대로다. 운영 상태는 배포 전후가 같다.

## 배포 뒤 확인
| 항목 | 결과 |
|---|---|
| 헤더 없는 `/v1/text/events` | 200 `text/event-stream`, `event: ready` / `data: {}`(배포 전과 같음) |
| `X-Knowslink-Arrival: queue` | 200, `ready` 프레임 같음. 대기열이 비어 있어 arrival digest는 운영에서 보지 못했다. digest 형식은 통합 시험 `TestTextEventsHTTP`로 확인했다. 시험 메시지는 보내지 않았다(지시) |
| `/mcp` events/stream 무토큰 | local과 public 모두 401 + Bearer, 스트림 아님 |
| relay 오류·재시작 | 오류 줄 0, RestartCount 0, healthy(StartedAt 15:02:21Z) |
| 쿠어 watch | 프로세스 PID 28572(12-05 기동)가 살아 있고 lock을 유지한다. poll 방식이라 끊긴 스트림이 없다. watch.log는 이벤트만 적어서 이번 구간에 줄이 없다. 쿠어 agent의 `Used`(분 단위)는 재시작(15:02:21Z) 뒤 15:03:00Z로 갱신됐다. 제 스트림 호출이 없던 15:04:00Z에도 다시 갱신돼 watch의 poll이 다시 붙은 것으로 판단했다 |

## 롤백
- 하지 않았다.
- 필요하면 `ssh shin@64.176.237.173 'bash /tmp/deploy-8b5d97cc.sh rollback'`를 실행한다. 태그 `knowslink-rollback:5e146356-relay-arrival001`을 `knowslink-relay`로 돌리고, 체크아웃을 `5e146356`으로 되돌린 뒤, relay만 `up`하고 같은 검사를 다시 돈다.
- mcp·DB·ingress·`.env`는 건드리지 않는다.

## 남긴 것
- 서버: `/tmp/deploy-8b5d97cc.sh`(롤백용), `/tmp/kl-used.sh`(읽기 전용 조회), 작업 폴더 `~/deploy/knowslink-state/arrival001-ops-20261207/`, 롤백 태그.
- 로컬 실행 로그: `.devtools/arrival-deploy-001.log`.
