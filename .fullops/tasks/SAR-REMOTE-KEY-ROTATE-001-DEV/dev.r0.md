---
id: handover-dev
title: "SAR-REMOTE-KEY-ROTATE-001-DEV — 배포 때 원격 설치마다 새 Ed25519 서명 키와 새 kid로 교체하고 옛 kid 철회, 다시 로그인 없이"
status: draft
updated: 2026-12-11
owner: dev
summary: "배포 때 원격 설치마다 새 Ed25519 서명 키와 새 kid로 교체하고 옛 kid 철회, 다시 로그인 없이"
key: SAR-REMOTE-KEY-ROTATE-001-DEV
role: dev
goal: "배포 때 원격 설치마다 새 Ed25519 서명 키와 새 kid로 교체하고 옛 kid 철회, 다시 로그인 없이"
base: 1a898cddd4b64bf97d37268ffb33092816920758
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-REMOTE-KEY-ROTATE-001-DEV — 원격 설치 서명 키 교체

- 작성일: 2026-12-11
- From / To: coor → dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 주인 2026-12-11 쿠어 항목 70 답 "새 키로 바꾸기". 원격 설치 서명 키 교체 코드·시험·설계 문서·ops-guide 배포 자료.
- 추가 승인이 필요한 행위(구현을 멈추고 lead에 먼저 알린다): 사용자가 다시 로그인·다시 연결해야 하는 설계, 기존 시험 기대 값 변경, 운영 배포, 운영 DB 변경.
- 선행: SAR-REMOTE-KEY-SEAL-001-DEV(main 1a898cdd에 병합됨)
- 담당 / 워크트리 / 브랜치: KnowsLink / C:/Users/shin/orca/workspaces/KnowsLink/dev / fullops/dev
- 복귀: coor 터미널 term_954533e4-87fb-4300-9ed4-37874fa37860

## 현재 상황과 확인 근거

- SAR-REMOTE-KEY-SEAL-001-DEV로 `remoteInstall.Private`는 봉인되지만 개인키 자체는 그대로다. 옛 pg_dump 백업에는 같은 개인키가 평문으로 남아 있어, 백업을 가진 사람이 그 연결이 살아 있는 동안 서명할 수 있다(`.fullops/tasks/SAR-REMOTE-KEY-SEAL-001-DEV/qa/report.md` '알아 둘 것').
- 관련 코드: `internal/relay/remote_auth.go`(`remoteInstall{Owner, Agent, Kid, Private}`, `signingKey`, `Key.matches`, 봉인·`Reseal`, `remoteRefreshToken`), 에이전트 공개키 `st.Agents[..].Keys[kid]`(`Revoked`), `store.go`, `remote_tools.go`.

## 목표

배포하면 이미 있는 원격 에이전트 설치마다 새 Ed25519 서명 키(새 kid)를 만들어 봉인해 저장하고 옛 kid를 철회한다. 옛 백업의 평문 개인키로는 더 이상 서명하거나 인증할 수 없다.

## 해야 할 일

- [ ] 교체: 설치마다 한 번만(표시를 남겨) 새 키·새 kid를 만들고 봉인 저장, 옛 kid `Revoked`. 중간 실패·재시작에 안전(한 트랜잭션 또는 멱등).
- [ ] 다시 로그인 없음: 이미 발급된 access/refresh token이 교체 뒤에도 쓰이는지, 옛 개인키로 refresh token을 위조할 수 없는지 시험한다. 다시 로그인이 꼭 필요하면 멈추고 lead에 알린다.
- [ ] 상대 쪽 검증: 상대가 새 kid의 공개키를 받아 검증하는지, 교체 순간 전송 중이던(최대 1시간) 메시지·서명, 기존 사전 승인(grant)·연결·routine이 어떻게 되는지 확인하고 시험한다.
- [ ] 배포 자료(ops-guide): 순서(봉인 열쇠 준비 → 읽기 판 → 봉인 판 → 교체), 각 단계 되돌리기, **되돌릴 수 없는 지점** 표시, 교체 확인 방법.
- [ ] 설계 문서 해당 줄.

## 완료 기준과 검증

- 증명: `go test -count=1 -tags integration ./internal/relay ./cmd/...`(다른 시험과 같은 Postgres·Redis를 겹쳐 돌리지 않는다), 필요하면 `cd mcp && cargo test --locked`, `fullops lint --from origin/main` ERROR 0. 합격 줄을 보고에 붙인다.
- 증거 문서: `fullops doc stamp --path tasks/SAR-REMOTE-KEY-ROTATE-001-DEV/qa/report.md --task SAR-REMOTE-KEY-ROTATE-001-DEV`.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음(문서만).

## 완료 보고

브랜치 / SHA / 고친 것 / 사용자에게 보이는 영향 / 배포 순서와 되돌릴 수 없는 지점 / 검증. 상세는 `tasks/SAR-REMOTE-KEY-ROTATE-001-DEV/qa/report.md`.
