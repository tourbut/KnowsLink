---
title: SAR-REMOTE-KEY-SEAL-001-DEV 검증 보고
status: draft
updated: 2026-12-11
owner: dev
tasks: [SAR-REMOTE-KEY-SEAL-001-DEV]
summary: "원격 설치 개인키 봉인(설치 ID AAD), 평문·봉인 둘 다 읽기, 열쇠 없으면 원격 MCP 시작 거부, 메모리 리뷰 low 2건"
---

# SAR-REMOTE-KEY-SEAL-001-DEV 검증 보고

제품 변경은 커밋 세 개다.

| 커밋 | 내용 |
|---|---|
| `11114c75` | 메모리 리뷰 low 2건 |
| `2b740e4f` | 봉인 값과 평문을 둘 다 읽는다(쓰기는 예전 그대로). 먼저 배포할 수 있는 판이다 |
| `754a9205` | 저장할 때 봉인하고, 열쇠 없는 원격 MCP 기동을 거부한다 |

## 완료 기준별 결과

| 기준 | 결과 | 시험 |
|---|---|---|
| 평문 → 봉인 이행 | 다음 저장 때 모든 설치가 봉인된다. 이행 앞뒤로 원격 도구 호출이 된다 | `TestInstallKeysSealedInStore` |
| 다른 설치 ID로 열면 실패 | 거절한다 | `TestSealedInstallKey` |
| 열쇠 없음 기동 거부 | 실제 실행 파일이 오류를 내고 종료 코드 1로 끝난다 | `TestRemoteMCPNeedsSealKey`, 아래 실행 기록 |
| 원격 OAuth·refresh 회귀 | 실제 DB에서 승인 → 토큰 → refresh → 옛 토큰 재사용 거절까지 봉인된 열쇠로 돈다 | `TestRemoteOAuthHTTP`, `TestSealedInstallKey` |
| 열쇠 교체(`Reseal`) | 새 열쇠로 옮긴다. 못 여는 값은 세고, 설치는 지우지 않는다 | `TestInstallKeysSealedInStore` |
| low 1 | 번호가 달라도 같은 열쇠면 기동을 거부한다 | `TestOwnerStorage` |
| low 2 | 지운 routine의 빈 Key를 세지 않는다 | `TestResealSkipsRemovedRoutine` |
| 배포 자료 | 순서·되돌리기·옛 백업 | [ops-guide](../../../docs/operations/ops-guide.md) |

## 합격 줄

격리 Docker Postgres 17·Redis 8(운영 compose와 같은 digest), 겹친 실행 없음. 컨테이너는 지웠다.

```text
go test -count=1 -tags integration ./internal/relay ./cmd/...
ok  	github.com/tourbut/KnowsLink/internal/relay	112.622s
ok  	github.com/tourbut/KnowsLink/cmd/migrate	0.070s
ok  	github.com/tourbut/KnowsLink/cmd/relay	3.307s
```

실행 파일 확인(Google 설정은 가짜 값):

```text
열쇠 없음            KNOWSLINK_SEAL_KEY is required with Google login: remote MCP seals installation keys with it   (exit 1)
열쇠 있음            relay starting; ... google login configured=true ...
Google·열쇠 모두 없음  relay starting; ... google login configured=false ...
```

로그와 실행 파일은 `D:/workspace/KnowsLink/.devtools/sar-remote-key-seal-001/`에 있다.

## 스스로 정한 것

- **봉인 값의 저장 모양:** `"Private":"sealed:…"` 문자열이다. 이 과제 전의 relay로 되돌리면 상태를 읽지 못해 모든 요청이 503이 된다. 다른 모양으로 저장하면 옛 relay가 설치를 죽은 것으로 보고 에이전트를 철회하므로, 복구할 수 있는 쪽을 골랐다.
- **못 여는 열쇠:** 설치를 지우지 않고 그 요청만 503으로 거절한다. 옛 열쇠를 되돌리면 낫는다.
- **`unreadable`만 셈:** 기동 로그의 `moved`에는 설치 개인키를 넣지 않았다. 모든 저장이 옮기므로 수가 매번 다르다.

## 알아 둘 것

- 기존 시험의 기대 값은 그대로다. 준비 코드 두 곳만 바꿨다. `TestRemoteOAuthHTTP`는 두 relay 중 하나에만 열쇠가 있던 것을 같은 열쇠로 맞췄고, `BenchmarkRemoteClaimSubscriptions`는 새 형식에 맞췄다.
- 봉인은 개인키를 바꾸지 않는다. 옛 백업의 평문은 그 연결이 살아 있는 동안 유효하다. 교체는 범위 밖이다.
- 운영 서버는 확인하지 않았다. 운영 `.env`에 열쇠가 있는지는 배포 때 본다.
