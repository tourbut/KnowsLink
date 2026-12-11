---
title: SAR-DEPLOY-BETA-MCP-FIX-001-DEV 검증 보고
status: draft
updated: 2026-12-11
owner: dev
tasks: [SAR-DEPLOY-BETA-MCP-FIX-001-DEV]
summary: beta.sh up이 배포 중 mcp를 멈추지 않게 수정
---

# SAR-DEPLOY-BETA-MCP-FIX-001-DEV 검증 보고

## 원인

`up`의 `dc config --services | grep -qx mcp`다. `grep -q`는 첫 일치에서 끝나고, compose는 서비스마다 따로 쓰므로(strace로 6번 확인) 다음 쓰기에서 실패한다. `pipefail`이 그 실패를 조건의 거짓으로 만들어 `docker stop knowslink-mcp-1` 분기로 간다.

- Linux `docker:29-cli`(compose v5.8.1)에서 이 레포의 compose 파일로 1,600회 실행: 3회가 `PIPESTATUS=255 0`(compose 실패, grep은 mcp를 찾음). 나머지는 `0 0`이다.
- `config --services`의 출력 순서는 실행마다 다르다. 그래서 같은 배포 파일에서도 되다 안 되다 한다.
- 운영 서버에는 접속하지 않았다. 사고 당시의 종료코드는 확인하지 못했다.

## 검증

| 확인 | 결과 |
|---|---|
| `bash deploy/knowslink/test_beta_up.sh <고치기 전 beta.sh>` | 실패(rc 1): `stop knowslink-mcp-1` 뒤 `up relay` |
| `bash deploy/knowslink/test_beta_up.sh` (Git Bash, Linux 컨테이너) | 통과(rc 0). 다섯 경우: mcp 있음, 목록 실패, 빈 목록, mcp 없는 rollback, rollback `up` 실패 |
| 실제 compose로 빌드 중 mcp 관찰(빌드 20초짜리 임시 프로젝트, `up -d --build --wait relay mcp`) | 빌드 동안 옛 mcp가 계속 `running`, 빌드 뒤 새 컨테이너로 교체. 임시 컨테이너·이미지는 지웠다 |
| `bash -n` | 통과 |
| shellcheck | 설치돼 있지 않아 실행하지 않음 |

## 남은 것

`deploy`는 시작할 때 읽은 `beta.sh`의 함수로 끝까지 돈다. 서버에 있는 것은 고치기 전 판이므로 **다음 배포를 서버의 `beta.sh deploy`로 시작하면 이 수정이 적용되지 않는다.** 새 파일로 시작하는 명령을 ops-guide의 `/mcp` 중단 수정 항목에 적었다.
