---
id: handover-dev
title: SCORE-BOOST-004-DEV — 옛 합성 확인의 문구를 지금 화면에 맞추고 셋째 묶음 리뷰의 low와 nit을 고친다
status: draft
updated: 2026-12-31
owner: dev
summary: 옛 합성 확인의 문구를 지금 화면에 맞추고 셋째 묶음 리뷰의 low와 nit을 고친다
key: SCORE-BOOST-004-DEV
role: dev
goal: 옛 합성 확인의 문구를 지금 화면에 맞추고 셋째 묶음 리뷰의 low와 nit을 고친다
base: 29b2cdbe07aeda547b226c1b410bd818c4331139
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-004-DEV — 옛 합성 확인의 문구를 지금 화면에 맞추고 셋째 묶음 리뷰의 low와 nit을 고친다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 아래 할 일. 데이터베이스 변경(migration), 운영 접속, 배포, 채점은 승인되지 않았다. 기존 시험의 기대 값은 할 일 1에 적은 것만 바꿀 수 있다. 그 밖에 필요하면 멈추고 preamble의 `ask`로 묻고, 답을 기다리는 동안 다른 할 일을 한다.
- 상위 의도와 맡는 성공 기준: 셋째 묶음의 후속(쿠어 중계 msg_81980f0a61e6). 확인 스크립트가 다시 믿을 수 있고, 막힌 사람이 맞는 안내를 본다.
- 병합 전에 만들지 않은 세션의 독립 리뷰를 꼭 받는다. 리뷰는 lead가 맡긴다. 코드 양이 적어도 생략하지 않는다.

## 현재 상황과 확인 근거

- 운영은 e807679f다. `make verify-mvp`의 끝에 있는 `adapters/dist/synthetic.js` 두 단계(그냥, `--seed`)가 실패한다. 직전 운영 판 bcf50d2c에서도 같다. 통합 시험(-race)과 `trial-check.js`는 통과한다.
- synthetic.ts:215는 소유자 승인 화면에 `granularity_min`, `pending`, `disclosure policy absent`라는 글이 있기를 기대한다. 지금 화면은 사람 말로 그린다(gate_summary.go의 `gateKinds`, `gateScopes`, "시간 단위"). `--seed` 없는 실행은 이 단언이 깨진 뒤 `knowslink_pull_once`가 isError로 끝났다고 나온다. 뒤따른 실패인지 따로 있는 실패인지는 확인하지 않았다.
- 리뷰 발견의 근거: `.fullops/tasks/SCORE-BOOST-003-DEV/reviews/1ec552c4a754/report.md`, `.fullops/tasks/SCORE-BOOST-003-WEB/reviews/c42734a3b601/report.md`

## 적용 기준과 예외

- 할 일 1의 허락(주인 답 "고치기"): 확인하는 내용은 그대로 두고 문구만 지금 화면에 맞춘다. 단언을 지우거나 느슨하게 하지 않는다. 지금 화면에 셋 가운데 빠진 것이 있거나 뒤에서 다른 것이 실패하면 고치지 말고 `ask`로 알린다. 다른 기존 기대 값에는 이 허락이 해당하지 않는다.
- 뜻이 그대로이고 말만 친절해진 거절·안내 문구는 바꿔도 된다. 바뀐 기대 값을 보고서에 모두 적는다.
- 친구 요청의 보안 조건은 그대로다: 없는 코드, 있는 코드, 나를 막은 사람의 코드, 내 코드의 답이 같다. 남의 상태가 드러나지 않는다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`: 이 역할의 지난 결정·교훈
- 위의 두 리뷰 보고서

## 해야 할 일과 파일 소유권

web 과제가 돌고 있지 않으니 아래에 적은 `web/**` 파일도 이 과제가 고친다. 줄 번호는 리뷰한 커밋의 것이다.

- [x] 1. `adapters/src/synthetic.ts`의 화면 단언을 지금 소유자 승인 화면의 말로 맞춘다. 전에 보던 셋을 계속 하나씩 본다: 무엇을 허락하는지(요청 유형과 시간 단위), 아직 대기 중인지, 허락해도 공개 정책이 없어 상대에게 공개되지 않는다는 것. 그 뒤의 승인과 거절 흐름까지 두 단계가 끝까지 통과하는지 본다. 셋 가운데 하나를 화면에서 빼면 실패하는 것을 한 번 확인하고 되돌린다.
- [x] 2. 키 교체(`rotateLocal`, connections.go:296)도 이어 쓰기(`rekey`)처럼 그 에이전트가 받은 파일의 옛 내려받기 주소를 곧바로 끝낸다. 파일은 그대로이고 새 키로 새 주소를 받는다. `files_rekey_test.go`처럼 시험을 더한다.
- [x] 3. 연결용 안내(`connectNext`, device.go:134)를 연결하는 길의 거절에만 붙인다. `/v1/send`의 서명 실패와 owner API의 agent ID 중복에는 붙이지 않는다. 두 쪽을 모두 단언한다.
- [x] 4. 동의 화면에서 친구 요청이 가지 않았을 때의 글(remote_auth.go:716)을 까닭에 맞춘다. 내가 보낸 요청이 많은 경우에만 "보낸 요청을 정리하라"고 한다. 서비스 전체 상한이면 지금은 요청을 보낼 수 없으니 나중에 친구 화면에서 다시 보내라고 한다. 서버 틀, connect.jsx, ko와 en 사전을 함께 맞춘다.
- [x] 5. 한 줄 명령의 안내(web/src/mcp-guide.jsx:19)에 두 경우를 더한다: 이미 knowslink를 등록해 add가 오류를 내도 로그인은 이어진다는 것, 로그인 창을 닫거나 실패했으면 터미널에서 `claude mcp login knowslink`를 다시 실행한다는 것. 실제 명령이 그렇게 도는지 빈 설정 폴더와 로컬 주소로 확인하고 쓴다. 길게 늘리지 않는다. README 두 곳과 어긋나면 함께 맞춘다.
- [x] 6. 어댑터가 relay의 설명을 보일 때(core.ts:117) 보이지 않는 서식 문자(`\p{Cf}`, 방향 바꾸기 등)가 있어도 버린다. failure-reasons.test.ts에 경우를 더한다.
- [x] 7. 동의 화면의 답 비교 시험(remote_friend_ask_integration_test.go:170)에 내 코드와 나를 막은 사람의 코드를 더한다.
- [x] 8. authz_http_integration_test.go:168-187의 CSRF 시험과 다른 audience 시험에 "올바른 요청은 통과한다"는 대조를 더한다.

## 완료 기준과 검증

- 목표 숫자: `python3 scripts/make.py verify-mvp`가 끝까지 통과(종료 코드 0).
- 확인 명령: `python3 scripts/make.py lint`, `go test ./internal/relay/`, `npm test --prefix adapters`, `node --test web/test/*.test.js`, 바꾼 통합 시험. 끝에 `python3 scripts/make.py verify-mvp` 한 번(통합 시험 전체를 -race로 돌리는 것이 들어 있고 10분쯤 걸린다). 노드는 레포의 `.devtools/node-v22.22.2-win-x64`를 make.py가 고른다.
- 낮추지 않을 조건: 기존 시험의 기대 값(할 일 1 말고), 친구 요청의 보안 조건, 남의 것이 있는지 드러내지 않는 것.
- 멈출 때: 같은 실패를 세 번 고쳐도 남으면 `ask`로 묻는다.

## 갱신할 산출물

- `.fullops/tasks/SCORE-BOOST-004-DEV/qa/report.md`(할 일마다 바뀐 것, 시험 이름과 결과, 바뀐 기대 값, 확인하지 못한 것)
- 동작이 문서와 달라지면 interface-design.md

## 제약·협업·후속

- 같은 PC에서 다른 사람이 시간을 재는 시험을 도커로 돌릴 수 있다. 무거운 것은 한 번에 하나만 돌린다. `mabu-`로 시작하는 컨테이너와 다른 워크트리는 건드리지 않는다. 도커 이름은 `kl-score4-`로 시작하고, 끝나면 이름을 지정해 치운다(verify-mvp가 남긴 `knowslink-mvp-…` 이미지 포함). prune은 쓰지 않는다.
- 비밀값, .env, 키, 토큰은 열지 않는다. 실제 회원의 메시지·메모리·정보를 읽지 않는다.
- 임시 파일과 로그는 주 체크아웃의 `.devtools/score-boost-004/`에 둔다.
- 한도나 계정을 묻는 화면이 뜨면 고르지 않는다.

## 완료 보고

- 증거: [tasks/SCORE-BOOST-004-DEV/qa/report.md](../tasks/SCORE-BOOST-004-DEV/qa/report.md). 구현 9a7a9182, `python3 scripts/make.py verify-mvp` 종료 0(통합 -race 전체, synthetic 두 단계, trial-check).
- 디자인 스킬: 없음(화면 구조·스타일은 바꾸지 않았다. 동의 화면 held 문장 둘과 안내 문장만 바꿨다)
- 남은 일: 병합 전 독립 리뷰(lead가 맡김). 로그인 창을 닫았을 때 `claude mcp login`이 기다리는지는 OAuth를 끝까지 하는 로컬 relay가 없어 보지 못했다(안내는 조건부로 씀).
