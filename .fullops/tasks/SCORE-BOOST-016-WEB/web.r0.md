---
id: handover-web
title: SCORE-BOOST-016-WEB — ask 규칙 안내에 옛 판에서는 묻지 않을 수 있으니 한 번 확인하라는 말을 넣는다
status: draft
updated: 2026-12-31
owner: web
summary: ask 규칙 안내에 옛 판에서는 묻지 않을 수 있으니 한 번 확인하라는 말을 넣는다
key: SCORE-BOOST-016-WEB
role: web
goal: ask 규칙 안내에 옛 판에서는 묻지 않을 수 있으니 한 번 확인하라는 말을 넣는다
base: 41915d2480987d857e91e3eaa7c928998e4c182b
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-016-WEB — ask 규칙 안내에 옛 판에서는 묻지 않을 수 있으니 한 번 확인하라는 말을 넣는다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 안내 문구에 한 문장만 더한다. 규칙의 꼴, 도구 정의, 첫 부탁(FIRST_ASK), 화면 구조, 서버 동작은 바꾸지 않는다. 병합 전 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: 쿠어 중계 msg_c5e29e6c2462

## 현재 상황과 확인 근거

- SCORE-BOOST-013-WEB이 안내의 ask 규칙을 `mcp__*__knowslink_send` 꼴로 바꿨다. 확인한 판은 Claude Code 2.1.358뿐이고, 이 꼴을 알아듣는 가장 낮은 판은 문서에 없다(013 리뷰의 발견 1). 옛 판이 이 꼴을 모르면 사용자는 묻는 줄 아는데 묻지 않고 보낼 수 있다.
- 지금 안내에는 이 한계가 없다. 화면 글은 "그러면 auto 모드에서도 보내기 전마다 묻습니다."로 끝나 언제나 묻는다고 읽힌다.

## 적용 기준과 예외

- 한 문장이면 된다. 뜻: 옛 판의 Claude Code는 이 규칙을 모를 수 있으니, 넣은 뒤 한 번 보내 보며 정말 묻는지 확인한다. 언제나 묻는다고 읽히는 말이 남지 않게 한다.
- 확인하는 방법이 안전해야 한다. 규칙이 듣지 않으면 그 글은 바로 간다. 그러니 가도 괜찮은 글로 확인하라고 적는다.
- 확인하지 않은 판 번호를 최소 판처럼 적지 않는다.

## 먼저 읽을 문서

- `.fullops/guide/roles/web.md`, `.fullops/tasks/SCORE-BOOST-013-WEB/qa/report.md`와 그 리뷰의 발견 1

## 해야 할 일과 파일 소유권

- [x] 013이 고친 자리 가운데 사용자가 읽는 안내 모두에 넣는다: `web/src/mcp-guide.jsx`, `internal/relay/landing_pages.go`, `internal/relay/i18n_en_member.go`, `web/src/i18n/dict.json`(만드는 방법은 011 보고서), README 둘, `docs/hosts.md`, `docs/operations.md`. 긴 글에서는 같은 뜻의 짧은 괄호로 충분하다.

## 완료 기준과 검증

- 확인 명령: 웹 단위 시험, `go test ./internal/relay`의 번역 관련 시험, 390px 화면 한국어와 영어에서 넘침이 없는지. 전체는 `fullops lint`로 한 번. 서로 의존하지 않는 검사는 나란히 돌린다.
- 낮추지 않을 조건: 기존 시험의 기대 값과 제한 시간을 바꾸거나 느슨하게 하지 않는다. 바꿔야 하면 `ask`로 묻는다.
- 멈출 때: 문구만으로 풀 수 없을 때. 가장 낮은 판을 재지 않는다. 진짜 `claude`를 부르지 않는다.

## 갱신할 산출물

- `tasks/SCORE-BOOST-016-WEB/qa/report.md`(20줄 이하)

## 제약·협업·후속

- 산출물은 `D:/workspace/KnowsLink/.devtools/score-boost-016-web/`에만 둔다. 다른 과제와 다른 세션의 폴더, 컨테이너는 건드리지 않는다.
- 비밀값, 키, 토큰, 메시지·회원 내용은 읽지 않는다. 배포와 병합은 하지 않는다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-016-WEB/qa/report.md`
- 디자인 스킬: 없음(기존 안내 문단에 문장 하나만 더함, 화면 구조 불변)
- 남은 일: 없음. 병합 전 독립 리뷰는 lead가 맡긴다.
