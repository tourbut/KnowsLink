---
title: SAR-ORCA-BOT-002-DEV QA 보고
status: draft
updated: 2026-11-29
owner: dev
summary: SAR-ORCA-BOT-002-DEV 결정과 표적 검증
---

# SAR-ORCA-BOT-002-DEV QA 보고

- base: abdcd58066a1a3b64aed92e33494a89b9d8bf3c6
- 테스트 레벨: lite (표적 테스트)

## 결정

- **answer 형식: (c) 둘 다.** `orca.answer.v1`에 선택 필드 `choice`(1–9 정수)를 더했다. 선택지를 고르면 `choice`=번호, `answer`=그 선택지 글자다. 원격 `/mcp`의 `knowslink_send`·`knowslink_receive` 설명, 로컬 Orca MCP 설명, SKILL이 이 방식을 안내한다. 근거: Grok은 원격 커넥터라 도구 설명만 따른다. 글자만 요구하면 모델이 번호를 쓰는 습관을 막기 어렵고, 번호만 받으면 decision 원문 없이는 뜻을 알 수 없다. 둘을 함께 받으면 어느 쪽이 빠져도 Orca 봇이 확인할 수 있다. 선택 필드라 v1 호환이다(구 형식 `"answer":"1"` 계속 수용, 이전 adapter는 receive에서 그대로 보인다).
- **receive 출력에서 번호→글자 연결은 하지 않는다.** adapter는 보낸 decision을 저장하지 않는다(본문 보관을 늘리지 않음). Orca 봇이 `item`으로 자기 decision 원문과 맞춘다. 되돌리는 법: `orcaView`에 decision 저장·조회를 더하면 된다.
- **GROK-WAKE low 2(중복 POST): 막았다.** lease가 finish 없이 끝나면 POST가 나갔을 수 있으므로 그 집합을 포기한다(기존 '보냈지만 응답 없음 무재시도'와 같은 원칙). 대가로 POST 전에 멈춘 드문 경우 그 알림 하나를 잃고, 다음 새 도착이 다시 울린다. D05에 적었다.
- **GROK-WAKE low 1(카운터): 해제는 URL·key만 지우고 카운터를 남긴다.** 원격 설치가 정리될 때 remote sweep이 함께 지운다.
- **ORCA-BOT low 1:** Grok은 원격 커넥터라 직접 해당하지 않지만, 로컬 plugin 경로의 자리 표시 채우는 법을 SKILL에 적었다.
- **ORCA-BOT low 2:** 배포 순서(받는 쪽 adapter 먼저, grant 나중)를 `adapters/README.md` Orca 절과 D12 ORCA-BOT-001-OPS 절에 적었다.
- **ORCA-BOT low 3:** wake marker를 잡은 뒤 본문을 읽고, 이미 receive가 가져갔으면 울리지 않는다. 그래서 `--item` 없는 answer 도어벨이 없다.

## 검증

- `go test ./internal/relay/ -count=1`: ok. 새 표적: `TestRoutineRemoveThenRegisterKeepsCounters`, `TestRoutineExpiredLeaseIsNotPostedAgain`, `TestGrantAdmitsOnlyLiveOwnerForm`의 choice 신·구 형식 수용과 잘못된 choice 거부.
- `go vet ./internal/relay/`: ok.
- `npm test`(adapters): 전부 PASS. `orca.test.ts`에 choice 수용·거부, receive가 claim 뒤 가져간 answer는 울리지 않음(4a)을 더했다.
- 배포 뒤 실제 왕복(쿠어 decision → Grok answer가 choice·글자로 오는지)은 lead가 확인한다.
