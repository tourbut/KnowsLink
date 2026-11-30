---
id: handover-dev
title: "SAR-README-MCP-ONLY-001-DEV — README와 웹 안내 문구를 원격 MCP 중심으로 간결하게, 로컬 설치는 docs로 옮겨 이전 방식 표시"
status: draft
updated: 2026-12-01
owner: dev
summary: "README와 웹 안내 문구를 원격 MCP 중심으로 간결하게, 로컬 설치는 docs로 옮겨 이전 방식 표시"
key: SAR-README-MCP-ONLY-001-DEV
role: dev
goal: "README와 웹 안내 문구를 원격 MCP 중심으로 간결하게, 로컬 설치는 docs로 옮겨 이전 방식 표시"
base: 4c27536af3591ef94ea83633999c6ee065c16ef6
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-README-MCP-ONLY-001-DEV — README와 웹 안내 문구를 원격 MCP 중심으로 간결하게, 로컬 설치는 docs로 옮겨 이전 방식 표시

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채우고 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-01
- From / To: coor(lead) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위:
  - 주인 결정(쿠어 msg_4cdec5f2e96e, msg_8fb08eaf0a84, msg_711e2a1547d0)이다. KnowsLink는 앞으로 MCP로만 서비스한다.
  - 운영 배포는 따로 묻는다.
  - 되돌릴 수 있는 결정은 추천안으로 정한다. `fullops done`을 실행해도 된다.
- 추가 승인이 필요한 행위:
  - 문서 파일 삭제
  - 화면 구조의 큰 변경. 별도 Astryx UI 전환(intent SAR-WEB-ASTRYX-001)이 맡는다.
  - 기능 제거(엔드포인트, CLI 코드 삭제)
- 상위 의도: 없음

## 현재 상황과 확인 근거

- README 개편(SAR-README-REVAMP-001-DEV)은 병합됐다. README는 개요, 사용법, MCP 연동(원격·로컬)만 남겼고, 호스트 설치 원문은 `docs/hosts.md`에 있다.
- 기존 에이전트 이어 쓰기(SAR-AGENT-REATTACH-001-DEV)도 병합됐다. 원격 동의 화면의 기본값은 '새 에이전트'이고, 이어 쓰기를 고르면 경고가 나온다. '내 에이전트'는 연결 방식과 마지막 사용 시각을 보인다.
- 주인 결정은 두 가지다.
  - MCP로만 서비스한다. 기본은 원격 MCP다: `https://link.knowslog.com/mcp`, Remote HTTPS, Google 로그인과 동의.
  - 웹 문구는 간결하게 한다. 화면 구조는 크게 바꾸지 않는다. 이 과제의 문구가 Astryx UI 전환 때 새 UI 문구의 원본이 된다.

## 적용 기준과 예외

- README(`README.md`, `README.en.md`)
  - 설치·연결 방법에는 MCP 연동만 둔다. 원격이 기본이다.
  - Orca 봇처럼 지금 쓰는 로컬 stdio MCP는 "MCP 로컬 연결"로 짧게 남겨도 된다. 이것도 MCP다. 남길지 여부와 근거를 적는다.
  - 다음은 `docs/hosts.md`로 옮긴다. 이미 있으면 표시만 한다. 각 절 머리에 "이전 방식(지원 종료 예정)"을 붙인다.
    - 로컬 설치 스크립트
    - CLI(`plugin.js` 등)
    - Claude Code·Codex 자동 설정 명령
    - 플러그인·번들 설치
    - Grok Bot 로컬 설치
  - 정보는 지우지 않는다.
- 웹 문구(ko·en 모두)
  - 대상 화면:
    - 랜딩
    - 로그인·재인증
    - 동의 화면(원격·로컬)
    - '내 에이전트': 어디에서 사용할까요, 연결 상태, 사전 승인, Grok Bot 도착 알림
    - 친구·대화
  - 문장은 한두 줄로 쓴다. 같은 말을 반복하지 않는다. 내부 용어(D번호, 과제 키, 개발 용어)는 뺀다.
  - '어디에서 사용할까요'는 MCP 연동 중심으로 줄인다. 원격 주소 복사와 연결 순서를 보인다. 로컬 설치·CLI·자동 설정 안내는 웹에서 빼거나 `docs/hosts.md` '이전 방식' 링크 하나로 줄인다. 어느 쪽으로 했는지와 근거를 적는다.
  - 보안 안내는 짧게라도 남긴다: 재인증, 지문 확인, 받은 본문은 신뢰하지 않음, 이어 쓰기 경고.
  - 화면 구조, 컴포넌트, 스타일은 바꾸지 않는다. 템플릿의 문구와 i18n 문자열만 고친다.
  - 운영 코드가 README 앵커(`<a id>`)를 가리키면 링크를 `docs/hosts.md`나 README 새 절로 고친다. 필요 없어진 README 앵커는 정리해도 된다.
- 제안(코드 변경 없음, 보고에만): Orca 봇을 원격 MCP로 옮길 때 도착 알림을 받는 방안을 추천안 하나와 대안으로 적는다. 비교 기준은 로컬 watch 유지, routine webhook 방식, Events poll 등이다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`
- `README.md`, `README.en.md`, `docs/hosts.md`, `adapters/README.md`
- `internal/relay/human_pages.go`, `landing_pages.go`, `i18n_en_*.go`와 템플릿

## 해야 할 일과 파일 소유권

- [ ] README 두 개를 MCP 전용으로 고치고, 옮긴 절에 '이전 방식' 표시를 붙인다.
- [ ] 웹 문구를 간결하게 고친다(ko·en).
- [ ] 저장소 안 링크 검사 결과 0건(`.devtools/linkcheck.py` 등 기존 방법)
- [ ] 화면 테스트가 문구를 단언하면 함께 고친다.

## 완료 기준과 검증

- `fullops lint --from <base>` 통과
- `tasks/SAR-README-MCP-ONLY-001-DEV/qa/report.md`에 다음을 적는다.
  - 바꾸기 전과 후의 주요 문구 8~12개(ko, en 일부)
  - 옮긴 절 목록
  - 링크 검사 결과
  - Orca 원격 전환 시 도착 알림 제안

### UI 작업의 디자인 기준과 검증

- 문구만 바꾼다. designer 검수는 배정하지 않는다.

## 갱신할 산출물

- README 두 개, `docs/hosts.md`, 웹 템플릿과 i18n

## 기대 산출물

- 문서, 문구, qa 보고

## 제약·협업·후속

- 범위 밖:
  - Astryx 전환
  - 원격 키 교체(SAR-REMOTE-ROTATE-001-DEV)
  - Dots
- 하위 에이전트: README와 웹 문구는 파일이 겹치지 않으므로 나눠도 된다.

## 완료 보고

`fullops done`을 실행하고 그 출력 한 줄을 worker_done 본문으로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.
