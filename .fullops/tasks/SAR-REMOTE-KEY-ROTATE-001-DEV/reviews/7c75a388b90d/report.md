# SAR-REMOTE-KEY-ROTATE-001-DEV 리뷰 보고

- base: 7c75a388b90d3fdb0f2d5219b523c050a581c4c0
- head: 7c75a388b90d3fdb0f2d5219b523c050a581c4c0
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-7cc04b81

## 리뷰 초점(lead, 쿠어 지시 2026-12-11)

병합 뒤 운영 배포 전 독립 리뷰다. 첫 저장부터 되돌릴 수 없고 로그인 토큰과 서명을 바꾸는 변경이다.

- 옛 개인키로 만든 refresh token·access token·메시지 서명이 교체 뒤 정말 거절되는가(모든 검증 경로: `remoteRefreshToken`, 토큰 검증, `/v1/keys`, 원격 도구 서명).
- 기존 사용자가 끊기지 않는가: 교체 전 발급 토큰, 전송 중 메시지 재서명, 사전 승인·routine·파일, 로컬 상대의 공개키 조회.
- 설치마다 한 번만: 중간 실패(트랜잭션 롤백), relay 재시작, **relay가 둘 이상 동시에 떠 있을 때**(행 잠금·경쟁), 옛 판으로 되돌렸다가 다시 올릴 때.
- 열리지 않는 개인키·키 기록 상한(20) 근처 에이전트에서의 동작.

## 요약

교체 코드는 옛 개인키를 실제로 쓸 수 없게 만들고 기존 연결을 끊지 않는다. critical·high는 없다. medium 1건은 운영 배포 문서의 SHA이며 **배포 전에 고쳐야 한다**.

### 기준 커밋과 예외

- 실제 검토 범위는 `1a898cdd..7c75a388`이다(제품 커밋 `7c1e03de`, 문서 `ac728c9b`).
- **예외:** 병합 뒤에 snapshot을 만들어 `targets.json`의 base와 head가 같고 대상 파일이 0개다. 그래서 `result.json`의 `files`도 비어 있고, `fullops review check`는 파일별 검토 여부를 확인하지 못한다. 검토한 파일은 아래에 적는다.
- 검토한 파일: `internal/relay/{remote_auth,remote_tools,public_text,grants,store}.go`, `{rotate_test,memory_integration_test}.go`, `.fullops/docs/design-docs/{data-model,database-design,interface-design}.md`, `.fullops/docs/operations/ops-guide.md`, 과제의 `dev.r0.md`·`qa/report.md`.
- 함께 읽은 파일: `ephemeral.go`, `files.go`, `http.go`, `cleanup*.go`, `text_events.go`, `connections.go`, `seal*.go`, `cmd/relay/main.go`, `adapters/src/{core,text,inbox}.ts`.
- 적용한 규칙: `.fullops/guide/rules/common/security.md`, `testing.md`, 지시서 `dev.r0.md`의 완료 기준.
- 테스트와 lint는 다시 돌리지 않았다. 근거는 `lint.json`(head `ac728c9b`, ERROR 0)과 구현자의 통합 시험 로그다. `ac728c9b..7c75a388`은 지시서 이동 한 건뿐이다.

## 리뷰 초점별 판단

| 초점 | 판단 | 근거 |
|---|---|---|
| 옛 개인키로 만든 refresh token | 거절된다. 설치를 끝내지도 못한다 | 토큰은 hash로 찾는다. 재사용 탐지는 새 개인키의 HMAC 또는 `Replaced` hash와 맞을 때만 동작한다(`remoteRefreshFamily`) |
| access token | 개인키와 무관하다 | `randomToken()`이고 hash로 찾는다(`remotePrincipal`) |
| 메시지 서명 | 거절된다 | `ingestPublicText`와 `ingest`가 `Revoked` 키를 거절하고 `/v1/keys`도 철회된 kid를 주지 않는다. `knowslink_receive`는 `Revoked`를 보지 않지만 서버가 이미 받아들인 봉투만 읽는다 |
| 개인키의 다른 쓰임 | 없다 | `signingKey` 호출은 서명, refresh 계산, 재사용 탐지, 교체 전 확인 네 곳뿐이다 |
| 기존 토큰 | 유지된다 | 교체는 `Tokens`를 건드리지 않는다 |
| 전송 중 메시지 | 새 키로 다시 서명된다 | `digest()`에 서명이 들어가지 않아 ID·digest·멱등 키가 그대로다 |
| 사전 승인·routine·파일 | 유지된다. 죽은 승인은 되살아나지 않는다 | 옛 kid가 있던 자리만 바꾼다. 파일의 AAD에는 kid가 없어 올리던 중인 파일도 끝까지 간다 |
| 로컬 상대 | 유지된다 | 공개키를 메시지마다 조회하고 저장하지 않는다. 저장한 받은 글에는 서명이 없어 나중에 다시 검증하지 않는다 |
| 한 번만, 중간 실패 | 안전하다 | Redis 쓰기와 SaveRelay 앞에서 바꾸고, 실패하면 메모리 상태를 버린다 |
| relay가 둘 이상 | 안전하다 | `SELECT … FOR UPDATE`와 epoch 비교. 둘째 relay는 첫 commit의 `remote2_`를 읽는다. 상태를 쓰는 곳은 `transaction` 하나다 |
| 되돌렸다 다시 올림 | 안전하다 | kid가 표시다. 되돌린 판은 `Replaced`만 잃으며, 그 결과는 토큰 하나의 재사용이 설치 종료 대신 거절로 끝나는 것이다 |
| 열리지 않는 개인키 | 바꾸지 않고 기다린다 | 운영은 이미 봉인됐으므로(`sealed=5 total=5`) 틀린 열쇠로 새 키를 봉인하는 경로가 없다 |
| 키 기록 상한 20 | 연결은 유지된다 | 상한 검사는 모두 `>=`이고 추가할 때만 본다. 21개가 되어도 상태 저장이 거절되지 않는다 |

## 발견 사항

1. **medium, 준수** `.fullops/docs/operations/ops-guide.md:21-34`: 교체 배포 절차의 SHA가 운영과 맞지 않는다. '이 과제의 병합 커밋' `7e94952c`는 운영판 `3bfb4191`을 포함하지 않아, 그대로 올리면 정책 시행일이 2026-12-11에서 2026-11-28로 되돌아간다.
2. **low, 버그** `internal/relay/store.go:213-224`: 교체가 operation 뒤에 돌아서, 기동 뒤 첫 transaction이 로컬 상대의 pull이면 곧바로 철회될 서명을 내준다. 보통 30초 뒤 다시 받는다.
3. **low, 버그** `internal/relay/remote_auth.go:222-224`: 교체 로그가 commit 전에 찍혀, 저장이 실패해도 남는다.

## 결론

**accept**. 교체 코드는 배포할 수 있다.

- **1번(medium) 처분: 배포 전 수정.** ops-guide를 '운영판 `3bfb4191`에서 시작, 4단계는 `2d75e5c7` 이후의 main, 되돌리기는 `3bfb4191`'로 고친 뒤 배포한다. 다음 배포를 새 `beta.sh`로 시작하라는 같은 문서의 안내도 함께 따른다.
- **2·3번(low) 처분: 후속.** 배포를 막지 않는다. 교체 확인은 로그가 아니라 ops-guide의 쿼리로 한다(운영의 원격 연결은 봉인 배포 기록 기준 5개).

확인하지 않은 것: 운영 DB의 실제 키 기록 수, relay 둘을 동시에 띄운 실행 시험, 로컬 상대의 재수신 실행 시험. 모두 코드로만 판단했다.
