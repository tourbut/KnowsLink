# SAR-MCP-SKILLS-001-DEV 리뷰 보고

- base: cb37fd8462b3f3ec3ee82b67619579322bb25dd7
- head: fb6b7de8d4b6b610d6923496156c03f4f24d0cf2
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-9faadd3b
- reviewer session: 2a26fab9-a61b-4ae5-af30-d5ceee7066d0 (구현 세션과 별개)

## 요약

병합 전 보안 리뷰(주인 조건)를 겸했다. 제품 파일 10개와 D05를 열람했고, 하네스 기록 2개는 preset대로 건너뛰었다.

- 인가: 스킬 메서드 다섯 개는 모두 `shell.rs`의 `/internal/mcp/auth` 성공 뒤에만 `skill_call`에 닿는다(토큰 확인 → notification 구분 → 메서드 분기 순서, shell.rs:266-277). Rust 쪽은 여전히 토큰을 읽거나 캐시하지 않는다. 블랙박스가 토큰 없는 `skills/list`의 401과 `WWW-Authenticate`를 확인한다. Go 인가 서버·토큰 인증은 바뀌지 않았다.
- 입력 경계: `SkillParams`는 `deny_unknown_fields`로 `_meta`·`uri`·`cursor`만 받는다. `uri` 필수/금지와 `null`이 아닌 cursor는 `invalid_schema`다. 본문은 기존 `BODY_LIMIT` 32 KiB 안이다. 모르는 URI는 오류 `data.uri`로 되돌려 주지만 JSON 인코딩된 문자열일 뿐이라 주입 면이 없다. URI는 고정 상수와 완전 일치로만 비교한다(경로 해석·파일 접근 없음, 대소문자 다르면 not found).
- 내용: SKILL.md는 `include_str!`로 바이너리에 고정되고 사용자 입력이 섞이지 않는다. 시험이 URL·`@`·`agent_`·CR 부재와 16 KiB 상한을 지킨다. `.gitattributes`의 `eol=lf`라 Windows 체크아웃에서도 digest가 같다. Dockerfile은 `skills/`를 빌드 전에 복사하고 `.dockerignore`는 `target`만 뺀다.
- 무변화: 선언 판정은 2026-07-28 `_meta` 버전이 있고 `extensions["io.modelcontextprotocol/skills"]`가 객체일 때만이다. 미선언이면 `discover(false)`가 이전 바이트 그대로(단위 시험 문자열 비교)이고, `skills/*`·`resources/*`는 기존 404/`unsupported_method`다. `modern_result`에 더한 `skills/get`·`resources/read` 장식은 선언한 성공 결과에서만 도달한다.
- 헤더: 선언한 `resources/read`는 `Mcp-Name` 필수이고 `params.uri`와 비교한다. 이 검사는 토큰 확인 전이라 admission budget을 쓰지 않는다. 미선언 경로의 비교 규칙은 그대로다.
- 스펙 대조: ext-skills `specification/beta/skills.mdx`를 직접 읽어 확인했다. `skills/get`은 `uri` 키, 결과 `skill`, entry `{uri, frontmatter, resources[{uri, digest:"sha256:<hex>", size}]}`, 모르는 스킬·파일 `-32602`, `resultType`·`ttlMs`·`cacheScope` 필수, 서버는 `resources` capability를 함께 선언(MUST). 구현이 모두 맞다. `resources/directory/read`는 `directoryRead`가 없으므로 생략이 맞다.
- SKILL.md 사실: 도구 네 개, 필수 인자(`to`·`idempotency_key`), 1시간/180초, Inbox 1시간 보관, Orca 고정 양식·`approval_required`·`choice` 규칙이 `mcp/testdata/catalog.json`의 도구 설명·스키마와 같다. "빈 결과까지 receive" 규칙은 기존 `routine_wake.go`·웹 안내 문구와 같다.
- 의존성: `sha2 0.11`은 rmcp가 이미 잠근 크레이트라 Cargo.lock에 간선 한 줄만 늘었다(새 외부 의존성 아님).

## 검증

- 다시 돌림: `mcp/`에서 `cargo test --locked`(target은 스냅샷 밖) → `test result: ok. 16 passed; 0 failed`. 새 시험 `skill_is_well_formed`·`manifest_matches_served_bytes`·`skill_calls_are_strict`·`skills_declaration_and_read_header` 포함. 스냅샷 `git status`는 깨끗하다.
- 다시 돌리지 않음: 블랙박스 `TestMCPBlackbox*`(격리 Postgres·Redis 필요). QA 보고의 Go·Rust 두 대상 통과 기록과 시험 diff로 확인했다. 제품 lint/test 기록(lint.json)은 통과다. `scripts/make.py test`에는 cargo가 없다.

## 발견 사항

없음(high 0, medium 0, low 0).

참고(결함 아님):
- 광고를 선언한 요청에만 준다. 스펙상 클라이언트는 서버 선언을 본 뒤에만 `skills/*`를 부른다. 그래서 discover 요청에 선언을 싣지 않는 클라이언트는 스킬을 못 본다. 인박스의 바이트 동일 조건을 지키는 선택이며 D05에 미확인으로 적혀 있다. 배포 뒤 실제 Claude Code로 확인해야 한다.
- lint SIZE-001 경고: `mcp/src/shell.rs`가 상한 300 근처를 넘었다. 다음 변경 때 `skill_call`·`SkillParams`를 `skills.rs`로 옮기면 해소된다.

## 결론

accept. 보안 관점에서 인가 우회, 사용자 입력의 내용 혼입, 미선언 클라이언트 응답 변화는 찾지 못했다.
