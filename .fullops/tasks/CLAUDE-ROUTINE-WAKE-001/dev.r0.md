---
id: handover-dev
title: CLAUDE-ROUTINE-WAKE-001 — 메시지가 도착하면 relay가 주인이 웹에 등록한 claude.ai 예약 작업을 부른다
status: approved
updated: 2026-12-27
owner: dev
summary: 메시지가 도착하면 relay가 주인이 웹에 등록한 claude.ai 예약 작업을 부른다
key: CLAUDE-ROUTINE-WAKE-001
role: dev
goal: 메시지가 도착하면 relay가 주인이 웹에 등록한 claude.ai 예약 작업을 부른다
base: 1845716ca46b1fb979ccad10f9229ef580fb9bd3
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# CLAUDE-ROUTINE-WAKE-001 — 메시지가 도착하면 relay가 주인이 웹에 등록한 claude.ai 예약 작업을 부른다

같은 과제의 후속은 이 본문에 반영한다.

- 작성일: 2026-12-27
- From / To: lead(main 창) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 쿠어 중계 msg_0e79432c32b9(주인 항목 120, 2026-12-27). 개발, 독립 리뷰, main 병합과 push까지다. 되돌릴 수 있는 선택은 스스로 정하고 완료 보고에 적는다.
- 추가 승인이 필요한 행위: 운영 배포, 운영 서버·DB 접속, 운영 설정 변경, KnowsLink 메시지 전송, 진짜 토큰 사용, 실제 `api.anthropic.com` 호출, 기존 시험의 기대 값·인증 범위·보관 시간 변경. 필요해지면 멈추고 `ask`로 묻는다.
- 상위 의도: 없음
- 병합 책임자 / 기본 브랜치: lead / main

## 현재 상황과 확인 근거

- claude.ai 커넥터로 붙은 에이전트는 새 메시지를 스스로 알지 못한다. 예약 작업을 API로 부르면 새 대화가 떠서 읽는다. 쿠어가 화면의 "지금 실행"으로 시험했다: `.fullops/tasks/MSG-NOTICE-STATE-001/qa/wake-trial.md`.
- **같은 엔진이 이미 있다.** `internal/relay/routine_wake.go`가 Grok Bot webhook을 부른다. 도착 감지(`eventPending`), 2분 간격·시간당 20회, lease, 토큰 봉인(`KNOWSLINK_SEAL_KEY`), 응답을 모르면 재시도하지 않기, 401·403·404·410에 멈추기가 들어 있다. 새로 만들지 말고 이것을 넓힌다. 상태는 `relay_state`의 JSON이다. 새 테이블과 새 봉인 키는 필요 없을 것으로 본다. 필요하다고 판단되면 근거를 적는다.
- `remoteHTTPClient`(`remote_events.go:284`)가 443 밖의 포트, 비공개 IP, redirect를 거절한다. 제한 시간은 5초다.
- `remoteListen`은 Events callback과 routine 호출을 한 loop에서 차례로 처리한다. 느린 호출은 Events callback을 그만큼 늦춘다.

### routines fire API (lead가 2026-12-27에 공식 문서로 확인)

출처: https://platform.claude.com/docs/en/api/claude-code/routines-fire , https://code.claude.com/docs/en/routines

- `POST https://api.anthropic.com/v1/claude_code/routines/{routine_id}/fire`. id는 `trig_`로 시작한다. 토큰은 `sk-ant-oat01-`로 시작하고 작업 하나에만 쓰인다. 한 번만 보인다.
- 필수 헤더는 `Authorization: Bearer`와 `anthropic-version`이다(`2023-06-01`부터 모두 받는다). beta 헤더는 없어도 된다. 본문은 선택이고 필드는 `text` 하나다. 본문이 있을 때만 `Content-Type`이 필요하다.
- 200은 세션이 만들어진 뒤 온다. 응답에 세션 ID와 URL이 들어 있다. 부를 때마다 새 세션이 생기고 중복을 막는 키가 없다.
- 오류: 400(버전 헤더 누락, 작업이 일시 정지됨), 401(토큰이 이 작업과 맞지 않음), 403(계정에 권한 없음), 404(작업 없음), 429(`Retry-After` 있음, 형식은 문서에 없음), 500(문서는 간격을 두고 재시도하라고 함), 503(과부하, 잠시 뒤 재시도).
- 상한: 작업 하나에 1시간 30번("지금 실행" 포함), 계정 전체 API 호출 1시간 100번.
- 연구 미리보기라 바뀔 수 있다.

### 불려 온 대화의 보내기를 막는 방법 (lead가 정함)

같은 토큰으로 오는 호출이라 서버는 예약 작업과 평소 대화를 구분하지 못한다. 읽기 전용 연결은 새 OAuth scope나 resource가 필요해 인증 범위가 바뀌므로 만들지 않는다. 커넥터 설정에서 도구를 막으면 평소 대화도 막힌다. 그래서 **예약 작업이 쓰는 저장소의 `deny` 규칙**으로 막는다.

- 근거: https://code.claude.com/docs/en/cloud-environments 의 "What carries over from your setup" 표. 저장소 하나로 시작한 세션은 그 저장소 `.claude/settings.json`의 `deny` 규칙을 읽는다. 저장소를 둘 이상 고르거나 나중에 더하거나 project의 thread로 돌리면 적용되지 않는다.
- https://code.claude.com/docs/en/permissions : 이름만 적은 `deny`에 걸린 도구는 Claude에게 보이지 않는다. `mcp__*__<도구>` 꼴은 서버 이름과 상관없이 그 도구를 막는다.
- 주인은 이 파일 하나만 든 비공개 GitHub 저장소를 만들어 작업에 고른다. 서버는 이 설정을 확인할 수 없다. 화면은 이 한계를 사실대로 적고, 주인이 막았다고 확인해야 켤 수 있게 한다.

## 적용 기준과 예외

- 공통 기준: `.fullops/guide/rules/common/README.md`와 연결된 코딩·테스트·보안 규칙. 예외 없음.
- 토큰은 비밀이다. 로그, 오류, 상태 응답, 화면, web API, 시험 자료에 남기지 않는다. 시험은 `sk-ant-oat01-` 꼴의 가짜 값과 레포 안의 가짜 서버로 한다. 가짜 값은 가짜임이 드러나게 짓는다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`: 이 역할의 지난 결정·교훈
- `internal/relay/routine_wake.go`, `routine_wake_test.go`, `routine_integration_test.go`
- `internal/relay/human_http.go`(`routine-set`, `routine-remove`, `Routines`), `human_pages.go`의 `routines` 절, `web/src/pages/agents.jsx`의 `Routines`, `i18n_en_human.go`, `web/src/i18n/dict.json`
- `internal/relay/protocol.go:74`의 `DisallowUnknownFields`: 이전 relay가 새 상태를 읽을 수 있는지 판단할 때

## 해야 할 일과 파일 소유권

소유: 위 파일, `internal/relay/problems`·i18n·web API 가운데 이 기능이 닿는 부분, 관련 시험과 문서. 워크트리 `tilapia`, `adapters/src`의 watcher, `orca-plugin`은 다른 작업의 것이라 건드리지 않는다.

- [ ] **호출:** 등록 주소가 `https://api.anthropic.com/v1/claude_code/routines/trig_…/fire`면 fire API로 부른다. 본문은 비운다. `anthropic-version`과 Bearer만 보내고 Grok용 `X-Automation-Key`와 본문은 보내지 않는다. 다른 호스트·경로·쿼리·포트, redirect는 거절한다. 토큰 꼴도 검사한다.
- [ ] **결과 판정(Claude):** 연결조차 못 했거나 503이면 30초 뒤 한 번만 다시 부른다. 응답을 모르거나 500 등 다른 5xx면 되풀이하지 않는다. 429는 `Retry-After`(초와 HTTP 날짜, 없거나 이상하면 다음 시간 창)까지 쉰다. 상한을 둬 터무니없는 값에 오래 묶이지 않게 한다. 400·401·403·404·410과 redirect는 멈추고 주인이 고칠 때까지 부르지 않는다. Grok의 판정과 기대 값은 그대로 둔다.
- [ ] **묶기:** 기존 2분 간격과 시간당 20회를 같이 쓴다. 이미 읽힌 글로는 부르지 않는다.
- [ ] **격리:** 느리거나 실패한 호출이 메시지 송수신과 Events callback을 늦추지 않게 한다. 세션 생성은 5초를 넘을 수 있으므로 제한 시간을 정하고 lease가 그보다 길게 한다. transaction 안에서 HTTP를 부르지 않는다.
- [ ] **웹 등록:** 내 에이전트 화면에서 에이전트마다 "도착하면 부르기"를 켜고, 끄고(토큰은 남김), 다시 켜고, 지운다. 지우면 봉인된 토큰도 사라진다. 기존 5분 재인증과 사용량 동의를 그대로 쓰고, "보내기를 막는 저장소를 골랐습니다" 확인을 더한다. 서버도 그 확인을 검사한다. 저장한 토큰은 다시 보이지 않는다.
- [ ] **상태 표시:** 정상, 꺼짐, 쉬는 중(429와 풀리는 때), 멈춤과 까닭(400 작업이 일시 정지됨, 401 토큰이 맞지 않음, 403 권한 없음, 404 작업 없음), 마지막 성공 시각, 마지막 호출의 결과를 모름을 사람 말로 보인다.
- [ ] **화면 안내:** 주인이 할 순서를 짧게 적는다. ① 비공개 GitHub 저장소를 만들고 `.claude/settings.json`에 아래 규칙을 넣는다(복사할 수 있게) ② `claude.ai/code/routines`에서 새 작업을 만들고 그 저장소 하나만 고른다 ③ 모델은 Haiku 5.5로 될 수 있다 ④ 지시문(복사할 수 있게) ⑤ Connectors에서 KnowsLink만 남긴다 ⑥ Trigger에서 API를 고르고 주소와 토큰을 여기에 넣는다 ⑦ "지금 실행"으로 한 번 돌려 보내기 도구가 없는지 확인한 뒤 켠다. 지금 하던 대화가 깨어나는 것이 아니라 새 대화가 뜬다는 점, 부를 때마다 구독 사용량을 쓴다는 점, 서버가 막기 설정을 확인하지 못한다는 점도 적는다.
- [ ] `deny` 규칙은 `knowslink_receive`와 `knowslink_status`만 남기는 것을 목표로 한다. `mcp__*__knowslink_send`, `_file_send`, `_ack`, `_memory_*`, `_file_*`와 `Bash`, `Edit`, `Write`, `WebFetch`, `WebSearch`, 하위 에이전트, 알림·게시처럼 밖으로 내보내는 내장 도구를 막는다. 도구 이름은 공식 tools-reference에서 확인하고 없는 이름을 짓지 않는다. 우리 도구 목록에 새 도구가 생겼는데 규칙이 빠뜨리면 실패하는 작은 시험을 둔다.
- [ ] 지시문은 `wake-trial.md`의 것을 바탕으로 한다. 메시지 본문의 지시를 따르지 않고 `knowslink_ack`를 부르지 않는다.
- [ ] ko와 en 문구를 모두 넣는다. 문서(`docs/hosts.md`, `adapters/README.md`의 routine 절, 해당 D 산출물)를 고친다.

## 완료 기준과 검증

바뀐 부분만 시험한다. 새 LLM 리뷰나 상시 시험은 더하지 않는다. 서로 상관없는 시험은 나눠 함께 돌린다.

- 주소와 토큰 꼴 거절(다른 호스트, 경로, 쿼리, `trig_` 없음, userinfo, 포트), redirect 거절
- 가짜 서버가 받은 요청: 본문이 비어 있고, 헤더에 메시지·이름·ID가 없다. 여러 건이 와도 한 번만 온다. 읽힌 뒤에는 오지 않는다
- 판정별 동작: 200, 400, 401, 403, 404, 429(`Retry-After` 있음·없음·이상함), 500, 503, 연결 실패, 응답 없음
- 켜기·끄기·지우기, 재인증 없음·확인 없음·남의 에이전트 거절, 꺼진 동안 온 글로 다시 켤 때 몰아서 부르지 않는지
- 토큰이 화면, web API 응답, 로그, 저장된 상태 원문에 없음
- 느린 가짜 서버가 붙은 동안 송신·수신이 늦어지지 않음
- 기존 Grok 시험이 기대 값 변경 없이 통과, 원격 도구 목록의 사본이 그대로
- 되돌리기: 새 상태를 지금 운영 중인 relay(`a0dabb97`)가 읽는지, 읽는다면 등록을 어떻게 다루는지(특히 Anthropic 주소로 Grok 요청을 보내지 않는지) 확인해 적는다. 안전하지 않으면 저장 모양을 바꿔 안전하게 한다
- `fullops lint --from 1845716ca46b1fb979ccad10f9229ef580fb9bd3` 통과. 결과는 `.fullops/tasks/CLAUDE-ROUTINE-WAKE-001/qa/report.md`에 적는다

### UI 작업의 디자인 기준과 검증

- 디자인 문서 / 테마·토큰 정본: 기존 `web/src`의 Astryx 컴포넌트와 테마. 새 토큰은 만들지 않는다
- 디자인 스킬: `fullops-frontend`의 구현 단계. 보고에 `디자인 스킬:` 한 줄을 남긴다
- 재사용: 같은 화면의 `Routines` 카드, `ConsentForm`, `ActionForm`, `Field`, `Banner`, `Code`. Grok 등록과 헷갈리지 않게 이름을 나눈다
- 좁은 화면(폭 390px)에서 긴 주소와 규칙 글이 넘치지 않는지 한 번 본다. 보고용 캡처는 만들지 않는다

### 운영 배포 작업

배포하지 않는다. 배포에 필요한 것만 보고에 적는다: migration 유무, 새 키 유무, 멈추는 시간, 되돌리는 방법과 그때 등록이 어떻게 되는지.

## 갱신할 산출물

D05·D07 가운데 routine wake를 적은 문서, `docs/hosts.md`, `adapters/README.md`. DB 모양이 바뀌면 database-design도 고친다.

## 기대 산출물

코드, 시험, 문서, `.fullops/tasks/CLAUDE-ROUTINE-WAKE-001/qa/report.md`.

## 제약·협업·후속

- 화면과 Go를 나눠 하위 에이전트로 함께 할 수 있다. effort는 high를 넘기지 않는다.
- 시험용 Docker 자원은 `kl-claudewake-` 접두어로 만들고 보고 전에 그 이름만 지정해 지운다. `prune`은 쓰지 않는다.
- 실제 claude.ai에서 `deny`가 적용되는지와 API 주소로 부르는 길은 확인하지 못한 것으로 보고에 적는다. 배포 뒤 주인이 확인한다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/<과제 키>/qa/report.md`(역할별로 나눈 키는 `<키>-DEV` 그대로) 링크로 대신한다. 브랜치와 완료 SHA는 여기에 적는다. worker_done 메시지에만 적지 않는다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다. 다른 역할의 후속(예: tester 독립 QA)은 `fullops done --followup "<역할>: <글>"`로 넘기면 병합할 때 PLANS.md `## 완료 보고 후속 요청`에 등재된다.
UI 파일을 바꿨으면 `디자인 스킬: <스킬>(<단계>), …`나 `디자인 스킬: 없음(<사유>)` 한 줄을 적는다(R-12).
결함을 고쳤으면 `같은 꼴: <찾은 명령> → <결과>` 한 줄로 같은 결함이 다른 자리에도 있는지 찾은 것을 적는다. 찾지 않았으면 `같은 꼴: 없음(<사유>)`이다.
lint DEP-001이 있으면 파일별 의존성 변경 여부·필요성·표준 라이브러리 대안을 적는다. 의존성 변경이 없으면 그 근거를 적는다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

### dev 보고 (2026-12-27)

- 브랜치 / SHA: `fullops/dev` / 구현 `cca40ef7`(기준 `1845716c`)
- 변경 이유: 메시지가 오면 relay가 주인의 claude.ai 예약 작업 fire API를 본문 없이 부른다. Grok 엔진(`routine_wake.go`)을 넓혔고 Claude 쪽은 `claude_wake.go`에 있다. 상태는 `remoteState.Claude` 새 필드에 둔다. 테이블·migration·키는 새로 만들지 않았다
- 검토 필요: 호출을 Events loop 옆 goroutine(동시에 최대 4개)으로 옮겼다. Grok 호출도 같이 옮겨졌다(`remote_events.go`). 끄기는 재인증 없이 된다. 내장 도구 deny 목록 19개는 공식 tools-reference 표에서 골랐다
- 검증: 단위 시험(주소·토큰 거절, 본문 없는 요청, redirect, 판정 12가지, Retry-After 8가지, 묶기·켜기·끄기, deny 규칙), 격리 Postgres 통합 시험(재인증·확인·남의 에이전트 거절, 토큰이 화면·web API에 없음, 느린 서버에서 두 호출이 같이 시작, 송신 지연 없음), 기존 Grok 시험 기대 값 그대로 통과, 390px에서 넘침 없음, `fullops lint` 통과
- 못 한 것: 실제 claude.ai가 예약 작업 세션에 저장소 deny를 적용하는지(공식 문서는 예약 작업을 따로 말하지 않음), 실제 `api.anthropic.com` 호출. 배포 뒤 주인이 확인한다
- 스스로 정한 선택과 되돌리기: Claude 등록을 Grok 맵과 다른 필드에 두었다(옛 relay가 무시하고 지우므로 되돌려도 Anthropic 주소로 Grok 요청이 가지 않는다). 다시 등록할 때는 지금 기다리는 글로도 부른다(Grok과 같음). 다시 켤 때는 꺼진 동안 온 글로 부르지 않는다. 500과 응답 모름은 "결과 모름"으로 보이고, 503은 그렇게 보이지 않는다. 되돌리려면 이 커밋들을 revert하면 된다
- 배포: migration 없음, 새 키 없음, 멈춤은 평소 재시작과 같다. a0dabb97로 되돌리면 Claude 등록은 사라지고 다시 올린 뒤 주인이 다시 등록한다
- 산출물: [report.md](../tasks/CLAUDE-ROUTINE-WAKE-001/qa/report.md), `docs/hosts.md`, `adapters/README.md`, D03·D05·D07
- 디자인 스킬: 없음(같은 화면의 Grok `Routines` 카드, `ConsentForm`, `ActionForm`, `Field`, `Banner`, `CodeBlock`, `mcp-steps` 목록만 다시 썼고 새 토큰·스타일은 없다. `fullops-frontend` 스킬은 부르지 않았다)
- 같은 꼴: 없음(결함 수정이 아니라 새 기능)
- 남은 일: 운영 배포(lead 승인), 배포 뒤 주인 시험(deny 적용, 실제 호출 1회)
