---
title: SAR-GRANT-UX-DEPLOY-001-OPS 배포 준비 보고
status: review
updated: 2026-12-01
owner: ops
tasks: [SAR-GRANT-UX-DEPLOY-001-OPS]
summary: a3778848 묶음 배포 스크립트와 sha256을 준비했다. 로컬 integration 2건 실패(기존 1·낡은 단언 1)와 롤백 확인 통과를 적는다. 운영 접속·실행은 하지 않았다
---

# SAR-GRANT-UX-DEPLOY-001-OPS 배포 준비 보고

ops는 서버에 접속하지 않았다. 실행은 주인이 한다(D098).

## 대상
- 대상 `a377884880fac569f66bca971140d7253fef0e0e`(dispatch 때 origin/main), 직전 운영 `ce50dd4c8156c97ac57c1f60f4857751a036d9aa`.
- `ce50dd4c..a3778848`: `db`·`deploy`·`compose.yaml`·`Dockerfile`·`tunnel`·env 변경 0. 코드는 `internal/relay`만, 나머지는 문서.
- 이후 origin/main은 `268917b9`로 갔으나 `.fullops` 밖 변경 0. 대상은 그대로다.

## integration(격리 Postgres 17·Redis 8, migration 후 `go test -tags=integration -count=1 ./internal/relay/`)
**2건 실패.** 코드 수정은 범위 밖이라 멈추고 보고했고 lead가 "보고 후 진행"으로 정했다. 테스트 수정은 lead가 별도 dev 과제로 둔다.
1. `TestConnectionResumeAndCodeTail/choices_follow_host_table…`: `connect_guide_integration_test.go:99`가 `<code>/knowslink-session on</code>`을 단언한다. `e2dc040c`(웹 문구 MCP 중심)가 문구를 바꿨고 단위 테스트 `autosetup_guide_test.go`만 갱신됐다. 낡은 단언, 이 묶음에서 새로 생김, 제품 결함 아님.
2. `TestSharedMessageCapacityHTTP`: `public_messages_integration_test.go:307` seed 99건 ingest가 `capacity`. Redis를 비운 단독 실행에도, `ce50dd4c` 트리에서도 실패한다. 묶음 이전부터 있던 실패이며 원인은 조사하지 않았다.
- `TestPublicNodeProcesses`는 `adapters/dist`가 필요해 dist 없는 스냅샷에서는 실패한다. 워크트리(dist 있음)에서 통과했고 최종 실행은 워크트리에서 했다. 나머지는 모두 통과.
- 로그(커밋 안 함): 메인 체크아웃 `.devtools/sar-grant-ux-deploy-001/integration2.log`.

## 롤백 확인(로컬 Docker, 같은 DB, 합성 상태: 에이전트 3·grant 3)
대상 이미지로 기동해 인증 요청 1건으로 `Used`를 기록시킨 뒤 같은 DB를 `ce50dd4c` 이미지로 되돌렸다.

| 단계 | healthz | 오류 로그 | 인증 `/v1/text/pull` | agents / grants / `Used` |
|---|---|---|---|---|
| 시드 | - | - | - | 3 / 3 / 0 |
| a3778848 | 200 | 0 | 200 | 3 / 3 / 1 |
| ce50dd4c(롤백) | 200 | 0 | 200 | 3 / 3 / 0 |

- 옛 버전은 모르는 `Used`를 무시하고 기동하며 첫 쓰기에 지운다(마지막 사용 표시만 사라짐). `Used`가 든 상태에서 옛 코드의 "내 에이전트" 화면은 200, 에이전트 둘 다 표시.
- 이번 시험에 routine은 없었다. 기존 주의 그대로, 새 코드에서 routine을 해제해 URL이 빈 항목이 남으면 옛 코드의 내 에이전트 화면이 깨지므로 해제 뒤에는 rollback을 쓰지 않는다.
- 컨테이너·볼륨·네트워크·이미지는 시험 직후 삭제했다.

## 스크립트
- [deploy-a3778848.sh](deploy-a3778848.sh) SHA256 `26d61de279f2013e409a6e85fd292f28fa60af300fd5cc94d5003634be5cfd2c`
- 지난 `deploy-ce50dd4c.sh`와 차이: SHA·rollback 태그(`knowslink-rollback:ce50dd4c-{relay,migrate}-grantux001`), 상태 확인에 `used_recorded`·에이전트 수·철회 수 추가, 바이너리 표지 문구 `이 연결 요청을 직접 시작한 경우에만 이어 쓰세요`(새 바이너리 2회·옛 0회), 끝에 롤백 한 줄 주석.
- 검증: `bash -n` 통과. 상태 확인 SQL은 임시 Postgres에서 시드 상태로 실행해 통과(값·URL·key 미출력).

## 주인 실행(lead 터미널, 지난번과 같은 방식)
`scp .fullops/tasks/SAR-GRANT-UX-DEPLOY-001-OPS/qa/deploy-a3778848.sh shin@64.176.237.173:/tmp/ && ssh shin@64.176.237.173 'sha256sum /tmp/deploy-a3778848.sh && bash /tmp/deploy-a3778848.sh'`
실행 전 서버 sha256이 위 값과 같은지 대조한다.

## 미확인
- 실제 Google·원격 동의 흐름, 배포 뒤 routine 알림·decision→answer는 배포 뒤 쿠어 확인.

## 배포 결과(2026-12-01, lead 기록)
D101 주인 승인, 쿠어가 실행(msg_5bb547b835f1). 서버 sha256 일치, exit 0. 원본 출력: 메인 체크아웃 `.devtools/d101-deploy-output.txt`(커밋 안 함).
- 백업 `ce50dd4c-20261201T133332Z.dump`(0600, 13107B, `f027e7e4…0367`), `…133334Z.dump`(13108B, `ef741b4c…e3d9`). rollback 태그 relay `sha256:e73fe258…`, migrate `sha256:8d1fd8a8…`.
- local checks ok, 인증 없는 공개 요청 404, redis 1%, relay healthy·restart 0·error 줄 0, `binary_has_reattach_warning=2`, `.env` 0600 514B(전후 동일).
- 상태 전후 동일: agents 32(철회 1), 지정 agent 2개 live, grant 3개(만료 2026-12-28), routine 1 sealed·broken 0, subscriptions 0, whsec 평문 0. 차이는 쿠어 agent `used_recorded` false→true(새 마지막 사용 기록, 예상대로).

### 배포 뒤 확인
| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay(knowslink-relay-01) | 배포본 | a377884880fac569f66bca971140d7253fef0e0e | healthy, verify 통과 |
| Grok Bot·Claude·Orca 원격 MCP | 설치본(원격 연결) | 변경 없음(재연결 불필요) | 쿠어 수동 확인 대기 |
