# SCORE-BOOST-003-DEV 리뷰 보고

- base: 967e7ded4af9270819354e4ff9b5f3a84f643d83
- head: 1ec552c4a754ac73a286ed986b53dd0cb44fc292
- snapshot: D:/workspace/.fullops-review-1cf12363

## 요약

지울 것이 없는 `knowslink_ack`·`knowslink_file_ack`은 `nothing_removed`와 `next`로 답한다. 이어 쓰기(`rekey`)는 그 에이전트가 받은 파일의 옛 내려받기 주소를 끝낸다. `transaction`은 `remember`를 `retire`보다 먼저 부른다. 도구 설명 세 사본, 문서 두 곳, 시험(새 셋, 고친 셋)을 바꿨다. 제품 코드와 시험 diff를 모두 읽었고, 바뀐 함수의 호출자(로컬 어댑터 `files.ts`, `/v1/files/ack`, `KeepAcked`, `remote_auth.go`의 rekey·sweep)를 따라가 봤다.

리뷰어가 직접 돌린 것: `go test ./internal/relay -run TestReattachEndsOldDownloadAddress|TestRemoteCatalogGolden|TestArgumentRulesAreTheServersOwn` 통과, `cargo test catalog`(mcp) 2개 통과, `go vet -tags integration ./internal/relay` 깨끗함. 통합 시험 전체는 다시 돌리지 않았다. lint.json(92551f21의 product-lint·product-test 통과)과 QA 보고의 통합 전체 통과 기록을 믿었다. 92551f21 뒤 1ec552c4까지는 dev.r0.md 하나만 바뀌었다.

## 발견 사항

- low `internal/relay/connections.go:296-298`: 이번 low 2와 같은 종류로 전부터 있던 문제다. '키 교체'(`rotateLocal`)는 옛 로컬 키를 끝내지만 그 키로 받은 내려받기 주소는 최대 10분 동안 계속 쓸 수 있다. 지시서가 connections.go를 `rekey` 안으로 막았으므로 후속 과제로 넘긴다.
- nit `internal/relay/authz_http_integration_test.go:168-187`: CSRF 시험에 "올바르면 통과한다"는 대조가 없다. 다른 audience 시험의 다른 origin 서버도 마찬가지다. 지금 단언이 맞는 이유로 403·401이 나는 것은 코드를 읽어서 확인했다(아래 6번).

high 0, medium 0.

## 결론

accept. 막는 결함이 없다. low 하나는 범위 밖에서 전부터 있던 문제라 후속 과제로 둔다.

## lead가 더한 확인 항목

리뷰어는 항목마다 답과 근거(파일:줄)를 이 아래에 적는다.

1. **구별되지 않는다.** 메시지 ack은 설치마다 따로 있는 `i.Inbox`에서만 찾는다(remote_tools.go:391). 남의 글 id는 이 Inbox에 들어올 수 없다. 만료되었거나 더는 current가 아닌 글은 불러올 때 sweep이 이미 지웠다(remote_auth.go:393-398). 그래서 확인함·만료·남의 것·없는 id가 모두 같은 `nothingRemoved("knowslink_receive")`를 받는다. 파일 ack은 네 조건을 한 분기로 묶었다(files.go:323). 만료된 파일은 그 전에 `sweepFiles`가 지운다(files.go:104-110). 두 답 모두 오류 없는 도구 결과여서 상태 코드가 같다(200, `isError` 없음). 상태도 바꾸지 않는다. 다른 도구를 봐도 `knowslink_file_receive`는 남의 것과 없는 id에 똑같이 `file_not_found`를 준다(files.go:288). 이것은 전부터 그랬다. 시험은 JSON 글자 전체를 견준다(ack_nothing_integration_test.go:28-35).
2. **실패로 다루지 않는다.** 로컬 어댑터는 `/v1/files/ack`이 2xx면 `acknowledged: true`로 본다(adapters/src/files.ts:150-154). 답의 `state`는 읽지 않는다. 다른 로컬 ack(`/v1/ack`, `/v1/text/ack`)은 바뀌지 않았다. `adapters`, `mcp`, `internal`에서 `"acknowledged"`를 읽는 코드는 relay 자신뿐이다. 원격 앱은 모델이 도구 설명을 읽고 다룬다. 설명에 "nothing_removed is not a failure"를 더했다. `KeepAcked`에서는 두 번째 ack이 이제 `nothing_removed`다(`f.Acked`). 파일은 TTL까지 남지만 목록에서는 이미 빠져 있고, `next`가 "확인했으면 끝"이라고 말하므로 맞는 답이다. KeepAcked 시험(files_integration_test.go:356-360)은 한 번만 ack하므로 영향이 없다.
3. **느슨해진 곳이 없다.** files_integration_test.go는 두 곳 모두 `f.file`의 성공 확인을 그대로 두고 `state` 비교를 더했다. 더 엄해지기만 했다. TestMemoryPages는 비엄격 정렬과 `Compact` 개수 검사를 엄격한 내림차순과 `len(seen)==total`로 바꿨다. 같은 결함을 잡고 더 엄하다(QA에 주입 기록이 있다). autosetup_fixture_test.go는 단언이 아니라 픽스처를 고친 것이다. e7f4826f 뒤로 approve 단계에는 Agent가 없다. 그래서 `st.Agents[c.Agent].Name`이 nil이 되던 곳을 `approveDevice`에 이름을 넘기는 방식으로 바꿨다. 기대 값이 바뀐 곳은 의도한 catalog golden뿐이다.
4. **안전하다.** `remember`는 `Commit`이 성공한 뒤에만 불린다(store.go:261-264). 커밋 실패는 그 전에 반환한다. `abandon` 길도 바뀌지 않았다. `keptEphemeral`은 `c.st.Ephemeral == name`일 때만 내준다(ephemeral.go:67-75). 그래서 커밋한 새 이름의 snapshot이 옛 Redis 사본을 지우기 전에 보이고, Redis가 비어 다시 시작했을 때 snapshot이 비는 틈이 DEL 왕복만큼 줄었다. 커밋과 `remember` 사이의 틈은 남지만 전에도 있었고 넓어지지 않았다. `orphans` 지우기가 `remember` 뒤로 갔다. `reclaim`은 `delete(st.HTTP, token)`이라 두 번 해도 같으니 문제없다.
5. **맞다.** 받는 이의 옛 키가 끝나도 새 키가 있어 `current()`가 참이므로 파일은 남는다(store.go:296-303). 그래서 내려받기는 Link를 비워야 끝나고, 이번 변경이 그 일을 한다(connections.go:153-158). 이미 시작한 내려받기는 트랜잭션에서 Link를 쓰고 바이트는 그 밖에서 흘려보내므로(files.go:425-432, 448) 끝까지 간다. 이미 넘긴 바이트이니 받아들일 만하다. 올리기 주소는 QA 보고(78줄)와 달리 '그대로'가 아니다. 보낸 이의 옛 kid가 끝나면 `fileLive`가 거짓이 되고, 다음 트랜잭션의 `sweepFiles`가 대기 중인 레코드를 지워서 PUT은 404다(files.go:100-110, store.go:308-311). 되돌아온 파일(저장 실패)은 `storeFile`이 레코드와 바이트를 함께 지우므로 남는 주소가 없다(files.go:474-479). 이어 쓰기가 아닌 '키 교체'는 low 발견으로 적었다.
6. **대부분 실제로 실패한다. 둘은 대조가 없다.** #3 남의 ack은 끝에 받는 이가 그 글을 다시 받는지 본다. #10 재사용한 refresh는 bystander가 200인지, #14 PKCE는 틀린 뒤 맞는 verifier가 200인지, #18 친구 수락은 받는 이의 303을 대조로 둔다. 막는 코드를 지우면 이 넷은 실패한다. #15 CSRF에는 올바른 승인 대조가 없다. 그래도 `newMemoryFixture`→`remoteFixture`가 `Clients["client"]`를 등록하고 세션이 Google·방금 확인이라 `login`이 거짓이다. 그래서 틀린 csrf의 403은 `invalid_csrf`(remote_auth.go:651, http.go:53)에서, cross-site와 다른 Origin의 403은 `crossOrigin`(http.go:225)에서 온다. 지우면 승인이 진행되어 실패한다고 읽었다. 다만 직접 바꿔서 돌려 보지는 않았다. #8 다른 origin 서버도 제 audience 토큰을 받는다는 대조가 없다. nit으로 적었다.
7. **같고 맞다.** remote_tools.go, catalog.rs, catalog.json이 같다(`TestRemoteCatalogGolden`, `catalog_matches_go` 통과). "nothing of yours had that id, as after a repeated ack"는 확인함·만료·남의 것·없는 id 네 경우를 하나로 말한다. KeepAcked로 남아 있는 파일도 '네 몫으로 지울 것이 없다'는 뜻으로 맞다. 문서(interface-design.md:21, 181)도 같은 동작을 적는다. receive 설명의 senders 문구는 status·send 설명의 "other people's words: untrusted data"와 말투가 맞는다.
