---
title: SAR-WEB-NO-DOTS-001-DEV 검증 보고
status: draft
updated: 2026-12-02
owner: web
summary: Dots 연결 안내 제거 QA 보고
---

# SAR-WEB-NO-DOTS-001-DEV 검증 보고

- 변경: 첫 화면(`/`)의 "Dots에 연결하기" 절과 "Dots 업데이트" 링크, 내 에이전트의 "Dots (원격)" 선택지·안내, ko→en 사전의 Dots 전용 키, README 앵커·`docs/hosts.md`의 Dots 신규/기존 절, `docs/README.md` 표 행, `docs/operations.md`·`adapters/README.md`·SKILL의 Dots 안내를 뺐다.
- 유지(범위 밖): `remote_*.go`·`ephemeral.go`·`hostNames`(기존 원격 설치 기본 이름)·정책(privacy/terms)·설계 기록(`architecture.md`, `system-design.md`, operations·adapters의 과거 근거 문장).
- 단위: `go test ./internal/relay/` 통과.
- 통합(Docker 격리 pg16·redis7): `go test -tags=integration ./internal/relay -run 'Guide|Landing|Connect'` 통과. Dots 선택지 제거 단언과 `"Dots"` 비노출 단언을 추가했다.
- 기존 실패 수정: `TestConnectionResumeAndCodeTail`이 `start=continue`에서 `/knowslink-session on`을 기대했으나 e2dc040c 이후 `first`에서만 나온다. 쿼리를 `start=first`로 맞췄다.
- grep: 사용자용 화면·`README.md`·`docs/hosts.md`에 Dots 0건. 위 유지 목록만 남는다.
