---
title: CLAUDE-ROUTINE-WAKE-001 검증 보고
status: review
updated: 2026-12-27
owner: dev
tasks: [CLAUDE-ROUTINE-WAKE-001]
summary: 메시지 도착 때 relay가 claude.ai 예약 작업 fire API를 부르는 기능의 구현과 검증
---

# CLAUDE-ROUTINE-WAKE-001 검증 보고

## 무엇을 바꿨나

- 엔진: `routine_wake.go`를 Grok·Claude 공용으로 넓혔다. Claude 쪽은 `claude_wake.go`에 있다. 도착 감지, 2분 간격, 시간당 20회, lease, 봉인은 같이 쓴다.
- 저장: `remoteState.Claude`(에이전트 → 등록) 새 JSON 필드다. 새 테이블, migration, 새 키는 없다. 봉인 AAD는 `claude:<agent>`라서 Grok key와 섞어 쓸 수 없다. `routineWake`에 `Off`, `Result` 필드를 더했다.
- 호출: 주소는 `https://api.anthropic.com/v1/claude_code/routines/trig_…/fire`만, 토큰은 `sk-ant-oat01-…`만 받는다. 본문 없이 `Authorization: Bearer`와 `anthropic-version: 2023-06-01`만 보낸다. redirect는 따라가지 않고 3xx로 판정한다. 제한 시간 30초, lease 45초.
- 판정(Claude만): 2xx 성공. 연결 실패·503은 30초 뒤 한 번 더. 응답 모름·500 등은 되풀이하지 않고 "결과 모름"으로 보인다. 429는 `Retry-After`(초·HTTP 날짜)까지 쉰다. 값이 없거나 이상하면 다음 시간 창까지 쉬고, 30초~1시간으로 자른다. 400·401·403·404·410·3xx·토큰 열기 실패는 멈추고 다시 등록할 때까지 부르지 않는다. Grok 판정은 바꾸지 않았다.
- 격리: routine 호출을 `remoteListen` 옆 goroutine에서 한다(동시에 최대 4개). 끝나면 `pg_notify`로 loop를 깨운다. HTTP는 transaction 밖에서 한다. 종료할 때는 진행 중 호출을 기다린다.
- 웹: `POST /home/claude-routine-set|switch|remove`. 등록·켜기·지우기는 5분 재인증이 필요하다. 끄기는 필요 없다. 등록에는 사용량 동의(`consent=yes`)와 보내기 막는 저장소 확인(`guard=yes`, 서버가 검사)이 필요하다. 끄기는 토큰을 남긴다. 다시 켜면 꺼진 동안 온 글로는 부르지 않는다. 지우면 봉인된 토큰도 지운다.
- 화면: React `ClaudeRoutines`, HTML 템플릿 `#claude-routines`, ko/en 문구. 7단계 안내와 복사할 수 있는 `.claude/settings.json`·지시문이 있다. 상태는 켜짐, 꺼짐, 쉬는 중(풀리는 시각), 멈춤(까닭), 마지막 성공, 결과 모름이다.
- deny 규칙: `claudeGuard()`가 만든다. 공식 tools-reference에 있는 내장 도구 가운데 밖으로 보내거나 쓰거나 스스로 다시 깨어나는 21개와, 원격 도구 목록에서 `knowslink_receive`·`knowslink_status`를 뺀 전부(`mcp__*__<도구>`)를 막는다. 원격 도구가 새로 생기면 자동으로 막힌다. 시험이 이 성질을 확인한다.

## 검증

| 항목 | 근거 |
|---|---|
| 주소·토큰 꼴 거절 | `TestClaudeRoutineRegistrationRefusesBadInputAndSealsToken`: http, 다른 호스트, `trig_` 없음, `/fire` 없음, 쿼리, `..`, userinfo, 포트, Grok 주소. 토큰은 빈 값, 접두어 다름, 공백, 길이 초과 |
| 봉인과 비노출 | 같은 테스트: `claude:<agent>`로만 열림. 상태 JSON·view·guard에 토큰·전체 주소 없음. 지우면 Key가 비어 있음 |
| 요청 모양, redirect | `TestClaudeRoutineFireRequestIsBare`: 본문 0바이트, 헤더는 Authorization·anthropic-version과 Go 기본 헤더뿐. 302를 따라가지 않음. 429에서 Retry-After를 읽음. 운영 클라이언트의 SSRF 차단 유지 |
| 판정별 동작 | `TestClaudeRoutineResultHandling`: 200, 400, 401, 403, 404, 302, 토큰 열기 실패, 500, 응답 모름, 503×2, 연결 실패→200, 429 |
| Retry-After | `TestClaudeRoutineRetryAfter`: 초, 없음, 이상한 값, 음수, 0, 터무니없는 값, HTTP 날짜(가까운·먼). 쉼이 끝나면 다시 부름 |
| 묶기, 읽힌 뒤, 켜기·끄기 | `TestClaudeRoutineCoalescesAndSwitches`: 2건 → 1회. 읽힌 뒤 부르지 않음. 남의 주인 거절. 꺼진 동안 안 부름, 다시 켤 때 몰아서 부르지 않음, 새 도착은 부름. Grok과 함께 등록 가능 |
| deny 규칙 | `TestClaudeGuardDeniesEveryToolButReading` |
| 웹·격리 통합(격리 Postgres·Redis) | `TestClaudeRoutineWakePostgres`: 재인증 없음 403, 확인 없음 422, 남의 에이전트 403, 거절 뒤 저장 없음. 등록 303. 화면과 `/web/api` JSON에 토큰·전체 주소 없음. 2초씩 걸리는 가짜 서버로 Claude·Grok 호출이 1초 안에 같이 시작됨(예전 직렬 loop였으면 2초 차이). 호출 중 송신 transaction이 1초 안에 끝남. fire 요청 경로·헤더 확인, `X-Automation-Key`·`Content-Type` 없음. 끄기(재인증 없이 됨), 켜기 재인증 403, 지우기 |
| 기존 Grok | `TestRoutine*`, `TestRoutineWakePostgres` 기대 값 그대로 통과. 공용 준비 코드만 `routineHarness`로 뺐다 |
| 좁은 화면 | 가짜 `/web/api`와 vite로 390px에서 `#claude-routines`를 열었다. 문서 폭 390, 넘치는 요소 0. 보고용 캡처는 남기지 않았다 |

```
gofmt -l cmd internal              # i18n_en_member.go만 나옴(이 과제 전부터)
go vet -tags=integration,... ./cmd/... ./internal/...     # 통과
go test -count=1 ./internal/... ./cmd/...                 # 통과
# 격리 컨테이너 kl-claudewake-pg(postgres:17)·kl-claudewake-redis, go run ./cmd/migrate 뒤
TEST_SYNTHETIC_DATABASE=1 TEST_DATABASE_URL=<격리> TEST_REDIS_URL=<격리> \
  go test -count=1 -tags=integration -run 'Routine|TestRemote|TestHuman|TestWebAPI|Storage|Reseal' ./internal/relay/   # ok 10.3s
cd web && npm test (19/19) && npm run build              # 통과
```

컨테이너와 그 익명 volume은 이름을 지정해 지웠다.

## 되돌리기(운영 a0dabb97)

a0dabb97은 `relay_state`를 `json.Unmarshal`로 읽는다(`store.go:192`). 그 `remoteState`에는 `Claude` 필드가 없다. 그래서 그 버전은 Claude 등록을 무시하고, 다음 저장 때 지운다. Anthropic 주소로 Grok 요청을 보낼 일은 없다. Claude 등록을 Grok `Routines` 맵에 넣지 않은 이유가 이것이다. 넣었다면 옛 relay가 URL 검사 없이 Grok 요청(본문, `X-Automation-Key`)을 보냈을 것이다. 다시 올리면 주인이 다시 등록해야 한다. Grok 등록에 더한 `Off`·`Result`는 옛 버전이 무시한다.

## 배포에 필요한 것

migration 없음. 새 키 없음(`KNOWSLINK_SEAL_KEY`가 이미 있음). 멈춤은 평소 relay 재시작과 같다.

## 확인하지 못한 것

- 실제 claude.ai가 예약 작업 세션에 저장소 `deny` 규칙을 적용하는지. 공식 cloud-environments의 "What carries over" 절은 저장소 하나로 시작한 세션에 적용된다고만 하고, 예약 작업을 따로 말하지 않는다. 배포 뒤 주인이 "지금 실행"으로 확인한다.
- 실제 `api.anthropic.com` fire 호출과 응답 모양. 가짜 서버로만 시험했다.
- 내장 도구 이름은 tools-reference 표에서 골랐다. 문서가 바뀌면 목록도 고쳐야 한다.

## lint 경고

SIZE-001·SIZE-002는 경고다. 추가 줄의 절반 넘게가 시험(단위 280줄, 통합 약 170줄), ko/en 문구, 생성된 `dict.json`이다. 화면·라우트·엔진은 한 기능이라 나누지 않았다. 이미 상한을 넘던 파일(`human_http.go`, `remote_auth.go`, `agents.jsx` 등)을 나누는 일은 이 과제 범위 밖이다.

## 1차 수정 (round 1)

lead가 찾은 세 결함과 deny 추가를 고쳤다.

| 결함 | 고친 곳 | 수정 전 실패한 시험 |
|---|---|---|
| 429 쉼 무시: 쉬는 동안 집합이 비고 새 글이 오면 `Next`를 2분 간격으로 덮어씀. 화면 "쉬는 중"도 사라짐 | `claimWake`가 새 집합을 잡을 때 `Next`를 앞당기지 않는다(2분 간격보다 늦으면 그대로). 끄고 켜도 `Next`는 남는다. Grok의 시간 창 대기도 같이 지켜진다 | `TestClaudeRoutineRestOutlivesANewArrival` |
| 호출 중 새 도착 놓침 | 호출 중(lease)에는 대기 집합이 비어도 `Pending`을 지우지 않는다. 끝낼 때 `job.Wake.Pending`만 알린 것으로 적는다. lease 만료 때도 그 호출의 집합만 포기한다. Grok도 같다 | `TestRoutineArrivalDuringCallIsNotLost`(Grok에서 먼저 실패) |
| 멈춘 뒤 토큰 재입력 필요 | 멈춘 작업에 "다시 켜기"(5분 재인증)를 보인다. 저장된 토큰으로 다시 시작하고, 멈춰 있던 동안 온 글로는 부르지 않는다. 토큰을 열 수 없으면(`routineSealLost`) `claude_reregister`로 거절하고 버튼을 숨긴다. 멈춤 까닭 문구(400·403·그 밖)를 ko/en으로 고쳤다 | `TestClaudeRoutineResumesAfterStop` |

- `claudeBuiltinDeny`에 `McpEvents`와 `ScheduleWakeup`을 더했다. deny 시험은 그대로 통과한다.
- 기존 `Routine`·`Claude` 단위 시험과 격리 통합 시험(`Routine|TestRemote|TestHuman|TestWebAPI|Storage|Reseal`, ok 10.1s)은 기대 값을 바꾸지 않고 통과했다. `go test ./internal/relay` 통과. `cd web && npm test`(19/19), `npm run build` 통과.
- 시험용 컨테이너 `kl-claudewake-pg`·`kl-claudewake-redis`와 그 익명 volume은 이름을 지정해 지웠다.
- 같은 꼴: `grep -n 'w.Seen, w.Pending = w.Pending' internal/relay/*.go` → `finishRoutine`·`finishClaude`(고침), lease 만료 갈래(호출 중 `Pending`을 지우지 않게 해서 함께 고쳐짐).
