---
title: SAR-WEB-ASTRYX-001 — KnowsLink 웹 UI를 Astryx React로 전면 전환
status: draft
updated: 2026-12-02
owner: coor
tasks: [SAR-WEB-ASTRYX-API-001-DEV, SAR-WEB-ASTRYX-UI-001-DEV, SAR-WEB-ASTRYX-DEPLOY-001-OPS, SAR-WEB-ASTRYX-WIRE-001-DEV]
summary: "Go 서버에 웹용 JSON API를 붙이고, Vite로 빌드한 Astryx React 앱을 Go 바이너리에 embed해 같은 출처에서 서빙한다. MCP와 relay API는 그대로 둔다."
---

# SAR-WEB-ASTRYX-001 — KnowsLink 웹 UI를 Astryx React로 전면 전환

## 배경

- 주인 결정은 2026-11-30이고 쿠어 msg_3cd1452bde00으로 전달됐다. 내용은 Meta Astryx React로 전면 전환하고, 글꼴은 시스템 글꼴만 쓴다는 것이다.
- 시안: https://claude.ai/artifact/LaNuxQfswgh7yS29zwhbWL. 기준은 B(KnowsLink 청록 토큰)이고 라이트·다크를 모두 쓴다.
- 시안 소스는 `shipworm/.devtools/kl-astryx/`에 있고 커밋되지 않았다. 구성은 Vite, React 19, `@astryxdesign/core` 0.7.17이고, 테마 정의는 `src/themes/knowslink.mjs`다.
- 지금 웹은 Go `html/template`이고 JS가 0줄이며 CSP는 `default-src 'none'`이다.

## 구조(lead 결정)

1. Go 서버는 그대로 둔다. 웹 화면이 쓰던 폼 처리를 같은 핸들러 로직 위의 JSON API(`/web/api/...`)로 연다.
   - 세션 쿠키, CSRF, 5분 재인증, OAuth 동의 파라미터 검증은 지금 코드를 재사용한다. 새로 만들지 않는다.
2. React 앱은 Vite로 정적 파일을 빌드한다. 결과물은 Go `embed`로 relay 바이너리에 넣어 같은 출처에서 서빙한다. Node 서버는 두지 않는다.
3. 빌드는 Dockerfile에 버전과 digest를 고정한 Node 빌드 단계를 더하는 것을 추천한다. 빌드 산출물을 커밋하는 방식은 쓰지 않는다. Dockerfile이 바뀌므로 배포 승인 때 이 점을 함께 밝힌다.
4. CSP는 `script-src 'self'`만 허용하고 `style-src`는 필요한 최소로 둔다. 인라인 스크립트, 외부 CDN, `font-src`는 쓰지 않는다.
5. Astryx 버전은 정확히 고정한다. `astryx init`은 실행하지 않는다. AGENTS.md와 CLAUDE.md를 덮어쓰기 때문이다.
6. 화면 전환 동안에는 기존 템플릿 경로를 남긴다. 새 UI를 검증한 뒤 같은 배포에서 기본 경로를 바꾼다. 롤백은 직전 이미지로 한다.

## 과제

| 키 | 역할 | 내용 | 예상 크기 |
|---|---|---|---|
| SAR-WEB-ASTRYX-API-001-DEV | dev | 웹 JSON API, embed 서빙, CSP, Dockerfile Node 빌드 단계, 표적 테스트 | Go 600~900줄 |
| SAR-WEB-ASTRYX-UI-001-DEV | dev | 모든 화면을 React로 옮김(랜딩, 로그인·재인증, 원격·로컬 동의와 이어 쓰기 경고, 내 에이전트, 사전 승인, Grok Bot 도착 알림, 친구·대화). B 테마, 라이트·다크, ko·en. 문구는 웹 문구 간결화 결과를 그대로 쓴다 | TS/JSX 2,000~3,000줄 |
| (리뷰) | 독립 | 보안 경계 1회: CSP, CSRF, 세션, 재인증, OAuth 파라미터 | — |
| SAR-WEB-ASTRYX-DEPLOY-001-OPS | ops | 백업, rollback 태그, 배포, verify. 실행은 주인이 직접 한다 | — |

## 순서

1. 이어 쓰기 병합(진행 중)
2. MCP 전용 README·웹 문구 간결화. 새 UI 문구의 원본이 된다.
3. 지금까지의 묶음 배포 승인 요청. grant 만료 2026-12-28 05:08 UTC보다 앞서 한다.
4. 원격 키 교체(SAR-REMOTE-ROTATE-001-DEV). '내 에이전트' 동작이 먼저 정해져야 UI가 그대로 옮긴다.
5. API → UI → 리뷰 → 배포 승인 요청

## 범위 밖

- MCP(`/mcp`)와 relay API의 동작
- 웹 글꼴 파일

## 되돌릴 수 없는 것

- 없다. 배포는 이미지 롤백이 가능하고 DB 변경도 없다. DB 변경이 필요해지면 그때 묻는다.

## 승인

- 잠정: 쿠어 msg_3cd1452bde00(주인 결정 전달, "계획을 보내고 바로 진행"). 운영 배포는 이 터미널에서 따로 승인받는다.

## 변경(2026-12-01)

- 주인 지시(쿠어 msg_26c0aa26b23a): Rust MCP 분리(SAR-MCP-RUST-001)와 병렬로 진행한다. 새 역할 `web`(워크트리 `fullops/web`)이 맡는다.
- 지금은 코드만: SAR-WEB-ASTRYX-API-001-DEV(Go `/web/api`) → SAR-WEB-ASTRYX-UI-001-DEV(React 앱 소스).
- Dockerfile·compose·Go embed 연결·CSP와 `/web/api` 오류 객체 맞춤은 SAR-WEB-ASTRYX-WIRE-001-DEV로 떼어 Rust 분리가 main에 병합된 뒤에 한다. 오류 객체는 Rust 과제 내부 API 형식(`{error:{code,message,data}}`)을 따른다.
- WIRE 과제에 넣을 것(API 리뷰 low, e8773d9a): `/web/api`의 JSON 본문 파싱과 404 응답이 `boundedHTTP` 밖이라 admission 계수와 공용 보안 헤더를 건너뛴다. WIRE에서 `boundedHTTP` 안으로 옮기고 설계 문서에 적는다.

## 변경(2026-12-02) — WIRE 완료

- SAR-WEB-ASTRYX-WIRE-001-DEV: Dockerfile Node 단계, `-tags webui` embed, 같은 출처 서빙, 앱 CSP(`script-src 'self'`, `style-src 'self'`), 오류 코드 확정, 본문 파싱·404를 `boundedHTTP` 안으로, 화면 묶음별 코드 분할(첫 JS 1.1MB → 824KB).
- 새 UI는 `KNOWSLINK_WEB_UI=1`일 때만 켜진다. 기본은 템플릿이고, 끄는 것이 롤백이다(구조 6의 '직전 이미지 롤백'보다 가볍다). 설정·CSP는 [D05](../../design-docs/interface-design.md)·[D12](../../operations/ops-guide.md)에 있다.
