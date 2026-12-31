---
id: handover-web
title: SCORE-BOOST-011-WEB — 보내기 전마다 묻게 하는 방법을 auto 모드에서도 맞게 안내한다
status: draft
updated: 2026-12-31
owner: web
summary: 보내기 전마다 묻게 하는 방법을 auto 모드에서도 맞게 안내한다
key: SCORE-BOOST-011-WEB
role: web
goal: 보내기 전마다 묻게 하는 방법을 auto 모드에서도 맞게 안내한다
base: 59eb1038c4d585f638fce7dd4aac52a9e1cc2535
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-011-WEB — 보내기 전마다 묻게 하는 방법을 auto 모드에서도 맞게 안내한다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 안내 문구만이다. 서버의 도구 정의(`requiresUserInteraction` 표시)는 바꾸지 않는다. 주인이 D205로 정하는 중이다. 병합 전 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: 쿠어 답 msg_78a4a4e7b3eb, `.fullops/docs/planning/intents/SCORE-BOOST-009.md`. 보내기 전마다 묻게 하고 싶은 사람이 안내대로 하면 정말 묻는다.

## 현재 상황과 확인 근거

- 안내는 "보내기 전마다 물어보게 하려면 knowslink_send와 knowslink_file_send를 항상 허용으로 두지 마세요"라고 한다. Claude Code는 이제 auto 모드로 시작하고, 이 모드는 항상 허용하지 않은 MCP 도구도 묻지 않고 실행할 수 있다. 그래서 안내대로 해도 묻지 않을 수 있다.
- 같은 말이 있는 자리: `web/src/mcp-guide.jsx:98`, `internal/relay/landing_pages.go:34`, `internal/relay/i18n_en_member.go`의 두 줄, `web/src/i18n/dict.json`(만들어지는 파일), `README.md:50`, `README.en.md:48`. `docs/hosts.md`와 `docs/operations.md`의 같은 말도 읽고, 틀리면 함께 고친다. 글을 다시 찾아 빠진 자리가 없는지 본다.
- lead가 공식 문서에서 찾은 방법: 설정의 `permissions.ask`에 넣은 도구는 어느 모드도 스스로 승인하지 않는다(settings-reference `permissions.ask`, permission-modes "Actions no mode auto-approves", auto-mode-config "Add a human checkpoint"). dontAsk 모드에서는 묻지 않고 거부한다. 문서를 직접 다시 확인하고, 명령 안에서 넣는 길(`/permissions`)이 있으면 함께 본다.

## 적용 기준과 예외

- 확인한 것만 적는다. Claude Code가 아닌 클라이언트의 동작은 아는 만큼만 적는다(지금 문장의 뜻은 다른 클라이언트에는 남긴다).
- 도구 이름은 우리 안내대로 `knowslink`로 추가했을 때의 이름(`mcp__knowslink__knowslink_send`, `mcp__knowslink__knowslink_file_send`)이다. 다르게 추가하면 이름이 달라진다는 것이 필요하면 짧게 적는다.
- 처음 쓰는 사람이 읽기 쉽게 짧게 쓴다. 첫 메시지까지의 단계에 할 일을 더하지 않는다. 원하는 사람만 하는 설정이다.
- 문장이 바뀌면 전의 문장과 뜻이 어긋난 다른 자리(신뢰 창 단계의 auto 모드 설명 등)도 맞춘다.

## 먼저 읽을 문서

- `tasks/SCORE-BOOST-009-WEB/qa/report.md`와 리뷰 `reviews/4c96b8effcae/report.md`

## 해야 할 일과 파일 소유권

- [x] 공식 문서로 방법과 조건을 확인하고 보고서에 주소와 함께 적는다. 가능하면 009의 방법(따로 만든 설정, 가짜 서버)으로 auto 모드에서 ask 규칙이 정말 묻는지 한 번 확인한다. 진짜 Claude 설정과 로그인은 읽거나 바꾸지 않는다.
- [x] 위 자리의 문구를 한국어와 영어로 바로잡는다.
- [x] 009 리뷰의 low 둘도 함께 고친다: README.md의 "기본(default) 모드"와 "기본으로 시작하는 auto 모드"가 헷갈리는 것, 신뢰 창의 제목이 폴더에 따라 조금 다를 수 있다는 것(저장소 안이면 다른 글).
- 건드리지 않는 자리: `web/vite.config.js`, `web/index.html`, `web/src/main.jsx`, `web/src/mount.jsx`, `web/src/app.jsx`, `web/src/pages/index.js`, `web/src/pages/start.jsx`(SCORE-BOOST-010-DEV가 고치는 중). 부탁 글 FIRST_ASK도 바꾸지 않는다(바꾸면 다시 재야 한다).

## 완료 기준과 검증

- 목표 숫자: 틀린 문장이 남은 자리 0.
- 확인 명령: 웹 시험, 한국어·영어 글 맞춤 검사, `go test ./internal/relay`의 관련 시험, `python3 scripts/make.py lint`. 전체 `make test`는 `fullops lint`로 한 번. 안내 화면을 390px에서 한국어와 영어로 열어 본다.
- 낮추지 않을 조건: 기존 시험의 기대 값은 바뀐 문구가 그대로 적힌 곳만 새 문구로 바꾸고, 목록을 보고서에 적는다. 그 밖에 필요하면 바꾸기 전에 `ask`로 묻는다.
- 멈출 때: 문구가 아닌 동작을 바꿔야 할 때

## 갱신할 산출물

- `tasks/SCORE-BOOST-011-WEB/qa/report.md`(40줄 이하)

## 제약·협업·후속

- SCORE-BOOST-010-DEV가 이 PC에서 뜨는 시간을 재고 있다. 무거운 시험은 한 번에 하나만 돌리고 도커는 쓰지 않는다.
- 산출물은 `D:/workspace/KnowsLink/.devtools/score-boost-011-web/`에만 둔다. 비밀값, 키, 토큰, 메시지·회원 내용은 읽지 않는다. 배포와 병합은 하지 않는다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-011-WEB/qa/report.md`
- 디자인 스킬: 없음(안내 문구만 바꾼 과제, 화면 구조·스타일 변경 없음. 390px 한·영으로 직접 확인)
- 남은 일: `/permissions` 실화면과 대화형 auto 모드의 묻는 창은 보지 않았다(문서와 -p 실측만)
