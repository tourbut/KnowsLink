---
id: handover-ops
title: RSI-88 — 설치기가 내려받는 Node 런타임을 22.22.2에서 보안 판 22.24.0으로 올리기
status: draft
updated: 2026-12-10
owner: ops
summary: 설치기가 내려받는 Node 런타임을 22.22.2에서 보안 판 22.24.0으로 올리기
key: RSI-88
role: ops
goal: 설치기가 내려받는 Node 런타임을 22.22.2에서 보안 판 22.24.0으로 올리기
base: b3da24266bc70e4ca53f4b8b04ad91bde47954fa
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-88 — 설치기가 내려받는 Node 런타임을 22.22.2에서 보안 판 22.24.0으로 올리기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `scripts/autosetup/knowslink-setup.ps1`(`$NodeVersion`·`$NodeSums`), `scripts/autosetup/knowslink-setup.sh`(`NODE_VERSION`·해시), `scripts/install_bot_mcp.sh`(`VERSION`·sum)의 판과 해시만. 추가 승인이 필요한 행위: engines 하한(`adapters/package.json`, `scripts/package_plugin.py`) 변경, 시스템 node 선택 규칙 변경, 기존 시험 수정, 릴리스(다음 플러그인 판에 lead가 묶는다).
- 원천: RSI 레저 RSI-88. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`. 병합 책임자: coor / main.

## 해야 할 일

- [ ] 세 설치기의 판을 22.24.0으로, 해시를 `https://nodejs.org/dist/v22.24.0/SHASUMS256.txt`의 해당 파일(각 설치기가 실제로 받는 압축 형식·아키텍처) 64자 전체로 바꾼다. 받은 SHASUMS256.txt 줄을 보고에 그대로 붙인다.
- [ ] 바꾼 URL마다 실제로 내려받아 sha256이 맞는지 한 번씩 확인한다(받은 파일은 `.fullops/local/` 아래에 두고 끝나면 지운다).

## 완료 기준과 검증

- `git grep -n '22\.22\.2' -- scripts` 결과가 engines 하한 등 의도한 곳만 남는지 보고한다.
- 기존 autosetup 시험(`test_linux_fresh.py` 등)과 `fullops lint --from b3da24266bc70e4ca53f4b8b04ad91bde47954fa` ERROR 0, `fullops rsi check RSI-88` 결과.
- 증거: `fullops doc stamp --path tasks/RSI-88/qa/report.md --task RSI-88`로 시작하고 끝낼 때 `--status review`를 붙인다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

없음.

## 기대 산출물

세 설치기 파일, `.fullops/tasks/RSI-88/qa/report.md`.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 범위 없는 파괴적 정리는 하지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-88/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.
