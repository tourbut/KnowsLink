---
id: handover-dev
title: "SCORE-BOOST-021-DEV — 웹 연결 안내에 unavailable 줄을 더하고, 5b에 더한 단언이 제품을 망가뜨리면 실패하는지 확인한다"
status: draft
updated: 2027-01-01
owner: dev
summary: "웹 연결 안내에 unavailable 줄을 더하고, 5b에 더한 단언이 제품을 망가뜨리면 실패하는지 확인한다"
key: SCORE-BOOST-021-DEV
role: dev
goal: "웹 연결 안내에 unavailable 줄을 더하고, 5b에 더한 단언이 제품을 망가뜨리면 실패하는지 확인한다"
base: dc2e89f3466a2a95339b1c42ffdabd8c4a24da13
route: direct
from: lead
round: 1
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-021-DEV — 웹 연결 안내에 unavailable 줄을 더하고, 5b에 더한 단언이 제품을 망가뜨리면 실패하는지 확인한다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 아래 둘만. 앞 차수(`dev.r0.md`)의 범위와 금지는 그대로다. 오류 코드, 상태 코드, 동작은 바꾸지 않는다. 병합 전 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: 앞 차수의 변경(19a36591)은 lead가 읽었고 그대로 둔다. OAuth 답은 표준 때문에 영어로만 쓰므로, 한국어 사용자는 웹 안내의 코드 줄로 까닭과 할 일을 본다. 그 줄이 `unavailable`에도 있어야 한다.

## 현재 상황과 확인 근거

- `web/src/mcp-guide.jsx:69` 언저리의 코드 목록에는 다섯 코드만 있고 `unavailable`이 없다. `TestOAuthRefusalSaysCauseAndNextStep`의 `strings.Contains(guide, code)`는 `temporarily_unavailable` 안의 글자로 통과한다.
- SCORE-BOOST-022-WEB은 제품 코드를 바꾸지 않고 끝나 병합됐다. 이제 `web/src/mcp-guide.jsx`도 이 과제가 맡는다.
- 보고서는 5b에 더한 단언(1, 4, 5, 8, 13, 17)을 제품을 망가뜨려 확인하지 않았다고 적었다.

## 적용 기준과 예외

- 안내 줄은 `oauthNext["unavailable"]`과 뜻이 같게 쓴다. 저장소 같은 내부 이름은 쓰지 않는다. 영어 번역(`dict.json`)도 더한다.
- 시험은 코드가 안내의 **한 줄로** 있는지 본다(따옴표로 감싼 코드 `'unavailable'`을 찾는 정도면 충분하다). 안내 줄을 빼면 실패하는지 확인한다.
- 안내에 `temporarily_unavailable`과 거의 같은 줄이 둘이 되니, 나란히 두고 사용자가 헷갈리지 않게 쓴다. 한 줄에 두 코드를 함께 보이는 것이 더 낫고 지금 구조로 쉬우면 그렇게 해도 된다.
- 보고서에서 권한 `invalid_request`의 "10분 뒤 다시"는 하지 않는다(D204로 그대로 두기로 한 까닭과 얽힌다).
- 망가뜨림: 더한 단언마다 그 단언이 지키는 제품 코드를 한 번씩 망가뜨려 실패를 보고 되돌린다. 실패하지 않는 단언은 고치거나 지킬 것이 없으면 뺀다. 새 Redis 시험의 네 가지는 이미 했으니 되풀이하지 않는다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`, `.fullops/tasks/SCORE-BOOST-021-DEV/dev.r0.md`

## 해야 할 일과 파일 소유권

- [x] 안내 줄과 번역, 시험 조이기
- [x] 5b에 더한 단언 여섯 자리의 망가뜨림 확인
- [x] 보고서에 이 차수의 결과를 덧붙이기(1c 표의 "그대로 둠" 줄도 고친다)
- 이 과제가 맡는 것: 앞 차수와 같고 `web/src/mcp-guide.jsx`가 더해진다

## 완료 기준과 검증

- 확인 명령: 바꾼 시험(단위와 해당 통합 시험), `web`의 `npm test`, 안내 글이 그려지는 브라우저 시험이 있으면 그것, 끝에 `fullops lint` 한 번. 서로 기대지 않는 시험은 나란히 돌린다.
- 낮추지 않을 조건: 기존 시험의 기대 값을 더 바꾸지 않는다.

## 갱신할 산출물

- `tasks/SCORE-BOOST-021-DEV/qa/report.md`

## 제약·협업·후속

- 산출물은 `D:/workspace/KnowsLink/.devtools/score-boost-021-dev/`에만 둔다. 도커는 `kl-score-boost-021-` 접두어로 만들고 끝나면 이름을 지정해 지운다(`prune` 금지). `mabu` 컨테이너는 건드리지 않는다.
- 비밀값, 키, 토큰, 메시지·회원 내용은 읽지 않는다. 운영 서버에 접속하지 않는다. 배포, 게시, 병합은 하지 않는다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-021-DEV/qa/report.md`
- 남은 일:
- 산출물: D02(SAR-CONNECT-SIMPLE-001.md) 고칠 필요 없음 — 그 표는 앱(adapters/src/reasons.ts)이 보이는 글이고, 이 과제는 서버 답에 error_description 칸과 웹 안내 줄만 더해 앱의 글과 동작이 그대로다
- 디자인 스킬: 없음(기존 안내 표의 한 줄에 코드 하나를 더한 글 변경이고 새 화면·배치가 아님)
