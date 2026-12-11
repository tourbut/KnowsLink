---
id: handover-dev
title: "SAR-MEMFILES-UX-001-DEV — memory 도구 응답에 사용량, 파일 이름 거절 이유 표시"
status: draft
updated: 2026-12-11
owner: dev
summary: "memory 도구 응답에 사용량, 파일 이름 거절 이유 표시"
key: SAR-MEMFILES-UX-001-DEV
role: dev
goal: "memory 도구 응답에 사용량, 파일 이름 거절 이유 표시"
base: 66ac50836691f8b4933e52b2ec075094c51ba105
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-MEMFILES-UX-001-DEV — 메모리·파일 도구 응답 개선

- 작성일: 2026-12-11
- From / To: coor → dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 원격 MCP 메모리 도구 응답에 사용량 추가, 파일 보내기의 이름 거절 이유 표시, 관련 시험·도구 설명·`mcp/testdata/catalog.json`(도구 목록에서 생성되는 경우)·인터페이스 문서. 상한 값·권한·저장 방식은 바꾸지 않는다.
- 추가 승인이 필요한 행위: 기존 시험 기대 값 변경(바꿔야 하면 멈추고 lead에 알린다), 상한 값 변경, 운영 배포.
- 상위 의도: `.fullops/docs/planning/intents/SAR-MEMORY-001.md`(도구와 웹 모두에서 사용량을 보여 준다), `SAR-FILES-001.md`
- 담당 / 워크트리 / 브랜치: KnowsLink / C:/Users/shin/orca/workspaces/KnowsLink/dev / fullops/dev
- 복귀: coor 터미널 term_954533e4-87fb-4300-9ed4-37874fa37860
- 일정: 서명 키 교체 배포와 같은 배포에 넣을 수 있으면 좋지만, 늦어지면 키 교체는 먼저 간다. 작게 끝낸다.

## 현재 상황과 확인 근거

쿠어가 2026-12-11 운영(claude.ai 기존 연결)에서 확인한 후속:

1. `knowslink_memory_list`와 `knowslink_memory_save` 응답에 사용량(유저 합계 바이트·개수와 상한)이 없다. 의도 문서는 도구와 웹 모두에서 보여 주기로 했다. 웹은 `storageUsage`(`internal/relay/memory.go:50` 부근)로 이미 보여 준다.
2. 파일 이름 거절(`../evil.txt`)이 `Request refused`로만 나와 이유를 알 수 없다(`internal/relay/files.go:213` `fileNameOK`).

## 해야 할 일

- [ ] memory save·list(필요하면 update·delete) 응답에 사용량: 유저 전체 바이트·개수, 상한(바이트·개수). 기존 응답 필드는 그대로 두고 더하기만 한다.
- [ ] 파일 이름 거절 때 이유를 알려 준다(예: 경로 구분자·`..`·제어 문자·예약 이름·길이). 다른 거절과 구분되는 오류 코드나 문구. 이유 문구가 공격자에게 내부 정보를 주지 않게 한다.
- [ ] 시험: 두 응답 모양, 거절 이유.

## 완료 기준과 검증

- 증명: `go test -count=1 -tags integration ./internal/relay -run 'Memory|File'`, Rust 도구 목록이 바뀌면 `cd mcp && cargo test --locked`, `fullops lint --from origin/main` ERROR 0. 다른 시험과 같은 Postgres·Redis를 겹쳐 돌리지 않는다.
- 증거 문서: `fullops doc stamp --path tasks/SAR-MEMFILES-UX-001-DEV/qa/report.md --task SAR-MEMFILES-UX-001-DEV`.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 완료 보고

브랜치 / SHA / 바뀐 응답 예(값은 시험 값) / 검증.
