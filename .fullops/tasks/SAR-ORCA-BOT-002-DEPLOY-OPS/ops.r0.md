---
id: handover-ops
title: SAR-ORCA-BOT-002-DEPLOY-OPS — ce50dd4c 운영 배포와 배포 뒤 읽기 전용 상태 확인
status: draft
updated: 2026-11-29
owner: ops
summary: ce50dd4c 운영 배포와 배포 뒤 읽기 전용 상태 확인
key: SAR-ORCA-BOT-002-DEPLOY-OPS
role: ops
goal: ce50dd4c 운영 배포와 배포 뒤 읽기 전용 상태 확인
base: 7074606bcfc393f0a7ab75e55804e6b613ce4e0a
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-ORCA-BOT-002-DEPLOY-OPS — ce50dd4c 운영 배포와 배포 뒤 읽기 전용 상태 확인

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채우고 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-11-29
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 사용자가 이 터미널 카드로 승인했다(D090 "ops 끝나면 배포", 2026-11-29). 승인된 일은 다음과 같다.
  - 순서: 백업 → rollback 태그 → 배포 → verify → 배포 뒤 읽기 전용 상태 확인. 실패하면 직전 배포 `c284e81c`로 되돌린다.
  - ops 브랜치 push(`fullops done`)도 승인됐다.
- 추가 승인이 필요한 행위: `.env`·Tunnel·DNS·방화벽·Redis 설정 변경, DB 마이그레이션, 데이터 정리. 생기면 멈추고 `ask`로 묻는다.
- 상위 의도: [SAR-ORCA-BOT-001](../../docs/planning/intents/SAR-ORCA-BOT-001.md)

## 현재 상황과 확인 근거

- 운영 서버는 Vultr `knowslink-relay-01`이고 `c284e81c`가 돌고 있다(SAR-GROK-WAKE-DEPLOY-001-OPS). routine 실제 알림 1회는 확인됐다(11-29 01:26 KST).
- 배포 대상은 지금 origin/main이다. 제품 변경은 SAR-ORCA-BOT-002-DEV(`05554d04`, ce50dd4c 병합) 하나다. 나머지 커밋은 `.fullops/` 기록뿐이다.
  - `orca.answer.v1` 선택 필드 `choice`를 받는다.
  - 원격 도구 설명을 고쳤다.
  - routine 시간당 카운터를 재등록 뒤에도 유지한다.
  - lease가 만료되면 중복 POST를 하지 않는다.
- lead가 `c284e81c..origin/main`을 확인했다. `db/`·`deploy/`·`compose.yaml`·`Dockerfile`·`tunnel/` 변경이 없고 새 env도 없다. 배포 전에 직접 다시 확인한다.
- auto mode 분류기는 ops의 운영 ssh를 두 번 거부했다. 이번에도 거부되면 lead가 주인에게 직접 실행을 받는다.

## 적용 기준과 예외

- D12 운영 절차와 공통 보안 규칙을 따른다. URL·key·본문·secret 값은 출력하지 않는다. 키 이름, 수, 시각, 불리언만 출력한다.

## 먼저 읽을 문서

- `.fullops/guide/roles/ops.md`
- `.fullops/tasks/SAR-GROK-WAKE-DEPLOY-001-OPS/qa/report.md`, `deploy-c284e81c.sh`, `state-check.sh`
  - 같은 절차에서 대상 SHA와 직전 SHA만 바꾼다.

## 해야 할 일과 파일 소유권

- [ ] 배포 스크립트 하나를 만든다. 배포 전 점검, 백업, rollback 태그, `beta.sh deploy`, verify(`local`·`public`·`redis`)를 하고, 끝에 배포 뒤 읽기 전용 상태 확인을 붙인다. 상태 확인은 지난 보고의 미확인 항목이다.
  - agent 2개와 grant 3개가 그대로인지
  - routine 등록 1건과 그 key가 봉인 형식인지(값은 출력하지 않는다)
  - LastOK, Count, Broken
  - Events 평문 secret 0건
- [ ] ssh로 서버 `/tmp/`에 올려 실행해 본다. 분류기가 거부하면 실행하지 않는다. 스크립트 경로와 sha256을 `ask`로 lead에 보내고, 주인 실행 출력을 받아 이어 간다.
- [ ] qa 보고를 쓴다. 대상 SHA, 백업 해시, verify 발췌, relay error 줄 수, 상태 확인 결과를 넣는다. lite 기준 40줄 안에 맞춘다. D12에 이번 배포 절을 짧게 더한다.

## 완료 기준과 검증

- `tasks/SAR-ORCA-BOT-002-DEPLOY-OPS/qa/report.md`에 위 항목이 있다.
- 실패하면 `c284e81c`로 되돌린 기록이 있다.

### UI 작업의 디자인 기준과 검증

해당 없음.

## 갱신할 산출물

- D12

## 기대 산출물

- 배포 스크립트, qa 보고, D12

## 제약·협업·후속

- 범위 밖: 코드 수정. 실제 decision → answer 확인은 배포 뒤 쿠어가 한다. Dots 관련 확인은 하지 않는다(주인 결정 2026-11-29).

## 완료 보고

`fullops done`을 실행하고 그 출력 한 줄을 worker_done 본문으로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.
