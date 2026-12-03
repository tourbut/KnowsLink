---
id: handover-ops
title: "SAR-RECV-SENDER-NAME-DEPLOY-001-OPS — D106 자동 롤백 수정: 공개 ingress에 /v1/contacts 목록 경로 추가"
status: draft
updated: 2026-12-03
owner: ops
summary: "D106 자동 롤백 수정: 공개 ingress에 /v1/contacts 목록 경로 추가"
key: SAR-RECV-SENDER-NAME-DEPLOY-001-OPS
role: ops
goal: "D106 자동 롤백 수정: 공개 ingress에 /v1/contacts 목록 경로 추가"
base: c382bf769ea8dfade99a47139557377ccb21458d
route: direct
from: lead
round: 1
budget: 2
test_level: lite
parallel: on
---
# SAR-RECV-SENDER-NAME-DEPLOY-001-OPS — D106 자동 롤백 수정: 공개 ingress에 /v1/contacts 목록 경로 추가

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-03
- From / To: lead(coor) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 배포 스크립트 r2 작성, `deploy/knowslink/tunnel/public-ingress.yml`에 경로 한 개 추가, 로컬 검증, sha256, qa 보고, 역할 브랜치 커밋.
- 추가 승인이 필요한 행위: 운영 서버 접속·실행(ssh·scp 포함). ingress 변경을 운영에 반영하는 것도 승인 대상이므로, lead가 D106 재요청에 함께 넣는다.

## 현재 상황과 확인 근거

- D106 실행(쿠어 msg_76d20f25923a): 서버 sha256 일치. 576초 뒤 `verify failed: /v1/contacts?names=1 public without token: 404`. 스크립트가 relay·mcp를 자동 롤백했다. 롤백 뒤 head d54a1082, 검사 통과, 공개 /mcp GET 405. 출력 전문: `D:/workspace/KnowsLink/.devtools/d106-deploy-output.txt`(값 출력 금지).
- 원인(lead 확인): `public-ingress.yml` 17행 정규식에 `/v1/contacts/[a-z][a-z0-9_:-]*`(단건)만 있고 목록 `/v1/contacts`는 없다. 그래서 새 로컬 adapter의 `contacts()`(`GET /v1/contacts?names=1`)도 운영 공개 주소에서는 404가 난다. 검사 기대값이 틀린 것이 아니라 기능이 실제로 막혀 있었다.
- ingress 변경과 반영 방식의 본: `.fullops/tasks/SAR-WEB-ASTRYX-DEPLOY-001-OPS/qa/deploy-cb5ad3be.sh`(ingress 규칙 추가와 cloudflared 검증 `cf()`).

## 해야 할 일과 파일 소유권

- [ ] `public-ingress.yml`의 공개 경로에 `/v1/contacts`(목록, 정확히 그 경로만)를 더한다. 쿼리는 경로 매칭에 들어가지 않는다는 근거를 적는다. 다른 경로는 넓히지 않는다.
- [ ] 이 경로의 인증을 확인한다. 토큰이 없으면 401이어야 하고, 남의 contacts를 볼 수 없어야 한다(`internal/relay/http.go` 127행 근처). 확인한 근거를 보고한다.
- [ ] 배포 스크립트 `qa/deploy-a55cc2c7-r2.sh`: 첫 실행이 남긴 백업·롤백 태그·작업 폴더와 충돌하지 않게 한다. ingress 반영은 D103 방식으로 하고 `cf()`로 검증한다. 공개 `/v1/contacts?names=1` 무토큰 401을 확인하고, 실패하면 ingress까지 롤백한다. 대상 SHA는 이 수정이 병합된 origin/main으로 하고, 변경 목록 대조를 갱신한다.
- [ ] 로컬 검증(가능한 범위): 정규식 매칭 시험(목록·단건 통과, `/v1/contactsX`·`/v1/contacts/` 등 거부), `bash -n`, LF, sha256. 이번에 만든 Docker 자원만 지운다.
- [ ] qa 보고 갱신(40줄 안), D12 한 줄.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
