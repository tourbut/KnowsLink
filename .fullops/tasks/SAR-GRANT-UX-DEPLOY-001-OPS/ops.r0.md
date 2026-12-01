---
id: handover-ops
title: SAR-GRANT-UX-DEPLOY-001-OPS — 묶음 배포 스크립트·sha256·DB 통합 테스트·롤백 확인을 준비한다(실행은 주인)
status: draft
updated: 2026-12-01
owner: ops
summary: 묶음 배포 스크립트·sha256·DB 통합 테스트·롤백 확인을 준비한다(실행은 주인)
key: SAR-GRANT-UX-DEPLOY-001-OPS
role: ops
goal: 묶음 배포 스크립트·sha256·DB 통합 테스트·롤백 확인을 준비한다(실행은 주인)
base: a377884880fac569f66bca971140d7253fef0e0e
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-GRANT-UX-DEPLOY-001-OPS — 묶음 배포 스크립트·sha256·DB 통합 테스트·롤백 확인을 준비한다(실행은 주인)


현재 과제는 이 역할 인박스에서 관리한다. 끝나면 완료 보고를 채우고 `fullops done` → `worker_done` 한 번(2.4.0: done은 역할 브랜치를 push하지 않는다).

- 작성일: 2026-12-01
- From / To: lead(coor) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: D098 "배포 준비"(쿠어 중계 msg_f62dcd193a8b). 스크립트 작성, 운영 밖 검증(문법·dry-run), 로컬 Docker DB 통합 테스트, sha256 계산, 역할 브랜치 커밋.
- 추가 승인이 필요한 행위: **운영 서버 접속·실행 일체(ssh·scp 포함)**. 실행은 주인이 직접 한다. `.env`·Tunnel·DNS·방화벽·Redis 설정 변경, DB 마이그레이션, 데이터 정리.
- 상위 의도: 없음(묶음 배포)

## 현재 상황과 확인 근거

- 운영: Vultr `knowslink-relay-01`, `ce50dd4c` 가동(SAR-ORCA-BOT-002-DEPLOY-OPS).
- 대상: dispatch 때의 origin/main(기준 SHA는 front matter `base`). 제품 변경은 ① grant 화면 개선 ② 이어 쓰기(보안 리뷰 accept 2회) ③ MCP 전용 웹 문구 ko·en ④ README 2회 ⑤ 원격 키 교체(9c738cc6, 리뷰 accept).
- lead 확인: `ce50dd4c..c803764c` 코드 23파일 `internal/relay`만, `db/`·`deploy/`·`compose.yaml`·`Dockerfile`·tunnel·env 변경 없음. 배포 전 대상 SHA로 다시 확인한다.
- 상태 JSON에 새 필드 `Used`(omitzero)가 쓰인다. `store.go:181`은 일반 `json.Unmarshal`이라 옛 버전도 모르는 필드를 무시한다(lead가 읽음). 롤백 확인 항목으로 실제 시험한다.

## 적용 기준과 예외

- D12 운영 절차, 공통 보안 규칙. URL·key·본문·secret 값은 출력하지 않는다. 키 이름·수·시각·불리언만.

## 먼저 읽을 문서

- `.fullops/guide/roles/ops.md`
- `.fullops/tasks/SAR-ORCA-BOT-002-DEPLOY-OPS/qa/report.md`, `qa/deploy-ce50dd4c.sh`(같은 절차에서 대상·직전 SHA만 바꾼다)

## 해야 할 일과 파일 소유권

- [ ] 대상 SHA 확정, `ce50dd4c..대상`에서 db·deploy·compose·Dockerfile·tunnel·env 무변경 재확인.
- [ ] 로컬 Docker로 DB 통합 테스트(`scripts/make.py` 의 integration 계열 또는 지난번 쓴 명령) 실행. 특히 문구를 단언하는 테스트. 실패하면 멈추고 보고.
- [ ] 롤백 확인: 로컬 Docker에서 대상 이미지로 상태를 만들고(Used 기록 포함) `ce50dd4c` 이미지로 되돌려 기동·health·내 에이전트 목록이 깨지지 않는지 본다.
- [ ] 배포 스크립트 `qa/deploy-<대상8자>.sh`: 배포 전 점검 → 수동 백업 → rollback 태그 → `beta.sh deploy <대상>` → verify(local·public·redis) → 배포 뒤 읽기 전용 상태 확인(agent 수·revoked, grant 3개·만료, routine 봉인, Events 평문 secret 0). 끝에 롤백 명령 한 줄을 주석으로.
- [ ] `bash -n` 문법 검사, sha256 계산.
- [ ] qa 보고(40줄 안): 대상 SHA, 통합 테스트 결과, 롤백 확인 결과, 스크립트 경로·sha256, 주인 실행 명령 한 줄(서버에 올리는 방법 포함).

## 완료 기준과 검증

- `tasks/SAR-GRANT-UX-DEPLOY-001-OPS/qa/report.md`와 스크립트가 커밋되어 있다. 통합 테스트·롤백 확인 결과 발췌(최대 5줄)를 완료 보고에 붙인다.
- `fullops lint --from <base>` 통과.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

스크립트를 쓰고 운영 밖 검증까지만 한다. 스크립트 경로와 sha256을 완료 보고에 적는다. lead가 병합 뒤 sha256을 대조하고 쿠어를 거쳐 주인에게 실행을 맡긴다.

#### 배포 뒤 확인

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay | 배포본 | 대상 SHA(스크립트가 출력) | 주인 실행 뒤 채움 |
| Grok Bot·Claude·Orca 원격 MCP | 설치본(원격 연결) | 변경 없음(재연결 불필요) | 배포 뒤 쿠어 확인 |

## 갱신할 산출물

- D12(배포 절 짧게, 실행 뒤 결과는 후속에서)

## 기대 산출물

- 배포 스크립트, qa 보고

## 제약·협업·후속

- 범위 밖: 코드 수정, 운영 접속. 실제 Google·원격 동의 흐름은 배포 뒤 쿠어가 확인.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로 쓴다.

- 대상 `a377884880fac569f66bca971140d7253fef0e0e`(이후 main `268917b9`는 `.fullops` 밖 변경 0). infra 무변경 확인.
- integration 2건 실패: ① `connect_guide_integration_test.go:99` 낡은 단언(e2dc040c 문구, 새 실패) ② `TestSharedMessageCapacityHTTP`(ce50dd4c에서도 실패, 기존). lead 지시(A)로 진행. 테스트 수정은 lead의 별도 dev 과제.
- 롤백 확인 통과: 대상→ce50dd4c 같은 DB에서 healthz 200, 인증 요청 200, agents 3·grants 3 유지, 내 에이전트 화면 200.
- 스크립트 `.fullops/tasks/SAR-GRANT-UX-DEPLOY-001-OPS/qa/deploy-a3778848.sh` SHA256 `26d61de279f2013e409a6e85fd292f28fa60af300fd5cc94d5003634be5cfd2c`, `bash -n` 통과, 보고 `qa/report.md`, D12 준비 절 추가.
- 선택: 보고 55→본문 위주로 압축. 되돌리기: 해당 없음(코드 변경 없음).
