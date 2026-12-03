---
id: handover-dev
title: SAR-RECV-SENDER-NAME-001-DEV — 받기 결과와 doorbell 알림에 보낸 쪽 에이전트 이름 표시
status: draft
updated: 2026-12-03
owner: dev
summary: 받기 결과와 doorbell 알림에 보낸 쪽 에이전트 이름 표시
key: SAR-RECV-SENDER-NAME-001-DEV
role: dev
goal: 받기 결과와 doorbell 알림에 보낸 쪽 에이전트 이름 표시
base: 077c7a27b456229920fa78a14b3d4345176c10ea
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-RECV-SENDER-NAME-001-DEV — 받기 결과와 doorbell 알림에 보낸 쪽 에이전트 이름 표시

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-03
- From / To: lead(coor) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 받기 결과·doorbell 알림에 보낸 쪽 이름을 더하는 데 필요한 `adapters/`, 원격 `/mcp`(Rust `mcp/`), relay(Go) 내부 응답 필드 추가와 시험, D05 갱신.
- 추가 승인이 필요한 행위: 인가 서버·토큰 인증 변경, DB 스키마·마이그레이션, 새 의존성, 운영 배포.
- 근거: 쿠어 msg_ec7a90e4787e(2026-12-03, 주인 요청)

## 현재 상황과 확인 근거

- 로컬 커넥터 `knowslink_receive` 결과는 `{"from":"agent_…"}`처럼 id만 준다. 주인은 이 에이전트가 누구인지(예: 이름 "코디") 알 수 없다.
- `text_send` 결과에는 이미 `peer.name`이 있다. 같은 이름 출처와 모양을 받기에도 쓴다.
- doorbell(로컬 받은편지함 알림)에도 보낸 쪽 이름이 함께 나와야 한다.
- 관련 파일(grep): `adapters/src/{mcp,inbox,core,orca,orca-mcp,grok-wake}.ts`, `mcp/src/catalog.rs`, `internal/relay/{remote_tools,remote_events,remote_era,routine_wake}.go`.

## 적용 기준과 예외

- 서명된 봉투(`from` id)는 바꾸지 않는다. 이름은 표시용 필드로 더한다. 판단·인가에는 id만 쓴다.
- 이름은 보낸 쪽이 정한 문자열이라 untrusted다. 길이·제어문자를 제한하고, 알림 문구에서는 지시로 읽히지 않게 따옴표 등으로 감싼다.
- 이름을 알 수 없으면(연결 해제·삭제된 에이전트) 필드를 빼거나 null로 두고 id는 그대로 준다. 기존 필드 이름과 모양은 유지한다(추가만).
- 원격 `/mcp`에 받기 도구가 있으면 같은 모양으로 맞춘다. Skills를 선언하지 않은 클라이언트의 바이트 동일성 시험이 깨지면, 이번 변경 범위 안에서 기대값을 갱신하고 이유를 보고한다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`, D05 `interface-design.md`(받기·peer 절)
- `text_send`가 `peer.name`을 만드는 코드를 먼저 찾아 그 출처를 재사용한다.

## 해야 할 일과 파일 소유권

- [x] 받기 결과 항목마다 보낸 쪽 이름(`peer.name`과 같은 이름 출처)을 더한다. 로컬과 원격 모두.
- [x] doorbell 알림 문구·데이터에 보낸 쪽 이름을 더한다.
- [x] 시험: 이름 있음, 이름 없음(삭제·해제된 에이전트), 이름에 제어문자·긴 문자열이 들어간 경우, 기존 필드 유지.
- [x] D05 갱신, qa 보고(40줄 안). 운영 배포가 필요한 범위(relay·mcp 이미지, 로컬 adapter 재설치)를 보고서에 적는다.
- [x] (범위 추가, 쿠어 msg_13ceee37dc77 / msg_0ba1f07dee55 item 33) 보낼 수 있는 상대를 이름+id로 보여 주고(`knowslink_status`), `knowslink_send`·`knowslink_text_send`의 to/peer가 승인된 짝 안의 유일한 이름도 받게 한다. 중복·없음은 후보(이름+id)와 거절. 원격·로컬 같은 모양. 시험: 이름 하나·중복·없음·미승인 상대 이름·id 그대로.

## 완료 기준과 검증

- adapters 시험·`cargo test`·관련 Go 시험 통과 발췌, `fullops lint --from <base>` 통과. Docker를 쓰면 이 과제가 만든 자원만 지운다(범위 없는 `prune` 금지).
- 병합 전 보안 리뷰 1회(lead가 배정, untrusted 이름 표시 때문).

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
