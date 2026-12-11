---
id: handover-web
title: SAR-MEMORY-001-WEB — 내 메모리 웹 화면(유저·에이전트별 보기·지우기·사용량)과 오래 보관·서버 암호화 개인정보·서비스 안내 문구
status: draft
updated: 2026-12-11
owner: web
summary: 내 메모리 웹 화면(유저·에이전트별 보기·지우기·사용량)과 오래 보관·서버 암호화 개인정보·서비스 안내 문구
key: SAR-MEMORY-001-WEB
role: web
goal: 내 메모리 웹 화면(유저·에이전트별 보기·지우기·사용량)과 오래 보관·서버 암호화 개인정보·서비스 안내 문구
base: 076fd9ec87eab1057fa1a8486f747502fc285aa5
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-MEMORY-001-WEB — 내 메모리 웹 화면과 안내 문구

- 작성일: 2026-12-11
- From / To: coor → web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 의도 문서 SAR-MEMORY-001 범위 5와 승인 절의 안내 문구 요구. `/web/api` 메모리 경로, 웹 화면(`web/src`), 개인정보·서비스 안내 문구(`internal/relay/policy_pages.go`·i18n), relay 메모리 함수에 웹용 얇은 진입점이 필요하면 그 추가.
- 추가 승인이 필요한 행위: 운영 배포·운영 DB 변경, 기존 시험 기대 값 변경, MCP 도구·저장 형식 변경(dev 영역), 의도 문서와 다른 제품 규칙. `ask`로 묻는다.
- 상위 의도: `.fullops/docs/planning/intents/SAR-MEMORY-001.md`(approved) — 성공 기준 S5
- 담당 / 워크트리 / 브랜치: KnowsLink / C:/Users/shin/orca/workspaces/KnowsLink/web / fullops/web
- 병합 책임자 / 기본 브랜치: coor / main
- 복귀: coor 터미널 term_954533e4-87fb-4300-9ed4-37874fa37860
- 동시 진행: dev가 SAR-FILES-001-DEV(파일 주고받기)를 같은 때 한다. dev는 `internal/relay/memory.go`를 바꾸지 않고 `owner_storage.go`의 사용량에 파일 종류를 더할 수 있다. 겹치면 web은 `memory.go`·`web_api.go`·`web/src`·`policy_pages.go`만 고친다.

## 현재 상황과 확인 근거

- SAR-MEMORY-001-DEV가 main 076fd9ec에 병합됐다. 저장·봉인·권한은 `internal/relay/memory.go`, `owner_storage.go`. 웹이 쓸 함수: `memoryPage(ctx, owner, agent, query, cursor)`(목록·찾기, agent 빈 값이면 유저 메모리), `memoryDelete(ctx, owner, agent, id)`, `memoryClear(ctx, owner, agent)`(에이전트 단위 삭제), `storageUsage(ctx, owner)`. 모두 owner를 SQL 조건에 건다. 세션 owner를 넘기는 책임은 이 과제다.
- 독립 리뷰 low 3(`reviews/226a485ec81c/report.md`): `memory.go:145` 못 여는 행 하나가 목록 전체를 막아 유저가 지울 ID를 알 수 없다. 이 과제에서 정한다(추천: 못 여는 행은 '열 수 없는 메모리'로 ID·크기·시각만 보이고 지울 수 있게).
- 철회된 에이전트의 메모리는 남는다(M3). 웹에서 '철회된 에이전트'로 묶어 보이고 지울 수 있어야 한다.
- 주인 요구(승인 절): 메모리를 오래 보관하고(유저가 지울 때까지, 계정 삭제 때 함께), 서버 암호화라 운영자가 기술적으로 열 수 있다는 점을 개인정보·서비스 안내 문구에 적는다. 배포 승인 자료에 그 문구를 넣을 수 있게 보고서에 그대로 옮긴다.
- 웹은 Astryx React(`web/src`)와 `/web/api` JSON(`internal/relay/web_api.go`). 기존 "내 에이전트" 화면 패턴을 따른다.

## 적용 기준과 예외

- 공통 기준과 `.fullops/guide/roles/web.md`. 디자인 정본과 기존 컴포넌트를 쓴다.
- 예외 없음. 세션·재확인 기준을 완화하지 않는다(삭제는 기존 위험 행동 기준을 따른다).

## 먼저 읽을 문서

- `.fullops/docs/planning/intents/SAR-MEMORY-001.md`
- `.fullops/tasks/SAR-MEMORY-001-DEV/qa/report.md`, `reviews/226a485ec81c/report.md`
- `.fullops/guide/roles/web.md`
- `internal/relay/memory.go`, `owner_storage.go`, `web_api.go`, `policy_pages.go`, `web/src/pages/agents.jsx`

## 해야 할 일과 파일 소유권

- [ ] `/web/api` 메모리 경로: 사용량, 유저 메모리 목록·찾기(쪽 넘기기), 에이전트별 목록(철회된 에이전트 포함), 하나 삭제, 에이전트 단위 삭제. 세션 owner만.
- [ ] 웹 화면 "내 메모리": 유저 메모리와 에이전트별 메모리를 나눠 보이고, 사용량(바이트·개수, 상한 대비)을 보인다. 하나·에이전트 단위 삭제. 본문은 글자로만 보인다(HTML로 해석하지 않음).
- [ ] 못 여는 행(review low 3) 처리.
- [ ] 개인정보·서비스 안내 문구: 오래 보관, 서버 암호화(운영자가 기술적으로 열 수 있음), 지우는 방법·계정 삭제 시 함께 삭제. 한국어·영어.
- [ ] 시험: API 권한(다른 유저 세션으로 남의 메모리·에이전트 ID가 안 보이고 못 지움, S5), 화면 표적 시험.

## 완료 기준과 검증

- S5: 웹에서 두 메모리를 보고 지우면 MCP 목록에서도 사라지고, 다른 유저 세션으로는 보이지 않는다.
- 증명: 관련 Go 통합 시험(격리 Postgres·Redis), `cd web && node --test test/*.test.js`, `fullops lint --from origin/main` ERROR 0. 출력 합격 줄을 보고에 붙인다.
- 화면 캡처 1–2장(좁은 폭 포함)을 `tasks/SAR-MEMORY-001-WEB/qa/`에 둔다.
- 증거 문서: `fullops doc stamp --path tasks/SAR-MEMORY-001-WEB/qa/report.md --task SAR-MEMORY-001-WEB`.

### UI 작업의 디자인 기준과 검증

- 디자인 정본·토큰: 기존 Astryx 웹(`web/src`)과 `.fullops/docs/design-docs/` 디자인 문서.
- 재사용: "내 에이전트" 목록·삭제 확인 패턴. 새 공용 컴포넌트는 만들지 않는다.
- 디자인 lint: 등록된 lint로 확인. 피할 것: 메모리 본문을 카드 장식으로 크게 보이기, 위험 삭제 버튼을 기본 강조로 두기.

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

`interface-design.md`(웹 API 절), 화면 문서가 있으면 해당 절.

## 기대 산출물

`internal/relay` 웹 API·시험, `web/src` 화면·시험, 안내 문구, `tasks/SAR-MEMORY-001-WEB/qa/report.md`(배포 승인 자료용 안내 문구 원문 포함).

## 제약·협업·후속

- MCP 도구·저장 형식은 바꾸지 않는다. 필요하면 `ask`.
- 새 LLM 리뷰·통합 시험·상시 eval 없음.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검증한 것과 못 한 것 / 스스로 정한 선택 / 안내 문구 원문 / 남은 일. 상세는 `tasks/SAR-MEMORY-001-WEB/qa/report.md`.
