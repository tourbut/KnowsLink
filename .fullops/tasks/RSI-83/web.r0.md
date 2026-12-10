---
id: handover-web
title: RSI-83 — adapters 잠금 파일의 cross-spawn을 7.1.2로 올려 npm audit critical 경고 없애기
status: draft
updated: 2026-12-10
owner: web
summary: adapters 잠금 파일의 cross-spawn을 7.1.2로 올려 npm audit critical 경고 없애기
key: RSI-83
role: web
goal: adapters 잠금 파일의 cross-spawn을 7.1.2로 올려 npm audit critical 경고 없애기
base: 101f4a135260ac2cd0c2c89f4d57d0c3c6fa7626
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-83 — adapters 잠금 파일의 cross-spawn을 7.1.2로 올려 npm audit critical 경고 없애기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/package-lock.json`의 `node_modules/cross-spawn` 항목만(7.0.6 → 7.1.2, 기존 `^7.0.5` 범위 안). 추가 승인이 필요한 행위: `adapters/package.json` 변경, 다른 패키지 버전 변경(`npm update`·`npm audit fix` 전체 실행 금지), 시험 수정, 릴리스.
- 원천: RSI 레저 RSI-83(GHSA-ghv9-86vm-4v8m critical 외 2건, 범위 <7.1.1). 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/web` / `fullops/web`. 병합 책임자: coor / main.
- 배정 사유: adapters 의존성은 web. ops·web 모두 비어 있고 dev 인박스는 보류 과제 점유.

## 해야 할 일

- [x] `cd adapters; npm install cross-spawn@7.1.2 --package-lock-only --no-save` 같은 방법으로 잠금 파일의 그 항목만 바꾼다(방법은 자유, 결과 diff가 cross-spawn 항목뿐이어야 한다). `git diff --stat`에 package.json이 없어야 한다.
- [x] `npm ci` 뒤 `npm audit --omit=dev` 출력(전후)을 보고에 남긴다.
- [x] 배포 묶음 `dist/plugin.js`에 cross-spawn이 들지 않는지(들면 그 사실) 보고에 적는다.

## 완료 기준과 검증

- `npm audit --omit=dev` total 0(남으면 그 목록), `npm run check`·`npm test` 통과(Node 22.22.2), 잠금 파일 diff가 cross-spawn 항목뿐.
- `fullops lint --from 101f4a135260ac2cd0c2c89f4d57d0c3c6fa7626` ERROR 0, `fullops rsi check RSI-83` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-83/qa/report.md --task RSI-83`로 시작하고 끝낼 때 `--status review`를 붙인다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음.

## 갱신할 산출물

없음.

## 기대 산출물

`adapters/package-lock.json`, `.fullops/tasks/RSI-83/qa/report.md`.

## 제약·협업·후속

- 범위 없는 파괴적 정리는 하지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-83/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

### 결과

- 브랜치 / SHA: `fullops/web` / 5da03c28.
- 변경 이유: cross-spawn 7.0.6 critical(GHSA-ghv9-86vm-4v8m 외 2건) 해소. 잠금 파일 cross-spawn 항목 3줄만 변경, package.json 무변경.
- 검토 필요: 없음(범위 안 패치 버전, 의존성 동일).
- 검증: Node 22.22.2에서 `npm audit --omit=dev` 1 critical → 0, `npm run check`·`npm test`(27/27) 통과, lint ERROR 0, `fullops rsi check` 위반 0. 못 한 것: Windows 배치 spawn 실재현.
- 스스로 정한 선택: `npm install --no-save`가 잠금을 안 써 `npm update cross-spawn --package-lock-only` 사용. 되돌리기는 이 커밋 revert.
- 산출물: [qa/report.md](../tasks/RSI-83/qa/report.md). `dist/plugin.js`에 cross-spawn 없음.
- 남은 일: 없음.
