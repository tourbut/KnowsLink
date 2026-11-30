---
title: SAR-ORCA-GRANT-UX-001-DEV QA
status: draft
updated: 2026-11-30
owner: dev
summary: grant 거부 같은 화면 alert·만료 임박 안내 QA
---

# SAR-ORCA-GRANT-UX-001-DEV QA

- 테스트 레벨: lite. 기준 `2085a71f`.
- 변경: grant 생성·철회 거부를 routine 폼과 같은 패턴으로 바꿨다. 일반 오류 페이지 대신 "내 에이전트"를 다시 그리고 맨 위 `role="alert"`에 이유를 보인다. 고른 from·to·kind는 유지한다. 재확인 전이면 grant 절에 '로그인 다시 확인'을 미리 보인다. 만료 7일 안의 행에 '곧 만료' 안내를 보인다. ko·en 문구.

## 결정

- 철회는 재확인을 요구하지 않는다. 인박스는 '생성·철회 5분 재인증'이라 적었지만, 코드와 D05는 철회를 "정리 예산으로 늘 받는다"로 둔다. 철회에 재확인을 더하면 보안 규칙 변경이고 권한 끊기가 어려워진다. 그래서 바꾸지 않았다. 철회 거부(없는·남의 grant)만 같은 화면 alert로 바꿨다. 재확인 안내 문구에 "끄기는 재확인 없이 됩니다"를 적었다.
- 형식 오류는 `grant_pair` 문구(서로 다른 내 에이전트·목록의 형식·키 필요)로, 동의 없음은 `grant_consent`로 422를 준다. 되돌리려면 `human_http.go`의 grant 분기를 이전 커밋으로 되돌린다.
- 연장 기능은 만들지 않았다. 추천: 만료 7일 안 행에 '같은 설정으로 다시 만들기' 버튼(from·to·kind 미리 채움)을 두면 재생성이 한 번에 끝난다.

## 검증

```
go test -count=1 ./internal/relay/                                    # ok 3.4s
# 격리 컨테이너 postgres:17-alpine·redis:8.10.2-alpine(kl-grantux-*), go run ./cmd/migrate 뒤
TEST_SYNTHETIC_DATABASE=1 TEST_DATABASE_URL=<격리> TEST_REDIS_URL=<격리> \
  go test -count=1 -tags=integration -run 'TestGrantFormRefusalsPostgres|TestRoutineWakePostgres|TestHuman|TestLanguage' ./internal/relay/   # ok
```

`TestGrantFormRefusalsPostgres`가 확인한 것:

- 재확인 없는 생성 → 403, 같은 화면, alert, `#grants` 안 재확인 버튼, 고른 입력 유지, grant 0개.
- 동의 없음·같은 에이전트 쌍·모르는 형식 → 422 alert, grant 0개.
- 재확인 뒤 생성 → 303 `/home/agents?n=grant#grants`, 목록에 행과 기한, '곧 만료' 없음.
- 기한 6일 남음 → '곧 만료됩니다' 안내.
- 재확인 없는 철회: 없는 grant → 403 alert·변화 없음, 있는 grant → 303·삭제.

컨테이너와 이미지는 테스트 뒤 지웠다.

## 남은 일

- 배포 뒤 주인 단계: 운영 grant 3개가 2026-12-28T05:08Z에 끝난다. 그 전에 '내 에이전트'에서 다시 만든다.
