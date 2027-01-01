# SCORE-BOOST-018-WEB 리뷰 보고

- base: 6c9787de8ff22cfc7d9979e353e21b5afd6ab37b
- head: a336899d450a45a085fdad2551623e352f6ab2a7
- snapshot: D:/workspace/.fullops-review-391556d1

## 요약
변경 코드 6개(Makefile, docs/development.md, webui_browser.mjs, webui_browser_integration_test.go, verify_mvp.py, agents.jsx)를 읽었다. 격리 Postgres·Redis(kl-review-018-pg·-redis, 끝나고 이름으로 지움)와 snapshot에서 빌드한 web/dist로 새 시험을 직접 돌렸다. 기준 통과(4.5초), 망가뜨리기 셋, flood 시험 단독 실행을 했다. 바꾼 파일은 모두 되돌렸고 git status는 깨끗하다. web/node_modules·web/dist는 지웠다.

## 발견 사항
high 0, low 3(result.json).
1. 낡은 web/dist: 존재만 본다. 소스를 망가뜨리고 다시 빌드하지 않으면 go test가 통과했다. make verify-mvp는 먼저 빌드해 안전하고, 스크립트나 go test를 직접 돌릴 때만 빈틈이다.
2. 다른 에이전트의 안쪽 철회 칸이 열려도(바깥이 접혀 있으면) 시험이 못 잡는다. 지금 코드는 맞다.
3. nit: Windows 사용자 설치 Chrome 경로가 빠짐(실패는 크게 난다). KNOWSLINK_MVP_PROJECT_PREFIX가 문서에 없음.

## 결론
accept. 시험은 React가 그린 화면을 실제로 보고, 망가뜨리면 실패한다. 철회는 펼치기만 하고 실행하지 않는다.

## lead가 꼭 보라고 한 것

이 절은 지우지 말고 번호마다 답을 적는다.

1. 스크립트 시험: 정말 React가 그린 화면을 보는가(서버가 그린 화면으로 빠지지 않는가). 빈 화면이나 오류 화면에서 통과할 길이 있는가. 넣은 글이 저장될 때 이미 바뀌거나 걸러져 시험이 쉬워지지 않았는가. 넣은 글의 표식(`data-xss`) 없이 요소가 생기는 길을 놓치지 않는가.
   답: React 화면이다. webUI가 /home 아래 모든 GET에 앱 껍데기를 주고(web_ui.go, webAPIPath), 시험은 dist/index.html이 없으면 먼저 실패한다. 빈 화면·오류 화면은 (가) innerText에 넣은 글이 없어 실패한다. 메시지는 실제 POST /home/conversation/send, 메모리는 실제 MCP save로 넣고 (가)가 원문 그대로를 요구하므로 저장 중 바뀌면 실패한다. 이름은 mutateState로 바로 넣는다(validName 통과만 먼저 단언). 넣은 요소는 모두 data-xss를 달고, 표식 없는 요소가 생겨도 인라인 핸들러·이미지는 CSP 위반 기록(빼는 것은 style-src-elem inline 하나)으로 걸린다.
2. 일부러 망가뜨리기: 다섯 가운데 적어도 둘(대화 메시지, 철회의 `open`)을 직접 바꿔 시험이 실패하는지 본다. 빌드가 낡은 `web/dist`로 통과할 길이 있는가. 바꾼 것은 되돌린다.
   답: 직접 해 봤다. talk.jsx 메시지 {m.Text} → dangerouslySetInnerHTML: 다시 빌드하면 FAIL(shown false, injected 3, CSP 3건). 안쪽 철회 open={returned} 제거: FAIL(재확인 뒤·재확인 전 두 단언과 wait). 빌드 없이 같은 메시지 변경으로 go test: 통과 → 낡은 web/dist 길이 있다(발견 1, make verify-mvp는 먼저 빌드해 막는다). 추가로 open={Boolean(hash)}는 통과(발견 2). 모두 되돌렸다.
3. CSP 거부 하나(`style-src-elem inline`)를 뺀 것이 타당한가. 넣은 글의 `<style>`까지 가려 주지 않는가. Astryx `Code`의 inline style이 막히는 것이 회원에게 보이는 문제인지도 적는다.
   답: 타당하다. 빼는 것은 style-src-elem inline 한 종류이고 넣은 글에는 <style>이 없다. 나중에 <style> 페이로드를 넣어도 data-xss로 (나)가 잡는다. 다만 <style>만 넣은 회귀는 CSP 단언으로는 안 보인다. Astryx Code의 inline style 거부는 식별자 글씨의 구문 색만 빠지는 기존 현상으로 보고, 화면으로 직접 보지는 않았다.
4. 철회: 재확인 뒤 펼쳐지기만 하고 저절로 실행되지 않는가. 재확인 전 그 주소를 열면 철회 단추가 없는가. 다른 에이전트는 접혀 있는가. 누름 수가 하나 주는가.
   답: 맞다. defaultIsOpen으로 펼치기만 하고 제출은 사람의 단추다. 시험이 끝에 A·B 모두 철회되지 않았음을 상태로 본다. 재확인 전 세션은 A에 '로그인 다시 확인'만 있고 철회 단추가 없다. 해시가 없으면 A·B 모두 접힘, 다른 에이전트 B는 접힘(바깥 칸 기준, 발견 2). 누름 수는 재확인 뒤 안쪽 칸 펼치기 한 번이 준다.
5. `verify_mvp.py`와 `Makefile`: Chromium이나 `web/dist`가 없을 때 조용히 건너뛰지 않는가. `make verify-mvp`를 쓰던 다른 자리(CI, 문서, 스크립트)가 깨지지 않는가. 시험이 끝나면 브라우저 프로세스와 프로필이 남지 않는가.
   답: Chromium이나 web/dist/index.html이 없으면 compose를 띄우기 전에 RuntimeError로 무엇이 없는지 말한다. CI(test.yml)는 make test만 돌려 verify-mvp를 쓰지 않고, 다른 스크립트도 부르지 않는다(scripts/schema.py는 문서 문장에 이름만 적는다). docs 표는 고쳐졌다. 시험 뒤 host-resolver-rules를 단 chrome.exe 0개, 임시 프로필 0개였다(t.TempDir이 지우고, 안 지워지면 시험이 실패한다).
6. `TestValidCredentialCleanupFlood`가 부하로 실패했다는 설명이 맞는가(이 변경이 까닭이 아닌가). 브라우저 시험이 다른 시험과 나란히 돌아 부하를 주는지 본다.
   답: 맞다. 통합 시험 파일에 t.Parallel이 없고, -list 순서로 flood가 21번째, 브라우저 시험이 235·313번째라 나란히 돌지 않는다. npm build도 compose 전에 끝난다. 리뷰에서 단독 실행은 통과(25초). 5초 기한을 쓰는 시간 민감 시험이라 부하 실패 설명과 맞는다.

도커를 써야 하면 `kl-review-018-` 접두어로 만들고 끝나면 이름을 지정해 지운다. `mabu` 컨테이너와 `.devtools`의 다른 폴더는 건드리지 않는다. 무거운 시험은 한 번에 하나만 돌린다.
