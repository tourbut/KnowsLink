---
title: SAR-INTEG-TEST-FIX-001-DEV QA 보고
status: draft
updated: 2026-12-01
owner: tester
summary: "통합 테스트 2건(connect guide 단언, 공용 큐 상한 seed)을 현재 동작에 맞춘 lite QA 보고"
---

# SAR-INTEG-TEST-FIX-001-DEV QA 보고

테스트 레벨 lite. 제품 코드 변경 없음, 통합 테스트 2건의 단언·seed만 현재 동작에 맞췄다.

## 1. `TestConnectionResumeAndCodeTail` — 원인: 테스트가 낡음

- `/home/agents?use=claude&start=continue`는 e2dc040c 이후 `human_pages.go`가 `같은 명령을 실행하면 기존 설치를 갱신합니다…`만 보이고 `/knowslink-session on`은 `start=first`에서만 보인다. 단위 테스트 `autosetup_guide_test.go:57-59`가 이미 같은 규칙을 단언한다.
- 수정: `start=first`에서 `<code>/knowslink-session on</code>`, `start=continue`에서 갱신 문구를 각각 단언(단언 삭제 없음, 하나 추가).

## 2. `TestSharedMessageCapacityHTTP` — 원인: 테스트 seed가 낡음(제품 버그 아님)

- 8288e995(SAR-MSG-TTL-1H-001-DEV, 2026-11-28)가 `capacity.go`에 `ownerQueueLimit = 20`(owner 한 명당 미전달 20건)을 넣었다. 테스트는 한 owner(agent_a)로 99건을 seed해 21번째에서 `capacity`가 났다. 그 커밋 이후 계속 실패(ce50dd4c도 같은 이유).
- 수정: owner 6명(agent_a 10건 + agent_d~h 20·20·20·20·9건, 모두 agent_b와 pair)으로 99건을 seed. 남은 1칸은 owner 몫이 아닌 공용 100 상한이 정한다(경쟁 8건 중 1건 성공, 이후 409). 한도·단언은 그대로다.

## 실행

Docker `postgres:17-alpine`, `redis:8.10.2-alpine`(migration 1~4 적용), `adapters/dist` 있음.

```
go test -tags=integration ./internal/relay
ok  	github.com/tourbut/KnowsLink/internal/relay	121.332s
```

두 테스트 PASS. Docker `kl-integ-test-fix-pg`·`kl-integ-test-fix-redis`는 컨테이너·볼륨까지 지웠다.

## web(SAR-WEB-NO-DOTS-001-DEV)과 겹침

`connect_guide_integration_test.go:73`의 선택지 순서에 `"dots"`가 있다. web이 Dots를 지우면 그 줄을 같은 파일에서 고칠 수 있어 병합 시 충돌 가능(내 변경은 :99 부근). 병합은 lead.
