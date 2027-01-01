# SCORE-BOOST-024-DEV 리뷰 보고

- base: f7906bb7c37592aad249d3a93f6f14e0bd621c71
- head: 5379d8b5fbca7a4d7d711fa95b94e9ea600731fa
- snapshot: D:/workspace/.fullops-review-70606fdb

## 요약

SCORE-BOOST-023 리뷰의 발견 1~4를 메운 변경을 봤다. 바뀐 것은 시험 하나(통합), 어댑터 `relayHttpError`의 `retry_at` 꼴 검사와 `relayDetail`의 코드 제한, 그 시험, 설계 문서 한 줄이다. 서버 코드는 바뀌지 않았다. 리뷰 사본 밖 복사본(`D:/workspace/KnowsLink/.devtools/review-score-boost-024-dev/src`, `git archive 5379d8b5`)에서 직접 돌렸다.

- 통합 `TestConnectRefusalRecoveryHTTP`(head) → ok (`head.txt`)
- 같은 시험, `capacity.go:326`을 `respond(w, nil, readErr)`로 → FAIL `an oversized connect body 422 {"error":"invalid_json"}` (`reverted.txt`). 같은 상태에서 `go test ./internal/relay`는 ok (`reverted-unit.txt`)
- `npm test`(adapters, head) → all 30 test files passed (`adapters-head.txt`)
- `failure-reasons.test.js`에 f7906bb7의 `core.ts`를 넣으면 → AssertionError `(1 UTC)` (`adapters-old-core.txt`). 되돌리면 PASS

## 발견 사항

없음.

참고(발견 아님): 1번 지킴 시험은 `-tags integration`에서만 돈다. `make test`와 `fullops lint`는 326행을 되돌려도 통과하고, `verify_mvp.py`(DB·Redis) 쪽에서만 걸린다. 입장이 `s.transaction`(store.go, Pool 필요)을 먼저 지나 DB 없는 단위 시험으로는 닿지 않으므로 지시서가 허락한 대안 그대로다.

## 결론

accept. high 0.

## lead가 꼭 보라고 한 것

이 절은 지우지 말고 번호마다 답을 적는다. 작은 변경이라 짧게 본다. 도커 자원은 `kl-review-024-` 접두어로 만들고, 끝나면 이름을 적어 없앤다. 무거운 것은 한 번에 하나만 돌린다. `mabu-*`는 건드리지 않는다. 산출물은 `D:/workspace/KnowsLink/.devtools/review-score-boost-024-dev/`에만 두고, 지울 것은 경로만 적는다.

주인이 정한 것: 시각은 분으로 올리지 않고 그대로 둔다. 그래서 최대 59초 이르게 보인다. 이 한계는 알고 둔 것이니 발견으로 세지 않는다.

1. 실패한다. 위 요약대로 326행만 `respond`로 바꾸면 새 줄(`connect_refusal_integration_test.go:30`)이 `422 {"error":"invalid_json"}`(글 없음)로 실패하고, 원래대로면 통과한다. 단위 시험만으로는 여전히 못 잡는다(위 참고).
2. 모두 받는다. 서버가 `retry_at`을 내는 자리는 셋이다: `capacity.go:344` `rateLimited`(`retry`는 초로 올림, `store.go:185`의 UTC `now`와 JSON에서 읽은 UTC `Rates`에서 옴), `capacity.go:393` `capacityResponse`(`.UTC()`), `device.go:153` `errorBody`(`.UTC()`, 초로 올림). 모두 `time.RFC3339`라 `YYYY-MM-DDTHH:MM:SSZ`이고 소수 초는 없다. 새 꼴 `^\d{4}-\d\d-\d\dT\d\d:\d\d(:\d\d(\.\d+)?)?Z$`는 이것과 소수 초를 받는다. `files_test.go:93`의 파일 경로 429도 `capacityResponse`다. Go 밖(web, claude-channel)에 `retry_at`을 내는 곳은 없다. 읽는 쪽 `inbox.ts:268`, `reasons.ts:93`은 `\S+`라 더 좁은 값을 그대로 받는다.
3. 빠진 것 없다. 서버 글 가운데 "the time shown"/"안내된 시각"을 말하는 것은 `device.go:138` `agent_rate`와 `device.go:142` `rate_limited`뿐이다(`internal`·`adapters/src`·`web/src` 검색). `capacity`는 "a few minutes", `service_capacity`는 "Later", `unavailable`은 "a moment"이고, `oauthNext`(remote_auth.go:472)에는 시각을 말하는 글도 `rate_limited`도 없다.
4. 없다. 전 시험의 두 경우(`2026-10-27T01:02:03Z`→시각 보임, `not a time`→안 보임)와 그 꼬리 기대 값은 그대로다. 횟수 검사는 `"01:02 UTC"`에서 `" UTC"`로 넓혀 셌으므로 더 엄격해졌다. 다른 시험 파일의 기대 값은 바뀌지 않았다.

정리: 컨테이너 `kl-review-024-pg`, `kl-review-024-redis`는 `docker rm -f -v`로 지웠다. 지울 것: `D:/workspace/KnowsLink/.devtools/review-score-boost-024-dev/src`(복사본과 node_modules).
