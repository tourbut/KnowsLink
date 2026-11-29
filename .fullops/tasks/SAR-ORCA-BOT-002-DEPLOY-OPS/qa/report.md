---
title: SAR-ORCA-BOT-002-DEPLOY-OPS 검증 보고
status: review
updated: 2026-11-29
owner: ops
tasks: [SAR-ORCA-BOT-002-DEPLOY-OPS]
summary: ce50dd4c 운영 배포는 미실행이다. 운영 ssh가 auto mode 분류기에 거부됐다
---

# SAR-ORCA-BOT-002-DEPLOY-OPS 검증 보고

## 결과

**배포 미실행. 서버 변경 없음.** 백업·rollback 태그·verify·상태 확인도 모두 미실행이다. D12는 고치지 않았다(운영 제품은 `c284e81c` 기록 그대로).

- 거부: 이 worker의 `scp`+`ssh` 한 호출을 Claude Code auto mode 분류기가 거부했다(`[Destructive or Unwanted Actions]`). 재시도·우회하지 않았다.
- 요청: `ask` msg_d0231b878d45, `escalation` msg_692a48711205. coordinator는 답 없이 종료했다(msg_e69cb92e3232).

## 준비한 것

- 대상 `ce50dd4c8156c97ac57c1f60f4857751a036d9aa`, 직전 `c284e81c522dc5df528094ecd4f473942b1d4cd3`. origin/main `7074606b`와는 `.fullops/` 밖 차이가 없다.
- `c284e81c..origin/main`: `db/`·`deploy/`·`compose.yaml`·`Dockerfile`·`tunnel/` 변경 없음.
- 스크립트 [deploy-ce50dd4c.sh](deploy-ce50dd4c.sh), SHA256 `f2fae566aa35c63c9a2b551a797d38a979850d81a157f35c2d5e76b526b274cc`. `bash -n`만 통과했다. 상태 확인 SQL은 실행해 본 적이 없고, 변경 전에 한 번 먼저 돌도록 두었다.

## 이어서 하기(주인 실행)

ops 워크트리의 Git Bash에서 실행한다. 두 `sha256sum`이 위 값과 같아야 한다.

```bash
f=.fullops/tasks/SAR-ORCA-BOT-002-DEPLOY-OPS/qa/deploy-ce50dd4c.sh
sha256sum $f && scp $f shin@64.176.237.173:/tmp/ && ssh shin@64.176.237.173 'sha256sum /tmp/deploy-ce50dd4c.sh && bash /tmp/deploy-ce50dd4c.sh' 2>&1 | tee /d/workspace/KnowsLink/.devtools/deploy-ce50dd4c.log
```

출력을 받으면 이 보고에 절을 덧붙이고 D12를 갱신한다.

## rollback 주의

새 코드에서 routine을 해제하면 URL이 빈 항목이 남는다. 이전 코드 `c284e81c`는 그 항목에서 내 에이전트 화면이 깨진다(`w.URL[len(w.URL)-4:]`). 배포 검증이 끝나기 전에는 routine을 해제하지 않는다.
