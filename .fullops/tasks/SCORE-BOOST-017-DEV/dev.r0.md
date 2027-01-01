---
id: handover-dev
title: "SCORE-BOOST-017-DEV — 정책 화면의 문의 이메일이 공개 주소에서 보이고, 파일 블록·503·두 JSON 거절·세 입력 오류의 글이 까닭과 할 일을 말한다"
status: draft
updated: 2027-01-01
owner: dev
summary: "정책 화면의 문의 이메일이 공개 주소에서 보이고, 파일 블록·503·두 JSON 거절·세 입력 오류의 글이 까닭과 할 일을 말한다"
key: SCORE-BOOST-017-DEV
role: dev
goal: "정책 화면의 문의 이메일이 공개 주소에서 보이고, 파일 블록·503·두 JSON 거절·세 입력 오류의 글이 까닭과 할 일을 말한다"
base: 2336550fe8703ae36a5cd8f8426c2f4871bfebb9
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-017-DEV — 정책 화면의 문의 이메일이 공개 주소에서 보이고, 파일 블록·503·두 JSON 거절·세 입력 오류의 글이 까닭과 할 일을 말한다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 아래 네 가지. 오류 코드, 상태 코드, 동작은 그대로다. 거절·안내 문구만 바뀌는 기존 시험과 `catalog.json`·그 사본의 기대 값은 묻지 않고 맞추고 보고서에 적는다. 다른 기존 기대 값이 바뀌면 바꾸지 말고 `ask`로 묻는다. DB 변경, CSP 풀기, Cloudflare 설정, 정책 문구·시행일(`policyEffective`) 변경은 하지 않는다. 병합 전 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: 쿠어 중계 msg_506d339035a7(일곱째 묶음). 두 가지로 읽히는 곳을 어느 쪽으로 읽어도 맞게 고친다. 점수보다 회원에게 나아지는지를 먼저 본다.

## 현재 상황과 확인 근거

- 이메일: 공개 `/privacy`에서 `mailto:` 링크가 `/cdn-cgi/l/email-protection#…`과 `[email protected]`로 바뀐다(2027-01-01 공개 주소에서 확인). 원본은 `internal/relay/policy/{privacy,terms}.{ko,en}.html` 네 파일이고 `policy_pages.go`가 `template.HTML`로 그대로 넣는다.
- 파일: `internal/relay/files.go:302`(inline의 `resource`)와 `:310`(`resource_link`)의 블록에는 표시가 없고, 같은 답의 `untrusted: true`에만 있다.
- 503: "일시적으로 처리할 수 없습니다. 잠시 뒤 다시 시도하세요."가 까닭 없이 나온다. `member.go` 157, 184, 212, 334, 353, 375, 438, `member_agents.go:405`, `memory_web.go:67`, `web/src/view.js:20`, `capacity.go`의 `admissionFailed`, `i18n_en_member.go:308`. 연결 도중의 `connectUnavailable`(device.go:173)은 까닭이 있다.
- JSON: `device.go`의 `connectNext`는 영어뿐이다. 어댑터(`adapters/src/core.ts:117`)는 1~400자이고 제어·서식 문자가 없는 글만 보여 준다. 한글은 통과하지만 400자를 넘으면 통째로 버린다.
- 입력 오류: `human.go:56`("이름은 1–40자로 입력하세요", 까닭 없음), `human_http.go:656`(빈 친구 코드), `human_http.go:658`과 `remote_auth.go:706`(미동의, 조건만 말함).

## 적용 기준과 예외

- 이메일: Cloudflare 문서의 `<!--email_off-->…<!--/email_off-->`로 주소를 감싸는 것이 한 방법이다. html/template은 템플릿 안의 주석을 지우므로 실제로 나가는 HTML에 표시가 남는지 시험으로 단언한다(네 화면 모두). 서버가 HTML로 그리는 다른 화면에도 온전한 이메일이 글로 나오는지 찾아 같은 방법으로 고친다(입력 칸의 값, 가린 주소, JSON으로 나가는 React 화면은 Cloudflare가 바꾸는지 문서로 확인하고 보고서에 적는다).
- 파일 블록: 지금 쓰는 MCP 규격 판에서 `_meta`, `annotations`, `description`이 들어갈 수 있는 자리를 문서로 확인하고, 규격에 맞는 가장 작은 표시를 고른다. `_meta` 키 이름 규칙을 지킨다. `resource_link`에는 모델과 사람이 읽는 `description`도 검토한다. 모르는 칸을 거부하는 클라이언트가 깨지지 않는지 공식 SDK의 스키마로 확인한다(TypeScript, Python, Rust 가운데 되는 것). 파일 이름, 주소, 크기, 바이트는 그대로다.
- 503의 글: 사실만 적는다. 저장이 됐는지 모르는 자리에서는 됐다거나 안 됐다고 말하지 않는다. 한 문장은 까닭(예: 서버가 지금 데이터를 읽거나 저장하지 못한다), 한 문장은 할 일이다. 서로 다른 글을 여럿 만들지 말고 상수 하나를 함께 쓴다.
- 두 JSON 거절: 한국어와 영어를 한 글에 담고 합쳐서 400자 이하로 한다. 까닭과 다음 할 일이 두 언어에 모두 있어야 한다. 기존 영어 문장은 시험이 지키면 그대로 둔다.
- 세 입력 오류: 까닭 한 문장, 할 일 한 문장. 예(다듬어도 된다): "이름이 비어 있거나 40자보다 깁니다. 1–40자로 다시 입력하세요.", "친구 코드가 비어 있습니다. 친구에게 받은 코드를 붙여 넣으세요.", "연결 범위에 동의하지 않아 친구 요청을 보내지 않았습니다. 범위를 읽고 동의하면 동의란을 고른 뒤 다시 보내세요." 영어도 같은 꼴로 짧고 자연스럽게 쓴다. 동의를 기본값으로 넘기거나 미리 채우지 않는다. `validName`이 이 글을 내는 모든 조건에서 까닭이 사실인지 본다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`, `.fullops/docs/evaluations/RSI-SCORE-2027-01-01-B6/confirm.md`(표와 "애매한 곳")

## 해야 할 일과 파일 소유권

- [x] 이메일(정책 네 파일과 그 밖의 서버 화면)과 시험
- [x] 파일 블록의 표시와 시험(`files.go`, `files_integration_test.go`), `interface-design.md`의 같은 설명
- [x] 503의 글, 두 JSON 거절, 세 입력 오류와 영어, `web/src/view.js`, `web/src/i18n/dict.json`(`KL_WEB_DICT=write`로 생성), 걸리는 시험(`web/test/view.test.js` 포함)
- [x] 새 시험마다 고치기 전 코드에서 실패하는지 확인해 보고서에 적는다
- 이 과제가 맡는 것: `internal/relay`의 제품 코드, 위에 적은 시험, `web/src/view.js`, `web/src/i18n/`, `web/test/view.test.js`. 건드리지 않는 자리: `web/src/pages/`, `web/src/ui.jsx`, `scripts/verify_mvp.py`, `internal/relay/*browser*`, `internal/relay/testdata/*browser*`(SCORE-BOOST-018-WEB이 맡는다)

## 완료 기준과 검증

- 확인 명령: 바꾼 부분의 `go test ./internal/relay -run …`과 걸리는 통합 시험, `web`의 `node --test test/*.test.js`, 끝에 `fullops lint` 한 번. 서로 기대지 않는 시험은 나란히 돌린다.
- 낮추지 않을 조건: 위 범위 말고는 기존 시험의 기대 값을 바꾸거나 느슨하게 하지 않는다. authorize의 JSON 답(D204)은 까닭을 드러내지 않고 그대로다.
- 멈출 때: 스키마·동작·DB를 바꿔야 할 때, 표시를 넣으면 클라이언트가 깨질 때

## 갱신할 산출물

- `tasks/SCORE-BOOST-017-DEV/qa/report.md`(40줄 이하): 나가는 HTML의 이메일 부분, 블록의 앞뒤 JSON, 바뀐 글의 앞뒤(한·영), 맞춘 기존 시험 목록, 확인하지 못한 것

## 제약·협업·후속

- 산출물은 `D:/workspace/KnowsLink/.devtools/score-boost-017-dev/`에만 두고, 만든 임시 폴더는 끝나면 치운다(D:가 13GB쯤 남았다). `.devtools`의 다른 폴더(특히 `confirm-b4`, `score-b5-measure`)와 `mabu` 컨테이너는 건드리지 않는다. 도커는 `kl-score-boost-017-` 접두어로 만들고 끝나면 이름을 지정해 지운다(`prune` 금지).
- 비밀값, 키, 토큰, 메시지·회원 내용은 읽지 않는다. 배포와 병합은 하지 않는다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-017-DEV/qa/report.md`
- 디자인 스킬: 없음(화면 구조·스타일은 그대로이고 정책 HTML의 주석 표시와 거절 글만 바꿈)
- 남은 일: 공개 주소(Cloudflare 뒤)의 이메일은 배포 뒤 확인, 가린 주소(`k***@`)도 가려지는지 확인 필요
