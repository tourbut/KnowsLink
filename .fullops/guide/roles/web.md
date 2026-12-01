---
title: web 컨텍스트
status: draft
updated: 2026-12-01
owner: web
tasks: [SAR-WEB-ASTRYX-API-001-DEV]
summary: 웹 UI 전환(Astryx React)과 /web/api를 맡는 web 역할의 결정·교훈
---

# web 컨텍스트

2026-12-01 주인 지시(쿠어 msg_26c0aa26b23a)로 dev와 병렬로 웹 전환을 맡으려고 만든 역할이다. 정본 계획은 `docs/planning/intents/SAR-WEB-ASTRYX-001.md`다.

- 범위: Go `/web/api` JSON 핸들러와 테스트, React 앱 소스(`web/` 아래). dev가 맡은 원격 MCP 파일(`remote_*.go`, `capacity.go`, 내부 리스너)은 고치지 않는다.
- Dockerfile·compose·Go embed 연결은 Rust MCP 분리(SAR-MCP-RUST-001)가 main에 병합된 뒤 따로 한다.
- 기술 규칙과 지난 교훈은 `dev.md`를 함께 읽는다.
- 2026-12-01 SAR-WEB-ASTRYX-API-001-DEV: `/web/api`는 기존 HTML 핸들러를 그대로 돌리는 adapter(`web_api.go`)다. 새 화면 동작은 HTML 핸들러에만 넣으면 JSON에도 열린다. view 키 `Code`는 회원 친구 코드이니 사유 코드는 `Reason`에 둔다. 응답 writer는 `langMarks` 아래에 있으므로 `apiOf`로 찾는다.
- 2026-12-01 SAR-WEB-ASTRYX-UI-001-DEV: 앱은 `/web/api` 응답의 `page`(템플릿 이름)로 화면을 고른다. 문구는 Go 사전에서 뽑은 `web/src/i18n/dict.json`(키는 템플릿 한국어 원문, `TestWebDictionary`가 동기화 검사)이다. Windows에서 python `open(...,'w')`는 CRLF를 써서 gofmt lint가 깨지니 `newline='\n'`을 준다. 로컬 확인은 언어 fixture + `KL_FIXTURE=1 npm run dev`다.
