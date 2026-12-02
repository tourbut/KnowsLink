---
title: SAR-MCP-SKILLS-001-DEV QA
status: draft
updated: 2026-12-02
owner: dev
summary: "Rust /mcp에 Skills extension(선언한 2026-07-28 요청만), 미선언·legacy 응답은 Go와 바이트 동일, 블랙박스 두 대상 통과"
---

# SAR-MCP-SKILLS-001-DEV QA

테스트 레벨 lite. 계약은 [D05 Skills 절](../../../docs/design-docs/interface-design.md#원격-mcp-skills-extension--sar-mcp-skills-001-dev)이다.

## 스펙 확인 메모 (2026-12-02, 1차 출처)

- 상태: [Extensions 개요](https://modelcontextprotocol.io/extensions/overview)에서 Skills는 "Beta, destination not yet stated"이다. 정본은 `ext-skills/specification/beta/skills.mdx`이고, 2026-07-28 이상만 정의한다.
- 협상: 서버는 `server/discover`의 `capabilities.extensions`에 광고하고 `resources` capability도 MUST로 선언한다. 클라이언트는 요청마다 `_meta` clientCapabilities `extensions`로 선언한다. 상대가 선언하지 않으면 "treat that extension as unsupported" 후 graceful degradation이다.
- 메서드: `skills/list`(cursor 선택), `skills/get {uri}`(SKILL.md URI), 내용은 base `resources/read`다. `resources/directory/read`는 `directoryRead:true`일 때만 쓴다(구현하지 않음).
- 결과: `resultType:"complete"`와 `ttlMs`·`cacheScope`가 REQUIRED다. entry는 `{uri, frontmatter, resources:[{uri, digest:"sha256:<64 lowercase hex>", size}]}`이고 manifest는 완전해야 한다.
- URI: `skill://<skill-path>/SKILL.md`. 마지막 조각이 frontmatter `name`과 같아야 한다(MUST). SKILL.md의 mimeType은 `text/markdown`(SHOULD)이다.
- 오류: 모르는 스킬·파일은 `-32602`(MUST). base resources 예시는 `"Resource not found"` + `data.uri`다.
- 헤더: 2026-07-28 `Mcp-Name`은 `resources/read`에서 `params.uri`를 담고 REQUIRED이며, 다르면 거부해야 한다.
- 선택: 미선언 클라이언트에 바이트 동일(인박스 기준)을 지키려고, discover 광고와 메서드 제공을 선언한 요청으로만 한정했다.

## 검증

```text
cargo test (mcp/)                 test result: ok. 16 passed; 0 failed   (새 시험 4개)
TestMCPBlackbox* 대상 Go /mcp:     PASS Legacy / Modern / Skills(선언해도 404) / AuthAndBoundary
TestMCPBlackbox* 대상 Rust:        PASS Legacy (0.33s) / Modern (0.34s) / Skills (0.19s) / AuthAndBoundary (0.19s)
go vet -tags integration ./internal/relay/   통과
```

- 새 블랙박스 `TestMCPBlackboxSkills`: Go 대상은 선언해도 Skills가 없음(롤백 경로)을 확인한다. Rust 대상 확인 항목: 선언한 discover, list·get·read 왕복, 받은 본문의 SHA-256·길이가 manifest와 같음, 모르는 URI `-32602`, 모르는 키·cursor `invalid_schema`, `Mcp-Name` 불일치·누락 `-32020`, 토큰 없음 401, legacy 거부.
- 미선언 무변화: `TestMCPBlackboxModern`에 `skills/list`·`skills/get`·`skill://` `resources/read` 404와 discover에 skills·resources 없음을 넣었다. Go·Rust가 같은 답을 낸다. legacy 시험은 수정 없이 통과했다.
- Rust 단위 시험: SKILL.md 형식(이름 규칙, 평문 YAML, URL·`@`·agent ID 없음, CR 없음, 16 KiB 미만), digest·size가 보내는 바이트와 같음, era 협상과 `resources/read` 헤더, 엄격한 params.
- 실행: 격리 Postgres `kl-mcpskills-pg`·Redis `kl-mcpskills-redis`, 로컬 debug 빌드 `127.0.0.1:18090`. 끝난 뒤 두 컨테이너와 익명 볼륨 하나를 지웠다. Dots는 대상에서 뺐다.

## 의존성

`sha2 = "0.11"`를 직접 의존으로 더했다. rmcp가 이미 `sha2 0.11.3`을 쓰므로 Cargo.lock에는 의존 간선 한 줄만 늘었다. 새 크레이트는 없다.

## 남은 것

- Claude Code가 이 extension을 clientCapabilities에 선언하는지는 문서에 없다. 선언하지 않으면 스킬이 보이지 않는다. 배포 뒤 실제 클라이언트로 확인해야 한다. Grok·Orca 지원도 미확인이다.
- 병합 전에 보안 리뷰를 받아야 한다(lead 배정). 운영 배포는 별도 ops 과제다.
