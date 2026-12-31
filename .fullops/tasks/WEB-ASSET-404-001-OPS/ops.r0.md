---
id: handover-ops
title: WEB-ASSET-404-001-OPS — 빌드된 웹 파일 이름이 모두 공개 통로 규칙에 맞아 운영 웹이 열린다
status: draft
updated: 2026-12-31
owner: ops
summary: 빌드된 웹 파일 이름이 모두 공개 통로 규칙에 맞아 운영 웹이 열린다
key: WEB-ASSET-404-001-OPS
role: ops
goal: 빌드된 웹 파일 이름이 모두 공개 통로 규칙에 맞아 운영 웹이 열린다
base: 124fc4c6703c3bea2b3fc3a46690e97a8731a1a7
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# WEB-ASSET-404-001-OPS — 빌드된 웹 파일 이름이 모두 공개 통로 규칙에 맞아 운영 웹이 열린다

칸을 쓰고 채우는 법은 `fullops-work` 스킬에 있다. 끝낼 때 `fullops done`이 할 일과 완료 보고를 본다.

- 승인된 범위 / 추가 승인이 필요한 행위: 아래 할 일. 운영이 멈춰 있어 가장 먼저 한다. 공개 통로 규칙(public-ingress.yml), 운영 config.yml, 데이터베이스, 의존성 변경과 운영 접속, 배포는 승인되지 않았다. 필요하면 멈추고 preamble의 `ask`로 묻는다.
- 상위 의도와 맡는 성공 기준: 운영 웹(https://link.knowslog.com)이 다시 열리고, 같은 까닭으로 다시 닫히면 배포 전에 검사가 실패한다
- 병합 전에 만들지 않은 세션의 독립 리뷰를 꼭 받는다. 리뷰와 배포는 lead가 맡는다.

## 현재 상황과 확인 근거

- 운영 판 e807679f의 `/assets/container.stylex-nn97-ILe.js`가 바깥에서 404다(lead가 다시 확인함). 서버 안에서는 200이다. 다른 `/assets` 파일은 바깥에서 200이다.
- 공개 통로 규칙은 `/assets/[A-Za-z0-9_-]+-[A-Za-z0-9_-]{8}\.(js|css)`이다(deploy/knowslink/tunnel/public-ingress.yml:19). 이름에 점이 하나 더 있으면 404로 간다.
- 404 답은 최대 4시간 저장된다. 그래서 규칙이 아니라 파일 이름을 바꾼다.
- web/vite.config.js, scripts/check_public_ingress.py, Makefile은 e807679f와 main이 같다.
- main에는 아직 배포하면 안 되는 변경이 있다. 그래서 고침 커밋은 e807679f에서 갈라 만들고, 그 커밋을 그대로 main에도 합친다.

## 적용 기준과 예외

- 고침 커밋에는 이 고침과 그 검사만 넣는다. 다른 파일, 문서, 정리를 섞지 않는다.
- 빌드 파일 이름은 해시 8자를 그대로 두고 앞 이름에서 규칙에 없는 글자만 바꾼다. js 조각, 첫 파일(entry), css와 그 밖의 자원 모두에 적용한다. 규칙에 없는 확장자가 나오면 빌드나 검사가 실패해야 한다.
- 검사는 규칙을 public-ingress.yml에서 읽는다. 규칙을 다른 곳에 베끼지 않는다. 빌드 결과가 없을 때 조용히 통과하지 않는다. CI의 `make test`나 lint에서 실제로 빌드한 파일로 돈다(운영 이미지는 Dockerfile의 `npm run build`로 만든다).
- 전부터 있던 시험의 기대 값은 바꾸지 않는다. 바꿔야 하면 `ask`로 묻는다.

## 먼저 읽을 문서

- `.fullops/guide/roles/ops.md`: 이 역할의 지난 결정·교훈

## 해야 할 일과 파일 소유권

이 과제의 파일: web/vite.config.js, scripts/check_public_ingress.py, Makefile, 필요하면 scripts/make.py와 .github/workflows/test.yml. 다른 과제가 `web/src/**`, internal, adapters를 고치고 있으니 건드리지 않는다.

- [x] 1. 이 워크트리에서 `git switch -c hotfix/web-asset-names e807679f20244e3a48a118d7b324e1bc5e650c2d`로 갈라 고침과 검사를 커밋 하나로 만든다.
- [x] 2. 고치기 전 설정으로 빌드한 파일에서 검사가 `container.stylex-…js`를 짚어 실패하고, 고친 뒤 통과하는 것을 둘 다 기록한다.
- [x] 3. 갈라진 가지에서 빌드해 `/assets`의 이름 모두를 적고, index.html과 조각들이 부르는 이름이 실제 파일과 모두 맞는지 확인한다. 운영과 같은 Dockerfile로 이미지를 한 번 만들어 그 안의 웹도 같은 이름인지 본다.
- [x] 4. 그 이미지나 로컬 relay 앞에 공개 규칙과 같은 문지기를 두고(규칙에 맞지 않으면 404) 새 프로필의 실제 브라우저로 첫 화면이 그려지는지, 콘솔 오류와 404가 없는지 본다. 고치기 전 판은 "화면을 열지 못했습니다."가 다시 나오는지도 본다.
- [x] 5. `python3 scripts/make.py lint`와 `python3 scripts/make.py test`를 갈라진 가지에서 통과시킨다.
- [x] 6. `git switch fullops/ops` 뒤 고침 커밋을 merge로 합친다(cherry-pick 하지 않는다. 배포할 SHA가 main의 조상이어야 한다). main 위의 웹 빌드에서도 검사가 통과하는지 본 뒤 보고서를 커밋하고 완료 보고한다.

## 완료 기준과 검증

- 목표 숫자: 빌드된 `/assets` 이름 가운데 공개 규칙에 맞지 않는 것 0.
- 확인 명령: 위 2~6. verify-mvp와 되돌리기 연습은 lead가 따로 돌린다.
- 낮추지 않을 조건: 공개 규칙, CSP, 해시 이름, 기존 시험의 기대 값.
- 멈출 때: 같은 실패를 세 번 고쳐도 남으면 `ask`로 묻는다. 한 시간을 넘길 것 같으면 지금까지 한 것을 알린다.

## 갱신할 산출물

- `.fullops/tasks/WEB-ASSET-404-001-OPS/qa/report.md`(고침 커밋의 전체 SHA, 고치기 전과 뒤의 파일 이름, 검사 실패와 통과 기록, 브라우저 확인, 확인하지 못한 것). 고침 커밋이 아니라 fullops/ops에 커밋한다.

## 제약·협업·후속

- `mabu-`로 시작하는 컨테이너와 다른 워크트리는 건드리지 않는다. 무거운 것은 한 번에 하나만 돌린다. dev와 web 워커에게는 무거운 시험을 잠시 멈추라고 했다. 서로 상관없는 가벼운 검사는 함께 돌려 시간을 줄이되 시험을 빼지는 않는다.
- 도커 이름은 `kl-asset404-`로 시작하고 끝나면 이름을 지정해 치운다. prune은 쓰지 않는다. 로그는 `D:/workspace/KnowsLink/.devtools/web-asset-404/`에 둔다.
- 비밀값, .env, 키, 토큰은 열지 않는다. 실제 회원의 내용을 읽지 않는다. 계정, 한도, 권한을 묻는 창은 고르지 않는다.

## 완료 보고

- 증거: `tasks/WEB-ASSET-404-001-OPS/qa/report.md`
- 고침 커밋: `5adeae53d0d6a1280a88fd889120b776c7c37898`(e807679f에서 갈라짐, fullops/ops에 merge `d3025c98`)
- 산출물: D10(module-design.md)·D12(ops-guide.md)에 `--dist` 검사와 이름 규칙을 적었다. D13(transition.md) 고칠 필요 없음 — 인수 항목의 ingress 규칙과 변경 절차가 그대로다
- 남은 일: 독립 리뷰, 배포와 배포 뒤 바깥 확인(lead). Chrome 임시 프로필은 shell guard가 삭제를 막아 `.devtools/web-asset-404/`에 남음
