---
id: handover-dev
title: SAR-DEPLOY-BETA-MCP-FIX-001-DEV — beta.sh up이 배포 중 mcp를 멈추지 않게 수정
status: draft
updated: 2026-12-11
owner: dev
summary: beta.sh up이 배포 중 mcp를 멈추지 않게 수정
key: SAR-DEPLOY-BETA-MCP-FIX-001-DEV
role: dev
goal: beta.sh up이 배포 중 mcp를 멈추지 않게 수정
base: c70c04fbcd8f8c307253f55dae030a2071c20c1e
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-DEPLOY-BETA-MCP-FIX-001-DEV — beta.sh가 mcp를 멈춘 문제

- 작성일: 2026-12-11
- From / To: coor → dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `deploy/knowslink/beta.sh`의 `up`(과 같은 패턴이 있으면 그곳), 시험(스크립트 단위 재현), ops-guide 한 줄. 쿠어 지시: 서명 키 교체 배포 전에 고친다.
- 추가 승인이 필요한 행위: 운영 서버 접속·배포, 기존 시험 기대 값 변경.
- 담당 / 워크트리 / 브랜치: KnowsLink / C:/Users/shin/orca/workspaces/KnowsLink/dev / fullops/dev
- 복귀: coor 터미널 term_954533e4-87fb-4300-9ed4-37874fa37860

## 현재 상황과 확인 근거

2026-12-11 운영 배포(`ops-guide.md` '메모리·파일·개인키 봉인 운영 배포 기록')에서 봉인 판 `beta.sh deploy 3bfb4191` 중 mcp 컨테이너가 03:20:38에 멈췄고(Exited 0, 재시작 정책 unless-stopped인데 수동 stop), relay 빌드가 끝날 때까지 `/mcp`가 약 3~4분 끊겼다. 앞선 읽기 판 배포에서는 mcp가 정상으로 다시 만들어졌다. 그 판과 봉인 판 사이에 compose·deploy 변경은 없다.

```bash
up() { # mcp joins only when this checkout defines it; an older checkout (rollback) stops a leftover one
  services=relay
  if dc config --services | grep -qx mcp; then services="relay mcp"; else docker stop knowslink-mcp-1 >/dev/null 2>&1 || true; fi
  dc up -d --build --wait $services; dc ps -a
}
```

추정 원인: `set -euo pipefail`에서 `grep -q`가 첫 일치에 끝나 `dc config`가 SIGPIPE로 실패하면 파이프라인이 실패해 else 분기(mcp stop)로 간다. 다른 원인(예: `dc config` 실패)도 함께 본다. 확정되지 않았으니 재현으로 확인한다.

## 해야 할 일

- [ ] 원인을 재현으로 확정한다(운영 접속 없이).
- [ ] mcp 존재 판단이 실패할 수 없게 고친다(예: 출력을 변수로 받은 뒤 비교). 판단 자체가 실패하면 mcp를 멈추지 않고 멈춘다(배포 중단).
- [ ] 빌드가 오래 걸리는 동안 mcp를 멈추지 않는지(빌드 뒤 교체) 확인한다.
- [ ] ops-guide에 고친 사실 한 줄.

## 완료 기준과 검증

- 증명: 재현 시험(고치기 전 실패, 뒤 통과), `bash -n`, shellcheck가 있으면 실행, `fullops lint --from origin/main` ERROR 0.
- 증거 문서: `fullops doc stamp --path tasks/SAR-DEPLOY-BETA-MCP-FIX-001-DEV/qa/report.md --task SAR-DEPLOY-BETA-MCP-FIX-001-DEV`.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음(다음 배포가 이 판을 쓴다).

## 완료 보고

브랜치 / SHA / 원인 / 고친 것 / 검증.
