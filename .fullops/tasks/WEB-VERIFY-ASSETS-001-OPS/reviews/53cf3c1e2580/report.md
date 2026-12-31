# WEB-VERIFY-ASSETS-001-OPS 리뷰 보고

- base: be037a6d255c4d4c52f5712f038816ae399b483e
- head: 53cf3c1e25808e19631709373d6436770bb08090
- snapshot: D:/workspace/.fullops-review-5a61d52e

## 요약

`webui … on`은 셸이 부르는 /assets 이름에서 시작해, 받은 js·css 본문의 `assets/…`·`./…` 이름을 새 이름이 없을 때까지 따라가 동시 8개로 모두 받는다. 200이 아니거나 형식이 틀린 파일을 모두 적고 실패한다. `off`와 기존 단언, `beta.sh`, 공개 규칙은 그대로다. 표준 라이브러리만 쓴다.

확인한 것(도커·전체 시험·공개 주소 요청 없음):
- 메인 체크아웃의 실제 빌드 `web/dist`(index.html과 assets 44개: js 37, css 7)에 crawl_assets를 오프라인으로 돌렸다. 44개 중 44개에 닿았고 빠진 것 0개, 빌드에 없는 이름을 잡은 것 0개, js·css가 아닌 참조 0개다. 셸의 script·stylesheet·modulepreload 5개, 묶음 안의 `assets/…` 목록과 `./x.js` 가져오기를 모두 탔다.
- 새 시험 4개: 지금 코드에서 통과한다. 고치기 전 verify.py에서는 (2) 조각 404와 (3) 점 든 이름 404가 SystemExit 없이 지나간다(놓침이 보인다). (1)은 출력 문구만 다르다. (4)는 고치기 전 코드에서도 통과한다(아래 3번).
- 끝나는가: 이름마다 한 번만 받고(`seen`), 다음 차례는 받은 본문에서 처음 보는 이름만 남는다. 정상 서버에서는 반드시 끝난다. `sorted(wave)`를 먼저 리스트로 만들어 돌므로 돌면서 wave를 바꿔도 안전하다.
- 잘못 통과하는 길: 200이어도 js·css의 Content-Type이 다르면 실패한다(SPA처럼 html로 답하는 경우도 실패). 연결 오류는 traceback으로 실패한다. 이름 셋이 비면 `app script missing`에서 실패한다. 첫 스크립트 이름에 점이 들면 기존 script 정규식이 `/ is not the app shell`로 실패시킨다(바뀐 것 아님, 잘못 통과는 아니다).
- `make test`는 `test-plugin-puller`를 거쳐 새 시험을 돌리고, CI의 `make test`에도 걸린다.

## 발견 사항

high 0, low 3. 셋 다 실패 쪽으로만 틀리거나 지금 빌드에는 해당하지 않는다.

1. `verify.py:149` 정규식에 끝 경계가 없어 `./package.json`→`package.js`, `./x.jsx`→`x.js`, 다른 곳의 `…/assets/lib.js`→`lib.js`로 잡힌다. 정상 배포가 실패로 나올 수 있다(잘못 통과는 아니다). 지금 빌드에서는 0개다.
2. 따라가는 확장자가 js·css·svg·png·woff(2)뿐이다. jpg·webp·ttf·ico가 빌드에 들어오면 404여도 통과한다. 지금은 js·css뿐이다. 한 파일의 연결 오류는 이름 목록 없이 traceback으로 끝난다(실패는 맞다).
3. `test_verify_webui.py:78` 빈 목록 시험은 script 없는 셸이라 crawl 앞에서 멈춘다. 고치기 전 코드도 통과하고, 새 단언 `app script missing from the asset list`를 거치는 시험이 없다.

## 결론

accept. lead가 짚은 2026-12-31 장애(점 든 조각이 공개 주소에서만 404)는 새 확인이 잡고, 실제 빌드에서 빠뜨리는 파일이 없다. 위 low 셋은 다음에 이 코드를 고칠 때 손보면 된다.

## lead가 꼭 보라고 한 것

이 확인은 2026-12-31에 조각 하나가 공개 주소에서만 404라 웹이 안 열린 것을 다시 놓치지 않으려는 것이다.

1. 따라가기(`crawl_assets`)가 빠뜨리는 파일이 있는가. Vite가 만드는 이름을 부르는 모양(셸의 script, modulepreload, css 링크, `__vite__mapDeps` 목록, `./x.js`, `import("./x.js")`, css의 `url()`)을 실제 빌드에서 보고, 빌드된 파일 목록과 견준다. 빠진 파일이 있는데도 통과하는 길이 있으면 적는다.
2. 잘못 통과하는 길: 200이지만 형식이 다른 답, 연결 오류나 시간 초과, 빈 목록, 이름에 점이 든 첫 스크립트. 거꾸로 js 안의 우연한 글자를 파일 이름으로 잡아 정상 배포를 실패로 만들 길이 있는가.
3. `webui off`, `webui local`, 다른 확인과 기존 단언이 그대로인가. `beta.sh`와 공개 규칙이 바뀌지 않았는가.
4. 서버의 Python에서 표준 라이브러리만으로 도는가. 끝나지 않고 돌 길이 있는가.
5. 새 시험이 `make test`에서 실제로 도는가. 고치기 전 코드로는 경우 (2)와 (3)이 놓치는 것을 확인한다.

다른 세션이 점수를 재고 있다. 도커와 전체 시험은 돌리지 않고, 그 세션의 `.devtools` 폴더는 건드리지 않는다. 점수 이야기는 하지 않는다. 공개 주소에는 GET만 몇 번 보내도 된다.
