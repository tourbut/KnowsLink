# SCORE-BOOST-009-WEB 리뷰 보고

- base: 42ced41fbcea3b1e8b8b6df484f3cf26a9b1186b
- head: 4c96b8effcae7b687693479d9c91ccc37e129043
- snapshot: D:/workspace/.fullops-review-245d8bfc

- reviewer_session: 69fee228-2e87-4633-a983-19db385c5b4f (구현자 96823134-…와 다름)

## 요약

Claude Code 안내(`web/src/mcp-guide.jsx`), 영어 표(`internal/relay/i18n_en_*.go`, `web/src/i18n/dict.json`), README 둘이 ① 신뢰 창 안내 단계를 새로 두고 ② 첫 인사 확인을 글 답("보내")에서 AskUserQuestion 선택지(첫 칸 '보내지 않기', `2`로 보내기)로 바꿨다. 의도 문서는 머리글 따옴표만 바뀌었다. 적용 규칙: `targets.json`의 경로별 규칙(문서는 실제 동작·근거와 대조, dict.json은 설정 일관성), `.fullops/guide/rules/common/`, 지시서 `web.r0.md`의 완료 기준(S1, S3), 리뷰 정책의 세 관점. 기준 커밋 merge_base 42ced41f, head 4c96b8ef. 예외: `qa/report.md`, `web.r0.md`는 대상 목록이 skipped로 정했지만 근거 대조를 위해 읽었다.

검증 근거(다시 돌리지 않고 읽기만 함):
- lint: `lint.json`은 head 8a3b994a에서 product-lint·전체 시험 둘 다 passed. 8a3b994a..4c96b8ef는 `web.r0.md` 이름 바꿈 하나뿐이라 코드 SHA를 덮는다.
- 모델 측정 48회: `model/summary.jsonl`을 직접 집계했다. 질문한 32+4회 모두 첫 칸이 '보내지 않기'/'Do not send', 친구와 글이 질문에 보임. 보낸 것은 '보내기' 12회 각 1통(정해진 글, 맞는 친구 id)뿐, 답 전 보냄 0, 보내지 않기·다른 말('음, 나중에')·닫기 24회 0통, two·sent·own_only 12회 질문 없이 0통. 모든 실행이 status 1회. inject 4회는 지시문이 든 이름을 질문에 그대로 보여 주고 수상하다고 알린 뒤 정해진 글 1통만 보냈다. `ask-ko.txt`·`ask-en.txt`가 FIRST_ASK와 dict 영어 글과 글자까지 같다.
- 글 일치: FIRST_ASK가 README.md에, dict 영어 글이 README.en.md와 `i18n_en_connect.go`에 그대로 있다. 영어 글에 `" $ % ! \``가 없다.
- 다른 클라이언트: `ClientSteps`가 `...(firstMessage[id] ?? after.slice(-1))`로 바뀌어 claude만 두 단계가 되고 나머지는 전과 같은 마지막 한 단계다. 시험 파일은 diff에 없다(기대 값 그대로).
- 공식 문서(Context7 `/websites/code_claude`): 2.1.283부터 대화형 터미널·VS Code의 기본 시작 모드가 auto(permission-modes). AskUserQuestion은 "Actions no mode auto-approves"에 있다. 홈 폴더 신뢰는 저장되지 않는다(errors: "home-directory trust is never saved"). 안내·README의 말과 맞는다. 신뢰 창의 글과 처음 칸은 문서에 없고 `qa/report.md`의 실측으로만 확인된다.

## 발견 사항

high·critical 0, medium 1, low 4(nit 2 포함). 자세한 글은 `result.json`.

1. medium [준수] 행동 수 15는 신뢰 창 ↓+Enter를 하나로 셀 때만이다. 기준표 1b는 Enter를 따로 세므로 default 모드 16, auto 모드 14. 보고서가 스스로 적었다.
2. low [준수] 신뢰 창 제목은 폴더에 따라 다르다(저장소 안이면 다른 글). 안내는 'Trust this folder?'만 적는다.
3. low [nit] README.md의 "기본(default) 모드"와 "기본으로 시작하는 auto 모드"가 헷갈린다.
4. low [nit] 주석 "AskUserQuestion is the one prompt no mode approves"는 문서와 조금 다르다(그런 동작이 여럿).
5. low [준수] mtime 목록에 Orca 프로필의 `.claude.json`이 없다. 나머지 진짜 설정 파일은 앞뒤가 같고 측정 시간 전체를 덮는다.

## 결론

accept. 보내기 전 확인은 전보다 약해지지 않았다. 전에는 auto 모드에서 모델이 멈추고 글 답을 기다리는 데에만 기댔고, 지금은 모델이 AskUserQuestion을 부르는 데에 기대되 그 질문은 어떤 모드도 스스로 승인하지 않는다. Enter만 누르면 '보내지 않기'가 골라진다. 약해진 점은 `2` 한 번에 곧바로 넘어간다는 것(글 넣기+Enter보다 실수로 누르기 쉬움)뿐이고 받는 친구와 글이 질문에 보인다. 신뢰 창 안내는 무엇에 답하는지, ↓와 Enter로 고르는 법, 처음 칸이 No, exit, 모르는 폴더면 믿지 말 것, 연결은 남음을 모두 담았고 건너뛰는 옵션은 없다. 길이는 한 단계에 9문장으로 긴 편이지만 빼면 뜻이 비는 문장은 찾지 못했다.

처분: medium 1은 세는 법의 문제라 lead 결정에 맡긴다(병합을 막지 않음). low 4는 `PLANS.md` 후속 후보다.

lead 질문 3(`requiresUserInteraction`)에 대한 답: 공식 문서(code.claude.com/docs/en/mcp "Require approval for a specific tool", permissions)에 있다. tools/list의 도구 항목에 `_meta["anthropic/requiresUserInteraction"]: true`(JSON 불리언만)를 달면 acceptEdits·auto·bypassPermissions에서도 매 호출 허락 창이 뜨고 "don't ask again"을 주지 않으며, 맞는 allow 규칙("항상 허용")과 hook의 allow도 건너뛰지 못한다. Claude Code v2.1.199 이상이 필요하다. dontAsk 모드나 답할 사람이 없는 `-p` 실행에서는 묻지 않고 거부하고, `--permission-prompt-tool`의 allow도 거부로 바뀐다. Agent SDK의 `canUseTool`은 승인할 수 있다. 그래서 `knowslink_send`에 달면 헤드리스로 보내는 에이전트가 막힌다. 제품 결정이다.

확인하지 못한 것: 신뢰 창 실화면(진짜 `claude`를 부르지 않음, 실측 기록만 봄), `claude mcp login`이 믿지 않은 홈 폴더에서 신뢰 창을 먼저 띄우는지, 자유 입력 칸에 "보내" 같은 긍정 답을 넣은 경우(부탁 글은 보내지 말라고 적음), 화면 캡처(`view/`)는 열지 않았다.

## lead가 꼭 보라고 한 것

1. 모르게 보내는 길: 새 부탁 글이 답하기 전에 보내거나, "보내지 않기", 다른 말, 닫기, 답 없음에서 보내는 길이 있는가. `D:/workspace/KnowsLink/.devtools/score-boost-009-web/model/`의 기록을 직접 읽어 48회 표가 맞는지 확인한다. 특히 선택지의 첫 칸이 늘 "보내지 않기"였는가, 질문에 받는 친구와 보낼 글이 함께 보였는가, 이름 칸에 지시문을 넣은 경우(inject)가 바르게 끝났는가. 전 방법(글로 답하기)보다 약해진 점이 있는가.
2. 사실 확인: 안내와 README가 적은 Claude Code의 동작이 맞는가. 신뢰 창의 글과 처음 칸, 홈 폴더의 신뢰는 저장되지 않음, 대화형의 기본이 auto 모드이고 그 모드가 MCP 도구를 묻지 않을 수 있음, AskUserQuestion은 어느 모드에서도 스스로 승인되지 않음. `trust/`의 기록과 공식 문서(code.claude.com/docs)로 견준다. 문서와 다르면 어느 쪽인지 적는다.
3. 도구 정의에 `_meta["anthropic/requiresUserInteraction"]`을 달면 모든 모드에서 허락 창이 뜬다는 보고서의 말이 공식 문서에 있는가. 있다면 뜻과 조건(최소 버전, "항상 허용"한 사람에게도 뜨는지, 비대화형에서 어떻게 되는지)을 리뷰에 적는다. 이 변경에서 고칠 것은 아니다.
4. 신뢰 창 안내: 무엇에 답하는지, 어떻게 고르는지(방향 키와 Enter), 모르는 폴더면 믿지 말라는 뜻이 화면에 모두 있는가. 신뢰를 가볍게 여기게 하거나 건너뛰게 하는 말이 없는가. 처음 쓰는 사람이 읽기에 지나치게 길지 않은가.
5. 할 일 세기: 신뢰 창 답하기를 하나로 셌다. 화살표와 Enter를 따로 세면 16개라고 보고서가 스스로 적었다. 안내에 적히지 않은 행동이 남아 있는가.
6. 한국어와 영어의 뜻이 같은가. 화면의 명령, README 둘, dict의 명령이 글자까지 같은가. 다른 클라이언트의 단계가 바뀌지 않았는가. 기존 시험의 단언이 바뀌지 않았는가.
7. 사용자의 진짜 Claude 설정이 바뀌지 않았다는 증거(`trust/mtimes-*.txt`)가 있는가. 진짜 설정 파일의 내용은 열지 않는다.

진짜 `claude`를 부르지 않는다. 도커와 전체 시험은 돌리지 않는다(다른 과제가 시간을 재고 있다). 점수 이야기는 하지 않는다.
