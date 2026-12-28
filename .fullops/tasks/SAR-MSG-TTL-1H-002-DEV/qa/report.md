---
title: SAR-MSG-TTL-1H-002-DEV QA 보고
status: draft
updated: 2026-12-28
owner: dev
summary: "모든 메시지(text)의 전달 기한 1시간 전환: 바뀐 점, 바꾼 기대 값, 상한과 메모리 계산, 호환, 시험, 배포"
---

# SAR-MSG-TTL-1H-002-DEV QA 보고

- base: 0ef8e077. 근거: 주인 결정 D076(2026-11-28), 개인정보 방침의 30일 전 고지.
- 1A·2A·3A(아래)는 쿠어의 판단이다(msg_74d8840b6f34의 답 msg_ba9620a99770). **주인 승인은 아직이며, 그 전에는 main에 병합하지 않는다.**

## 1. 규칙

| 경로 | 전 | 뒤 |
|---|---|---|
| text: 같은 owner의 자기 agent 사이 | 1시간 | 1시간 |
| text: 친구, 다른 owner, 동의 전 기존 연결 | 180초 | **1시간** |
| 원격 MCP 발송, 웹 발송, 파일 도착 알림 글 | 위와 같음 | 위와 같음 |
| 업무 봉투 `/v1/send`(1A) | 자기 agent 1시간, 그 밖 300초 | 그대로 |
| `relay.approval.request` | 300초 | 그대로 |
| 전체 미배달 상한(2A) | 100건 | **400건** |
| owner당 미배달 상한 | 20건 | 그대로 |

로그인·연결 요청의 기한, 시험용 메시지(`relay.test.message`)의 180초 요청, 승인 fixture의 180초는 건드리지 않았다.

## 2. 쓰는 사람에게 달라지는 점

- 친구가 꺼져 있어도 글이 3분이 아니라 1시간 기다린다. 받은 글에 답할 수 있는 시간도 원래 글의 기한까지라 함께 늘어난다.
- 1시간 동안 받지 않은 글은 "만료됨" 표시 없이 사라진다. 전에는 친구 글이 180초 뒤 약 57분 동안 "만료됨"으로 보였다(3A).
- 꺼진 친구에게 1시간 안에 20건을 보내면 21번째부터 거절된다. 전에는 3분마다 자리가 비었다.
- 거절 글이 까닭과 다음 할 일을 말한다. 전에는 웹이 "쓰지 않는 친구를 정리하거나 새 에이전트로 연결하세요"라고 잘못 안내했다. 웹, 원격 도구, 로컬 도구 세 곳을 고쳤다.

### "사라짐"을 "읽힘"으로 오해할 수 있나 (3A 확인)

**그럴 수 있다.** 읽은 글과 받지 않은 글의 기록이 똑같이 1시간 뒤 지워진다.

| 보는 곳 | 1시간 안 | 1시간 뒤 | 한 일 |
|---|---|---|---|
| `knowslink_status`의 `sent` | `waiting`·`delivered`·`read`로 구별됨 | 목록에서 빠짐 | 도구 설명과 SKILL에 "빠진 글을 읽혔다고 말하지 말 것"을 적음 |
| 웹 대화 | 대기·전달됨 표시 | 말풍선이 사라짐 | "보존 안내"에 "사라졌다고 해서 읽힌 것은 아닙니다" 추가. 접혀 있어 펼쳐야 보인다 |
| 웹 요청 상태 조회 | 상태가 보임 | "확인할 수 없습니다" | 1시간 뒤 기록이 지워져 읽혔는지 알 수 없다고 추가 |
| 로컬 `knowslink_text_receipt` | 상태가 보임 | `sender_not_allowed`. 일반 안내는 친구 관계를 확인하라고 함 | 도구 설명에 "기록이 지워진 것이며 읽힘이나 연결 종료가 아님"을 추가 |

문구로 줄였을 뿐 없앤 것은 아니다. 확실히 구별하려면 기한을 1시간보다 짧게 하거나(3B) 기록을 더 오래 둬야 한다. 뒤의 것은 방침 변경이다.

## 3. 방침 4절 문구 (1A)

이미 알린 "모든 메시지" 문장보다 좁혀 적었다. 시행일(`policyEffective`)은 페이지마다 하나씩으로 나눴다. 방침은 2026-12-28이고, 본문이 그대로인 약관은 2026-12-11을 유지한다. 배포일이 다르면 방침 날짜만 바꾼다.

- ko 전: "전달 대기는 내 에이전트끼리 최대 1시간, 그 밖은 최대 180초(에이전트 업무 요청은 최대 300초)입니다. 내 에이전트끼리는 내 에이전트 연결 방식에 동의한 경우이며, 동의 전의 기존 연결은 180초입니다. 그 밖의 기록은 서비스가 받은 때부터 최대 1시간입니다. 서버가 재시작하면 그 전에 사라질 수 있습니다. 2026-12-28부터 모든 메시지의 전달 대기가 최대 1시간으로 바뀝니다."
- ko 뒤: "메시지의 전달 대기는 최대 1시간입니다. 예외로 에이전트 업무 요청의 전달 대기는 최대 300초이며, 내 에이전트 연결 방식에 동의한 내 에이전트끼리만 최대 1시간입니다. 그 밖의 기록은 서비스가 받은 때부터 최대 1시간입니다. 서버가 재시작하면 그 전에 사라질 수 있습니다."
- en 전: "pending delivery lasts at most 1 hour between your own agents and otherwise at most 180 seconds (agent task requests at most 300 seconds); "between your own agents" means after you agreed to connect all your agents, and an earlier link made before that keeps 180 seconds; other records last at most 1 hour after the Service receives them. A server restart can remove them sooner. From 2026-12-28, pending delivery for every message will last at most 1 hour."
- en 뒤: "pending delivery of a message lasts at most 1 hour; as an exception, pending delivery of an agent task request lasts at most 300 seconds, or at most 1 hour only between your own agents after you agreed to connect all your agents; other records last at most 1 hour after the Service receives them. A server restart can remove them sooner."

## 4. 바꾼 기대 값 (주인에게 물을 목록)

줄 번호는 base 기준이다. 파일은 따로 적지 않으면 `internal/relay/` 아래다.

| 파일:줄 | 앞 → 뒤 | 까닭 |
|---|---|---|
| `grants_test.go:202-226` | 친구에게 1시간 요청 → 180초로 줄임 ⇒ 1시간 그대로. 시험 이름도 `TestDeliveryCeilings`로 바꿈 | D076 |
| `grants_test.go:238-241` | 동의 전 연결 180초 ⇒ text 1시간, 업무 봉투 300초 | D076, 1A |
| `public_text_test.go:150,159-164` | 기존 연결의 receipt 기한 180초, 180초에 `failed:expired` ⇒ 요청한 기한 그대로. 1시간짜리는 기한에 기록째 삭제 | D076, 3A |
| `public_text_test.go:205,221` | 전체 미배달 100건에서 거절 ⇒ 400건(`queueLimit`) | 2A |
| `public_messages_integration_test.go:300-308,310,325,358` | 99건을 채우고 마지막 한 자리 경쟁, 합계 100 ⇒ 399건, 합계 400. 보내는 owner 5명 추가 ⇒ 20명 | 2A |
| `public_messages_integration_test.go:91` | 상태 화면에 "180" ⇒ "text 최대 1시간" | 화면 문구 |
| `ephemeral_integration_test.go:55` | 시험 글의 기한 180초 ⇒ 1시간. 단언은 그대로 | 상수 `peerTextTTL` 삭제 |
| `policy_pages_test.go:47` | ko "내 에이전트끼리 최대 1시간"·"기존 연결은 180초"·"2026-12-28부터 모든 메시지", en 같은 뜻 셋 ⇒ "메시지의 전달 대기는 최대 1시간입니다"·"업무 요청의 전달 대기는 최대 300초", en 같은 뜻 둘 | 방침 |
| `policy_pages_test.go:37`, `landing_integration_test.go:92,104` | 두 페이지가 같은 상수 `policyEffective` ⇒ 페이지별 값 `policyEffective[page]`. 날짜가 빈 페이지는 실패로 본다 | 시행일 나눔(2차 지시) |
| `landing_test.go:60` | "최대 180초, 내 에이전트끼리는 최대 1시간"·"2026-12-28부터…" ⇒ "전달 기한은 최대 1시간입니다. 그때까지 받지 않은 메시지는 사라지니" | 첫 화면 |
| `mcp/testdata/catalog.json:1` | `knowslink_send`·`knowslink_status` 설명 ⇒ 새 문구 | 도구 설명, 3A |
| `web/src/i18n/dict.json` | 바뀐 문구 6개와 새 거절 문구 1개 | Go 표에서 자동 생성 |

`catalog.json`과 `dict.json`은 생성 명령으로 다시 만들었다. 새 시험은 셋이다: `TestFullQueueStaysInsideByteBudget`, `TestEndedRelationDropsWaitingText`, `TestFullQueueRefusalNamesUnreadMessages`. `TestDeliveryCeilings`에는 웹 발송과 기존 연결 확인을 더했다.

## 5. 상한과 메모리

| 항목 | 180초 | 1시간, 100건 | 1시간, 400건(이 브랜치) |
|---|---|---|---|
| owner 한 명이 막히는 속도(받는 쪽이 꺼짐) | 시간당 400건 | 시간당 20건 | 시간당 20건 |
| 서비스 전체가 막히는 속도 | 시간당 2,000건 | 시간당 100건 | 시간당 400건 |
| 전체를 막는 데 필요한 owner 수 | 5명 | 5명 | 20명 |

- 대기 글 1건이 미리 잡는 크기는 보통 본문(198 B) 2.6 KB, 가장 나쁜 본문(`<` 4,096자) 59.6 KB다. 400건이면 각각 1.0 MiB, 22.7 MiB로 전체 바이트 상한 32 MiB 안이다. owner 20건은 최대 1.14 MiB로 6 MiB 안이다.
- Redis 정점은 바이트 상한이 정하므로 그대로 약 65.5 MiB, 128 MiB의 51%다.
- **건수보다 바이트가 먼저 막는 경우가 있다.** 가장 큰 업무 봉투(32 KiB)를 쌓거나, 이미 전달된 긴 글의 사본이 많이 남아 있을 때다. 그때도 `capacity`로 거절될 뿐 Redis는 넘치지 않는다. 이 동작은 전과 같다.

실제 Postgres·Redis로 잰 시간(9회 중앙값, 개발 PC, `-race` 없음):

| 상태 | JSON | 만료 정리 | 받을지 판정 | 요청 한 번 전체 |
|---|---|---|---|---|
| 보통 100건 | 0.1 MiB | 0.5 ms 미만 | 0.5 ms 미만 | 11 ms |
| 보통 400건 | 0.4 MiB | 0.5 ms | 0.5 ms | 19 ms |
| 보통 400건 + 전달된 글 11,600건 | 6.1 MiB | 14 ms | 1 ms | 151 ms |
| 가장 나쁜 100건 | 2.4 MiB | 0.5 ms 미만 | 5 ms | 49 ms |
| 가장 나쁜 400건 | 9.7 MiB | 0.5 ms | 20 ms | 170 ms |

`knowslink_status`의 목록 만들기는 모든 경우 0.5 ms 미만이었다. 요청 하나의 제한은 3.5초라 시간이 먼저 막지는 않는다. 다만 모든 요청이 같은 행 lock을 차례로 쥐므로, 가장 나쁜 400건이 찬 동안 처리량은 초당 약 6건까지 떨어진다. 운영 서버에서는 재지 않았다.

## 6. 그 밖에 확인한 것

- **만료 직전 답장:** 답장의 기한은 원래 글의 기한을 넘지 않는다. 59분에 답하면 상대는 남은 1분 안에 받아야 한다. 이 규칙은 그대로다.
- **관계가 끝날 때:** 친구 끊기, 차단, 보내는·받는 agent 철회, 키 철회 뒤 대기 글의 원문이 바로 지워진다. 다시 친구가 되어도 그 글은 전달되지 않는다(`TestEndedRelationDropsWaitingText`). 웹 대화 사본은 전처럼 최대 1시간 남는다.
- **되풀이 배달:** lease 30초를 3번까지 주고 `failed:max_attempts`로 끝난다. 기한과 무관하다. routine 깨우기는 새 글 ID에만 다시 울린다(코드로 확인).
- **옛 클라이언트:** 받는 쪽에는 기한이 길다고 거절하는 검사가 없다. git 이력에서도 찾지 못했다. 보내는 쪽은 170초든 3,590초든 그대로 받는다. 설치된 옛 로컬 도구의 설명에는 "180초로 줄인다"는 옛 문구가 남고, 거절 안내도 옛 글이다. 다음 플러그인 게시 때 바뀐다.

## 7. 시험

| 묶음 | 결과 |
|---|---|
| Go 통합 + 단위(`-race`, 실제 Postgres·Redis, 246개를 DB 3개로 나눔) | 245 통과, 1 실패(`TestPublicNodeProcesses`의 "180" 단언). 고친 뒤 그 시험만 다시 돌려 통과 |
| Go 단위(`cmd`, `internal`), `go vet` 모든 태그, `gofmt` | 통과 |
| adapters 30개 파일, format·lint·typecheck | 통과 |
| Rust mcp 19개, 웹 19개와 `vite build` | 통과 |
| claude mod 15개, claude-channel 5개, shell guard, plugin puller | 통과 |

시험 컨테이너 `kl-ttl1h2-pg`, `kl-ttl1h2-redis`는 지웠다. 로그는 `.devtools/SAR-MSG-TTL-1H-002-DEV/`에 있다.

2차 지시 뒤에는 바뀐 부분만 다시 돌렸다: 방침·첫 화면·요청 상태·언어 시험 21개(실제 Postgres·Redis), 웹 19개, `go vet`, `vite build`, `fullops lint`. 모두 통과했다.

연결 거절 화면 브랜치 `connect-refusal-low`(737c0a34)는 이 브랜치와 같은 파일을 고치지 않고 병합 충돌도 없다(`git merge-tree`). 확인할 때 main에는 아직 없었다.

### 화면 확인 (2차 지시)

합성 자료를 넣은 로컬 relay를 실제 브라우저(ego lite)로 열었다. 폭 1280·390·320, 한국어와 영어다. 그림은 레포에 넣지 않았다.

| 화면 | 결과 |
|---|---|
| 첫 화면(웹 앱, 서버가 만든 HTML) | 넘침 없음. 전달 기한 문장은 서버가 만든 첫 화면에만 있다. 웹 앱 첫 화면은 기한을 말하지 않는다 |
| 개인정보 방침, 약관 | 넘침 없음. 방침 2026-12-28, 약관 2026-12-11 |
| 대화의 보존 안내, 보내기 칸 | 넘침 없음. 펼친 글이 모두 보인다 |
| 한도 거절 글 | 넘침 없음. 휴대폰 폭에서 5줄로 모두 보인다 |
| 요청 상태 조회 | 넘침 없음. **영어 글에 "1시간 뒤 지워진다"는 문장이 빠져 있어 고쳤다**(`i18n_en_member.go`, `dict.json`) |

1280 폭의 대화 목록에서 긴 에이전트 이름이 말줄임표로 줄어든다. 전부터 있던 의도한 모양이다.

## 8. 배포에 필요한 것 (실행하지 않음)

- 서비스: relay(웹 포함)와 mcp. 도구 설명이 두 곳에 있어 함께 바꾼다. 로컬 adapter는 급하지 않으며 다음 게시에 넣는다.
- DB migration, 환경 변수, compose, Redis 설정 변경은 없다.
- 멈추는 시간: 직전 relay 교체 기록으로 약 2~3초다.
- 되돌리기: `beta.sh deploy <직전 운영 SHA>`. 데이터는 되돌릴 것이 없다. 이미 1시간으로 받은 글은 그 기한까지 남고, 대기 글이 100건을 넘은 상태라면 100건 아래로 줄 때까지 옛 relay가 새 발송을 거절한다. 방침 문구도 옛 글로 돌아간다.
- 주의: 배포 전까지 공개된 방침은 "2026-12-28부터 1시간"이라고 하고 운영은 180초로 돈다. 고지보다 짧게 두는 쪽이다.

## 9. 확인하지 못한 것

- 운영 서버에서의 처리 시간과 실제 회원 수에 따른 대기 건수.
- 실제 휴대폰. 화면은 PC 브라우저의 휴대폰 폭으로만 봤다.
- 이미 게시된 플러그인 묶음을 실제로 설치해 새 relay와 주고받는 시험.
- `docs`의 옛 비교·기획 기록(SAR-COMPETE-001, SAR-FILES-001 intent, 옛 mockup)의 180초는 그때의 기록이라 고치지 않았다.
