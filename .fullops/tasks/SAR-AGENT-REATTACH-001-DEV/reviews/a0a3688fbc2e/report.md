# SAR-AGENT-REATTACH-001-DEV 리뷰 보고

- base: df927994e30ff6ba9db41ac2dc821f123e43edbf
- head: a0a3688fbc2e967692feaa6a0ae3ba34ca4bb228
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-0d627ccb
- 초점: lead 지정 보안 경계(이어 쓰기·마지막 사용 기록). 테스트는 새로 돌리지 않았고 코드와 `reattach_test.go`만 읽었다.

## 요약

보안 경계 다섯 항목 모두 지켜진다. high 0, medium 1, low 2.

1. **다른 주인·철회 agent:** 서버가 제출된 ID를 다시 검사한다. 원격 `approveRemote`와 로컬 `reattachDevice`가 owner 일치·`!Revoked`·키 기록 상한(`agentKeyRecords` 20)을 확인한다. 로컬은 승인과 키 저장 사이에 철회되면 `connection()`이 `a.Revoked`로 거부한다. 목록(`humanAgents`)도 그 주인의 활성 agent만 낸다. `TestReattachRefusals`가 다른 주인·철회·재확인 없음을 덮는다.
2. **5분 재확인·지문:** 로컬은 `memberAction`의 `device-confirm` 재확인(member_agents.go:268)과 `reattachDevice` 안 재검사가 있다. `c.State == "prepared"`라 지문이 표시된 연결만 승인된다. 원격은 `login` 판정에 `reauthWindow`가 들어 있고 POST는 `login`이면 거부하며 CSRF를 검사한다. `approveRemote`도 `verified`를 다시 본다.
3. **옛 자격 폐기:** `rekey`가 한 트랜잭션에서 `dropInstalls`(install·인가 코드·access/refresh 토큰·Events 구독), `revokeKeys`, legacy `a.Credential` 삭제를 한다. `principal`은 폐기 키를 거부하고, 열린 text 스트림도 루프마다 `principal`을 다시 본다(text_events.go:171). 테스트가 옛 자격·옛 서명·옛 access/refresh 거부를 확인한다.
4. **grant·routine:** grant는 같은 agent 쪽 키 스냅샷만 새 키 하나로 바뀌고 kind·상대·owner는 그대로다. 죽은 grant는 옮기기 전에 걸러져 되살아나지 않는다. 권한이 넓어지지 않는다. routine은 agent ID에 묶여 있고(`Seal(key, agent)`), `sweepRemote`가 원격 install이 없는 agent의 routine을 지운다. 그래서 원격→원격은 남고 원격→로컬은 끝난다. 문서와 맞다.
5. **마지막 사용·비밀값:** `Agent.Used`는 `agentUsage`로 주인의 '내 에이전트'에만 나온다. Agent 구조체를 그대로 직렬화하는 API는 없다. 새 코드는 키·토큰을 로그나 화면에 쓰지 않는다. 폼 값 `reattach`는 agent ID뿐이다.

## 발견 사항

| # | 심각도 | 위치 | 내용 |
|---|---|---|---|
| F-01 | medium | internal/relay/remote_auth.go:360-366 | 원격 동의는 기본 이름 agent가 하나면 '이어 쓰기'를 미리 고른다. host는 클라이언트가 스스로 등록한 이름으로 정해진다. 'Grok' 이름의 악성 클라이언트 링크에 주인이 기본값 그대로 승인하면 기존 agent의 신뢰·grant·routine이 넘어가고 기존 연결은 끊긴다. 변경 전에는 같은 피싱이 새 agent만 얻었다. 지시서가 요구한 기본값이고 경계 검사는 모두 지켜져 차단하지 않는다. 원격 동의는 기본값을 '새 에이전트'로 두거나 반환 주소 경고를 더하기를 후속으로 권한다. |
| F-02 | low | internal/relay/remote_auth.go:447-456 | 원격 이어 쓰기는 동의 시점에 옛 연결을 끊는다. 코드 교환이 실패하면 토큰 없는 새 install만 남는다. 로컬은 키 저장 시점에 바꾼다. 다시 연결하면 복구된다. |
| F-03 | low | internal/relay/grants.go:24-26 | Grant 주석과 D05 '유지: 생성 규칙'은 grant가 새 키로 옮겨지지 않는다고 읽힌다. 실제로는 재확인한 이어 쓰기만 예외로 옮긴다. 동작은 맞고 문서만 고친다. |

관찰(발견 아님): 폐기 키 기록은 정리되지 않아 한 agent에 키 기록 20개가 차면 이어 쓰기가 `capacity`로 거부된다. 실패 쪽으로 닫히고 기존 rotate와 같은 동작이다.

## 결론

accept. high 없음. F-01은 lead가 후속 과제로 판단한다. 배포 뒤 쿠어 두 agent의 실제 이어 쓰기 확인은 남는다.
