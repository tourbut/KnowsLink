---
id: handover-web
title: RSI-86 — adapters dev 도구 eslint 10.16.0·typescript-eslint 8.75.0으로 올려 npm audit moderate 9건 닫기
status: draft
updated: 2026-12-10
owner: web
summary: adapters dev 도구 eslint 10.16.0·typescript-eslint 8.75.0으로 올려 npm audit moderate 9건 닫기
key: RSI-86
role: web
goal: adapters dev 도구 eslint 10.16.0·typescript-eslint 8.75.0으로 올려 npm audit moderate 9건 닫기
base: b3da24266bc70e4ca53f4b8b04ad91bde47954fa
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-86 — adapters dev 도구 eslint 10.16.0·typescript-eslint 8.75.0으로 올려 npm audit moderate 9건 닫기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/package.json`의 devDependencies `eslint`(10.12.0 → 10.16.0)·`typescript-eslint`(8.71.0 → 8.75.0)와 그에 따른 `adapters/package-lock.json`. 추가 승인이 필요한 행위: 다른 의존성 판 변경(`npm update`·`npm audit fix` 전체 금지), eslint 설정·규칙 변경, 새 lint 오류를 고치려는 소스 변경(나오면 멈추고 목록을 보고), 시험 수정.
- 사람 승인: lint 도구(CI) 판 변경이라 lead가 완료 SHA로 결정 카드를 열고 승인 뒤 병합한다. worker는 보고까지 한다.
- 원천: RSI 레저 RSI-86. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/web` / `fullops/web`. 병합 책임자: coor / main.

## 해야 할 일

- [ ] 두 판을 올리고 `npm install`로 잠금 파일 갱신. `git diff adapters/package.json`에 두 줄 외 변경이 없는지 확인.
- [ ] `npm audit`(전체) 전후 출력을 보고에 남긴다. 목표 `found 0 vulnerabilities`, 남으면 목록.

## 완료 기준과 검증

- `npm run check`·`npm test` 통과(Node 22.22.2), 새 lint 오류 0.
- `fullops lint --from b3da24266bc70e4ca53f4b8b04ad91bde47954fa` ERROR 0, `fullops rsi check RSI-86` 결과.
- 증거: `fullops doc stamp --path tasks/RSI-86/qa/report.md --task RSI-86`로 시작하고 끝낼 때 `--status review`를 붙인다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

없음.

## 기대 산출물

`adapters/package.json`, `adapters/package-lock.json`, `.fullops/tasks/RSI-86/qa/report.md`.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 범위 없는 파괴적 정리는 하지 않는다.

## 완료 보고

- 브랜치 / SHA: `fullops/web` / 477c6ed9 (+ 보고 갱신 커밋).
- 변경 이유: `adapters` dev 도구 `eslint` 10.12.0 → 10.16.0, `typescript-eslint` 8.71.0 → 8.75.0. minimatch 계열 moderate 9건이 0건이 됐다.
- 검토 필요: lint 도구(CI) 판 변경이라 lead 결정 카드 승인 뒤 병합.
- 검증한 것: Node 22.22.2에서 `npm run check`·`npm test`(27 파일) 통과, `npm audit` 0건, `fullops lint` ERROR 0, `fullops rsi check RSI-86` 위반 0. 못 한 것: CI 실행.
- 스스로 정한 선택: 시스템 node 24라 `D:/workspace/KnowsLink/.devtools/node-v22.22.2-win-x64`를 PATH 앞에 두고 실행. 되돌리기: 커밋 revert.
- DEP-001: `adapters/package.json`·lock만 변경. 감사 취약점 해소가 필요 이유이고, dev lint 도구라 표준 라이브러리 대안은 없다. lock의 하위 의존 변경 목록은 보고서에 있다.
- 산출물: [tasks/RSI-86/qa/report.md](../tasks/RSI-86/qa/report.md).
- 남은 일: 없음.
