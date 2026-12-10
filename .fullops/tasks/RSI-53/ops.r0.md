---
id: handover-ops
title: RSI-53 — 연결 실패에서 서버 오류·예상 밖 응답을 인터넷 연결 확인으로 안내하지 않기
status: draft
updated: 2026-12-10
owner: ops
summary: 연결 실패에서 서버 오류·예상 밖 응답을 인터넷 연결 확인으로 안내하지 않기
key: RSI-53
role: ops
goal: 연결 실패에서 서버 오류·예상 밖 응답을 인터넷 연결 확인으로 안내하지 않기
base: d4cd10b620e6797f7f6457f4995453f890cc9014
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-53 — 연결 실패에서 서버 오류·예상 밖 응답을 인터넷 연결 확인으로 안내하지 않기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/src/reasons.ts`, `adapters/src/mcp-connect.ts`의 `NEXT` 표, 새 시험 파일(또는 새 시험 케이스 추가). 추가 승인이 필요한 행위: 기존 시험 케이스 수정·삭제, 기존 사유 코드 이름·문구 변경, 도구 이름·스키마 변경, 릴리스·운영 배포(모두 하지 않는다).
- 상위 의도: 없음(원천: RSI 레저 RSI-53)
- 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`
- 병합 책임자 / 기본 브랜치: coor / main
- 배정 사유: dev 인박스는 주인 판단으로 멈춘 보류 과제가 점유, web은 RSI-56(`mcp-shared.ts`·`text.ts`) 진행 중. 이 과제는 `reasons.ts`·`mcp-connect.ts`만 바꿔 파일이 겹치지 않는다.

## 현재 상황과 확인 근거

- `adapters/src/reasons.ts` `failureOf`: `agent_rate`·`service_capacity`·승인 뒤 확인 실패(`unconfirmed`)·비공개 폴더·429·`login expired`·`login cancelled`가 아니면 모두 `unreachable`("KnowsLink 서버에 연결할 수 없습니다. 인터넷 연결을 확인하고…")로 바꾼다. relay HTTP 5xx, 400·401 같은 예상 밖 응답, JSON 파싱 오류도 사용자 네트워크 문제로 안내된다.
- `adapters/src/mcp-connect.ts:34` `NEXT: Record<Reason, string>`가 사유마다 에이전트용 다음 행동을 둔다. 새 사유를 더하면 여기도 채워야 타입이 맞는다.
- 오류 메시지 형식은 `core.ts`의 `relay HTTP <상태>[ <코드>][ retry_at=…]`이다.
- `text.ts:439` 근처에도 `"unreachable"` 문자열이 있다. 그쪽은 메시지 도구(RSI-56 범위)라 이 과제에서 바꾸지 않는다.

## 해야 할 일과 파일 소유권

- [ ] `Reason`에 `server_unavailable`(relay HTTP 5xx)과 `unexpected`(그 밖의 relay HTTP 상태, 프로토콜·파싱 오류)를 더한다. `unexpected` 문구에는 상태 코드만 넣는다(예: "서버가 예상하지 못한 응답을 보냈습니다(HTTP 401). 다시 연결해도 같으면 알려 주세요."). 키·토큰·본문은 넣지 않는다.
- [ ] 네트워크 실패(fetch 실패, `TimeoutError`, 연결 거부)만 `unreachable`로 남긴다. 판별은 오류 메시지·타입으로 하고, 판별이 애매하면 지금처럼 `unreachable`로 둔다.
- [ ] 기존 사유의 판정 순서와 문구는 그대로 둔다(`unconfirmed`가 5xx보다 먼저인 것 포함).
- [ ] ko·en 문구와 `NEXT` 항목을 채운다.
- [ ] 새 시험을 더한다(기존 시험은 바꾸지 않는다).

## 완료 기준과 검증

- 새 시험: fetch 실패·`TimeoutError`→`unreachable`, `relay HTTP 503`→`server_unavailable`, `relay HTTP 400`·`relay HTTP 401 invalid_auth`→`unexpected`(문구에 상태 코드 포함, `invalid_auth` 외 비밀값 없음), 기존 사유(`agent_rate`·`service_capacity`·429·`expired`·`cancelled`·`private_folder`·`unconfirmed`)는 그대로임을 `KNOWSLINK_LANG` ko·en 두 언어로 확인.
- `cd adapters; npm test` 전부, `npm run check` 통과(Node 22.22.2, `.devtools/node-v22.22.2-win-x64`).
- `fullops lint --from d4cd10b620e6797f7f6457f4995453f890cc9014` ERROR 0, `fullops rsi check RSI-53` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-53/qa/report.md --task RSI-53`로 시작해 입력별 사유·문구 표와 시험 결과 발췌를 적는다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 플러그인 릴리스는 병합 뒤 lead가 한다.

## 갱신할 산출물

없음.

## 기대 산출물

`adapters/src/reasons.ts`, `adapters/src/mcp-connect.ts`, 새 시험, `.fullops/tasks/RSI-53/qa/report.md`.

## 제약·협업·후속

- web이 같은 시간에 `mcp-shared.ts`·`text.ts`를 바꾼다(RSI-56). 그 파일은 건드리지 않는다.
- 범위 없는 파괴적 정리는 하지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
- 브랜치 / SHA: `fullops/ops` / b7c98237
- 변경 이유: relay 5xx·예상 밖 응답·파싱 오류가 인터넷 연결 확인으로 안내됐다. `server_unavailable`·`unexpected` 사유를 더했다.
- 검토 필요: 로컬 상태 파일 파싱 오류도 `unexpected` 문구가 된다.
- 검증한 것과 못 한 것: `npm run check`·`npm test` 16개 파일, `fullops lint` ERROR 0, `fullops rsi check` 위반 0. 실제 relay 5xx에서 호스트 화면은 미확인.
- 스스로 정한 선택과 되돌리는 방법: 새 ko·en 문구와 `NEXT` 안내는 직접 정했다. 알 수 없는 오류는 `unreachable` 유지. 되돌리려면 b7c98237 revert.
- 산출물·로그 링크: `tasks/RSI-53/qa/report.md`
- 남은 일: 없음. 플러그인 릴리스는 병합 뒤 lead.

항목당 1~2줄로 쓰고 상세는 `tasks/RSI-53/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.
