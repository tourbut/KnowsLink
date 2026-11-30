---
title: SAR-AGENT-REATTACH-001-DEV QA
status: draft
updated: 2026-11-30
owner: dev
summary: 기존 agent 이어 쓰기(원격·로컬)와 내 에이전트 연결 방식·마지막 사용 표시의 표적 검증
---

# SAR-AGENT-REATTACH-001-DEV QA

테스트 레벨 lite. 상태 함수 단위 표적 테스트와 기존 전체 단위 테스트로 검증했다. DB 통합 테스트는 돌리지 않았다.

## 구현 요약

- 동의 화면 두 곳(원격 `/remote/consent/{id}`, 로컬 `/connect/{id}`)에 `reattach` 라디오: '새 에이전트로 연결' / '기존 에이전트 이어 쓰기: <이름 / 클라이언트 / 짧은 ID>'. 목록은 주인의 활성 agent만이다. 공용 템플릿 `reattach`, 기존 `choice`·`human-agent-label` 재사용, 새 스타일 없음.
- 기본값: 주인의 활성 agent 중 호스트 기본 이름(`hostNames`)과 같은 것이 정확히 하나면 그 agent, 아니면 새 에이전트(`reattachDefault`).
- 서버 검사: `approveRemote`·`reattachDevice`가 제출된 ID의 owner·철회 여부, 키 기록 상한(20), 5분 재확인을 다시 검사한다. 재확인은 화면 핸들러에도 이미 있어 이중이다.
- 이어 쓰기(`rekey`, 한 트랜잭션): 옛 키 전부 폐기, legacy agent 자격 삭제, 그 agent의 원격 install과 코드·토큰·구독 삭제(`dropInstalls`), 살아 있던 grant의 키 스냅샷을 새 키로 이동, 새 키 기록. 로컬은 클라이언트가 키를 저장하는 `completeConnection`에서 실행된다. adapter가 서명하는 `Mode`는 그대로 두고 `Connection.Reattach`로 구분한다.
- 내 에이전트 목록: '연결 방식: 로컬 / 원격 / 로컬·원격 / 연결 없음'과 '마지막 사용'. 주인 화면에만 보인다.

## 결정과 근거 (되돌릴 수 있음)

| 결정 | 근거 | 되돌리는 방법 |
|---|---|---|
| 이어 쓰기는 그 agent의 기존 연결을 종류와 무관하게 모두 대체한다(로컬·원격 공존 안 만듦) | 한 agent에 살아 있는 연결이 하나라 '어느 쪽이 쓰이는지'가 분명하다. 기존 규칙상 원격 install이 죽으면 sweep이 agent 전체를 철회하므로, 공존시키면 원격 토큰 만료가 로컬 연결까지 끊는다 | `rekey`에서 `dropInstalls`·`revokeKeys`를 같은 종류 키로 한정하고 sweepRemote의 agent 철회를 '다른 활성 키 없을 때'로 바꾼다 |
| grant 키 스냅샷을 새 키로 옮긴다 | 요구(grant 유지). grant 생성과 같은 수준의 동의(주인 세션 + 5분 재확인)로만 일어나고, 이어 쓰기 직전 살아 있던 grant만 옮겨 죽은 grant는 되살리지 않는다 | `rekey`의 grant 이동 루프 삭제 |
| routine은 원격→원격에서만 유지 | routine은 원격 전용 기능(Grok Bot webhook). 로컬 이어 쓰기 뒤에는 기존 sweep 규칙대로 끝난다 | — |
| 마지막 사용 = `Agent.Used`, 분 단위 내림, admission 트랜잭션에서 기록 | admission이 요청마다 상태 행 전체를 이미 commit하므로 추가 DB 쓰기가 없다. 분 내림으로 값 변화만 줄인다. migration 없음(JSON `omitzero`) | `capacity.go` 두 줄과 필드 삭제 |
| 이어 쓰기는 24시간 새 agent 횟수에 세지 않는다 | agent를 새로 만들지 않는다 | — |

## 검증

| 명령 | 결과 |
|---|---|
| `go test ./internal/relay/ -run 'Reattach\|AgentListShows' -count=1` | ok |
| `go test ./... -count=1` | ok (relay, config, migrate, relay cmd) |
| `go vet -tags integration ./internal/relay/` | ok (통합 테스트 컴파일 확인, 실행 안 함) |
| 변이 확인: grant 이동 제거, 로컬 재확인 검사 제거 | 각각 표적 테스트 FAIL 4건, 복구 후 ok |

표적 테스트(`internal/relay/reattach_test.go`):

- `TestReattachRemoteKeepsAgentAndEndsOldCredentials`: 로컬→원격, 원격→원격. ID·이름·agent 수 유지, grant 키 이동·live, routine 유지, 옛 로컬 자격·옛 키 서명(`invalid_auth`)·옛 access·옛 refresh 거부.
- `TestReattachLocalKeepsAgentAndEndsOldCredentials`: 원격→로컬. 원격 install·토큰 제거, 새 자격이 같은 ID로 인증, grant `ToKeys` 이동, 연결 방식 '로컬'.
- `TestReattachRefusals`: 다른 주인 agent·없는 agent·철회된 agent는 `sender_not_allowed`, 재확인 없으면 `reauth_required`(원격·로컬 모두). 거부 시 키·install·시도 상태 불변.
- `TestAgentListShowsConnectionKindAndLastUse`: admission이 `Used`를 분 단위로 기록, 목록에 ko·en '연결 방식'·'마지막 사용' 표시('로컬·원격', '기록 없음' 포함), 기본 선택 규칙과 동의 화면 checked 렌더.

## 남은 위험

- 실제 HTTP 동의 흐름(Google 로그인 포함)은 통합 테스트로 돌리지 않았다. 배포 뒤 쿠어가 실제로 한 번 이어 쓰고 확인해야 한다.
- 기존 경로: 웹 '연결·키 관리'에서 원격 agent에 로컬 키를 회전(rotate)하면 원격 키까지 폐기돼 sweep이 agent를 철회한다. 이번 변경 전부터 있던 동작이며 이번 범위에서 고치지 않았다.

## 수정 1 — 리뷰 a0a3688 F-01·F-02·F-03 (2026-11-30)

- F-01(medium): 원격 동의 GET이 `reattachDefault`로 이어 쓰기를 미리 고르던 것을 없앴다. 원격은 항상 '새 에이전트'가 기본이다. 이어 쓰기 선택지에 ko·en 경고('이 연결 요청을 직접 시작한 경우에만 이어 쓰세요. 기존 연결은 끊깁니다.')를 붙이고 '새 에이전트'가 선택돼 있으면 CSS `:has`로 숨긴다(`:has` 미지원 브라우저는 항상 보인다). 템플릿이 공유라 로컬 동의에도 같은 경고가 보인다. 로컬 기본값은 지문 비교가 있어 유지했다.
- F-02(low): 교체를 코드 교환 뒤로 옮기지 않았다. 교환 전까지 옛 키·새 키가 함께 사는 보류 상태와 install sweep 예외가 필요해서다. 이유와 영향(가용성만, 보안 영향 없음)을 D07에 적었다.
- F-03(low): `grants.go` Grant 주석과 D05 '유지' 항목을 실제 동작(재확인한 이어 쓰기만 살아 있던 grant를 새 키로 옮기는 예외)에 맞췄다.

| 검증 | 결과 |
|---|---|
| `go test ./internal/relay/` | ok |
| `go vet -tags integration ./internal/relay/` | ok (컴파일만) |
| 표적: `TestAgentListShowsConnectionKindAndLastUse`에 원격 동의 렌더 추가 | 기본 이름 agent가 하나여도 `value="" checked`, 이어 쓰기 미선택, 경고 문구 있음 |

원격 동의 핸들러 자체(GET 경로)는 통합 테스트로 돌리지 않았다. 변경은 그 경로의 기본값 대입 한 줄 삭제다.
