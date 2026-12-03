---
id: handover-dev
title: SAR-ORCA-INSTALL-ERR-001-DEV — orca install의 node.exe 덮어쓰기 실패·오류 은폐 수정
status: draft
updated: 2026-12-03
owner: dev
summary: orca install의 node.exe 덮어쓰기 실패·오류 은폐 수정
key: SAR-ORCA-INSTALL-ERR-001-DEV
role: dev
goal: orca install의 node.exe 덮어쓰기 실패·오류 은폐 수정
base: 2b979c9296981715f525739934cf6f09ad38f628
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-ORCA-INSTALL-ERR-001-DEV — orca install의 node.exe 덮어쓰기 실패·오류 은폐 수정

현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-03
- From / To: lead(coor) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/src/orca-host.ts` `install`과 `orca.ts` 오류 문구 처리의 수정, 시험, adapters README의 Orca 재설치 절차.
- 추가 승인이 필요한 행위: 새 의존성, 운영 배포, 설치 묶음 재게시.

## 현재 상황과 확인 근거(lead가 이 PC에서 확인)

- 쿠어 PC에서 `node dist\plugin.js orca install <연결 폴더> --bot 쿠어`(시스템 node v24.13.0)를 실행하면 `failed. KnowsLink Orca install failed.` 한 줄만 나오고 exit 1이다.
  - 이때 기존 watch는 이미 멈춘 뒤다. 설치 폴더 dist와 defaults.json은 바뀌지 않는다.
- 설치본 `%LOCALAPPDATA%\KnowsLink\orca
ode.exe`는 v22.22.2(87,074,816 bytes)이고, 시스템 node(89,953,280 bytes)와 크기가 다르다.
  - 그래서 `install`이 `copyFile(process.execPath, node)`로 덮어쓰려 한다.
  - 봇 MCP가 그 node.exe를 쓰고 있어 복사가 실패한 것으로 본다. 오류 원인은 `orca.ts` 385행 근처의 허용 목록 밖이라 숨겨진다.
- 우회: 설치본 node.exe로 install을 실행한다(쿠어에게 안내함).

## 해야 할 일과 파일 소유권

- [ ] 오류 순서를 고친다. 덮어쓸 수 없는 파일을 미리 검사하거나 복사를 먼저 해서, 실패해도 기존 watch가 멈춘 채로 남지 않게 한다. 실패하면 이전 watch를 다시 띄우는 방법도 된다.
- [ ] node.exe가 사용 중이면 덮어쓰지 않는다. 기존 설치본 node 버전이 engines(>=22.22.2 <23)를 만족하면 그대로 두고, 아니면 사용 중이라는 이유와 해결법을 알리고 중단한다.
- [ ] 실패 원인을 비밀·경로 값 없이 짧은 코드로 출력한다(예: `node_in_use`, `copy_failed`). 다른 플러그인 명령의 출력 규약을 따른다.
- [ ] 시험: 사용 중인 node.exe(복사 실패를 흉내 냄), 같은 node, 다른 node, 실패 뒤 watch 상태.
- [ ] README Orca 재설치 절차(설치본 node로 실행), qa 보고(40줄 안), lint 통과.

## 완료 보고

`fullops done` 출력 한 줄을 worker_done 본문으로.
