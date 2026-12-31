---
title: WEB-VERIFY-ASSETS-001-OPS 검증 보고
status: draft
updated: 2026-12-31
owner: dev
tasks: [WEB-VERIFY-ASSETS-001-OPS]
summary: 배포 뒤 확인이 빌드된 웹 파일 전부를 공개 주소로 받아 보게 한다
---

# WEB-VERIFY-ASSETS-001-OPS 검증 보고

## 바꾼 것

- `deploy/knowslink/verify.py` `webui … on`: 셸이 부르는 `/assets` 이름에서 시작해, 받은 js·css 본문이 부르는 이름(`assets/…`, `./…`)을 새 이름이 없을 때까지 따라가 모두 받는다(동시 8개). 200이 아니거나 js·css 형식이 틀린 파일을 이름·상태·형식으로 모두 적고 실패한다. 셸 스크립트가 목록에 없거나 목록이 비면 실패한다. 출력에 개수를 적는다. 이름 정규식은 공개 규칙보다 넓다(점 든 이름 포함).
- 이름 출처는 실행 중인 이미지가 아니라 공개 화면에서 따라가기로 골랐다. `webui public`은 서버 접속 없이 돌아야 하고, 브라우저가 실제로 부르는 파일이 받아져야 하는 파일이기 때문이다. `off`와 다른 단언은 그대로다.
- `deploy/knowslink/test_verify_webui.py`(표준 라이브러리 로컬 HTTP 서버, 4경우), `Makefile` `test-plugin-puller`에서 돈다.
- `ops-guide.md` 맨 위 목록에 한 문장.

## 검증

| 확인 | 결과 |
|---|---|
| 새 시험 4경우 | 통과 (모두 200 통과 / 조각 404 이름 짚어 실패 / `container.stylex-nn97-ILe.js` 404 실패 / 빈 목록 실패) |
| 고치기 전 `verify.py`로 같은 시험 | (2)(3)에서 SystemExit 없음 = 놓침, (1)은 출력 문구만 다름 |
| `python verify.py webui public` (GET만) | `44 /assets files 200` — lead의 이미지 기준 44개와 같다 |
| `python3 scripts/make.py lint`, `python3 scripts/make.py test` (이 PC에 make 없음, 같은 Makefile) | 둘 다 종료 0, 새 시험 `Ran 4 tests … OK` 포함 |

## 남은 일

- 서버 안 `webui local`과 다음 배포 뒤 `webui public`은 lead가 돌린다.
