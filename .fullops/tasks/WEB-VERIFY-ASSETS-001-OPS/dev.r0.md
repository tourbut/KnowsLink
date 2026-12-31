---
id: handover-dev
title: WEB-VERIFY-ASSETS-001-OPS — 배포 뒤 확인이 빌드된 웹 파일 전부를 공개 주소로 받아 보게 한다
status: draft
updated: 2026-12-31
owner: dev
summary: 배포 뒤 확인이 빌드된 웹 파일 전부를 공개 주소로 받아 보게 한다
key: WEB-VERIFY-ASSETS-001-OPS
role: dev
goal: 배포 뒤 확인이 빌드된 웹 파일 전부를 공개 주소로 받아 보게 한다
base: 1e73372306552f2f50fe3540609abe642a31608d
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# WEB-VERIFY-ASSETS-001-OPS — 배포 뒤 확인이 빌드된 웹 파일 전부를 공개 주소로 받아 보게 한다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 아래 파일의 확인을 더하는 것까지다. `deploy/knowslink/beta.sh`, 공개 통로 규칙(`tunnel/public-ingress.yml`), 데이터베이스는 바꾸지 않는다. 바꿔야만 하면 멈추고 묻는다. 배포, 서버 접속, 병합은 하지 않는다. 병합 전 독립 리뷰는 lead가 맡긴다.
- 상위 의도와 맡는 성공 기준: 쿠어 지시 msg_d22cb95862d1. 2026-12-31에 웹이 안 열린 일을 배포 뒤 확인이 다시 놓치지 않는다.

## 현재 상황과 확인 근거

- `deploy/knowslink/verify.py`의 `webui`는 `/`가 부르는 스크립트 하나만 받아 본다. 뒤이어 불리는 조각은 보지 않는다. 그래서 `container.stylex-nn97-ILe.js`가 공개 주소에서만 404인데 `webui public`이 통과했다(서버 안에서는 200이었다).
- `beta.sh:107`은 `verify.py local`만 부른다. `webui public`은 배포한 뒤 lead가 서버에서 `python3 deploy/knowslink/verify.py webui public`으로 돌린다.
- lead가 오늘 쓴 임시 확인은 실행 중인 relay 이미지에서 `/assets` 이름을 모두 뽑아(`docker cp knowslink-relay-1:/app/relay -`) 공개 주소로 요청했다: `D:/workspace/KnowsLink/.devtools/rollback-b5/prod-public-assets.sh`. 고장 난 판에서 35개 200, 1개 404를 잡았고 지금 판은 44개 모두 200이다.

## 적용 기준과 예외

- `verify.py`는 서버에서 표준 라이브러리만으로 돈다. 의존성을 더하지 않는다.
- 이름을 모으는 정규식을 공개 규칙과 같은 모양으로 좁히지 않는다. 그러면 점이 든 이름처럼 규칙에 맞지 않는 파일, 곧 잡아야 할 파일이 목록에서 빠진다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`: 이 역할의 지난 결정·교훈
- `.fullops/docs/operations/ops-guide.md` 맨 위 두 배포 기록

## 해야 할 일과 파일 소유권

- [x] `deploy/knowslink/verify.py`: `webui <local|public>`(on)이 빌드된 `/assets` 파일 전부를 받아 보고, 하나라도 200이 아니거나 형식(js, css)이 틀리면 그 이름과 상태를 모두 적고 실패한다. 이름을 어디서 얻을지(실행 중인 이미지, 또는 공개 화면에서 부르는 이름을 끝까지 따라가기)는 근거를 적고 고른다. 목록이 비었거나 첫 화면의 스크립트가 목록에 없으면 실패한다. 출력에 받은 개수를 적는다. 동시 요청은 8개 이하로 한다.
- [x] `webui … off`와 다른 확인의 동작, 지금 있는 단언은 그대로 둔다.
- [x] 작은 자동 시험을 하나 둔다: 표준 라이브러리의 로컬 HTTP 서버로 (1) 모두 200이면 통과, (2) 조각 하나가 404이면 그 이름을 짚어 실패, (3) 점이 든 이름(`container.stylex-XXXXXXXX.js`)도 목록에 들어 404이면 실패, (4) 목록이 비면 실패. 가까운 시험(`deploy/knowslink/test_pull_plugin.py`)이 도는 방식에 맞춰 `make test`나 `make lint`에서 돌게 한다.
- [x] `.fullops/docs/operations/ops-guide.md`에 배포 뒤 확인으로 `webui public`이 웹 파일 전부를 본다는 것을 한두 문장으로 적는다. 배포 기록 절은 고치지 않는다.

## 완료 기준과 검증

- 목표 숫자: 위 네 경우의 시험 통과. 고치기 전 `webui`로는 (2)와 (3)이 통과해 버리는 것(놓치는 것)을 한 번 보인다.
- 확인 명령: 새 시험, `python3 scripts/make.py lint`, `make test` 한 번. 공개 주소에 GET만 보내는 것은 해도 된다(`https://link.knowslog.com`, 많아야 몇 번). 서버에 들어가야 하는 확인은 하지 말고 lead에게 남긴다.
- 낮추지 않을 조건: 기존 시험의 기대 값을 바꾸거나 느슨하게 하지 않는다. 필요하면 바꾸기 전에 `ask`로 묻는다.
- 멈출 때: `beta.sh`나 공개 규칙을 바꿔야 할 때.

## 갱신할 산출물

- `ops-guide.md`의 위 문장, `tasks/WEB-VERIFY-ASSETS-001-OPS/qa/report.md`(40줄 이하)

## 제약·협업·후속

- 다른 세션이 이 PC에서 점수를 재고 있다. 무거운 시험은 한 번에 하나만 돌리고, 도커와 `verify-mvp`는 돌리지 않는다. 그 세션과 다른 과제의 `.devtools` 폴더와 컨테이너는 건드리지 않는다. 점수 이야기를 다른 세션에 전하지 않는다.
- 도구와 임시 산출물은 `D:/workspace/KnowsLink/.devtools/web-verify-assets/`에만 둔다. 비밀값, `.env`, 회원 내용은 읽지 않는다.

## 완료 보고

- 증거: `tasks/WEB-VERIFY-ASSETS-001-OPS/qa/report.md`
- 남은 일:
