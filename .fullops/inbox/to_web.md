---
id: handover-web
title: SCORE-BOOST-003-WEB — 첫 메시지까지 사람이 하는 일을 15개 이하로 줄이고 막힌 연결·빈 화면·이어 쓰기 기본값을 고친다
status: draft
updated: 2026-12-31
owner: web
summary: 첫 메시지까지 사람이 하는 일을 15개 이하로 줄이고 막힌 연결·빈 화면·이어 쓰기 기본값을 고친다
key: SCORE-BOOST-003-WEB
role: web
goal: 첫 메시지까지 사람이 하는 일을 15개 이하로 줄이고 막힌 연결·빈 화면·이어 쓰기 기본값을 고친다
base: ab1089e04110d9aaad7bc7e2d7e7c6ebc55552db
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-003-WEB — 첫 메시지까지 사람이 하는 일을 15개 이하로 줄이고 막힌 연결·빈 화면·이어 쓰기 기본값을 고친다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 아래 할 일. 데이터베이스 변경(migration), 새 공개 주소, 운영 접속, 배포, 기존 시험의 기대 값 변경은 승인되지 않았다. 필요하면 멈추고 preamble의 `ask`로 묻고, 답을 기다리는 동안 다른 할 일을 한다.
- 상위 의도와 맡는 성공 기준: [SCORE-BOOST-003](../docs/planning/intents/SCORE-BOOST-003.md)의 S1, S2, S4, S5
- 병합 전에 만들지 않은 세션의 독립 리뷰를 꼭 받는다. 코드 양이 적어도 생략하지 않는다.

## 현재 상황과 확인 근거

- 지금 첫 메시지까지의 22개(기준표 1b의 세는 법, 새 회원, Claude Code, 친구 코드를 이미 받음, 친구가 바로 수락): 1 명령 복사, 2 터미널로, 3 붙여넣기, 4 Enter, 5 "Google 계정 확인", 6 계정 고르기, 7 Google 계속, 8 "이 설치 연결 승인", 9 안내 탭으로, 10 "친구 화면" 링크, 11 내 이름 넣기, 12 "저장하고 친구 화면으로 이동", 13 친구 코드 넣기, 14 동의란, 15 "친구 요청 보내기", 16 안내로 돌아가기, 17 첫 메시지 명령 복사, 18 터미널로, 19 붙여넣기, 20 민지를 친구 이름으로 바꾸기, 21 Enter, 22 knowslink_send 허락.
- 5~8, 14, 22와 친구의 수락은 안전 단계다. 없애거나 미리 골라 두지 않는다.
- 처음 연결은 늘 로그인이 필요하다(remote_auth.go `remoteConsent`의 `login`). 동의 화면에 온 회원은 방금 로그인을 마쳤다.
- invalid_signature와 key_exists는 connections.go에서 코드만 JSON으로 나간다(device.go `connectionResponse`, http.go `respond`). remote_account는 다른 Google 계정이라는 까닭을 말하지 않는다(remote_auth.go `consentRefused`, device.go의 403). 기기 연결 화면의 503은 "잠시 뒤 다시 시도하세요."뿐이다(device.go `devicePage`).
- 홈(talk.jsx:175)과 에이전트(agents.jsx:682)의 빈 화면은 "첫 에이전트를 추가하세요"뿐이다. 새 대화에 친구가 없을 때도 할 일만 말한다.
- device.go:182가 `reattachDefault`로 이어 쓰기를 미리 고른다. 원격 동의 화면은 고르지 않는다(remote_auth.go의 F-01 주석).
- 첫 화면과 홈의 LCP p75는 2,296ms다(`scripts/rsi_score_ux.mjs`, 왕복 150ms, 1.6Mbps, 빈 캐시). 다음 문턱은 1,800ms다.

## 적용 기준과 예외

- 허락된 기대 값 변경: 뜻이 그대로이고 말만 친절해진 거절·안내 문구. 그 밖은 묻는다. 기존 문장을 남기고 까닭을 더하면 대개 시험을 바꿀 일이 없다.
- 안내만 짧게 쓰고 실제로 할 일이 남으면 줄인 것이 아니다. 복사 단추만 빼서 세는 수를 줄이지 않는다. 명령을 고치면 실제 사용자가 덜 하게 되는지로 판단한다.
- 화면 글은 한국어와 영어를 함께 고친다. 서버 틀(Go template)과 웹 앱이 같은 화면을 그리면 둘 다 맞춘다.

## 먼저 읽을 문서

- `.fullops/guide/roles/web.md`: 이 역할의 지난 결정·교훈
- `.fullops/rsi/rubric.toml`의 1b, 1c, 8a~8f(읽기만 한다)
- `.fullops/docs/evaluations/RSI-SCORE-2026-12-31/confirm.md`와 `evidence.md`의 1b, 1c, 8d

## 해야 할 일과 파일 소유권

이 과제의 파일: `web/**`, `internal/relay/`의 remote_auth.go, connections.go, device.go, google.go, human*.go, member*.go, i18n*.go와 그 시험, reattach_test.go, `adapters/src/connect*`와 코드를 보이는 어댑터 파일, README.md·README.en.md의 연결 안내.
dev 과제가 동시에 고치는 파일은 건드리지 않는다: remote_tools.go, remote_refusal.go, files.go, store.go, connections.go의 `rekey` 함수, memory_integration_test.go, files_integration_test.go, autosetup_fixture_test.go, `mcp/**`, interface-design.md, mockups/service-member-ui.md. http.go를 고쳐야 하면 `respond` 주변만 고치고 보고서에 적는다.

- [ ] 1b: 22개를 15개 이하로 줄인다. lead가 고른 길은 아래와 같다. 더 나은 길이 있으면 바꾸고 까닭을 `fullops decision add --chose`로 적는다.
  - 원격 동의 화면에 "친구 코드가 있으면 함께 요청하기(선택)" 자리를 둔다. 이름 없는 회원의 내 이름 칸, 친구 코드 칸, 지금 친구 화면과 같은 글의 동의란이 있고, 접지 않고 보인다. "이 설치 연결 승인" 한 번으로 연결과 친구 요청이 함께 간다. 9, 10, 12, 15, 16이 사라진다.
  - 비워 두면 지금과 똑같이 연결만 된다. 코드를 넣고 동의란을 고르지 않았거나 이름이 규칙에 안 맞으면 422로 넣은 값을 지키고 까닭을 말한다. 이때 연결도 승인되지 않는다. 동의란은 비어 있는 채로 시작하고, 친구 코드를 주소의 값으로 미리 채우지 않는다. 친구 요청은 기존 `requestFriend`와 같은 한도와 같은 답을 쓴다. 코드가 실제로 있는지 드러내지 않는다. events 범위의 동의 화면에는 두지 않는다. 취소하면 아무 요청도 가지 않는다.
  - 터미널 명령 끝에 Claude Code를 여는 것까지 묶어, 승인한 뒤 터미널로 돌아와 첫 글을 부탁하고 Enter를 누르면 되게 한다. 여러 줄을 한 번에 붙이면 `claude mcp login`이 다음 줄을 입력으로 먹을 수 있다. 실제 터미널에서 로컬 릴레이로 확인한다(운영에 등록하지 않는다). Windows PowerShell 5.1, PowerShell 7, bash, zsh에서 되는 꼴을 고른다. 확인하지 못한 셸은 보고서에 적는다. 되는 꼴이 없으면 명령을 그대로 두고 다른 행동을 줄인다.
  - 안내의 "친구 화면" 링크는 새 탭으로 열어 안내가 남게 한다(새 탭이라는 것을 낭독기에도 알린다). 코드를 나중에 받은 사람은 이 길을 쓴다. 이름과 친구 요청을 한 화면에서 끝낼 수 있으면 함께 줄인다.
  - 친구가 수락하기 전에는 보낼 수 없다는 것을 안내에 사실대로 적는다.
  - 새 22개 목록처럼 바뀐 길의 행동을 하나씩 적어 보고서에 넣는다. 엄하게도 한 번 센다.
- [ ] 1b의 시험: 함께 요청하기의 성공, 동의란 없음, 이름 틀림, 코드 없음(연결만), 취소, 한도에 걸림, events 범위를 단언한다. CSRF와 5분 재확인은 지금처럼 앞에서 막힌다.
- [ ] 1c: invalid_signature, key_exists의 JSON 답에 `error_description`을 더해 까닭과 다음 할 일을 말한다. 어댑터가 그 글을 사용자에게 보이는지 확인하고, 코드만 보이면 함께 보이게 한다. remote_account는 다른 Google 계정으로 로그인했다는 까닭을 말한다(원격과 기기 화면 모두). 기기 화면의 503은 서버가 지금 답하지 못했다는 까닭과 링크를 다시 여는 법, 기한이 지났을 때 할 일을 말한다. 그 밖의 unavailable이 연결 도중 사람에게 보이는 자리도 찾아 맞춘다. 영어도 함께 고친다.
- [ ] 8d: 홈, 에이전트, 새 대화의 빈 화면이 상태("아직 연결한 에이전트가 없습니다", "아직 친구가 없습니다")와 할 일을 함께 말한다.
- [ ] 8e: 로컬 기기 동의 화면은 "새 에이전트로 연결"이 기본이다. 422로 다시 그릴 때는 고른 값을 지킨다. `reattachDefault` 함수와 그 단언(reattach_test.go:265, 280)은 lead가 답을 전할 때까지 남긴다.
- [ ] 8f: 첫 화면과 홈의 LCP를 잡는 요소와 요청 순서를 먼저 재고 원인을 보고서에 적는다. 작은 변경(대략 50줄 안, 의존성 추가 없음)으로 p75가 눈에 띄게 줄면 넣는다. 크면 하지 않고 재 본 값과 필요한 변경을 보고한다. 1.8초를 맞추려고 화면을 비우거나 늦게 그리지 않는다. 따로 커밋한다.

## 완료 기준과 검증

- 목표 숫자: 1b 15개 이하(못 하면 20개 이하). 1c의 네 코드 모두 까닭과 다음 할 일. 8b, 8c는 24화면 모두 그대로 통과.
- 확인 명령: `python3 scripts/make.py lint`, `node --test web/test/*.test.js`, `go test ./internal/relay/`, 통합 시험은 `go test -tags=integration -count=1 -run '<바꾼 시험>' ./internal/relay/`, 화면은 기준표 8b의 명령. 전체 통합 시험은 끝에 한 번만 돌린다.
- 낮추지 않을 조건: 로그인, 두 동의, 권한 확인, 친구 수락. 기존 시험의 기대 값. 8a의 누름 수와 8b, 8c.
- 멈출 때: 같은 실패를 세 번 고쳐도 남으면 `ask`로 묻는다. 8f는 두 번 고쳐도 줄지 않으면 멈추고 보고한다.

### UI 작업의 디자인 기준과 검증

- 디자인 문서(`쓰는 기기`를 적은 곳) / 테마·토큰 정본 경로: 휴대폰 폭 390과 데스크톱. 토큰은 `web/src/themes/knowslink.mjs`
- 디자인 스킬(만들 때 하나, 비평할 때 하나) / 크게 바꾸는 화면(30줄 이상)이면 견줄 쪽의 URL과 상태 / 가린 견주기(기본 안 함): `fullops:fullops-frontend` / 동의 화면은 지금 화면과 견준다 / 안 함
- 재사용할 공용 컴포넌트 / 허용 변경 / 피할 스타일: Astryx의 TextInput, CheckboxInput, Banner와 talk.jsx의 친구 요청 칸 / 기존 화면 안의 자리 추가와 글 / 새 색, 새 카드 꼴
- 디자인 lint 명령·cwd: 없음
- 테마 전환 뒤 확인할 화면(테마를 바꿀 때만): 해당 없음

## 갱신할 산출물

- README.md와 README.en.md의 연결 순서(명령이 바뀌면), `.fullops/tasks/SCORE-BOOST-003-WEB/qa/report.md`(행동 목록, 바뀐 글, 시험 결과, LCP 전후, 확인하지 못한 것, 동의 화면 ko·en 캡처)

## 제약·협업·후속

- 새 주소를 만들지 않는다. 운영의 공개 터널은 허용한 경로만 통과시켜서 새 주소는 따로 승인이 필요하다.
- 이 PC에서 다른 레포(mabu)가 시간을 재는 시험을 도커로 돌리고 있다. `mabu-*` 컨테이너와 워크트리는 건드리지 않는다. 무거운 것(도커 통합 시험, 화면 측정, `-race` 전체)은 이 레포를 통틀어 한 번에 하나만 돌린다. 시작 전에 `docker ps`로 `kl-` 컨테이너가 없는지 보고, 있으면 dev 과제가 쓰는 중이니 가벼운 일을 먼저 한다. 서로 상관없는 가벼운 검사는 함께 돌려 시간을 줄인다. LCP를 재는 동안에는 다른 것을 돌리지 않는다.
- 컨테이너 이름은 `kl-score3web-`으로 시작하고 끝나면 이름을 지정해 지운다. 로그와 측정은 `D:/workspace/KnowsLink/.devtools/score-boost-003-web/`에 둔다.
- 비밀값, `.env`, 키, 토큰을 열지 않는다. 실제 회원의 내용을 읽지 않는다. 실제 계정으로 로그인하지 않는다. Claude 계정이나 권한을 묻는 창은 고르지 않고 알린다.
- 묻지 않고 정한 것은 `fullops decision add --key SCORE-BOOST-003-WEB --chose …`로 적는다.

## 완료 보고

- 증거: `tasks/<과제 키>/qa/report.md`
- 남은 일:
