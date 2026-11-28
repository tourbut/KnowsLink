---
id: handover-ops
title: SAR-GROK-WAKE-DEPLOY-001-OPS — c284e81c를 운영에 배포하고 routine 등록 화면과 기존 연결을 확인한다
status: approved
updated: 2026-11-29
owner: ops
summary: c284e81c를 운영에 배포하고 routine 등록 화면과 기존 연결을 확인한다
key: SAR-GROK-WAKE-DEPLOY-001-OPS
role: ops
goal: c284e81c를 운영에 배포하고 routine 등록 화면과 기존 연결을 확인한다
base: c284e81c522dc5df528094ecd4f473942b1d4cd3
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-GROK-WAKE-DEPLOY-001-OPS — c284e81c를 운영에 배포하고 routine 등록 화면과 기존 연결을 확인한다

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채우고 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-11-29
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 사용자가 이 터미널 질문 카드로 승인했다("지금 배포", 2026-11-28). 순서는 백업 → `c284e81c` 배포 → verify이고, 실패하면 직전 배포 `65a752fe`로 되돌린다. ops 브랜치 push(`fullops done`)도 승인됐다.
- 추가 승인이 필요한 행위: `.env`·Tunnel·DNS·방화벽·Redis 설정 변경, DB 마이그레이션, 데이터 정리. 생기면 멈추고 `ask`로 묻는다.
- 상위 의도: 없음

## 현재 상황과 확인 근거

- 운영 서버는 Vultr `knowslink-relay-01`이고 `65a752fe`가 돌고 있다(SAR-EVENTS-DEPLOY-001-OPS). `KNOWSLINK_SEAL_KEY`는 이미 들어가 있다.
- 배포 대상 `c284e81c`(origin/main)에는 SAR-GROK-WAKE-002-DEV가 들어 있다. relay가 메시지 도착 때 주인이 등록한 Grok Bot routine webhook을 부르는 기능과 웹 등록 화면이다. 리뷰는 accept였다.
- lead가 확인한 `65a752fe..c284e81c` 범위: `db/`·`deploy/`·`compose.yaml`·`Dockerfile`·`tunnel/` 변경 없음, 새 env 없음. 배포 전에 직접 다시 확인한다.

## 적용 기준과 예외

- D12 운영 절차와 공통 보안 규칙을 따른다. SSH 스크립트는 파일로 올려 실행하고, 서버 명령은 Bash 도구로 실행한다.

## 먼저 읽을 문서

- `.fullops/guide/roles/ops.md`
- `.fullops/tasks/SAR-EVENTS-DEPLOY-001-OPS/qa/report.md`와 그 배포 스크립트. 같은 절차에서 대상 SHA만 바꿔 쓴다.
- D12의 SAR-GROK-WAKE-002-DEV 절(운영 확인 항목)

## 해야 할 일과 파일 소유권

- [ ] 배포 전 `beta.sh backup`을 하고 rollback 태그를 만든다. 해시를 기록한다.
- [ ] `c284e81c`을 배포한다. `verify.py local`·`public`(redis 포함)이 통과하고 relay error가 0줄인지 확인한다.
- [ ] 기동 로그에서 routine wake가 켜졌다는 줄을 확인한다(D12에 적힌 줄). seal 키가 있으니 켜져야 한다.
- [ ] 운영 읽기 전용으로 두 가지를 확인한다. 쿠어·Grok Bot agent와 grant 3개가 그대로인지, routine 등록이 0건인지(배포 직후 기준).
- [ ] 평문 secret 0건을 다시 확인한다(SAR-EVENTS-DEPLOY-001-OPS 보고의 미확인 항목). 절차는 그 보고서에 있다.
- [ ] D12에 이번 배포 절을 짧게 더한다.

## 완료 기준과 검증

- `tasks/SAR-GROK-WAKE-DEPLOY-001-OPS/qa/report.md`에 다음을 적는다:
  - 배포 SHA와 백업 해시
  - verify 발췌
  - 기동 로그 줄
  - agent·grant 상태와 routine 등록 수
  - 평문 0건 결과
- 실패하면 `65a752fe`로 되돌린다.

### UI 작업의 디자인 기준과 검증

해당 없음.

## 갱신할 산출물

- D12

## 기대 산출물

- qa 보고, D12

## 제약·협업·후속

- 범위 밖: 웹에서 routine 등록과 실제 알림 확인(주인 단계, lead가 쿠어를 거쳐 요청), 코드 수정

## 완료 보고

`fullops done`을 실행하고 그 출력 한 줄을 worker_done 본문으로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.
