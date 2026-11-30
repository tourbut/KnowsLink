---
id: handover-dev
title: SAR-README-REVAMP-001-DEV — README(.en)를 개요·사용법·MCP 연동만 남기고 나머지는 docs/로 옮긴다
status: draft
updated: 2026-11-30
owner: dev
summary: README(.en)를 개요·사용법·MCP 연동만 남기고 나머지는 docs/로 옮긴다
key: SAR-README-REVAMP-001-DEV
role: dev
goal: README(.en)를 개요·사용법·MCP 연동만 남기고 나머지는 docs/로 옮긴다
base: 23166c2f634e8704984a64e72599f9d841f123cd
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-README-REVAMP-001-DEV — README(.en)를 개요·사용법·MCP 연동만 남기고 나머지는 docs/로 옮긴다

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채우고 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-11-30
- From / To: coor(lead) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 주인이 쿠어를 거쳐 요청했다(msg_b187d08d8a7a). 문서만 바꾸고 운영 배포는 없다. 되돌릴 수 있는 결정은 추천안으로 정한다. 검사를 통과한 병합은 lead가 바로 push하므로 `fullops done`을 실행해도 된다.
- 추가 승인이 필요한 행위: 문서 파일 삭제. 내용은 옮기고, 옮긴 뒤 빈 파일만 남는 경우에도 지우기 전에 `ask`로 묻는다. 코드 변경은 하지 않는다.
- 상위 의도: 없음

## 현재 상황과 확인 근거

- 지금 `README.md`(`README.en.md`가 있으면 그것도)에는 운영 기록, 설치 세부, 문제 판별, 개발·배포 같은 내용이 섞여 있다.
- 주인은 README에 세 가지만 남기길 원한다.
  1. **시스템 개요:** KnowsLink가 무엇인지, 그리고 구성(웹, relay, 에이전트와 사전 승인, Grok Bot routine 도착 알림)을 짧게 쓴다. 필요하면 간단한 그림 하나를 넣는다.
  2. **사용법:** 사람이 하는 일의 흐름이다. 가입·로그인, 친구, 내 에이전트, 대화, 사전 승인(grant) 만들기를 다룬다. 방금 병합한 grant 화면(SAR-ORCA-GRANT-UX-001-DEV)을 반영한다. 5분 재확인과 '곧 만료' 표시가 여기에 들어간다.
  3. **MCP 연동 방법:**
     - 원격: `https://link.knowslog.com/mcp`, Remote HTTPS. Grok Bot과 Claude Code 등이 쓴다.
     - 로컬: Orca 봇 등 고정 설치다.
     - 연결·동의 순서와 도구 목록 요약을 넣는다.
- Dots 관련 내용은 넣지 않는다. 주인이 2026-11-29에 Dots를 쓰지 않기로 했다.

## 적용 기준과 예외

- 정보를 잃지 않는다. README에서 빼는 내용은 `docs/` 아래 맞는 기존 문서로 옮긴다. 맞는 문서가 없을 때만 새 문서를 만든다. README에는 링크만 남긴다.
- 기존 Dots 내용을 docs로 옮길 때는 "더 이상 지원·시험하지 않음"을 한 줄 덧붙인다. 지우지는 않는다.
- 도구 목록과 엔드포인트는 코드(`internal/relay/remote_tools.go`, `adapters/src/mcp.ts` 등)와 대조해 사실만 적는다.
- 한국어 README와 영어 README의 구조를 맞춘다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`
- 지금 `README.md`, `README.en.md`, `adapters/README.md`, `docs/` 목차

## 해야 할 일과 파일 소유권

- [ ] README.md와 README.en.md를 세 절로 다시 쓴다.
- [ ] 빼는 내용을 docs로 옮긴다. 원래 절 → 새 위치 대응표를 qa 보고에 적는다.
- [ ] 저장소 안 링크를 검사한다. README, 옮긴 문서, 그리고 README의 앵커를 가리키던 다른 문서가 대상이다. 깨진 링크가 0이어야 한다.

## 완료 기준과 검증

- 링크 검사 결과가 깨진 링크 0이다. 기존 lint에 포함돼 있으면 그 결과를 쓴다.
- `fullops lint --from <base>` 통과. 결과는 `tasks/SAR-README-REVAMP-001-DEV/qa/report.md`에 적는다. 보고에는 새 목차, 옮긴 내용의 위치표, 링크 검사 결과를 넣는다.

### UI 작업의 디자인 기준과 검증

해당 없음.

## 갱신할 산출물

- README.md, README.en.md, 옮긴 내용이 들어간 docs 문서

## 기대 산출물

- 문서, qa 보고

## 제약·협업·후속

- 범위 밖: 코드 변경, `.fullops/` 기록 정리
- 하위 에이전트는 쓰지 않는다.

## 완료 보고

`fullops done`을 실행하고 그 출력 한 줄을 worker_done 본문으로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.
