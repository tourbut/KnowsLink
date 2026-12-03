---
title: SAR-KURO-401-DIAG-001-TESTER 쿠어 로컬 커넥터 401 진단
status: draft
updated: 2026-12-03
owner: tester
summary: 쿠어 로컬 키가 relay에서 더는 유효하지 않아 401 invalid_auth가 난다. 같은 agent에 원격 호스트 키가 붙어 있다.
---

# 쿠어 로컬 커넥터 401 invalid_auth 진단

읽기 전용 진단이다. 받기·ack, 재연결, 폴더 수정, 철회, 운영 서버 접속, 제품 코드 수정은 하지 않았다. 비밀·URL·본문은 쓰지 않는다.

## 결론

원인은 후보 (a)와 (b)가 아니라 (d)다. agent `5513ec51…`는 철회되지 않았고 활성 키가 1개 있다. 그런데 그 키는 로컬 키가 아니라 "원격 호스트" 키다. 폴더 `orca-agent-20261128`의 로컬 키(`key_2cde…`)는 relay가 더는 받지 않는다. 폴더 파일은 11-28 이후 그대로라 로컬 쪽은 잘못이 없다.

## 근거

| # | 확인 | 결과 |
|---|---|---|
| 1 | 폴더 `orca-agent-20261128`로 `GET /v1/contacts` | 401 `invalid_auth` |
| 2 | 같은 폴더로 `GET /v1/text/events`(SSE) | 401 `invalid_auth`, 스트림 안 열림 |
| 3 | 철회된 `events-test-a`·`-b`·`-b2`, 별도 폴더 `orca-agent` | 모두 같은 401 (유효한 로컬 키 기준선은 이 PC에 없음) |
| 4 | 웹(scshin88) 내 에이전트·기존 연결 화면 | `쿠어`(`agent_5513ec51…`)는 "연결 완료 · 키 1개 활성". 종류는 "원격 호스트 / 2d434e41", 마지막 사용 오늘 12:20. 철회 표시 없음 |
| 5 | 같은 화면의 시험 agent | `events-test-a`·`-b`·`-r`는 "철회 · 키 0개 활성" |
| 6 | `internal/relay/store.go` `principal()` | 철회 안 된 키의 해시가 토큰과 같을 때만 통과. 서명 검사는 이 단계 뒤라 서명 규약 변경(b)은 401을 만들 수 없다 |
| 7 | `connections.go` `rekey()` (SAR-AGENT-REATTACH-001) | 기존 agent를 이어 연결하면 이전 키와 레거시 credential이 모두 끝난다 |

해석: 11:13 마지막 수신 이후 12:20쯤 같은 agent를 원격 MCP로 이어 연결(reattach)하면서 로컬 키가 끝났다. 이 해석은 4·7로 추정한 것이다. 키 폐기 시각은 서버 기록이 없어 확인하지 못했다. 웹의 `2d434e41`은 키 ID 앞부분이 아니다(로컬 시험 agent도 kid와 표시가 다르다).
20:38 시험 agent 철회와는 무관하다. 쿠어 agent는 그 뒤에도 키 1개가 활성이다.

(c) 0.1.2 plugin.js는 `defaults.json`의 올바른 폴더를 읽는다. 폴더의 `agent.json`은 쿠어 agent와 일치한다.

## watch 상태

- 프로세스 82528 `plugin.js orca watch ...orca-agent-20261128 --bot 쿠어`: 15:43 이후 실행 중이다.
- SSE 응답이 401이라 연결이 안 된다. `watch.log`는 11:13 이후 기록이 없다.
- `knowslink_status`의 contacts 누락과 autoReceive off 표시는 모두 이 401에서 나온 것이다. AUTO_RECEIVE off 자체는 의도된 값이다.

## 이 PC에서 할 조치 (실행하지 않음)

선택 A. 원격 MCP로 쓴다. 로컬 커넥터와 watch는 쓰지 않는다. 이미 활성인 원격 키를 그대로 쓰므로 키 변경이 없다.

선택 B. 로컬 키를 다시 만든다. 주의: 같은 agent를 이어 연결하면 `rekey()`가 지금의 원격 키를 끝내서 원격 쿠어 연결이 끊긴다. 원격도 쓰려면 새 agent로 만든다.

```powershell
# 1) watch 중지
& "$env:LOCALAPPDATA\KnowsLink\orca\node.exe" "$env:LOCALAPPDATA\KnowsLink\orca\dist\plugin.js" orca stop
# 2) 새 agent로 연결 (브라우저에서 scshin88 로그인, 지문 비교, 새 이름 입력, 동의)
& "$env:LOCALAPPDATA\KnowsLink\orca\node.exe" "$env:LOCALAPPDATA\KnowsLink\orca\dist\plugin.js" orca setup-connect https://link.knowslog.com "$env:LOCALAPPDATA\KnowsLink\orca-agent-20261203"
# 3) 설치본이 새 폴더를 보게 재설치 (defaults.json 갱신, watch 재시작)
& "$env:LOCALAPPDATA\KnowsLink\orca\node.exe" "$env:LOCALAPPDATA\KnowsLink\orca\dist\plugin.js" orca install "$env:LOCALAPPDATA\KnowsLink\orca-agent-20261203" --bot 쿠어
```

기존 agent를 다시 쓰려면 2단계 동의 화면에서 "기존 연결 계속"을 고르면 되고, 그 경우 원격 키가 끝난다. 새 agent를 쓰면 친구·사전 승인은 새로 맺어야 한다.

## 제품 쪽 관찰 (버그 아님, 개선 후보)

로컬 키가 끝났는데 `knowslink_receive`는 `relay HTTP 401 invalid_auth`만 내고, watch는 로그 없이 재시도한다. "키가 다른 연결로 교체됨" 같은 안내가 있으면 이번 같은 진단이 필요 없다. 별도 과제로 판단은 lead에게 맡긴다.

## 한계

- 키 폐기 시각·사유는 서버 로그 없이는 모른다(운영 서버 접속은 범위 밖).
- 이 PC에 유효한 로컬 키 기준선이 없어 (b)는 코드 경로(6)로만 배제했다.
- 웹 로그인으로 scshin88 브라우저 세션이 열렸다. 로그아웃은 하지 않았다(최대 12-04 09:58 KST까지 유지).
