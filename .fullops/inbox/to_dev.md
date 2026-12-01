---
id: handover-dev
title: SAR-REMOTE-ROTATE-001-DEV — 원격 연결이 있는 에이전트의 로컬 키 교체가 원격 연결과 에이전트를 철회하지 않게 한다
status: draft
updated: 2026-12-01
owner: dev
summary: 원격 연결이 있는 에이전트의 로컬 키 교체가 원격 연결과 에이전트를 철회하지 않게 한다
key: SAR-REMOTE-ROTATE-001-DEV
role: dev
goal: 원격 연결이 있는 에이전트의 로컬 키 교체가 원격 연결과 에이전트를 철회하지 않게 한다
base: 81a662594eecd6ff70114e83b4f6fd498d3b57a1
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-REMOTE-ROTATE-001-DEV — 원격 연결이 있는 에이전트의 로컬 키 교체가 원격 연결과 에이전트를 철회하지 않게 한다


현재 과제는 이 역할 인박스에서 관리한다. 끝나면 완료 보고를 채우고 `fullops done`으로 보존한 뒤 `worker_done`을 한 번 보낸다(2.4.0: `done`은 역할 브랜치를 push하지 않는다. 원격 반영은 lead의 merge가 한다).

- 작성일: 2026-12-01
- From / To: lead(coor) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: internal/relay 코드·테스트·관련 문서 수정, 역할 브랜치 커밋. 추가 승인이 필요한 행위: 운영 접근·배포, DB 스키마 변경, 키 교체 의미를 넘는 제품 규칙 변경(예: 교체를 막거나 원격 연결을 함께 끊는 정책)
- 상위 의도: `docs/planning/intents/SAR-WEB-ASTRYX-001.md` 순서 4(새 UI가 옮길 '내 에이전트' 동작을 먼저 고친다)
- 담당 / 브랜치: dev 워크트리 / `fullops/dev`. 병합 책임자 lead, 기본 브랜치 main

## 현재 상황과 확인 근거

- 기준 main `81a66259`(코드는 c803764c와 같음).
- 웹 '연결·키 관리'에서 로컬 연결 코드를 `mode=rotate`로 완료하면(`internal/relay/connections.go:182`, `:262` 부근) 기존 키를 모두 철회한다. 이때 같은 에이전트의 원격(MCP) 키·install까지 폐기되어 sweep이 에이전트 자체를 철회한다. 출처: `.fullops/tasks/SAR-AGENT-REATTACH-001-DEV/qa/report.md` `남은 위험`. 이어 쓰기 변경 전부터 있던 동작이다.
- 화면 문구: `member_pages.go:58` "키 교체 (완료하면 기존 키가 모두 철회됨)", 영문 `i18n_en_member.go:54`.

## 적용 기준과 예외

- `.fullops/guide/rules/common/README.md`와 연결된 코딩·테스트·보안 규칙. 예외 없음. 기존 인증·철회 경계를 약하게 하지 않는다.

## 먼저 읽을 문서

- `.fullops/guide/roles/dev.md`
- `.fullops/tasks/SAR-AGENT-REATTACH-001-DEV/qa/report.md`(이어 쓰기에서 원격·로컬 자격 이동 규칙과 테스트)
- `internal/relay/connections.go`, `remote_auth.go`, sweep 경로, `reattach_test.go`

## 해야 할 일과 파일 소유권

- [ ] 원인 확인: rotate 완료가 원격 키·install을 지우는 지점과 sweep이 에이전트를 철회하는 조건을 찾는다.
- [ ] 수정: 로컬 키 교체(rotate)는 그 에이전트의 로컬 서명 키만 바꾼다. 원격 install·access/refresh 토큰·grant·routine·에이전트 ID는 그대로 산다. 옛 로컬 키 서명은 거부된다.
- [ ] 원격만 있는 에이전트(로컬 키 없음)에 rotate가 들어오면 원격 연결을 끊지 않는 쪽으로 정한다(새 로컬 키 추가로 처리하거나 거절하고 안내 — 추천안을 고르고 보고에 이유).
- [ ] 화면 문구 ko·en을 실제 동작에 맞춘다("기존 로컬 키가 철회됨, 원격 연결은 유지" 취지).
- [ ] 표적 테스트: 원격+로컬 에이전트 rotate 뒤 에이전트·원격 토큰·grant 유지, 옛 로컬 키 `invalid_auth`, sweep 뒤에도 에이전트 live. 로컬만 있는 에이전트의 기존 rotate 동작 회귀.
- [ ] 관련 설계 문서(D05/D07 해당 절)가 있으면 실제 동작에 맞춘다.
- 예상 규모: Go 100~250줄(테스트 포함). 파일: `internal/relay/` 안.

## 완료 기준과 검증

- `go test ./internal/relay/` 통과, 새 표적 테스트 이름과 PASS 줄을 보고에 붙인다(최대 5줄).
- `fullops lint --from 81a66259` 통과(cwd: dev 워크트리 루트).
- 다시 돌릴 인접 흐름: 이어 쓰기(`reattach_test.go`), 원격 동의·토큰 갱신(`remote_test.go`).
- 증거: `.fullops/tasks/SAR-REMOTE-ROTATE-001-DEV/qa/report.md`(front matter 필수). 로그는 `.fullops/local/`.
- 병합 전 독립 보안 리뷰 1회(lead가 배정). 리뷰 포인트: 옛 로컬 키 확실 철회, 원격 자격의 오용 경로 없음.

### UI 작업의 디자인 기준과 검증

해당 없음. 기존 템플릿의 문구 한 줄만 바꾼다. 화면 구조·스타일 변경 없음.

### 운영 배포 작업

해당 없음. 배포는 별도 묶음 승인으로 한다.

#### 배포 뒤 확인

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay | 배포본 | 해당 없음(이 과제는 배포하지 않음) | - |

## 갱신할 산출물

없음(설계 문서에 rotate 동작이 적혀 있으면 그 절만 맞춘다).

## 기대 산출물

- `internal/relay/` 코드·테스트, `tasks/SAR-REMOTE-ROTATE-001-DEV/qa/report.md`.

## 제약·협업·후속

- 범위 밖: 웹 UI 전환(Astryx), MCP 동작 변경, DB 스키마.
- 병렬 하위 에이전트는 쓰지 않아도 된다(작은 버그). 쓰면 파일 소유권을 나눈다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일. 항목당 1~2줄, 상세는 qa/report.md. worker_done 본문은 `fullops done` 출력 한 줄 그대로.

- 브랜치 / SHA: `fullops/dev` / 37ba7084(구현 7b98604e + rekey 정리)
- 변경 이유: rotate가 원격 install 키까지 철회해 sweep이 에이전트를 철회했다. 이제 live 원격 install 키를 뺀 로컬 키만 철회하고 live grant 스냅샷을 새 키로 옮긴다.
- 검토 필요: 보안 리뷰 포인트 — 옛 로컬 키 철회, `remoteKids`가 live install만 남기는지, 원격 kid만 담은 grant가 넓어지지 않는지(`rotateLocal`).
- 검증한 것과 못 한 것: `TestRotateKeepsRemoteConnectionAndAgent` PASS, 수정 전 코드로는 FAIL 확인. relay 전체·lint(product-test 포함) 통과. 실제 Grok·운영 DB는 미확인.
- 스스로 정한 선택과 되돌리는 방법: 원격만 있는 에이전트 rotate는 로컬 키 추가로 처리. 로컬만 있는 에이전트도 rotate 뒤 live grant가 새 키로 이어짐(되돌리기: `rotateLocal`의 grant 교체 루프 삭제).
- 산출물·로그: `.fullops/tasks/SAR-REMOTE-ROTATE-001-DEV/qa/report.md`, `.fullops/local/SAR-REMOTE-ROTATE-001-gotest.log`
- 남은 일: lead 배정 보안 리뷰 1회, 배포는 별도 묶음.

