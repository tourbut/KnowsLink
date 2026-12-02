---
title: SAR-MCP-RUST-DEPLOY-001-OPS 배포 준비 보고
status: review
updated: 2026-12-02
owner: ops
tasks: [SAR-MCP-RUST-DEPLOY-001-OPS]
summary: Rust mcp 서비스 분리 배포 스크립트와 sha256을 준비했다. 로컬 Docker로 Rust 대상 시험과 롤백을 확인했다. 운영 접속·실행은 하지 않았다
---

# SAR-MCP-RUST-DEPLOY-001-OPS 배포 준비 보고

ops는 서버에 접속하지 않았다. 실행은 주인이 한다.

## 대상
- 대상 `20513fa515d47d3f4d4f492ab233fb8948221fc4`(`fullops/ops`, origin/main `ac80863c`(Dots 정리 `d444693` 포함)에 `beta.sh up`·`verify.py` 변경 커밋 `d3d90fae`를 합친 병합 커밋). 직전 운영 `a377884880fac569f66bca971140d7253fef0e0e`. lead 병합·푸시 뒤 origin에 있어야 서버가 가져간다. squash·rebase하지 않는다.
- `a3778848..대상` 인프라 변경 17개(compose 2, public-ingress.yml, test_public_config.sh, beta.sh, verify.py, `mcp/` 10). `db`·Dockerfile·go.mod·go.sum 0이라 migration 없음. 스크립트가 이 목록과 정확히 대조한다.

## 결정
- **ingress:** 운영 Tunnel은 서버 로컬 `tunnel/config.yml`(D12)이라 스크립트가 반영한다. 대시보드 단계 없음. live의 relay 규칙이 옛 repo 규칙과 같을 때만 `/mcp` 규칙을 그 앞에 끼우고, 후보를 `ingress validate`·`ingress rule`로 확인한 뒤 교체·재시작한다. 터널 연결 4개나 공개 `/mcp` 시험이 실패하면 백업으로 즉시 복원한다.
- **beta.sh:** `up`이 compose에 `mcp`가 있으면 `relay mcp`를, 없으면 relay만 올리며 남은 `knowslink-mcp-1`을 멈춘다(rollback 겸용). 서버의 첫 `deploy`는 옛 `beta.sh`라 relay만 올리므로 스크립트가 새 `up`을 한 번 더 부른다.
- **verify.py:** `mcp [포트]`(401+Bearer challenge, `-32022`), `mcp-network`(healthy·nonroot·제한, ingress 망에서 `:8081` 안 닿음, mcp-internal 망에서만 닿음), `mcp-public`. `local`은 mcp가 있으면 게시 포트 2개를 허용한다.
- 비밀 `KNOWSLINK_MCP_INTERNAL_SECRET`은 서버에서 `openssl rand -hex 32`로 만들어 0600 `.env`에 없을 때만 더한다(길이·줄 수만 출력).

## 로컬 Docker 검증(합성 DB, 끝난 뒤 이 과제 자원만 삭제)
```text
Rust(8090): mcp http://127.0.0.1:8090 no token -> 401 + Bearer challenge, unsupported version -> 400 -32022
Rust 망:    mcp network ok: healthy, nonroot, limits; internal listener reachable on mcp-internal only
롤백 뒤 Go(8080): mcp http://127.0.0.1:8080 no token -> 401 + Bearer challenge, unsupported version -> 400 -32022
롤백 뒤:    relay 로그 "internal mcp listener" 0, knowslink-mcp-1 Exited(0), healthz 200
```
- 흐름: 옛 트리 up → 옛 beta.sh로 새 트리 relay만 → 새 `beta.sh up`으로 mcp(Rust 빌드 로컬 약 1분 반) → 시험 → 새 `up`을 옛 트리에 적용(롤백). ingress는 live 모양을 흉내 내 후보를 만들고 고정 cloudflared 2026.9.1로 확인했다(`/mcp`→mcp:8090 rule #0, `/mcp/x`·`/healthz`·`/owner` 404, 나머지 relay).
- 못 한 것: 서버에서 전체 스크립트 실행, `verify.py local`의 `ss` 부분(Windows), 실제 live config 모양(불일치면 스크립트가 변경 전에 멈춤), 서버 Rust 빌드 시간·메모리.

## 스크립트·실행
- [deploy-20513fa5.sh](deploy-20513fa5.sh) SHA256 `d59c8ba16812c8819b3b12067367ffde40d1c09ebd277aca306de857ec948000`. `bash -n` 통과.
- 주인 실행: `scp .fullops/tasks/SAR-MCP-RUST-DEPLOY-001-OPS/qa/deploy-20513fa5.sh shin@64.176.237.173:/tmp/ && ssh shin@64.176.237.173 'sha256sum /tmp/deploy-20513fa5.sh && bash /tmp/deploy-20513fa5.sh'`. 실행 전 서버 sha256 대조. 손 단계 없음(ingress·비밀 모두 스크립트).
- 롤백(서버, 순서대로): `cp -p /home/shin/deploy/knowslink-state/mcprust001-ops-20261202/config.yml.pre-mcprust001 /home/shin/deploy/knowslink-state/tunnel/config.yml && docker restart knowslink-cloudflared-1` → `docker stop knowslink-mcp-1` → relay까지 필요할 때만 `bash /home/shin/deploy/knowslink/deploy/knowslink/beta.sh deploy a377884880fac569f66bca971140d7253fef0e0e`. relay `/mcp`는 그대로라 재연결·토큰 재발급 없음.
- 위험: 서버에서 Rust를 컴파일한다(실패해도 relay는 새 코드로 서 있고 `/mcp`는 Go가 처리). 배포 뒤 쿠어 실왕복은 아직이다.

### 2026-12-02 사전 점검 정렬 수정

첫 실행이 사전 점검에서 멈췄다(서버 변경 없음). 서버 `sort` 로케일이 `mcp/.dockerignore`를 다른 자리에 놓아 같은 17개 파일 목록이 다르다고 판정했다. 비교 쪽을 `LC_ALL=C sort`로 고정했다(1줄). 로컬에서 a3778848..20513fa5 목록이 기대 목록과 같음을 다시 확인했다. 새 SHA256 `ededa17e9915fa8708dde53125949235ebc212fd37f7723146a24074b681604e` (이후 대체됨).

### 2026-12-02 cloudflared 경로 수정

두 번째 실행은 사전 점검의 `test -x` cloudflared에서 멈췄다(서버 변경 없음, 빈 작업 폴더는 쿠어가 지움). 서버에는 cloudflared 실행 파일이 없고 컨테이너 `knowslink-cloudflared-1`로만 돈다. 그래서 ingress 후보 검증을 실행 중인 그 컨테이너의 이미지로 바꿨다: `docker run --rm --network none --user <shin> -v <작업 폴더>:/w:ro <같은 이미지> tunnel --config /w/config.candidate.yml ingress validate|rule`. 로컬에서 같은 이미지(cloudflared 2026.9.1)로 후보 파일의 validate OK, /mcp가 mcp:8090으로 가는 것을 확인했다. 실패 지점마다 `ERROR: line N exited rc: <명령>` 문구가 나오게 했다(ERR trap과 errtrace; 명령 글자만 나오고 값은 펼치지 않는다). 후보 검사 3개와 작업 폴더·live 읽기에도 따로 문구를 붙였다. 새 SHA256 `d59c8ba16812c8819b3b12067367ffde40d1c09ebd277aca306de857ec948000`.

### 2026-12-02 배포 결과(D102)

주인 승인, 쿠어 실행. 서버 sha256 `d59c8ba1…948000` 일치, 종료 코드 0. 출력 전체는 메인 체크아웃 `.devtools/d102-deploy-output.txt`(커밋 안 함).

#### 배포 뒤 확인

| 항목 | 결과 |
|---|---|
| 운영 head | 20513fa5 |
| relay·mcp | healthy, 재시작 0, 오류 줄 0, 내부 mcp 리스너 true |
| mcp 이미지·사용자 | sha256:359474eb…d3b9, 65532:65532 |
| 내부 비밀 | 새로 생성(64자, 값 출력 없음) |
| 백업 | a3778848-20261201T232429Z.dump, a3778848-20261201T232431Z.dump(모두 0600) + rollback 태그 |
| ingress | 백업 뒤 /mcp 규칙만 추가, cloudflared 재시작, 연결 4개 등록, 후보 경로 8개 기대대로 |
| 공개 /mcp | 401+Bearer, -32022 확인 |
| 상태 전후 | 같음(agents 31/revoked 0, routines 1 sealed) |
| 쿠어 실왕복(Grok Bot·Claude·Orca), Dots 안내 사라짐 | Dots 선택지·이전 방식 블록 없음 확인(2026-12-02). 원격 MCP 왕복은 다음 실사용 때 쿠어 확인 |

D101 직후 agents 32/revoked 1이 이번 배포 전 31/0이 된 것은 정리 기능이다. 철회된 에이전트는 철회 24시간 뒤 지워진다(`internal/relay/connections.go`의 `revokedRetention = 24h`, 332행).

롤백(서버, 순서대로): ingress 백업 `mcprust001-ops-20261202/config.yml.pre-mcprust001` 복원 + cloudflared 재시작 → `docker stop knowslink-mcp-1` → 필요할 때만 relay를 a3778848로.
