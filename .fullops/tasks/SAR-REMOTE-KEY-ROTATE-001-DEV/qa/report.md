---
title: SAR-REMOTE-KEY-ROTATE-001-DEV 검증 보고
status: draft
updated: 2026-12-11
owner: dev
tasks: [SAR-REMOTE-KEY-ROTATE-001-DEV]
summary: "배포 때 원격 설치마다 새 Ed25519 서명 키와 새 kid로 교체하고 옛 kid 철회, 다시 로그인 없이"
---

# SAR-REMOTE-KEY-ROTATE-001-DEV 검증 보고

제품 변경은 커밋 `7c1e03de` 하나다. 살아 있는 원격 설치마다 서명 키와 kid를 한 번 바꾸고 옛 kid를 철회한다. 사용자가 다시 로그인하거나 다시 연결할 일은 없다.

## 완료 기준별 결과

| 기준 | 결과 | 시험 |
|---|---|---|
| 설치마다 한 번만 교체, 옛 kid 철회 | 새 kid는 `remote2_`로 시작하고 개인키는 봉인된다. 두 번째 저장에서는 그대로다 | `TestRotateInstallsEndsOldKeyOnly`, `TestInstallKeysReplacedInStore` |
| 중간 실패에 안전 | 저장이 실패하면 kid가 그대로고, 다음 저장에서 교체된다 | `TestInstallKeysReplacedInStore` |
| 다시 로그인 없음 | 교체 전 access token과 refresh token이 교체 뒤에도 쓰인다(실제 DB와 HTTP) | `TestInstallKeysReplacedInStore` |
| refresh token 위조 | 옛 개인키로 만든 토큰은 거절한다. 거절할 때 설치를 끝내지도 않는다 | `TestRotateInstallsEndsOldKeyOnly` |
| refresh token 재사용 탐지 | 교체 전 토큰을 두 번째로 쓰면 전처럼 설치를 끝낸다 | `TestRotateInstallsEndsOldKeyOnly` |
| 옛 개인키 서명 | 옛 kid로는 `invalid_auth`, 새 kid로는 `invalid_signature`다 | `TestRotateInstallsEndsOldKeyOnly` |
| 전송 중 메시지 | 본인 에이전트·친구·사전 승인 형식 메시지가 새 키 서명으로 남고 검증된다. 원격 상대가 교체 뒤에 받는다 | 위 두 시험 |
| 사전 승인·routine·파일 | 남는다. 죽은 사전 승인은 되살아나지 않는다 | `TestRotateInstallsEndsOldKeyOnly`, `TestRotateInstallsRevivesNothing` |
| 상대의 검증 | 로컬 상대는 메시지마다 `/v1/keys/{agent}/{kid}`로 공개키를 받고 저장하지 않는다(`adapters/src/core.ts`의 `signedBy`). 원격 상대는 서버가 검증한다 | 코드 확인 |
| 배포 자료 | 순서, 되돌리기, 되돌릴 수 없는 지점, 확인 쿼리 | [ops-guide](../../../docs/operations/ops-guide.md) |

코드를 일부러 망가뜨려(옛 키 철회, 다시 서명, 사전 승인 이동, 파일 이동, 재사용 탐지, 한 번만 교체) 여섯 경우 모두 시험이 실패하는 것을 확인했다.

## 합격 줄

격리 Docker Postgres 17·Redis 8(운영 compose와 같은 digest), 겹친 실행 없음.

```text
go test -count=1 -tags integration ./internal/relay ./cmd/...
ok  	github.com/tourbut/KnowsLink/internal/relay	112.175s
ok  	github.com/tourbut/KnowsLink/cmd/migrate	0.071s
ok  	github.com/tourbut/KnowsLink/cmd/relay	4.785s
```

`mcp/`(Rust)는 바꾸지 않았고 kid를 쓰는 코드가 없어 cargo test는 돌리지 않았다. ops-guide의 확인 쿼리는 시험 DB에서 문법만 확인했다(설치 0건). 로그는 `D:/workspace/KnowsLink/.devtools/sar-remote-key-rotate-001/`에 있다.

## 스스로 정한 것

- **교체 표시는 kid 앞부분이다.** 상태에 따로 표시를 두면 예전 판으로 되돌렸을 때 그 판이 저장하면서 지운다. kid는 어느 판이든 보존한다.
- **교체 시점은 상태를 저장하는 transaction 안이다.** 기동 때 따로 돌리면 DB 장애 때 다시 시도하는 코드가 필요하다.
- **열리지 않는 개인키는 바꾸지 않는다.** 봉인 열쇠가 틀렸을 때 새 키까지 틀린 열쇠로 봉인하는 것을 막는다. 확인 쿼리로 드러난다.
- **전송 중 메시지는 서버가 새 키로 다시 서명한다.** 서명은 원래 서버가 하므로 믿는 대상은 그대로다. 메시지 ID, digest, 기한은 바뀌지 않는다.

## 알아 둘 것

- 기존 시험의 기대 값과 준비 코드는 바꾸지 않았다.
- 교체 전의 refresh token 가운데 이미 쓴 것은 재사용해도 설치를 끝내지 않고 거절만 한다. 교체 순간 살아 있던 하나는 탐지한다.
- 로컬 상대가 재시작 직전에 받아 확인하던 메시지 하나는 그 수신이 실패하고 30초 뒤 다시 받을 수 있다. 실제로 재현하지는 않았다.
- 키 기록이 19개인 에이전트는 교체 뒤 상한 20에 닿는다. 운영에 그런 에이전트가 있는지는 확인하지 않았다.
