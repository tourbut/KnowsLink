# SCORE-BOOST-017-DEV 리뷰 보고

- base: f8f579c5dec9b23b905a3655378c09ebfd6dea70
- head: 8dcf8e52e72f4923f3e9f834806cd6f3052178c8
- snapshot: D:/workspace/.fullops-review-dc2e6b54

## 요약

제품 파일 26개(정책 HTML 넷, relay Go, web view·사전, 시험)를 모두 읽었다. 오류 코드, 상태 코드, 동작은 바뀌지 않았고 글과 블록 표시만 바뀌었다. 단위 시험(`TestConnectJSONRefusal…`, `TestHumanNames…`, `TestPolicyPages*`, `TestTranslation*`, `TestEnglishScreens…`, `TestHumanPages…`)은 head에서 통과했다. 고치기 전 `device.go`·`human.go`를 `go test -overlay`로 끼우면 두 새 시험이 실패한다(`connect_refusal_test.go:153 no Korean`, `human_test.go:78`). 스냅샷 파일은 바꾸지 않았다.

## 발견 사항

- low `internal/relay/capacity.go:341-346`: 새 상수를 `storeStopped`의 doc 주석과 그 선언 사이에 넣었다. 그래서 `storeStopped` 줄이 `serverUnavailable`의 doc 첫 줄이 되고 `storeStopped`는 doc이 없다. 동작은 같다.
- low `internal/relay/remote_auth.go:641` 외: 가린 주소가 운영의 서버 HTML로 나간다. Cloudflare가 이를 바꾸는지는 확인하지 못했다(아래 1번). 병합을 막을 일은 아니다.

## 결론

accept, high 0. 위 둘 가운데 앞의 것은 다음 손볼 때 같이 고치면 되고, 뒤의 것은 배포 뒤 공개 주소에서 확인할 일이다.

## lead가 꼭 보라고 한 것

이 절은 지우지 말고 번호마다 답을 적는다.

1. 이메일: 정책 본문은 `template.HTML`로 그대로 들어간다(`policy_pages.go:29`). 그래서 html/template이 주석을 지우지 않고, 나가는 HTML에 `<!--email_off-->`와 `<!--/email_off-->` 쌍이 남는다. `TestPolicyPagesEmailOff`가 실제 handler의 답으로 이를 단언한다. 단, ko와 en의 주소 줄이 글자까지 같아서, 언어 고르기가 틀려도 이 시험은 잡지 못한다. 네 파일은 diff로 따로 확인했다. 꼴은 Cloudflare 문서의 `<!--email_off-->contact@example.com<!--/email_off-->`와 같고, `mailto` href까지 감쌌다(문서상 `a href`는 바뀌는 속성이다). 정책 문구와 시행일(`policyEffective`), CSP는 그대로다. 서버 HTML에서 온전한 주소는 입력 칸 `value`(landing_pages.go:50, member_pages.go:49)에만 나온다. 문서에 따르면 `a href` 말고 속성 안의 주소는 바뀌지 않는다. 가린 주소는 다섯 자리에서 서버 HTML로 나간다. 원격 승인 화면의 `승인하는 Google 계정`(remote_auth.go:641)은 운영에서 회원이 보는 화면이다. 나머지는 확인 코드 화면(member.go:192·216, 이메일 로그인), 기존 연결(member.go:325), 설정(human_http.go:116)이다. Cloudflare 문서는 어떤 글을 주소로 읽는지 적지 않았다. `*`는 주소의 local-part에 쓸 수 있는 글자다.
2. 파일 블록: 2025-06-18 이후 규격에서 `EmbeddedResource`는 블록에 `_meta`·`annotations`를 두고, 안쪽 `resource._meta`는 ResourceContents(내용물)의 것이다. `ResourceLink`는 `description`, `size`, `_meta`를 둔다. 블록 전체가 untrusted라는 표시이므로 블록의 `_meta`가 맞다. 그렇게 두면 resource_link와 자리도 같다. 키 `com.knowslog/untrusted`는 운영 도메인 `link.knowslog.com`의 역순이고 예약 접두어(`modelcontextprotocol`, `mcp`)가 아니다. uri, name, mimeType, size, blob은 그대로다. 시험에 size 단언이 더해졌다. 2025-03-26 판에는 EmbeddedResource의 `_meta`와 resource_link가 없다. 하지만 resource_link는 전부터 보냈고, 추가 칸은 TS·Python SDK 스키마가 받아 준다. 그래서 새로 깨질 길은 찾지 못했다. 실제 호스트는 확인하지 않았다. 전역 `fileUntrusted` map은 JSON 인코딩이 읽기만 하고, relay 안에서 `_meta`를 고쳐 쓰는 곳은 없다(grep).
3. 503의 글: 서버 HTML의 `serverUnavailable` 자리 9곳을 확인했다. 모두 transaction의 closure가 거절을 값으로 돌려준다. 그래서 err로 오는 것은 저장소 fault(`unavailable`, `abnormal_clock`)와 `invalid_auth`(따로 처리)뿐이다. 글은 저장 여부를 말하지 않는다. `abnormal_clock`(store.go:187, DB 시계가 거꾸로 감)은 데이터 장애는 아니다. 그래도 그때 서버는 상태를 읽지도 저장하지도 않고 거절하므로 "데이터를 읽거나 저장하지 못합니다"는 사실이다. 옛 글은 Go, web, dict 어디에도 남지 않았다. `admissionFailed`는 처리 전에 멈추는 자리라 `storeStopped`("바뀐 것은 없습니다")를 그대로 둔 것이 맞다.
4. 두 JSON 거절: 어댑터가 `error_description`을 읽게 된 것은 9bfbafc8(2026-12-31)부터다. 그 전 판은 이 칸을 읽지 않으므로 영향이 없다. 그 뒤 판의 규칙은 `/^[^\p{Cc}]{1,400}$/u`와 지금의 `[^\p{Cc}\p{Cf}]`이고, 한글을 통과시킨다. 시험은 코드 포인트보다 엄한 UTF-16 400 단위로 센다. ASCII만 허용하던 검사를 바꿨어도 잃은 것은 "ASCII만"뿐이다. 제어 문자, `"`, `\`, 영어 안의 again, 두 문장 검사는 남았다. 한국어에는 "니다."와 "다시 시작하세요."가 더해졌다. `oauthNext`와 authorize의 JSON 답(D204)은 diff에 없어 그대로다.
5. 입력 오류 셋: `nameRefusal`을 부르는 6곳은 모두 `validName`이 거절했을 때만 부른다. 금지 문자와 agent ID 형식은 먼저 걸러지고, 잘못된 UTF-8은 따로 나뉜다. 그래서 "비어 있거나 40자보다 깁니다"에 닿는 것은 trim 뒤 0자이거나 41자 이상일 때뿐이고, 그때 까닭이 사실이다. 원격 승인(remote_auth.go:703)은 `approveRemote`보다 앞에서 돌아간다. 그러니 "연결을 승인하지 않았고"도 사실이다. 동의란은 게시한 값이 "yes"일 때만 골라진다(685행). 이 자리에서는 비어 있다. 친구 코드는 사람이 입력한 값을 다시 보여 줄 뿐, 서버가 미리 채우지 않는다. 한국어와 영어 모두 까닭 한 문장, 할 일 한 문장이고 읽기에 자연스럽다.
6. 글 말고 느슨해진 기대 값은 없다. 친구 코드와 동의 시험은 일부 글이 아니라 온전한 문장을 단언하게 되어 오히려 엄해졌고, 파일 시험에는 size가 더해졌다. 느슨해진 것은 `TestTranslationCoversGoText`의 예외 하나다. `connectNext` 값은 JSON이라 화면 번역 대상이 아니므로 맞다. 고치기 전 코드에서 직접 실패를 확인한 시험은 둘이다. `TestConnectJSONRefusalSaysCauseAndNextStep`은 "no Korean"으로 실패했다. `TestHumanNamesAndIdentity`는 `human_test.go:78`로 실패했다(`-overlay`, 스냅샷 파일은 바꾸지 않음). 통합 시험(`TestFileRoundTrips` 등)은 도커가 필요해 다시 돌리지 않았다. 구현자 보고의 실패 행만 읽었다.
