# WEB-ASSET-404-001-OPS 리뷰 보고

- base: 7d88af5292f163f85a98386091df80e504a31d44
- head: 1d009b1cd7d7c3322a7ae1cd8c7550d56a137934
- snapshot: D:/workspace/.fullops-review-6c353e77

## 요약

배포 대상 `5adeae53`은 운영 판 `e807679f`에서 세 파일(web/vite.config.js, scripts/check_public_ingress.py, Makefile)만 바꾼다. 데이터베이스, 의존성(package.json·lock 동일), 공개 규칙(public-ingress.yml), CSP(web_ui.go)는 그대로다. 문서 두 개는 실제 동작과 맞다.

직접 확인한 것(웹 빌드와 가벼운 시험만, 도커·전체 시험 없음):

1. 범위: `git diff --stat e807679f 5adeae53`는 세 파일, 34줄 추가 2줄 삭제.
2. 빌드 이름: 고치기 전/후를 같은 lock(Node 22.22.2)으로 따로 빌드했다. 고치기 전 `container.stylex-e6qJeHRc.js` 하나만 규칙 밖이고(index·Card·BottomSheet·Selector·memory·defineSyntaxTheme가 부른다, index가 부르므로 첫 화면부터 깨졌다), 고친 뒤 `container_stylex-DIxzeRKj.js`로 바뀌어 36개 모두 `/assets/[A-Za-z0-9_-]+-[A-Za-z0-9_-]{8}\.(js|css)`에 맞는다. 새 이름은 운영에 있던 적이 없어 저장된 404와 겹치지 않는다. 다른 js 조각 해시도 바뀌지만 모두 새 이름이라 문제 없다. css 6개는 이름·해시가 그대로다.
3. 조각·미리 받기·css: 조각 36개, 파일마다 크기 동일, 중복 이름 없음. index.html의 modulepreload 4개(mount, rolldown-runtime, defineSyntaxTheme, themeAdaptations)가 그대로 붙고, 고른 css `index-D5lJM7UE.css`는 해시가 같아 내용이 같다.
4. 검사: 고치기 전 빌드에서 `built files the public ingress answers 404 for: ['assets/container.stylex-e6qJeHRc.js']`로 실패, 고친 빌드 통과(36 files, 36 loaded names), 빌드 없음·`--dist`만·모르는 인자는 실패, 인자 없는 기존 lint 호출은 그대로 통과. `make test-web`을 Windows w64devkit make(scripts/make.py와 같은 PATH)로 돌려 26 pass와 검사 통과를 봤다. CI는 `npm ci --prefix web` 뒤 `make test`가 test-web을 부르고 건너뛰는 분기가 없다. Dockerfile은 같은 web/index.html·vite.config.js·src로 `npm run build`를 하므로 같은 설정을 본다(Node 24 대 22 차이는 이름 규칙에 영향 없음).
5. relay `/assets`는 dist 안 파일을 이름 그대로 내주고 없으면 no-store 404라 새 이름을 받는다. verify.py의 셸 스크립트 정규식도 `index-CM6vxeR-.js`를 받는다.
6. 옛 화면: 고치기 전 판은 index가 깨진 조각을 불러 첫 화면부터 실패했으므로 쓰던 옛 화면이 없다. 실패 화면은 `openFailed`가 한 번 자동 새로고침하고, 이미 새로고침한 탭은 오류 화면의 "다시 시도"를 누르면 새 셸(no-cache)과 새 이름을 받는다. 저장된 옛 404는 옛 이름에만 붙어 있다.

## 발견 사항

- low · deploy/knowslink/verify.py:162 — 공개 webui 검사는 셸의 진입 스크립트 하나만 받아 본다. 이번 장애(조각 404)는 이 검사로 잡히지 않았다. modulepreload와 조각이 부르는 이름까지 공개 경로로 받아 보면 배포 뒤에도 같은 장애를 잡는다. 빌드 시점 검사가 이미 막으므로 이번 배포를 막는 사유는 아니다.

## 결론

accept. high 0. 배포 대상 `5adeae53`은 lead가 확인을 요청한 여섯 항목을 모두 만족한다.

## lead가 꼭 보라고 한 것

운영 웹이 멈춘 장애의 고침이다. 배포할 것은 고침 커밋 `5adeae53d0d6a1280a88fd889120b776c7c37898`(운영 판 e807679f에서 갈라짐) 하나다. 빠르게, 그러나 아래는 모두 확인한다.

1. e807679f..5adeae53에 파일 셋(web/vite.config.js, scripts/check_public_ingress.py, Makefile) 말고 다른 변경이 없는가. 데이터베이스, 의존성, 공개 규칙, CSP가 그대로인가.
2. 직접 빌드해 `/assets` 이름이 모두 공개 규칙에 맞는가. 운영에서 404인 이름이 남지 않는가. 새 이름은 저장된 404와 겹치지 않는가(4시간 저장).
3. 이름을 바꾼 뒤 서로 다른 조각이 같은 이름으로 겹치거나, 첫 화면의 미리 받기(preloadApp)와 사용한 css 고르기가 깨지지 않는가. 고치기 전과 조각 수와 크기가 같은가.
4. 검사가 고치기 전 빌드에서 실패하고, 빌드가 없으면 실패하며, CI의 `make test`와 이 PC의 `scripts/make.py test`에서 정말 도는가. 조용히 건너뛰는 길이 있는가. 운영 이미지(Dockerfile)의 빌드와 같은 설정을 보는가.
5. relay가 `/assets`를 내주는 코드와 deploy/knowslink/verify.py의 규칙이 새 이름을 받는가.
6. 이 커밋을 배포하면 지금 열려 있는 옛 화면이나 저장된 옛 파일 때문에 다시 깨지는 사람이 있는가.

전체 시험(verify-mvp 포함)은 lead가 지금 돌리고 있다. 도커와 전체 시험은 돌리지 않는다. 웹 빌드와 가벼운 시험은 돌려도 된다.
