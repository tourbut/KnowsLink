# SCORE-BOOST-007-DEV 리뷰 보고

- base: 444c23a686412dce7a575b6362339bdf73dc245d
- head: 7deda0d77e31aba0df837425e16937b0e86dcf0c
- snapshot: D:/workspace/.fullops-review-b075c8e4

## 요약

- 리뷰어 세션: c3d0eead-28a0-4540-9df8-50d366db2d23(구현자 7b5bd74b…와 다름). snapshot만 읽었고 lint·시험은 다시 돌리지 않았다.
- 기준: merge_base 444c23a6 ~ head 7deda0d7. 적용 규칙: 지시서 `dev.r0.md`의 완료 기준·낮추지 않을 조건, `.fullops/guide/rules/common/`(보안 포함), targets.json 경로별 규칙(문서 2건은 프리셋 skipped).
- lint 증거: `lint.json`은 head 5a23830a(product-lint·product-test PASS). 5a23830a..7deda0d7은 `.fullops` 기록 파일(인박스→`dev.r0.md` 이동)만 바뀌어 코드 증거가 head를 덮는다.
- 외부 SDK 새 API 없음(Context7 불필요).

## 발견 사항

high·critical 0, low 2(result.json).

1. low [버그] `mcp-text.ts:110` — 수동 receive가 `autoStarted()`를 지난 뒤 시작되는 `startAuto`(receive 도중 connect 완료)와는 여전히 나란히 lease할 수 있고, 근본인 `Inbox.store`의 pid 고정 tmp 이름(EEXIST)은 남았다. 후속 과제로 store의 동시 같은 id 처리를 권한다.
2. low [버그] `mcp-text.ts:102-110` — 시작 중이면 수동 receive가 busy를 쥔 채 ACL 검사 제한 시간만큼(바쁘면 수십 초) 기다린다. 제한은 있고 영구 대기는 아니다.

## lead 질문에 대한 답

1. 까닭 설명(같은 프로세스 두 저장이 `<id>.json.<pid>.tmp`를 `open(wx)` → EEXIST → `publicFailure` failed)은 `inbox.ts:33`과 `mcp-text.ts`의 serial 없는 pull 경로와 맞는다. `beginAuto`는 전부 try/catch 안이라 사슬이 거절로 남지 않는다(`starting`은 항상 이행). 멈춤은 `memberTransport`/`Inbox.open`의 ACL 검사 제한 시간(10초)으로 묶인다. 앞선 시작이 실패해도 뒤 시작은 다시 돈다(state.auto 없음, autoError만 설정).
2. 기다림은 시작 시간만큼이며 별도 제한·취소는 없다(finding 2). `KNOWSLINK_AUTO_RECEIVE=off`·codexHost는 `beginAuto`가 바로 끝나 사실상 즉시 지나가고, Codex는 전처럼 `s`가 receiver다. 동작 변화 없음.
3. 새로 사라지거나 두 번 보이는 길은 없다. 고침은 직렬화만 더했다. 다른 프로세스 동시 받기는 pid가 달라 tmp가 겹치지 않고 store의 기존 중복 처리 그대로다(변경 없음). 남은 같은 프로세스 창은 finding 1.
4. 재현(`leaseAt`, 같은 메시지 pull 답을 첫 pull 뒤 2초에 함께 돌려줌, ack에서 풀림)은 고치기 전 경쟁을 결정적으로 만든다. QA 보고 기록: 고치기 전 8중 6·4중 3 실패, 고친 뒤 20중 0. 제한 시간·재시도·건너뛰기 변경 없음. 단언은 `error` 칸을 더해 오히려 엄격해졌다. 다만 큐가 있는 모든 pull이 2초 늦어 시험이 약 15초 길어졌다(33→48s). 리뷰어는 고치기 전 실패를 직접 다시 돌리지 않았다.
5. `browser`는 path가 authorize이고 Accept에 `text/html`이 있을 때만 참 — `authorizeRefused`(remote_auth.go:582)와 같은 가르기다. 그 밖은 `respond(w,nil,err)` 그대로이고 시험이 Accept 없음·`application/json`을 바이트 비교한다. 화면은 상수 `storeStopped`와 `statusFor(err)`(503)만 쓰고 요청 값을 되비추거나 내부 정보를 드러내지 않는다.
6. 기존 기대 값 변경은 `store_stopped_integration_test.go`의 authorize 한 줄 제거뿐이다(같은 바이트 비교를 Accept 없음·json으로 옮기고 html 화면 단언 추가). `connect-simple.test.ts`의 기대 값은 바뀌지 않고 `error: undefined`만 더해졌다. 다른 변경 없음.

## 결론

accept. 지시서 완료 기준(까닭 하나를 코드로 짚음, 되풀이 20번 실패 0, authorize Accept 가르기와 ko·en 단언, 주석 정리)을 diff와 QA 보고가 충족한다. 미해결 low 2건은 `PLANS.md` 후속 후보로 남긴다(store의 동시 같은 id EEXIST 처리).

## lead가 꼭 보라고 한 것

1. 받기 충돌(`mcp-receive.ts`, `mcp-text.ts`): 까닭 설명(EEXIST 경쟁)이 코드와 맞는가. `startAuto`를 줄 세운 뒤 앞선 시작이 던지거나 끝나지 않으면, 뒤의 시작과 손으로 받기가 영영 막히거나 계속 실패하는가. `starting`이 거절된 채 남는 길이 있는지 꼭 본다.
2. 손으로 받기가 기다리는 동안 사용자가 보는 것: 자동 받기가 시작 중이면 얼마나 기다리나. 제한 시간이나 취소가 있는가. 자동 받기가 꺼진 폴더(`KNOWSLINK_AUTO_RECEIVE=off`)와 Codex 길은 그대로인가.
3. 메시지가 사라지거나 두 번 보이는 길이 새로 생기는가. 같은 메시지를 다른 프로세스가 동시에 받는 때는 어떤가.
4. 시험: `connect-simple.test.ts`의 새 재현이 고치기 전 코드에서 실제로 실패하는가. 제한 시간을 늘리거나 단언을 느슨하게 한 곳이 있는가.
5. `capacity.go`: `/remote/oauth/authorize`가 Accept에 text/html이 있을 때만 화면이고, 없거나 application/json이면 전과 같은 바이트인가. 화면이 내부 정보를 드러내거나 요청의 값을 그대로 되비추는가.
6. 기존 기대 값 변경은 `store_stopped_integration_test.go`의 authorize 한 줄뿐인가(쿠어에게 묻는 중이다). 다른 곳도 바뀌었으면 어느 것인지 적는다.

도커와 전체 시험은 돌리지 않는다. 어댑터 시험과 Go 단위 시험은 돌려도 된다.
