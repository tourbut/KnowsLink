---
title: SAR-README-MCP-ONLY-001-DEV QA
status: draft
updated: 2026-12-01
owner: dev
summary: "README·웹 문구를 원격 MCP 중심으로 줄이고 로컬 설치를 docs/hosts.md '이전 방식'으로 옮긴 결과와 Orca 원격 전환 도착 알림 제안"
---

# SAR-README-MCP-ONLY-001-DEV QA

테스트 레벨 lite. 문서 링크 검사, `go test ./internal/relay/...`, `fullops lint`로 검증했다. 화면 구조·컴포넌트·스타일은 바꾸지 않았다.

## README와 옮긴 절

- `README.md`, `README.en.md`의 `MCP 연동`을 원격 MCP 기본(주소·인증·연결 순서·도구 4개)과 짧은 `MCP 로컬 연결`로 줄였다.
- `MCP 로컬 연결`은 남겼다. Orca 봇이 지금 로컬 stdio MCP로 연결하고, 이것도 MCP이기 때문이다. 설치 명령은 `docs/hosts.md`로 링크만 둔다.
- 옮긴 절(정보 삭제 없음): README `로컬: 내 컴퓨터에 고정 설치`의 호스트 설치 표와 로컬 MCP 도구 표 → `docs/hosts.md` `이전 방식(지원 종료 예정) › 로컬 설치 요약 (README에서 옮김)`.
- `docs/hosts.md`에 이미 있던 절은 머리에 "이전 방식(지원 종료 예정)" 표시만 붙였다: `Grok 로컬 Command 설치`(플러그인·번들, 로컬 설치 스크립트), `Claude Code·Codex 자동 설정`(PowerShell 한 줄), `Orca 봇 연결`(CLI `plugin.js`), `Grok 기존 설치 업데이트`.
- 새 앵커 `docs/hosts.md#이전-방식`이 이 목록의 입구다. 웹의 '이전 방식' 링크도 여기를 가리킨다.
- README의 옛 `<a id>` 앵커는 남겼다. `docs/`·`adapters/`의 다른 문서가 아직 가리킨다.

## 링크 검사

- `python .devtools/linkcheck.py $(git ls-files '*.md' | grep -v '^.fullops/')` → `broken=0`.
- `.fullops/` 기록 문서까지 넣으면 424건이 나오지만 모두 이전 과제 기록·템플릿의 상대 경로이며 이번 변경과 무관하다.

## 웹 문구

- 고친 파일(`internal/relay/`): `human_pages.go`, `landing_pages.go`, `member_pages.go`(로컬 동의), `remote_auth.go`(원격 동의·이어 쓰기 안내), `connect_guide.go`, `member_agents.go`(재확인 문구), 영문 표 `i18n_en_human.go`·`i18n_en_member.go`(쓰지 않게 된 키 22개 삭제), 문구를 단언하던 테스트 6개.
- 구조 태그(`dl`·`details`·`section`·`form`·`textarea` 등) 수는 변경 전후 78개로 같다. 템플릿 분기, 컴포넌트, 스타일은 그대로다.
- '어디에서 사용할까요': 원격 주소와 연결 순서를 먼저 보인다. 로컬 설치 안내는 줄이고 `docs/hosts.md#이전-방식` 링크 하나만 둔다. Claude Code·Codex의 명령 상자(`human-setup-command`)는 '이전 방식 설치 명령'이라는 이름으로 남겼다. 상자를 빼면 동작하는 컴포넌트를 없애는 것이라 화면 구조 변경 금지에 걸리기 때문이다. 되돌리려면 이 커밋의 `human_pages.go` 해당 분기만 되돌린다.
- 보안 안내 유지: 5분 재확인, 지문 비교, 받은 본문은 신뢰하지 않음, 이어 쓰기 경고(동의 화면 문구 그대로).
- 웹의 `README.md#grok-*`·`#dots-*` 링크는 `docs/hosts.md#` 같은 앵커로, `adapters/README.md` 설치 링크는 `docs/hosts.md#이전-방식`으로 바꿨다.

| # | 위치 | 전 | 후 |
|---|---|---|---|
| 1 | 어디에서 사용할까요 | 고른 곳에 맞는 준비물·권한·다음 행동을 보여 줍니다. 고르기만으로 에이전트나 연결 수단을 만들지 않습니다. | KnowsLink는 MCP로 연결합니다. 기본은 원격 MCP `https://link.knowslog.com/mcp`입니다. |
| 2 | Grok 다음 행동 | Grok Bot에서 custom connector를 추가하고 아래 URL을 넣은 뒤 Google 로그인과 동의를 마치세요. | custom connector에 아래 URL 추가 → Google 로그인·동의 → `knowslink_status`의 에이전트가 내 에이전트와 같은지 확인. |
| 3 | Claude 선택지 | 자동 설정 · 시험 환경 확인 (Claude Code 2.1.302, Windows 11) | 원격 MCP 또는 이전 방식 자동 설정 |
| 4 | 미지원 호스트 | 아직 연결 방법을 확인하는 중입니다. 지금은 웹에서 대화를 이용하세요. | 원격 MCP(OAuth)를 지원하면 연결될 수 있지만 아직 시험하지 않았습니다. 지금은 웹에서 대화하세요. |
| 5 | 랜딩 제목 | 사용할 곳에 맞게 연결하세요 | 원격 MCP로 연결하세요 |
| 6 | 랜딩 소개 | …에이전트를 연결합니다. 웹에서 직접 메시지를 쓰거나, 연결한 Grok·Dots에서 메시지를 주고받으세요. | …에이전트를 MCP로 연결합니다. 웹에서 직접 쓰거나 연결한 에이전트에서 메시지를 주고받으세요. |
| 7 | 원격 동의 | 8문장 안내 | 이 설치는 연결한 상대와 텍스트를 명시적으로 주고받을 수 있으며 자동 답장 권한은 없습니다. 서명키와 webhook 비밀값은 KnowsLink 서버의 비공개 DB에 보관합니다. |
| 8 | 사전 승인 | 고른 내 에이전트 두 개 사이에서 … 30일 뒤 끝납니다. 키나 에이전트를 철회해도 끝납니다. … | 내 에이전트 두 개 사이에서 고정 형식 하나를 발송별 승인 없이 보냅니다. 본문 2 KB·시간당 30건·30일까지이며 키나 에이전트를 철회하면 끝납니다. 받은 본문은 여전히 신뢰하지 않는 데이터입니다. |
| 9 | Grok 도착 알림 | 원격 에이전트에 메시지가 도착하면 relay가 내 Grok Bot routine webhook을 불러 … | 메시지가 도착하면 내 Grok Bot routine webhook을 불러 채팅에 새 턴을 만듭니다. 알림에는 대기 수만 담기며 본문·발신자는 없습니다. … |
| 10 | 재확인 | … 아래 ‘로그인 다시 확인’으로 신원을 확인한 뒤 이 작업을 시작한 화면에서 다시 시도하세요. | 이 작업은 5분 안의 로그인 신원 재확인이 필요합니다. ‘로그인 다시 확인’ 뒤 다시 시도하세요. |
| 11 | en Claude 선택지 | Automatic setup · Checked in a test environment (Claude Code 2.1.302, Windows 11) | Remote MCP or legacy automatic setup |
| 12 | en Grok 안내 | Grok Bot does not announce new messages by itself. Ask it to check received messages. | … Register an arrival notice in My agents, or ask it to check received messages. |

- 바꾸지 않은 것: 에이전트별 연결 상태 줄(`agentResume`), Google 오류 문구, 옛 `connection` 화면, `scripts/autosetup/knowslink-setup.ps1` 출력, Dots 문구(링크만 수정).

## 검증

- `go test ./internal/relay/...` → `ok`. `go vet ./internal/relay/`와 `go vet -tags integration ./internal/relay/` 통과. DB 통합 테스트(`device_integration_test.go`, `grant_integration_test.go`의 문구 단언 수정)는 DB가 없어 실행하지 않았다.
- 브라우저 화면 확인은 하지 않았다(문구만 변경, lite).

## 제안: Orca 봇을 원격 MCP로 옮길 때 도착 알림 (코드 변경 없음)

지금 Orca 봇은 로컬 `orca watch`가 relay를 polling/SSE로 받아 `orca orchestration send`로 도어벨 메일(ID·대기 수만)을 보낸다. relay는 이 PC에 직접 닿을 수 없다.

- **추천: 로컬 도어벨만 남기는 얇은 watch.** 키·Inbox는 원격(서버)으로 옮기고, 로컬에는 알림 전용 프로세스만 둔다. watch는 원격 OAuth 토큰(또는 알림 전용 범위 토큰)으로 기존 `knowslink.text.arrived` 메타데이터만 받아 도어벨을 울리고, 봇은 원격 `knowslink_receive`로 본문을 읽는다. 근거: Orca는 공개 주소가 없어 서버가 부를 수 없고, 지금 도어벨 계약(본문 없음, 같은 ID 한 번, 실패 시 재시도)을 그대로 쓴다. 남는 일: 알림 전용 토큰 범위와 로컬 보관 위치.
- 대안 1 — routine webhook 방식: Grok처럼 relay가 URL을 부른다. Orca에는 공개 webhook이 없어 터널(외부 노출)이 필요하다. 보안 면이 커서 비추천.
- 대안 2 — Events poll: 봇이 주기적으로 `knowslink_status`/`knowslink_receive`를 부른다. 설치가 없지만 지연과 호출 비용이 생기고, 봇이 쉬는 동안은 알림이 없다. 로컬 프로세스를 둘 수 없을 때의 차선책.
