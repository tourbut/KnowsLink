---
id: handover-dev
title: SCORE-BOOST-010-DEV — 공개 첫 화면의 p75를 1800ms 이하로 줄인다. 보이는 내용과 접근성은 그대로 둔다
status: draft
updated: 2026-12-31
owner: dev
summary: 공개 첫 화면의 p75를 1800ms 이하로 줄인다. 보이는 내용과 접근성은 그대로 둔다
key: SCORE-BOOST-010-DEV
role: dev
goal: 공개 첫 화면의 p75를 1800ms 이하로 줄인다. 보이는 내용과 접근성은 그대로 둔다
base: 4b65fecf2ceabd893f7bc587edcaa0aebff9bdcd
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SCORE-BOOST-010-DEV — 공개 첫 화면의 p75를 1800ms 이하로 줄인다. 보이는 내용과 접근성은 그대로 둔다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 웹이 처음 받는 양과 뜨는 순서를 줄이는 것까지다(`web/vite.config.js`, `web/index.html`, `web/src/main.jsx`, `web/src/mount.jsx`, 화면 묶음 나누기, CSS). 새 의존성, Astryx 고쳐 쓰기, 보안 정책(CSP) 느슨하게 하기, 공개 주소 규칙 변경, 서버 API 변경이 필요하면 멈추고 묻는다. 병합 전 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: `.fullops/docs/planning/intents/SCORE-BOOST-009.md`의 S4

## 현재 상황과 확인 근거

- 재는 법은 `scripts/rsi_score_ux.mjs`의 8f다. 왕복 150ms, 1.6Mbps, 빈 캐시로 첫 화면과 홈을 10번씩 열어 20번의 p75를 본다. 스무 번 가운데 열다섯 번이 1,800ms 안이어야 하므로 둘 다 빨라져야 한다.
- 지난 값(SCORE-BOOST-005-WEB의 `qa/report.md` A절): 첫 화면 2,200~2,244ms, 홈 1,936~1,972ms. 까닭은 처음 받는 양이다. 첫 화면은 내려받기가 약 1.9초에 끝나고 나머지는 JS 실행이다. 이 회선은 30KB가 약 0.15초다.
- 지난번에 넣지 않은 것과 까닭도 그 절에 있다. 이메일 칸을 늦게 나타나게 하는 것은 이번에도 하지 않는다.

## 적용 기준과 예외

- 사용자가 보는 것이 정말 빨라져야 한다. 재는 값만 낮추는 방법(빈 틀이나 로고를 먼저 크게 그려 LCP로 잡히게 하기, 재는 스크립트 바꾸기)은 쓰지 않는다. 먼저 그린 것은 진짜 내용이어야 하고, 앱이 뜬 뒤 글이 바뀌거나 밀리거나 깜박이면 안 된다.
- 보이는 내용, 글, 접근성, 한국어와 영어, 390px와 1280px 모습, 화면을 옮길 때 빈 화면이 없는 것은 그대로다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`, 위 의도 문서, 위 보고서의 A절
- `scripts/check_public_ingress.py`, `deploy/knowslink/verify.py`의 `webui`(웹 파일 이름과 셸의 모양을 본다)

## 해야 할 일과 파일 소유권

- [x] 지금 값을 먼저 재고, 처음 받는 파일을 크기와 받는 차례로 표로 적는다.
- [x] 줄일 자리를 하나씩 재며 고른다. lead가 본 후보: (1) CSS를 첫 화면에 쓰는 것만 먼저 받기(지금 gzip 약 38KB를 한 번에 받는다), (2) 두 언어의 글 묶음(`dict`)과 큰 묶음(`ui`, `mount`, `SwipeActionsLayer`, `BottomSheet`)에서 첫 화면이 쓰지 않는 것 떼기, (3) 첫 화면의 진짜 내용을 빌드 때 HTML로 그려 넣기. (3)은 언어, 로그인 상태, 로그인 방법에 따라 내용이 달라지므로 틀린 내용이 잠깐이라도 보이면 쓰지 않는다. 서버를 바꿔야 하면 묻는다.
- [x] 효과가 재는 폭(약 ±30ms)보다 작은 변경은 넣지 않는다. 복잡함에 견주어 얻는 것이 작으면 빼고 보고서에 적는다.
- [x] 1,800ms가 안 되면 거기까지의 가장 나은 값과, 더 줄이려면 무엇을 바꿔야 하는지 적는다. 억지로 맞추지 않는다.
- 건드리지 않는 자리: `web/src/mcp-guide.jsx`와 안내 글(SCORE-BOOST-009-WEB이 고치는 중).

## 완료 기준과 검증

- 목표 숫자: 8f p75 1,800ms 이하. 문턱의 5% 안이면 세 번 재서 가운데 값을 쓰고 셋을 모두 적는다. 8b와 8c는 24/24 그대로다.
- 확인 명령: 웹 시험과 빌드, `scripts/check_public_ingress.py --dist`, `verify.py webui local`(로컬 릴레이로 띄울 수 있을 때), `python3 scripts/make.py lint`. 전체 `make test`는 `fullops lint`로 한 번. 새 프로필의 Chrome으로 첫 화면, 홈, 연결 화면을 한국어와 영어로 열어 콘솔 오류와 CSP 위반이 0인지 본다.
- 낮추지 않을 조건: 기존 시험의 기대 값과 제한 시간을 바꾸거나 느슨하게 하지 않는다. 화면 묶음을 나누다 묶음 이름의 기대 값이 바뀌어야 하면 바꾸기 전에 `ask`로 묻는다.
- 멈출 때: 새 의존성, CSP나 공개 규칙 변경, 서버 API 변경이 필요할 때

## 갱신할 산출물

- `tasks/SCORE-BOOST-010-DEV/qa/report.md`(후보마다 잰 값과 넣은 까닭, 앞뒤 표. 50줄 이하)

## 제약·협업·후속

- 재는 동안 다른 무거운 일을 함께 돌리지 않는다. SCORE-BOOST-009-WEB도 이 PC에서 돌고 있으니 값이 튀면 다시 잰다.
- 산출물은 `D:/workspace/KnowsLink/.devtools/score-boost-010-dev/`에만 둔다. 도커 자원은 `kl-score-boost-010-` 접두어로 만들고 끝나면 이름을 지정해 지운다(`prune` 금지). 남의 컨테이너와 다른 과제의 폴더는 건드리지 않는다.
- 비밀값, 키, 토큰, 메시지·회원 내용은 읽지 않는다. 배포와 병합은 하지 않는다.

## 완료 보고

- 증거: `tasks/SCORE-BOOST-010-DEV/qa/report.md`
- 디자인 스킬: 없음(화면 모양을 바꾸지 않는 받는 순서 변경이고, 24장 스크린샷이 기준과 픽셀까지 같다)
- 남은 일: 8f p75 2,096ms로 1,800ms에 못 미침. 더 줄이려면 서버의 첫 화면 HTML, Astryx Button·Tooltip·Layer 고리, 공개 경로 brotli 가운데 하나가 필요하다(보고서). CodeBlock의 기존 CSP style-src 위반 1건은 Astryx 안이라 그대로다
