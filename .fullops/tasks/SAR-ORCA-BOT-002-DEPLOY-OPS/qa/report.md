---
title: SAR-ORCA-BOT-002-DEPLOY-OPS 검증 보고
status: review
updated: 2026-11-30
owner: ops
tasks: [SAR-ORCA-BOT-002-DEPLOY-OPS]
summary: ce50dd4c를 운영에 배포해 verify와 배포 전후 상태 확인을 마쳤다. 복귀는 없다
---

# SAR-ORCA-BOT-002-DEPLOY-OPS 검증 보고

## 결과

**배포 완료, 복귀 없음.** 주인이 lead 터미널에서 스크립트를 직접 실행했고(D091) `exit=0`이다. 실행 전 로컬·서버 sha256 대조는 lead 보고다. ops는 서버에 접속하지 않았다.

| 항목 | 값 |
|---|---|
| 대상 / 직전 | `ce50dd4c8156c97ac57c1f60f4857751a036d9aa` / `c284e81c522dc5df528094ecd4f473942b1d4cd3` |
| 스크립트 | [deploy-ce50dd4c.sh](deploy-ce50dd4c.sh), SHA256 `f2fae566aa35c63c9a2b551a797d38a979850d81a157f35c2d5e76b526b274cc` |
| 백업(수동, 배포 전) | `c284e81c-20261130T120838Z.dump`, 0600, 11945 bytes, SHA256 `69d51e58e2c02d5f4169051bf98629180ae729901edb769ca56be01ebad35881` |
| 백업(`beta.sh deploy`) | `c284e81c-20261130T120840Z.dump`, 0600, 11944 bytes, SHA256 `0a68877d2a996ff7e94ed4e58eccad179aa7bd663c23c13e305f6eb9c3aa961d` |
| rollback 태그 | `knowslink-rollback:c284e81c-{relay,migrate}-orcabot002` = `sha256:85f75bcc…68d8d`, `sha256:8fe4eacc…58f74` |
| verify local | `local checks ok`: health 200, unknown 404, owner/api 401, loopback relay, private Postgres, 0600/0700 |
| verify public / redis | 인증 없는 요청 5건 모두 404 / 1.5 MiB of 128 MiB(1%) |
| relay | 2026/11/30 12:11:29 기동(`events webhook configured=true`), healthy, `relay_error_lines=0`, restart 0(기동 직후 값) |
| 배포 확인 | `head=ce50dd4c…`, `binary_has_choice_description=1`, `.env` 0600 514 bytes(전후 동일) |

## 배포 뒤 읽기 전용 상태 확인

배포 전(12:08:37Z)과 후(12:11:36Z) 출력이 같다.

- 지정한 agent 2개 모두 `revoked=false`. grant 3개(`orca.answer.v1`·`orca.decision.v1`·`orca.task.v1`), 만료 2026-12-28.
- routine: total 1, registered 1, key sealed 1, plain 0, broken 0. LastOK `2026-11-29T12:17:45Z`, Count 1, Broken false.
- Events: subscriptions 0, 상태 안 `"whsec_` 문자열 0.

## 근거와 이력

- 원본 로그(커밋 안 함): 메인 체크아웃 `.devtools/deploy-ce50dd4c.log`, SHA256 `bb6540c6834f2201cbfd3b5e92b54304a479787dc4a95b63af47f69215c0f435`.
- 2026-11-29 첫 시도: worker의 `scp`+`ssh`를 auto mode 분류기가 거부해 서버 변경 없이 멈췄다. 재시도·우회하지 않았다.

## 미확인과 rollback

- 배포 뒤 새 routine 알림과 실제 decision → answer(`choice`)는 확인하지 않았다. 후자는 배포 뒤 lead 몫이다.
- rollback(미실행): 서버에서 `bash /home/shin/deploy/knowslink/deploy/knowslink/beta.sh deploy c284e81c522dc5df528094ecd4f473942b1d4cd3`.
- 주의: 새 코드에서 routine을 해제하면 URL이 빈 항목이 남는다. `c284e81c`는 그 항목에서 내 에이전트 화면이 깨진다. 해제한 뒤에는 이 rollback을 그대로 쓰지 않는다.
