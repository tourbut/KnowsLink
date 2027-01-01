# SCORE-BOOST-020-DEV 리뷰 보고

- base: 3d77f03e9bbd942cd8f25dc10222435c7b0ba15d
- head: c07477189b10ae554d9b8d5babc99faa5d77189e
- snapshot: D:/workspace/.fullops-review-9f867890
- 검토자 세션: 45e472cf-a213-4923-abd5-810108ddc570 (구현자 847b1931…와 다름)

## 요약

연결 길(`connectionResponse`를 거치는 `/v1/connect/start·poll·info·prepare·complete`)의 invalid_auth·sender_not_allowed·409 capacity에 코드마다 고정된 두 언어 글을 붙이고, 앱의 `unconfirmed`에도 `relayDetail`로 그 글을 덧붙이며, 알림이 못 간 파일 시험을 더한 변경이다. 적용 규칙: 지시서 `dev.r0.md`의 적용 기준과 완료 기준, `.fullops/guide/rules/common/`(security 포함), `targets.json`의 문서 규칙. 세 관점(버그·보안·준수)으로 diff와 연결된 코드(`connections.go`, `member_agents.go` connectAPI, `device.go` deviceAPI, `adapters/src/core.ts`, `login.ts`, `mcp-connect.ts`, `files.go` fileReady, 시험 fixture)를 직접 읽었다. 기록 파일 둘(`dev.r0.md`, `qa/report.md`)은 preset대로 skipped이지만 지시서와 보고 사실 대조에는 읽었다.

검증 근거: `lint.json`(구현자 결과 사본)은 head 2f0cb555에서 product-lint·product-test passed다. 리뷰 SHA c0747718은 그 위의 fullops 완료 기록 커밋 하나뿐이라(코드 변경 없음) 증거가 코드를 덮는다. 정책대로 lint·시험은 다시 돌리지 않았고, 파일 시험의 망가뜨림도 직접 돌리지 않고 단언을 읽어 판단했다(아래 6).

## 발견 사항

- low [버그] `device.go:136` capacity 글이 start의 2000 한도에 잘 맞지 않음: 세는 연결에 소비·만료된 것도 들고 Exp+24h에 지워져(`connections.go:315`) "기다리는 연결", "몇 분 뒤"가 꼭 맞지 않고, start는 늘 새 에이전트라 "새 에이전트로"도 비키지 못함. 틀린 말은 아님.
- low [버그] `connect_refusal_integration_test.go:86` 연결이 아닌 자리에 새 세 코드의 글이 붙지 않음을 보는 시험이 없음(구조로는 지켜짐).
- low [nit] `device.go:135` prepare의 kid 꼴 오류도 sender_not_allowed인데 글의 까닭에 없음.
- critical·high·medium 없음. nit 1건.

## 결론

accept. 미해결은 low 3건(nit 1 포함)이며 병합을 막지 않는다. 처분: 셋 모두 PLANS.md 후속 후보(capacity 낱말 다듬기, 비연결 자리 시험에 세 코드 추가)로 남긴다.

## lead가 꼭 보라고 한 것

이 절은 지우지 말고 번호마다 답을 적는다.

1. 드러나는 것: 글은 `connectionResponse`에서 `connectNext[code]`로만 붙고, 코드마다 하나의 상수라 까닭·시도 유무·남의 계정 여부가 글, 길이, 답의 꼴로 갈리지 않는다. 상태 코드와 `error`는 그대로다. start의 invalid_auth(토큰 중복), poll(없음·증명·닫힘·철회), info/prepare/complete의 `connection()`(없음·닫힘·철회·계정 꺼짐)이 모두 같은 글이다. capacity는 start와 complete 둘이지만 코드만으로 이미 같은 정도를 알았고 글이 둘을 함께 말한다. OAuth authorize(`remote_auth.go`, D204)는 diff에 없고, `/v1/send` 등은 `respond`를 써 글이 붙지 않는다. agent_rate·service_capacity는 `connectNext`에 없어 그대로다.
2. 사실: invalid_auth 글은 저장 여부를 말하지 않아 complete 성공 뒤 답을 잃은 재시도(consumed → `open()` 거짓 → invalid_auth, 키 있음)에도 참이다. sender_not_allowed는 info(읽기만), prepare(`c.Kid` 저장 전), complete(키 저장 전)에서 나와 "저장하지 않았습니다"가 참이다. complete의 capacity는 `addAgent` 뒤에 있으나 새 에이전트는 키가 0이라 나오지 않고, 기존 에이전트일 때는 키 저장 전이라 참이다. 할 일은 키 한도에는 "새 에이전트로"가 맞고, start의 2000 한도에는 반쯤 맞는다(low finding).
3. 사람이 읽기: 두 언어 모두 까닭 뒤 할 일 순서로 읽힌다. 영어 invalid_auth의 "This request was not done"이 조금 딱딱하지만 뜻은 분명하다. 400 UTF-16 이하, 따옴표·제어 문자 없음은 `TestConnectJSONRefusalSaysCauseAndNextStep`이 단언한다.
4. 로컬 앱: `told`는 `message`만 바꾸고 `unconfirmed`의 state·reason·agent·name은 그대로다(시험이 단언). 앞 문장 "다시 연결하면 먼저 이 시도를 확인합니다"와 invalid_auth 글의 "새 링크로"는 살짝 긴장하지만, 같은 시도의 재시도가 계속 거절되는 것은 전부터였고 `mcp-connect.ts:43`(내 에이전트 확인 뒤 fresh:true)과 서버 글("내 에이전트 확인 뒤 새 링크")이 같은 길을 말해 오히려 헤매임을 줄인다. 악의 있는 relay는 이미 `unexpected`로 같은 필터(알려진 코드, 1~400자, `\p{Cc}\p{Cf}` 없음, `core.ts:117`)를 거친 글을 보일 수 있었으므로 새 위험 종류는 아니다.
5. 바뀐 기존 시험: `device_test.go` completion replay는 `err == nil`만 보던 것을 invalid_auth, 키 남음, 글 조건까지 보게 강해졌다. `TestConnectionResponseErrorPriority`는 지시서가 허락한 본문 전체 비교 맞춤이다. `connect_refusal_test.go` 끝 검사는 `errorBody(invalid_auth)` 길이 1(그대로 남음)에 더해 `connectionResponse`의 invalid_schema 본문 전체를 보게 돼 잃은 것이 없다. 비연결 자리 시험 공백은 low로 적었다.
6. 파일 시험: `blackbox`가 `httptest.NewServer`(실제 소켓)를 쓰고 업로드는 `http.DefaultClient`로 PUT한다. 보내는 소유자의 몫(`ownerQueueLimit` 20)을 실제 `knowslink_send`로 채우고 21번째가 capacity인지 먼저 보므로 알림이 한도 때문에 못 간 것이 만들어진다(`notice` 필드가 있다는 단언은 설치가 있어 알림을 시도했음도 보인다). 알림 실패에 파일을 지우면 `waiting` 목록 단언이, 오류로 끝내면 업로드 200·state 단언이 잡는다. 망가뜨림은 읽기 전용 리뷰라 직접 돌리지 않았고, 보고서의 두 FAIL 결과가 단언과 맞는다.
7. `adapters/releases`와 `adapters/package.json`은 diff에 없다. 마지막 게시판은 0.1.11(99bf93bf, 2026-12-10)이고 `relayDetail`은 9bfbafc8(2026-12-31)에 생겨 보고서의 옛 설치본 설명이 맞다.

예외: 없음. 확인하지 못한 것: 파일 시험 망가뜨림의 직접 실행, `-race`, 진짜 앱 연결(구현자 보고와 같음).
