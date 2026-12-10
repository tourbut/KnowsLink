---
id: handover-ops
title: RSI-68 — plugin-release.md 5.2에 릴리스 노트 작성 규칙과 명령 더하기
status: draft
updated: 2026-12-10
owner: ops
summary: plugin-release.md 5.2에 릴리스 노트 작성 규칙과 명령 더하기
key: RSI-68
role: ops
goal: plugin-release.md 5.2에 릴리스 노트 작성 규칙과 명령 더하기
base: 0cc300bb581f99a77296cdaa0f324ac29f47800d
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-68 — plugin-release.md 5.2에 릴리스 노트 작성 규칙과 명령 더하기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `.fullops/docs/operations/plugin-release.md` 5.2절(약 143~160행)의 `--notes` 부분과 노트 작성 규칙 몇 줄. 추가 승인이 필요한 행위: 다른 절·릴리스 스크립트 변경, 이미 게시된 0.1.5~0.1.8 릴리스 노트 수정(외부 공개물 변경이라 하지 않는다), 플러그인 코드·버전 변경, 릴리스·운영 배포(모두 하지 않는다).
- 원천: RSI 레저 RSI-68. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`. 병합 책임자: coor / main.
- 배정 사유: 이 절차 문서를 쓰고 0.1.5~0.1.8 준비를 수행한 ops.

## 현재 상황과 확인 근거

- 5.2의 `gh release create … --notes "KnowsLink plugin $NEW. Install: docs/hosts.md"`(lead가 0.1.5~0.1.8에 그대로 썼다). 판에 담긴 항목은 과제 보고와 RSI 레저(`fullops rsi release`로 판·태그를 적는다)에 있다.

## 해야 할 일과 파일 소유권

- [x] 노트를 파일로 만들어 `--notes-file`로 넘기게 바꾼다. 노트 형식: 첫 줄 `KnowsLink plugin $NEW`, 담긴 항목마다 한 줄(사용자가 겪는 변화로, 과제 키는 괄호에), 끝 줄 설치 안내(`docs/hosts.md`).
- [x] 노트에 넣지 않을 것을 적는다: 비밀·토큰·내부 경로·워크트리 경로·사람 이름·이메일·서버 주소 외 내부 호스트.
- [x] 담긴 항목을 고르는 명령을 적는다: `git log --oneline plugin-v$OLD..$SHA`의 과제 키와 그 과제 보고 제목. 항목이 없으면(시험만 바뀐 판) 1절 규칙대로 애초에 릴리스하지 않는다는 점을 한 줄로 잇는다.
- [x] 노트 파일 위치는 `$OUT`(커밋 안 함)이다.
- [x] 문서 줄 순증은 최소로(바뀌는 줄만큼 기존 설명을 줄인다).

## 완료 기준과 검증

- 0.1.8 내용(RSI-63·RSI-64)으로 노트를 실제로 한 번 만들어 보고에 붙인다(게시하지 않는다).
- `fullops lint --from 0cc300bb581f99a77296cdaa0f324ac29f47800d` ERROR 0, `fullops rsi check RSI-68` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-68/qa/report.md --task RSI-68`로 시작한다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 이 과제는 릴리스 절차 문서만 바꾸고 플러그인 묶음은 바뀌지 않으므로 이 과제로 판을 내지 않는다.

## 갱신할 산출물

`.fullops/docs/operations/plugin-release.md`.

## 기대 산출물

`plugin-release.md` 5.2, `.fullops/tasks/RSI-68/qa/report.md`.

## 제약·협업·후속

- 범위 없는 파괴적 정리는 하지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-68/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치: `fullops/ops` (SHA는 `fullops done` 기록). 변경 이유: 릴리스 노트에 담긴 변화가 안 보여 5.2에 작성 규칙과 `--notes-file`을 더함.
- 검토 필요: 없음. 검증: 0.1.8 노트 실제 작성·`bash -n` 통과, 태그·게시는 실행 안 함.
- 선택·되돌리기·로그: [report.md](../tasks/RSI-68/qa/report.md). 남은 일: 없음.
