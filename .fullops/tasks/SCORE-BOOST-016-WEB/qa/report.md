---
title: SCORE-BOOST-016-WEB 검증 보고
status: draft
updated: 2026-12-31
owner: web
tasks: [SCORE-BOOST-016-WEB]
summary: ask 규칙 안내 8곳에 옛 판 Claude Code는 이 규칙을 몰라 묻지 않을 수 있으니 가도 괜찮은 글로 한 번 확인하라는 한 문장(긴 글은 짧은 괄호)을 더했다
---

# SCORE-BOOST-016-WEB 검증 보고
증거는 `D:/workspace/KnowsLink/.devtools/score-boost-016-web/`(`npm-test.log`, `go-test.log`, `view/shot.txt`·`guide-*-390.png`).
## 바꾼 글
- 화면 글(`mcp-guide.jsx`, `landing_pages.go`, `i18n_en_member.go` 두 줄, `dict.json`은 `KL_WEB_DICT=write`로 다시 만듦): "그러면 auto 모드에서도 보내기 전마다 묻습니다." 뒤에 "옛 판의 Claude Code는 이 규칙을 몰라 묻지 않고 보낼 수 있으니, 넣은 뒤 가도 괜찮은 글을 한 번 보내 정말 묻는지 확인하세요."(영어 "An older Claude Code may not know this rule …").
- README 둘은 같은 뜻 한 문장, `docs/hosts.md`·`docs/operations.md`는 괄호 안 짧은 문장. 판 번호는 적지 않았다(최소 판은 재지 않음).
- 규칙 꼴, 도구 정의, FIRST_ASK, 화면 구조, 서버 동작은 그대로.
## 시험
- `npm test`(web) → 38 통과, 0 실패
- `go test ./internal/relay` → ok(TestWebDictionary 포함). 기대 값·제한 시간은 바꾸지 않았다.
- `node view/shot.mjs <chrome> <serve.mjs 주소>` → 390 ko OK, 390 en OK(7단계, 새 문장 보임, 가로 넘침 없음, 영어 화면 한글 없음)
- `fullops lint --from 41915d24` → 통과, ERROR 0
## 확인하지 못한 것
- 실제 옛 판에서 규칙을 모르는지는 재지 않았다(과제 범위 밖, 진짜 `claude` 미호출).
