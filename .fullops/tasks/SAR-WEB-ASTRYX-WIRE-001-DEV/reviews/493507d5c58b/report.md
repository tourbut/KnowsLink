# SAR-WEB-ASTRYX-WIRE-001-DEV 리뷰 보고

- base: f31654dc320cbd8084569996616323a47c9ea84b
- head: 493507d5c58b1a80dddcc47ea712359ad15b0def
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-9b7bea1b

## 요약

Vite 앱 embed(`-tags webui`)·같은 출처 서빙·`KNOWSLINK_WEB_UI` 전환·앱 CSP·`/web/api` 오류 코드 확정·본문 파싱/404의 `boundedHTTP` 이동·화면 묶음 코드 분할을 diff 전체와 연결 코드(`boundedHTTP`, `apiWriter`, `member.go` 만료 처리, Astryx `ensureSlideRules`)로 확인했다.

- 롤백 경로: 기본값(비움·`0`)은 `s.webUI`가 `pages`를 그대로 돌려 기존 스택과 같다. `1`인데 태그 없는 바이너리는 기동 실패(조용한 폴백 없음).
- 라우팅: 앱 셸은 GET·HEAD이고 `webAPIPath`인 경로만. POST·`/v1`·`/owner`·OAuth·정책 페이지·Google callback은 기존 스택. 실제 GET 라우트 목록과 대조해 비-브라우저 클라이언트가 쓰는 경로가 셸로 바뀌지 않음을 확인했다.
- 보안: 앱 CSP `script-src 'self'; style-src 'self'`, 인라인 없음. Astryx Layer 인라인 `<style>`은 constructed sheet + 같은 id 표식으로 막혔고(`ensureSlideRules`가 id만 확인함을 0.7.17 소스로 확인), 다른 주입기(`touchActionRule`)는 이미 adopted sheet를 쓴다. `astryx.css`에 `url()` 없음 → `img-src`/`font-src` 없음과 충돌 없음. `/assets` 경로 탐색은 embed FS가 거부.
- `/web/api`: 본문 수신·변환이 10초 기한·16384바이트 안, 본문 오류와 경로 밖 404는 admission 뒤 공용 헤더와 함께 답한다(API 리뷰 low 해소). `writeJSON` 거절 코드 전달, 401 세션 만료 → `/?n=expired`(화면 값 있는 거절은 제외) 확인.
- 실행: `go test ./cmd/relay/ -run 'TestWebUISetting|TestInternalServer'`, `go test ./internal/relay/ -run 'TestWebUI|TestWebAPI'` 통과, `go vet ./cmd/relay ./internal/relay ./web` 통과. npm 빌드·Docker 빌드·통합 시험은 스냅샷에 node_modules가 없어 재실행하지 않았고 QA 보고 기록을 따랐다.

## 발견 사항

- low `cmd/relay/main.go:159-173`: webUI가 internalServer의 doc 주석 사이에 끼어 주석이 잘못 붙는다. 동작 영향 없음.
- low `web/src/app.jsx:79-81`: 재배포 뒤 열린 탭의 사라진 청크 import는 오류 화면(새로고침으로 복구). QA가 이미 적은 한계, 한 번 reload 처리를 후속 권고.
- info `internal/relay/web_ui.go:16-29`: 정적 셸·자산의 admission 제외는 의도된 설계이며 공용 헤더·경로 안전 확인.

high·medium 없음.

## 결론

accept. 차단 결함 없음. low 2건은 후속 정리로 충분하다.
