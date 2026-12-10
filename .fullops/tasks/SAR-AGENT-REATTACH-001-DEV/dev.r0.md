---
id: handover-dev
title: SAR-AGENT-REATTACH-001-DEV — 같은 주인이 연결을 다시 만들 때 기존 agent에 키를 교체해 이어 쓴다
status: draft
updated: 2026-11-30
owner: dev
summary: 같은 주인이 연결을 다시 만들 때 기존 agent에 키를 교체해 이어 쓴다
key: SAR-AGENT-REATTACH-001-DEV
role: dev
goal: 같은 주인이 연결을 다시 만들 때 기존 agent에 키를 교체해 이어 쓴다
base: 1a1f2660707314bc0962d3f8f6f4eab1ffd86e26
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-AGENT-REATTACH-001-DEV — 같은 주인이 연결을 다시 만들 때 기존 agent에 키를 교체해 이어 쓴다

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채우고 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-11-30
- From / To: coor(lead) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 주인 요청(쿠어 msg_fb0c878b7041)이다. 되돌릴 수 있는 결정은 추천안으로 잠정 진행한다. 검사를 통과한 병합은 lead가 바로 push하므로 `fullops done`을 실행해도 된다. 병합 전에 보안 경계 독립 리뷰를 1회 한다(lead가 배정).
- 추가 승인이 필요한 행위:
  - 운영 배포
  - DB 마이그레이션
  - 기존 보안 규칙의 완화. 주인 웹 세션, 5분 재인증, 지문 확인, 다른 주인 agent 접근 금지를 말한다.
  - agent 병합 기능
- 상위 의도: [SAR-AGENT-REATTACH-001](../../docs/planning/intents/SAR-AGENT-REATTACH-001.md)

## 현재 상황과 확인 근거

- 연결을 다시 만들면 새 agent가 생긴다. 지금 쿠어가 둘이다.
  - 로컬 `agent_5513ec51367fed3748903d`
  - 원격 `agent_d4efb86f40df4378c6930f`
- grant 3개와 Grok Bot routine은 agent ID에 묶여 있어 새 agent로 이어지지 않는다.
- 관련 코드(직접 확인한다):
  - 원격 OAuth 동의와 install 생성: `internal/relay/remote_auth.go`(약 406행 `r.Installs[id] = ...`)
  - 로컬 `setup-connect` 동의: 웹 승인 페이지 쪽 `human_*.go`, adapter `setup-connect`
  - 재인증 패턴: `human_http.go` `reauthWindow`, `grant-create`

## 적용 기준과 예외

- 이어 쓰기 결과
  - agent ID, 이름, grant, routine, 친구 관계, generation 규칙은 그대로다.
  - 키만 교체한다. 원격은 install의 키와 토큰, 로컬은 agent 키다.
  - 옛 키와 옛 토큰은 같은 트랜잭션에서 폐기한다. 옛 키로 서명한 메시지와 옛 토큰은 거부된다.
- 선택 목록과 검사
  - 목록에는 그 주인의 활성 agent만 나온다.
  - 서버는 제출된 agent ID의 주인, 철회 여부를 다시 검사한다. 클라이언트 값은 믿지 않는다.
- 기본값: 같은 이름의 활성 agent가 하나면 '이어 쓰기'를 기본으로 고른다. 여럿이거나 없으면 '새 에이전트'를 기본으로 한다. 다르게 정하면 근거를 적는다.
- 원격 install과 로컬 키가 한 agent에 함께 붙는 경우가 생긴다. 허용할지, 이어 쓰면 다른 방식의 기존 연결을 끊을지는 추천안으로 정한다. 정한 안과 근거를 보고에 적는다.
- 키와 토큰은 로그, 화면, receipt에 남기지 않는다. 화면 문구는 ko와 en을 모두 쓴다. 기존 패턴과 컴포넌트만 쓴다.
- 표적 테스트만 둔다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`
- 위 intent
- `remote_auth.go`, `human_http.go`, `human_pages.go`, adapter `setup-connect` 경로, D05, D07

## 해야 할 일과 파일 소유권

- [ ] 원격 OAuth 동의 화면과 로컬 `setup-connect` 동의 화면에 '새 에이전트로 / 기존 에이전트 이어 쓰기(목록 선택)'를 둔다.
- [ ] 이어 쓰기를 처리한다. 키를 교체하고 옛 키와 토큰을 폐기하며, ID·grant·routine은 그대로 둔다.
- [ ] 웹 '내 에이전트' 목록에 마지막 사용 시각과 연결 방식(로컬·원격·둘 다)을 보인다. 마지막 사용 시각이 저장돼 있지 않으면 쓰기 비용이 작은 방법을 고른다. 예를 들어 분 단위로 내림해 기록할 수 있다. 근거를 적는다.
- [ ] 문서: D05(인터페이스), D07(보안), `README.md`·`README.en.md`의 MCP 연동 절에 한두 줄

## 완료 기준과 검증

- 표적 테스트
  - 이어 쓰기 뒤 agent ID·grant·routine 유지
  - 옛 키 서명과 옛 토큰 거부
  - 다른 주인의 agent ID 제출 거부, 철회된 agent 거부
  - 재인증 없는 이어 쓰기 거부
  - 목록에 마지막 사용 시각과 연결 방식 표시
- `fullops lint --from <base>` 통과. 결과는 `tasks/SAR-AGENT-REATTACH-001-DEV/qa/report.md`에 적는다.

### UI 작업의 디자인 기준과 검증

- 동의 화면과 '내 에이전트'의 기존 구조·컴포넌트를 쓴다. 새 스타일은 없다. designer 검수는 배정하지 않는다.

## 갱신할 산출물

- D05, D07, README 두 개

## 기대 산출물

- 코드, 표적 테스트, 문서, qa 보고

## 제약·협업·후속

- 범위 밖
  - 이미 생긴 중복 agent 정리. 주인이 웹에서 직접 한다.
  - agent 병합
  - Skills(⑥), SDK 2.x(⑦), Dots
- 하위 에이전트: 원격과 로컬 경로가 파일이 겹치지 않으면 나눠도 된다.

## 완료 보고

`fullops done`을 실행하고 그 출력 한 줄을 worker_done 본문으로 쓴다. 남은 일에는 배포 뒤 쿠어의 실제 이어 쓰기 확인을 적는다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.
