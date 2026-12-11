# SAR-MEMORY-001-DEV 리뷰 보고

- base: fe1548268549037e879c4283ffa8679f1e3687d1
- head: 226a485ec81c0fb6a42049f8676ee1cd351ccdd6
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-821b8436

## 리뷰 초점(lead, D133 쿠어 지시)

- 봉인: 유저 데이터 열쇠 감싸기·AAD(owner·agent·ID·종류)·열쇠 번호와 `sealed:v1:` 호환·재봉인·열쇠 행 삭제.
- 유저 간 권한: scope user/agent, 같은 owner 다른 에이전트, 다른 owner, 철회 에이전트, 웹용 함수의 세션 owner 확인.
- SQL: 모든 쿼리의 owner 조건, 상한 검사의 동시성, migration·인덱스.

## 요약

**accept. high 0, medium 0, low 3.** 봉인·유저 간 권한·SQL에서 병합을 막을 결함은 없다.

| 초점 | 확인한 것 | 판정 |
|---|---|---|
| 봉인 | 유저 데이터 열쇠는 무작위 32바이트이고, 주 열쇠가 AAD `owner-key`·owner로 감싼다. 본문 AAD는 종류·owner·agent·ID다. `sealed:v1:`은 목록의 모든 열쇠로, v2는 적힌 번호의 열쇠로만 연다. 번호 없는 열쇠는 v1을 계속 써서 롤백이 된다. 재봉인은 옛 값이 그대로일 때만 바꿔(`ReplaceOwnerKey`) 동시 교체를 덮지 않는다. 열쇠 행을 지우면 FK 연쇄로 본문도 지워진다 | 통과, low 2 |
| 권한 | MCP의 owner·agent는 매 호출 검증한 설치(`remotePrincipal`)에서만 나오고 인자로 받지 않는다. 없는 것과 못 보는 것은 같은 `memory_not_found`다. 철회된 에이전트는 토큰 검사에서 막힌다. 웹용 함수는 owner를 받아 SQL 조건에 걸므로 남의 agent·ID를 넣어도 보이지 않는다. 세션 owner를 넘기는 책임은 WEB 과제에 있다 | 통과, low 1 |
| SQL | 유저가 부르는 모든 쿼리에 owner 조건이 있다(`UpdateMemory`는 같은 transaction의 scope 확인 뒤 실행). 상한 검사는 `owner_keys` 행 `FOR UPDATE`로 유저마다 차례로 돈다. 첫 저장 경합은 `ON CONFLICT DO NOTHING` 뒤 다시 잠근다. migration은 표 두 개만 더한다 | 통과 |

그 밖: `afterCommit`은 토큰 확인 transaction이 commit된 뒤에만 돌고 별도 연결 자리를 쓰며 응답 여유 2초를 남긴다. Rust 응답 상한 4 MB는 한 쪽 32 KB에 충분하다.

## 발견 사항

1. **low** `cmd/relay/main.go:166` — `KNOWSLINK_SEAL_KEY`에 번호를 붙이면 `KNOWSLINK_DATA_KEYS`와 같은 열쇠인지 잡지 못한다(재현함). 번호 없는 값에서는 동작한다.
2. **low** `internal/relay/owner_storage.go:143` — 지운 루틴의 빈 Key가 `unreadable`로 세어져 `KNOWSLINK_SEAL_KEY` 교체 때 `unreadable=0` 확인이 막힐 수 있다(재현함). 데이터 손실은 없다.
3. **low** `internal/relay/memory.go:145` — 못 여는 행 하나가 목록 전체를 막아 유저가 지울 ID를 알 수 없다. WEB 과제에서 함께 정하면 된다.

1·2는 `KNOWSLINK_SEAL_KEY`에 번호를 붙일 때만 나타나므로 그 전에 고치면 된다.

## 검증

- 직접 돌린 것: `go vet`(기본·`integration`) 통과, `TestOwnerStorage`·`TestSealer*` 통과. 발견 1·2는 사본을 고치지 않고 `go test -overlay`로 재현했다.
- 돌리지 않은 것: DB가 필요한 통합 시험(`TestMemory*`)과 `cargo test`. 작성자의 QA 보고를 따르고 코드는 읽어서 확인했다.

## 결론

accept
