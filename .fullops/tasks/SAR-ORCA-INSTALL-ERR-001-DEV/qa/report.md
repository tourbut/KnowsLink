---
title: SAR-ORCA-INSTALL-ERR-001-DEV QA 보고
status: draft
updated: 2026-12-03
owner: dev
summary: orca install의 node.exe 덮어쓰기 실패·오류 은폐 수정 검증
---

# SAR-ORCA-INSTALL-ERR-001-DEV QA 보고

- base: 2b979c9296981715f525739934cf6f09ad38f628
- 테스트 레벨: lite (표적 테스트)

## 결정

- **node.exe 판정은 watch를 멈추기 전에 한다.** 같은 경로·같은 크기이거나, 설치본이 engines(`>=22.22.2 <23`)를 만족하면 복사하지 않는다. 쿠어 PC(설치본 v22.22.2, 시스템 v24.13.0)는 이제 node.exe를 건드리지 않고 설치가 끝난다.
- **복사 순서는 node.exe, plugin.js다.** 하나라도 실패하면 멈췄던 watch를 설치본 `node.exe plugin.js orca start`로 다시 띄운다. defaults.json과 Run 값은 실패 시 바뀌지 않는다. 재시작 자체의 실패는 원래 오류를 가리지 않게 무시한다.
- **오류 코드:** `node_in_use`(node.exe가 EBUSY·EPERM), `copy_failed`(그 밖). `orca.ts` 허용 목록에 더해 stderr에 `<코드>. ...` 형식으로 나간다. 경로·비밀은 없다. `node_in_use`에는 해결법(설치본 node로 실행, 또는 봇을 끈 뒤 재실행) 한 줄을 붙였다. 되돌리는 법: 문구는 `orca.ts` `orcaMain` catch의 한 분기다.
- README Orca 고정 설치 절에 재설치 절차(설치본 node로 실행)와 두 코드를 적었다.

## 검증

- `npm test`(adapters): 전부 PASS.
- `orca.test.ts` 5b 새 표적:
  - `engineOk`: v22.22.2·v22.23.0 수용, v22.21.9·v24.13.0·빈 값 거부.
  - `nodeNeedsCopy`: 설치본 없음 → 복사, 같은 경로 → 안 함, 같은 크기 → 버전과 무관하게 안 함, 크기 다르고 v22.22.2 → 안 함, v22.1.0 → 복사.
  - `replaceFiles`: 정상 복사 시 재시작 0회, 대상 폴더 없음 → `copy_failed`와 재시작 1회.
  - Windows 실제 재현: node.exe 사본을 실행해 둔 채 덮어쓰기 → `node_in_use`, 재시작 호출 확인.
- `eslint`, `prettier --check` 변경 파일 통과.
- 확인하지 않은 것: 실제 `orca install` 전 과정(reg.exe·연결 폴더 필요)과 쿠어 PC 재실행은 lead가 확인한다. 방금 kill한 watch의 node.exe 핸들이 늦게 풀려 일시적으로 `node_in_use`가 날 수 있다(engines를 만족하는 설치본이면 복사 자체가 없어 해당 없음).
