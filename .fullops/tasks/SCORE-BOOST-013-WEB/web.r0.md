---
id: handover-web
title: SCORE-BOOST-013-WEB — 웹 커넥터로도 넣은 사람까지 보내기 전마다 묻게 하는 안내를 바로잡는다
status: draft
updated: 2026-12-31
owner: web
summary: 웹 커넥터로도 넣은 사람까지 보내기 전마다 묻게 하는 안내를 바로잡는다
key: SCORE-BOOST-013-WEB
role: web
goal: 웹 커넥터로도 넣은 사람까지 보내기 전마다 묻게 하는 안내를 바로잡는다
base: 747f9eb6f886abfd247cc6f5ddf8d73c79f82bf6
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-013-WEB — 웹 커넥터로도 넣은 사람까지 보내기 전마다 묻게 하는 안내를 바로잡는다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 안내 문구만 바꾼다. 거절·안내 문구를 친절하게 바꾸는 것은 묻지 않아도 된다(주인 답 D204 때). 도구 정의, 첫 부탁(FIRST_ASK), 화면 구조, 서버 동작은 바꾸지 않는다. 병합 전 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: `.fullops/docs/planning/intents/SCORE-BOOST-009.md` 뒤의 후속

## 현재 상황과 확인 근거

- 지금 안내는 ask 규칙에 `mcp__knowslink__knowslink_send`와 `mcp__knowslink__knowslink_file_send` 둘만 넣으라고 한다(SCORE-BOOST-011-WEB).
- Claude Code가 claude.ai에서 가져온 커넥터의 도구는 이름이 `mcp__claude_ai_<이름>__<도구>`다(https://code.claude.com/docs/en/permissions 의 MCP 절, lead가 확인함). `<이름>`은 사람이 커넥터에 붙인 이름이라 저마다 다르다. 이 도구는 지금 규칙에 걸리지 않아 auto 모드에서 묻지 않고 보낼 수 있다.

## 적용 기준과 예외

- 안내는 짧아야 한다. 커넥터를 쓰지 않는 사람이 읽을 것이 크게 늘면 안 된다. 화면에는 한 문장, README와 docs에는 필요한 만큼만 더한다.
- 확인하지 않은 이름이나 문법을 적지 않는다. 문서로만 확인한 것과 실제로 본 것을 보고서에 나눠 적는다.

## 먼저 읽을 문서

- `.fullops/guide/roles/web.md`, `.fullops/tasks/SCORE-BOOST-011-WEB/qa/report.md`와 그 리뷰의 발견 1

## 해야 할 일과 파일 소유권

- [x] 공식 문서(Context7 `/websites/code_claude`)로 ask 규칙에서 서버 이름 자리에 `*`를 쓸 수 있는지(예: `mcp__*__knowslink_send`) 확인한다. allow는 안 된다고 적혀 있고 ask와 deny는 다를 수 있다. 된다고 문서에 있고 가짜 서버로 실제로 묻는 것까지 보면, 규칙을 둘로 유지하면서 두 경우를 모두 덮는 이 방법이 가장 짧다. 안 되거나 분명하지 않으면 커넥터 이름을 넣는 문장을 더한다.
- [x] 정한 안내를 011이 고친 자리 모두에 맞춘다: `web/src/mcp-guide.jsx`, `internal/relay/landing_pages.go`, `internal/relay/i18n_en_member.go`, `web/src/i18n/dict.json`(만드는 방법은 011 보고서), README 둘, `docs/hosts.md`, `docs/operations.md`.
- [x] README 둘의 도구 표에서 `knowslink_file_receive` 줄에 파일 이름도 믿지 않는 데이터라는 말을 짧게 넣는다(SCORE-BOOST-015-DEV의 도구 설명과 맞추는 것이다. README는 이 과제만 고친다).
- 건드리지 않는 자리: `internal/relay/remote_tools.go`, `mcp/`, `interface-design.md`(SCORE-BOOST-015-DEV가 고친다)

## 완료 기준과 검증

- 확인 명령: 웹 단위 시험, `go test ./internal/relay`의 번역 관련 시험, 390px 화면 한국어와 영어에서 넘침이 없는지. 전체는 `fullops lint`로 한 번.
- 낮추지 않을 조건: 기존 시험의 기대 값과 제한 시간을 바꾸거나 느슨하게 하지 않는다. 바꿔야 하면 `ask`로 묻는다.
- Claude Code로 확인할 때는 진짜 설정과 계정을 건드리지 않는다. 011의 방식(`D:/workspace/KnowsLink/.devtools/score-boost-011-web/ask/`의 가짜 서버와 사람 역할 host, 따로 만든 설정)을 새 폴더로 본떠 쓰고, 먼저 어떤 실행본이 불리는지 확인한다. 실제 KnowsLink 서버에 연결하거나 메시지를 보내지 않는다.
- 멈출 때: 문구만으로 풀 수 없을 때

## 갱신할 산출물

- `tasks/SCORE-BOOST-013-WEB/qa/report.md`(30줄 이하)

## 제약·협업·후속

- 산출물은 `D:/workspace/KnowsLink/.devtools/score-boost-013-web/`에만 둔다. 다른 과제와 다른 세션의 폴더, 컨테이너는 건드리지 않는다.
- 비밀값, 키, 토큰, 메시지·회원 내용은 읽지 않는다. Claude 계정이나 권한을 묻는 창이 뜨면 고르지 않고 알린다. 배포와 병합은 하지 않는다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-013-WEB/qa/report.md`
- 남은 일: 없음. `/permissions` 실화면과 실제 claude.ai 커넥터 동작은 문서·가짜 서버로만 확인(보고서 끝 절)
- 디자인 스킬: 없음(규칙 이름 문자열만 바뀌어 화면 구조·길이가 그대로이고 390px 넘침 검사로 확인)
