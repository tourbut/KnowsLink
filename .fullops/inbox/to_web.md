---
id: handover-web
title: "SCORE-BOOST-009-WEB — Claude Code의 폴더 신뢰 창을 바르게 안내하고, 그 창까지 넣어 첫 메시지까지 할 일을 15개 이하로 줄인다"
status: draft
updated: 2026-12-31
owner: web
summary: "Claude Code의 폴더 신뢰 창을 바르게 안내하고, 그 창까지 넣어 첫 메시지까지 할 일을 15개 이하로 줄인다"
key: SCORE-BOOST-009-WEB
role: web
goal: "Claude Code의 폴더 신뢰 창을 바르게 안내하고, 그 창까지 넣어 첫 메시지까지 할 일을 15개 이하로 줄인다"
base: e665977e5816fb4d65578f85354dfdddc00dc00c
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-009-WEB — Claude Code의 폴더 신뢰 창을 바르게 안내하고, 그 창까지 넣어 첫 메시지까지 할 일을 15개 이하로 줄인다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 연결 안내(`web/src/mcp-guide.jsx`와 그 글), 동의 화면의 글과 README의 같은 설명이다. 권한, Google 로그인 범위(scope), 서버의 허락 규칙을 바꿔야 하면 멈추고 묻는다. 병합 전 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: `.fullops/docs/planning/intents/SCORE-BOOST-009.md`의 S1, S3

## 현재 상황과 확인 근거

- 안내의 한 줄 명령은 끝에서 `claude "<첫 부탁>"`을 연다. 새 터미널은 홈 폴더에서 열리고, Claude Code는 처음 보는 폴더에서 믿는지 묻는 창을 띄운다. 채점자는 문서(code.claude.com/docs/en/errors)로만 홈 폴더의 신뢰가 저장되지 않아 매번 뜬다고 봤다. 아무도 창을 직접 띄워 보지 않았다.
- 지금 세는 15개: 1 명령 복사, 2 터미널로 옮김, 3 붙여넣기, 4 Enter, 5 Google 계정 고르기, 6 Google 계속, 7 내 이름 넣기, 8 친구 코드 넣기, 9 동의란, 10 "이 설치 연결 승인", 11 터미널로 옮김, (신뢰 창 답하기), 12 `knowslink_status` 허락, 13 "보내" 넣기, 14 Enter, 15 `knowslink_send` 허락. 신뢰 창을 넣으면 16개다.
- SCORE-BOOST-008-WEB이 실제 Claude Code에 가짜 서버를 붙여 "답하기 전에 보내지 않음"을 쟀다(그 과제의 `qa/report.md`). 같은 방법을 다시 쓴다.

## 적용 기준과 예외

- 없애거나 기본값으로 넘기지 않는 것: 로그인, 동의, 친구 수락, 폴더 신뢰, 도구 허용, 보내기 전 확인. 친구 코드와 동의는 앱이나 주소가 미리 채우지 않는다. 도구 허락을 미리 주는 방법(허용 목록, 실행 옵션)은 `knowslink_status` 하나뿐이어도 만들지 말고 먼저 `ask`로 묻는다.
- 신뢰 창을 건너뛰거나 미리 답하게 하는 옵션·설정·폴더 우회를 안내하지 않는다. 신뢰가 무엇을 뜻하는지(그 폴더의 파일과 설정을 Claude Code가 읽고 쓰고 실행할 수 있게 함) 창에 실제로 적힌 글에 맞춰 바르게 적고, 모르는 폴더면 믿지 말라는 뜻이 남아야 한다.
- 안내 글만 짧게 쓰고 실제로 할 일이 남으면 줄인 것이 아니다.

## 먼저 읽을 문서

- 위 의도 문서, `tasks/SCORE-BOOST-008-WEB/qa/report.md`
- 1b의 세는 법: `.fullops/rsi/rubric.toml`의 1b, `.fullops/docs/evaluations/RSI-SCORE-2026-12-31-B4/confirm.md`의 "1b 행동 목록"

## 해야 할 일과 파일 소유권

- [x] S1 확인: 진짜 터미널(Orca 터미널 등)에서 신뢰 창을 띄워 글, 선택지, 처음 고른 칸을 그대로 적는다. 경우: 새 빈 폴더 처음, 같은 폴더에서 허락한 뒤 다시, 홈으로 삼은 새 빈 폴더에서 처음과 다시. 먼저 어떤 실행본이 불리는지 확인하고, 따로 만든 설정 폴더(`CLAUDE_CONFIG_DIR`)와 홈(`USERPROFILE`, `HOME`), 가짜 서버로만 돌린다. 사용자의 진짜 Claude 설정, 로그인, MCP 등록은 읽거나 바꾸지 않는다. 앞뒤로 진짜 설정 파일의 수정 시각이 이 시험 때문에 바뀌지 않았는지 본다. Claude 계정이나 권한을 묻는 진짜 창이 뜨면 고르지 말고 알린다.
- [x] S1 안내: 한국어와 영어로 신뢰 창이 언제 뜨고 무엇을 묻는지, 무엇을 보고 답하는지 적는다. README에도 같은 설명 자리가 있으면 맞춘다.
- [x] S3: 할 일을 줄일 길을 찾는다. lead가 본 후보 하나: "보내" 넣기와 Enter 두 개를, Claude Code가 선택지로 묻게 해(AskUserQuestion) 누르기 하나로 바꾼다. 이때 처음 골라진 칸은 "보내지 않기"여야 한다. Enter만 눌러서 보내지면 안 된다. 받는 친구와 글이 선택지와 함께 보여야 하고, `knowslink_send` 허락은 그대로 남는다. 더 나은 길이 있으면 그것을 쓴다.
- [x] 바꾼 부탁 글은 008과 같은 방법으로 실제 Claude Code에 되풀이해 재서, 답하기 전에 보낸 것이 0인지, "보내지 않기"와 다른 말에 보내지 않는지, 친구가 없음·여럿·수락 전·이미 보냄에서 보내지 않는지 확인한다. 한 번이라도 어기면 그 방법은 쓰지 않는다. 부탁 글은 전처럼 bash, PowerShell 5.1과 7, `claude.cmd`를 한 인자로 지나야 한다.
- [x] 끝난 뒤의 행동을 하나씩 다시 센다. 안전을 깎지 않고 15개 이하가 안 되면 S3는 하지 않고 까닭을 적는다.
- 건드리지 않는 자리: `internal/`의 authorize 거절과 `integration_test.go`(SCORE-BOOST-009-DEV), 웹 빌드 설정과 첫 화면을 띄우는 순서(`web/vite.config.js`, `web/index.html`, `web/src/main.jsx`, `web/src/mount.jsx`, 뒤의 SCORE-BOOST-010-DEV).

## 완료 기준과 검증

- 목표 숫자: 할 일 15개 이하(신뢰 창 포함). 답하기 전에 보냄 0회.
- 확인 명령: 웹 시험과 빌드, 한국어·영어 글 맞춤 검사, `python3 scripts/make.py lint`. 전체 `make test`는 `fullops lint`로 한 번. 바꾼 안내를 390px와 1280px에서 한국어와 영어로 열어 본다.
- 낮추지 않을 조건: 기존 시험의 기대 값과 제한 시간을 바꾸거나 느슨하게 하지 않는다. 뜻이 그대로인 안내 문구만 예외다. 그 밖에 필요하면 바꾸기 전에 `ask`로 묻는다.
- 멈출 때: 안전 단계를 줄여야만 숫자가 맞을 때

## 갱신할 산출물

- `tasks/SCORE-BOOST-009-WEB/qa/report.md`(신뢰 창의 실제 글, 경우별 표, 행동 목록, 모델 측정 표. 60줄 이하)

## 제약·협업·후속

- 산출물은 `D:/workspace/KnowsLink/.devtools/score-boost-009-web/`에만 둔다.
- 무거운 시험은 이 PC에서 한 번에 하나만 돌린다. 도커 자원은 `kl-<과제>-` 접두어로 만들고 끝나면 이름을 지정해 지운다(`prune` 금지). 남의 컨테이너와 다른 과제의 `.devtools` 폴더는 건드리지 않는다.
- 비밀값, 키, 토큰, 메시지·회원 내용은 읽지 않는다. 배포와 병합은 하지 않는다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-009-WEB/qa/report.md`
- 남은 일: 진짜 서버·로그인한 새 회원의 한 줄 명령 전체는 돌리지 않음. auto 모드에서 knowslink_send 허락 창이 없는 것은 서버 도구 정의(requiresUserInteraction) 판단으로 lead에게 넘김
- 디자인 스킬: 없음(기존 단계 목록에 글만 바꾸고 단계 하나를 나눔, 새 화면·구성요소 없음)
