---
title: SAR-WEB-ASTRYX-API-001-DEV 검증 보고
status: draft
updated: 2026-12-01
owner: web
summary: /web/api JSON adapter의 화면별 읽기·쓰기 목록과 표적·회귀 테스트 결과
---

# SAR-WEB-ASTRYX-API-001-DEV 검증 보고

## 구현 선택

- `/web/api<경로>`는 같은 `<경로>`의 기존 HTML 핸들러를 그대로 실행한다. 요청의 JSON 본문을 폼 본문으로 바꾸고, 응답(`render`, redirect, 세션 만료)만 JSON으로 바꾼다. 그래서 핸들러 로직을 함수로 나누거나 복사하지 않았다. 계약은 [interface-design.md](../../../docs/design-docs/interface-design.md#웹-json-api-webapi--sar-web-astryx-api-001-dev)에 있다.
- 시안 소스(`shipworm/.devtools/kl-astryx/`)에는 랜딩과 내 에이전트 두 화면만 있다. 나머지 화면은 지금 템플릿 경로를 기준으로 정리했다.
- 사유 코드는 view의 `Reason` 키로 넘긴다. person 화면 view의 `Code`는 이미 회원 친구 코드라서 쓰지 않았다. 이 충돌은 integration 테스트에서 발견했다.

## 화면별 읽기·쓰기

경로 앞에 모두 `/web/api`가 붙는다. 굵은 쓰기는 5분 재확인이 필요하다.

| 화면 | 읽기 (GET → `page`) | 쓰기 (POST, JSON 필드) |
|---|---|---|
| 랜딩 | `/` → `start`(Google·EmailLogin·Authenticated·Notice), `/lang/{ko\|en}` → `next` | — |
| 로그인·재인증 | `/auth/verify` → `verify`(Masked·Exp) | `/auth/start` {email}, `/auth/verify` {code}, `/auth/google` {} → Google `next`, `/auth/reauth` {}, `/auth/logout` {}, **`/auth/logout-all`** {} |
| 원격 동의·이어 쓰기 경고 | `/remote/consent/{id}` → `remote`(Name·Redirect·CSRF·Own·Reattach) | `/remote/consent/{id}` {csrf, decision, name, reattach} |
| 로컬 동의·이어 쓰기 경고 | `/connect/{id}` → `device`(Fingerprint·Exp·Client·Login·Name·Own·Reattach) | **`/home/device-confirm`** {connection, name, reattach} |
| 내 에이전트(키 교체 포함) | `/home/agents` → `human-agents`(Own·Usage·Resume·Attempts·Unnamed·NewName·Choices), `/home/connections/{id}` → `connection` | **`/home/agents`** {name, attempt}, `/home/agent-name` {agent, name}, **`/home/connect`** {agent, client, mode=register\|rotate} → `connection`(Token), **`/home/confirm`**·`/home/cancel` {connection}, `/home/attempt-remove` {connection}, **`/home/key-revoke`** {agent, kid}, **`/home/agent-revoke`** {agent} |
| 사전 승인 | `/home/agents`의 Grants·GrantKinds | **`/home/grant-create`** {from, to, kind, consent}, `/home/grant-revoke` {grant} |
| Grok Bot 도착 알림 | `/home/agents`의 Routines·RoutineOff | **`/home/routine-set`** {agent, url, key, consent}, **`/home/routine-remove`** {agent} |
| 친구·대화 | `/home`, `/home/name`, `/home/friends`, `/home/friends/{id}`, `/home/new?peer=`, `/home/conversation?from=&to=`, `/home/account` | `/home/profile` {name}, `/home/friends/request` {code, consent}, `/home/friends/decision` {friend, generation, decision, consent}, `/home/friend-code` {}, `/home/self-connect` {consent}, `/home/conversation/send` {from, to, text, attempt}, `/home/language` {lang} |
| (목록 밖) 요청 승인·기존 연결·요청 상태 | `/home/gates/{id}`, `/home/legacy`, `/home/receipts` | `/home/gates/{id}`·`/deny` {csrf}, 기존 쌍 처리 |

## 검증

- `go test ./internal/relay/` 통과. 새 단위 테스트 `TestWebAPIAdapter`가 화면·redirect·만료 401·재확인 코드·strict 본문 5종·cross-site 403·접두어 밖 404를 확인한다.
- 격리 Postgres 17·Redis 8.10.2 컨테이너(`kl-webapi-*`, 검증 뒤 삭제)에서 `go test -tags=integration -run TestWebAPI`:

```text
=== RUN   TestWebAPIPostgres
--- PASS: TestWebAPIPostgres (0.73s)
=== RUN   TestWebAPIAdapter
--- PASS: TestWebAPIAdapter (0.00s)
ok  	github.com/tourbut/KnowsLink/internal/relay	1.111s
```

- `TestWebAPIPostgres`는 실제 Handler로 확인한다. 세션 없는 읽기·쓰기는 401이다. OTP 로그인과 이름 저장, 7개 `/home` 화면 읽기, cross-site·외부 Origin 쓰기 403을 본다. 에이전트 생성과 같은 attempt 재전송, 키 교체 발급, 이름 거부의 입력 보존도 확인한다. 친구 요청 입력 거부와 접수, 권한 없는 대화 발송 403, 사전 승인 동의 누락, 도착 알림 미설정, 로컬 동의 401을 본다. 재확인이 지난 세션에서는 5개 쓰기가 `reauth_required`이고 상태는 폼과 같다(403·422). 언어 저장 뒤 영어 view와 로그아웃 뒤 401도 확인한다.
- 회귀: integration 전체를 돌리면 3건이 실패한다. `TestConnectionResumeAndCodeTail`(가이드 문구)과 `TestSharedMessageCapacityHTTP`(seed capacity)는 기준 커밋 `268917b9`의 임시 워크트리에서도 같게 실패하므로 이 변경과 무관하다. `TestPublicNodeProcesses`는 `adapters/dist` 미빌드 환경 문제다. 나머지 템플릿 화면 테스트는 통과했다.
- 확인하지 못한 것: 원격 동의(`/remote/consent`)의 JSON 왕복은 테스트하지 않았다. 이 경로는 dev의 Rust 분리 대상 파일에 있어서 adapter 목록에만 넣었다. Google 로그인 실제 왕복과 브라우저 fetch도 확인하지 않았다(UI 과제 몫).
