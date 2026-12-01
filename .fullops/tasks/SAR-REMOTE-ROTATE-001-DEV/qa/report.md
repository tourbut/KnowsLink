---
title: SAR-REMOTE-ROTATE-001-DEV QA
status: draft
updated: 2026-12-01
owner: dev
summary: 로컬 키 교체(rotate)가 원격 install·토큰·grant·routine·에이전트를 유지하고 옛 로컬 키만 철회하는지 표적 검증
---

# SAR-REMOTE-ROTATE-001-DEV QA

테스트 레벨 lite. 상태 함수 단위 표적 테스트와 relay 패키지 전체 테스트, fullops lint의 product-test로 검증했다.

## 원인

- `completeConnection`의 rotate가 `revokeKeys(a)`로 에이전트의 모든 키를 철회했다. 원격 install은 `Kid`로 같은 `a.Keys`의 키를 쓰므로 그 키도 철회됐다.
- 다음 `sweep` → `sweepRemote`에서 `remoteInstall`이 철회된 키 때문에 실패하고, 그 install의 에이전트를 `Revoked=true`로 만들었다(remote_auth.go `sweepRemote`). 토큰·구독·routine도 따라 사라졌다.
- grant는 생성 때의 활성 kid 스냅샷을 담으므로 rotate가 옛 키를 철회하면 grant도 끝났다.

## 수정

- `rotateLocal`(connections.go): live 원격 install의 kid(`remoteKids`)를 뺀 키만 철회한다. 교체 전 live grant는 이 에이전트 스냅샷에서 철회된 kid를 빼고 새 kid를 넣는다. 원격 kid만 담은 grant는 그대로다(새 키로 범위가 넓어지지 않는다).
- `rekey`(이어 쓰기)는 `dropInstalls` 뒤 `rotateLocal`을 부르도록 바꿨다. install이 없으니 모든 키가 철회되고 live grant는 `[새 kid]`가 되어 이전 동작과 같다. 이어 쓰기 연결이면 rekey만, 아니면 rotate일 때 `rotateLocal`을 부른다.
- `remoteKids`(remote_auth.go): live install의 kid 집합. `agentUsage`의 같은 루프를 이 함수로 바꿨다.
- 원격만 있는 에이전트에 rotate가 오면 철회할 로컬 키가 없어 새 로컬 키 추가와 같게 된다(추천안 "새 로컬 키 추가"). 거절은 사용자가 이미 브라우저 승인·클라이언트 준비를 마친 뒤라 헛걸음이고, 원격 연결을 끊을 이유도 없다.
- 문구 ko·en: "키 교체 (완료하면 기존 로컬 키가 모두 철회됨, 원격 연결은 유지)" / "Key rotation (all existing local keys are revoked on completion; remote connections stay)". 연결 확인 화면과 연결 추가 선택지 두 곳.
- 설계 문서: interface-design.md 연결 PoP 절, crud-design.md Key 행, service-member-ui.md 문구 두 곳.

## 검증

```
--- PASS: TestRotateKeepsRemoteConnectionAndAgent (0.00s)
--- PASS: TestReattachRemoteKeepsAgentAndEndsOldCredentials (0.00s)
--- PASS: TestReattachLocalKeepsAgentAndEndsOldCredentials (0.00s)
--- PASS: TestConnectionApprovalAndKeyCredentials (0.00s)
ok  	github.com/tourbut/KnowsLink/internal/relay	3.408s
```

- `TestRotateKeepsRemoteConnectionAndAgent`: 원격만 있는 에이전트 rotate → 로컬 키 추가, 원격 키 유지. 원격+로컬 rotate 뒤 `sweep`(now, +1분) → 에이전트 live, routine 유지, access 토큰 유효, refresh 교환 성공, 옛 로컬 credential 거부, 옛 로컬 키 서명 `invalid_auth`, 새 credential 유효, grant `FromKeys=[원격 kid, 새 kid]` live. 로컬만 있는 에이전트 rotate → 활성 키 1개, grant `ToKeys=[새 kid]`.
- 수정 전 코드(rotate에 `revokeKeys`)로 되돌리면 이 테스트가 실패하는 것을 확인했다.
- 기존 로컬 rotate 회귀: `TestConnectionApprovalAndKeyCredentials`(옛 키 전부 철회, 재시작 뒤에도 거부) PASS. 인접 흐름 `TestReattach*`, `TestRemote*`, `TestGrant*` PASS.
- `fullops lint --from 81a66259` 통과(head 37ba7084, ERROR 0): product-lint(gofmt·vet) PASS, product-test(`scripts/make.py test`, 229초) PASS. WARNING은 SIZE-001 connections.go 303줄·remote_auth.go 574줄(둘 다 이전부터 상한 근처/초과)과 LINT-002 실행 시간.
- 로그: `.fullops/local/SAR-REMOTE-ROTATE-001-gotest.log`

## 스스로 정한 선택과 되돌리는 방법

- 로컬만 있는 에이전트도 rotate 뒤 live grant가 새 키로 이어진다(이전에는 grant가 끝났다). rekey와 같은 근거(5분 재인증한 주인이 승인)다. grant를 끝내는 옛 동작으로 되돌리려면 `rotateLocal`의 grant 스냅샷 교체 루프를 지운다.
- 원격만 있는 에이전트의 rotate는 거절하지 않고 로컬 키 추가로 처리한다.

## 남은 위험

- 실제 Grok 원격 연결·운영 DB로는 확인하지 않았다. 새 표적 테스트는 상태 함수 단위다.
- 병합 전 독립 보안 리뷰 포인트: 옛 로컬 키 철회(principal·서명), 원격 kid 판정이 live install(`remoteInstall` 검사 통과)만 남기는지, grant 스냅샷이 원격 kid만 담은 경우 넓어지지 않는지.
