# SCORE-BOOST-004-DEV 리뷰 보고

- base: b30c72fb1f7f9bf95e09c92c4a2ccb4bcb0dd05c (과제 기준 29b2cdbe, 그 사이는 배정 준비 커밋 하나)
- head: 9c9aa460cac0c74320010cdb4fc15eb59ade7510
- snapshot: D:/workspace/.fullops-review-acbb7cf2
- 리뷰어 세션: 59050fb1-230d-4759-bc76-1185369eb62c (구현자 befc70f9-… 와 다르다)

## 요약

지시서 `dev.r0.md`의 할 일 1~8을 diff와 대조했다. 적용한 규칙은 `.fullops/guide/rules/common/`(보안 포함)과 `targets.json`의 경로별 문장(문서는 실제 동작과 맞는지, dict.json은 설정 일관성)이다. snapshot만 읽었고 lint와 시험은 다시 돌리지 않았다. lint 증거는 `lint.json`(head 5bc0e41d, product-lint·product-test 통과, SIZE-001 경고 두 건)이다. 5bc0e41d와 9c9aa460 사이에는 `dev.r0.md`만 바뀌어 코드에 대한 증거로 충분하다. `dev.r0.md`와 `qa/report.md`는 preset에 따라 skipped로 두었지만, 할 일과 검증 주장을 대조하려고 읽었다.

## 발견 사항

high·critical·medium은 없다. low 두 건이다(둘 다 시험 공백이고 동작 결함은 아니다).

1. low [버그] `web/src/pages/connect.jsx:216-227`: 웹 앱의 held-service 갈래를 보는 web 시험이 없다. 서버 틀 쪽은 통합 시험이 두 갈래를 모두 본다. 옛 held 갈래에도 시험이 없었으니 전부터 있던 공백이다.
2. low [버그] `internal/relay/connect_refusal_test.go:147-171`: 새 시험이 핸들러를 거치지 않고 `respond`를 직접 부른다. 지금 `/v1/send`와 `/v1/agents`가 쓰는 길(`http.go` `operation()` → `respond`)과는 맞다. 다만 핸들러가 바뀌면 이 시험은 그 변화를 잡지 못한다.

nit은 없다.

## lead가 꼭 보라고 한 것

1. **synthetic.ts의 세 단언**: 셋 다 계속 확인한다. 하나도 느슨해지지 않았고 오히려 좁아졌다.
   - 요청 유형과 시간 단위: `<dt>요청 유형</dt><dd>일정 가능 시간 확인</dd>`(`gateKinds["schedule.query"]`)과 `<dt>시간 단위</dt><dd>30분</dd>`(synthetic.ts:83의 `granularity_min: 30`)을 본다.
   - 대기 중: 상태 칸 배지 정규식이 ` 대기`를 본다. gate 상태 가운데 "대기"로 그려지는 것은 `pending`뿐이다(i18n.go `badges`의 queued·leased는 gate 상태가 아니다).
   - 공개 안 됨: `gateScopes["schedule.query"]`의 문장을 본다. 옛 단언의 `disclosure policy absent`(store.go:453)도 의도별로 고정된 문장이었으니, 같은 사실을 사람 말로 보는 셈이다.
   - 옛 단언은 원문 키(`granularity_min`)만 봤다. 새 단언은 dt/dd 쌍과 값까지 본다.
2. **다른 기존 시험의 기대 값**: 바뀌거나 약해지거나 지워진 곳은 없다.
   - authz 두 시험: 대조만 더했다.
   - remote_friend_ask:
     - 비교하는 코드를 둘에서 넷으로 늘렸다.
     - "full requests" 시험은 같은 기대에 mineFull 문장이 있는지, serviceFull 문장이 없는지를 더 본다.
     - 새 서비스 상한 시험은 끝나면 자기가 넣은 행을 치운다.
   - failure-reasons: 경우만 더했다.
   - files_rekey_test.go: 옛 본문을 그대로 `endsOldDownloadAddress`로 옮겼다. 첫 주소 성공, 바꾼 뒤 실패, 파일 유지, 새 주소 성공의 단언 넷이 모두 남았다. 이어 쓰기와 키 교체가 이 본문을 함께 쓴다.
3. **rotateLocal의 범위**: 부르는 곳은 셋이다.
   - `rekey`(connections.go:148). `rekey`는 `rotateLocal`을 부르므로 이어 쓰기 동작은 그대로다.
   - 키 교체(connections.go:298).
   - remote_auth.go:813의 `rekey`.
   - 지우는 것은 `f.To == agent && f.Ready`인 파일의 `Link`(내려받기)뿐이다. 올리기 주소(`Ready=false`)와 다른 에이전트의 주소는 건드리지 않는다.
   - 이미 시작한 GET은 거래 안에서 `Link`를 먼저 비우고 내보내므로(files.go:431) 끊기지 않는다.
   - 남은 원격 설치는 다음 받기(files.go:305 `fileLink`)에서 언제든 새 주소를 받는다. 키 교체 때 원격 설치가 받아 둔, 아직 안 쓴 주소도 함께 끝난다. 이 동작은 코드 주석과 interface-design.md에 적혀 있고 결함이 아니다.
4. **connectNext 이동**: `errorBody`를 쓰는 연결 길 다섯 자리는 모두 값으로 돌려 `connectionResponse`로 나간다.
   - device.go:110, device.go:115
   - member_agents.go:488, member_agents.go:491, member_agents.go:507
   - 연결 라우트는 `/v1/connect/start`, `/v1/connect/poll`, `/v1/connect/{info,prepare,complete}`가 전부다(member_agents.go:239-250). 거래 자체가 실패해 `respond`로 가는 길은 이 두 코드를 내지 않는다.
   - 그래서 1c의 까닭과 다음 할 일은 연결 길에서 그대로 붙는다. `TestConnectJSONRefusalSaysCauseAndNextStep`도 그대로다.
5. **held와 held-service가 드러내는 것**: `friendsFull`은 요청자 자신의 대기 수와 서비스 전체 수만 센다. 상대 코드를 받지 않으므로 답이 상대에 따라 달라질 수 없다.
   - "보냈습니다" 쪽에서는 네 코드(있는, 없는, 내 것, 나를 막은 사람의 것)의 HTML이 일회용 code만 빼고 같다는 단언이 있다.
   - 차단 행 fixture는 실제 block 경로(human.go:370-380)와 같은 모양이다: `A=blocker`, `BlockA`, `requestFriend`에서 `hidden`.
6. **글의 일치**:
   - 템플릿의 ko 두 문장, i18n_en_connect.go의 en, dict.json의 ko/en, connect.jsx의 키가 글자까지 같다.
   - 지운 옛 문장은 코드 어디에도 남지 않았다.
   - 한 줄 명령 안내는 QA 보고 5절의 실제 실행(빈 `CLAUDE_CONFIG_DIR`, Claude Code 2.1.358)과 맞는다.
   - 확인하지 못한 부분(창을 닫았을 때 login이 기다리는지)은 "아직 기다리고 있으면"이라는 조건으로 썼다. 사실처럼 적지 않았다.
7. **`\p{Cf}`**: 한글과 라틴 글자는 Cf가 아니다. `connectNext`의 두 설명은 ASCII 영어뿐이라 버려지지 않는다. 버려지는 것은 U+200B·U+202E·U+FEFF·ZWJ 같은 서식 문자가 섞인 설명뿐이다. 이때는 설명만 빠지고 코드와 실패 글은 남는다.
8. **connect-simple.test.ts 한 번 실패**: 이번 변경과 관련이 없다는 말이 맞다.
   - 이 시험은 `createServer`로 만든 가짜 relay와 이야기하고 Go 코드를 거치지 않는다.
   - 가짜 relay가 주는 거절에 `error_description`이 없다. 그래서 core.ts의 정규식 변경이 닿지 않는다.
   - `Date.now() + 1000`의 1초 capacity 같은 시간 의존 경우가 있다.
   - 원래 코드로 두 번 돌려 두 번 다 통과했다는 기록과도 맞는다.

## 예외

- 지시서는 할 일 1 말고 기존 기대 값을 바꾸지 말라고 했다. 이를 어긴 곳은 찾지 못했다.
- `requestFriend`의 `len(st.Friends) >= 20000` 상한은 동의 화면이 미리 보지 않는다. QA 보고가 범위 밖으로 적은 대로 전부터 그렇고, 답이 상대에 따라 달라지지 않아 정보도 새지 않는다.

## 결론

accept. 미해결 critical·high·medium은 없다. low 두 건은 수락을 막지 않는다. `PLANS.md`의 후속으로 남긴다(웹 RemoteReturn held·held-service 렌더 시험, `/v1/send` 거절 본문을 HTTP 핸들러를 거쳐 단언하기).
