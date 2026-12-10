---
title: RSI-78 검증 보고
status: review
updated: 2026-12-10
owner: web
tasks: [RSI-78]
summary: Windows knowslink_status의 ACL 검사 비용을 줄여 inbox.test 부하 실패 없애기(보안 경계 유지)
---

# RSI-78 검증 보고

## 변경

- `adapters/src/private-files.ts`
  - `windowsACL(paths, create)`: 경로 여러 개를 PowerShell 한 번으로 차례로 검사한다. 판정 스크립트(소유자=현재 SID, Allow 규칙은 현재 SID·SYSTEM·Administrators만)는 그대로이고, 경로마다 try/catch로 실패한 첫 경로의 순번을 stdout에 쓰고 끝낸다. 실패하면 그 경로로 `PrivateFolderError`를 던진다(순번을 못 읽으면 첫 경로).
  - 새 `privatePaths([[path, directory], ...])`: 경로를 차례로 lstat·모양 검사하고, Windows에서는 ACL 검사가 필요한 경로를 모아 한 번에 검사한다. 앞 경로의 ACL 실패가 뒤 경로의 lstat 오류보다 먼저 던져져, 하나씩 검사할 때와 같은 경로·같은 오류로 실패한다. `privatePath`는 이것의 한 경로 형태다.
  - 같은 프로세스 안 재검사 생략: ACL 검사를 통과한 경로를 `(directory, dev, ino, size, mtimeNs, ctimeNs, birthtimeNs)` 키로 기억하고, 다음 검사에서 키가 같으면 PowerShell을 띄우지 않는다. 키는 검사 전에 읽으므로 검사 중·후의 변경은 더 늦은 ctime을 받아 키가 어긋난다. 기억은 256개를 넘으면 비운다.
  - 비Windows: 모드·uid 검사는 그대로다(bigint lstat 값을 Number로 바꿔 비교).
- `adapters/src/text.ts` `memberTransport`: 세 경로를 `privatePaths` 한 번으로 넘긴다.
- 새 시험 `adapters/src/private-recheck.test.ts`, `adapters/run-tests.mjs` 목록에 `private-recheck` 한 줄. 기존 시험은 바꾸지 않았다.

## 캐시를 넣은 근거

- PowerShell 한 번만으로는 status ACL 검사가 약 480ms로 300ms 목표에 못 미쳤다.
- NTFS에서 ACL만 바꿔도 ctime이 바뀌는지 먼저 확인했다: 파일·폴더에 `icacls /grant *S-1-1-0:R` → 둘 다 ctimeNs 증가(크기·mtime 그대로). 폴더에 `(OI)(CI)` 상속 부여 → 자식 파일 ctimeNs도 증가.
- 표적 시험이 이를 증명한다(아래). 키에서 `ctimeNs`를 뺀 dist로 새 시험을 돌리면 `Missing expected rejection`으로 실패했다(변이 확인, 원복함).

## 검증

- 새 시험(Windows, 임시 폴더, 끝나면 지움): status 경로(`configuredMemberTransport`)를 두 번 통과시킨 뒤
  - `private.pem`에 Everyone 읽기 부여(크기·mtime 같음 단언) → status와 `privatePath`가 `private.pem` 경로의 `PrivateFolderError`로 거절, 권한을 지우면 다시 통과.
  - 폴더에 BUILTIN\Users 읽기 부여 → status와 `privatePath(folder, true)`가 폴더 경로로 거절, 지우면 통과.
  - 폴더에 Everyone `(OI)` 부여 → status 거절, 파일을 직접 건드리지 않은 `agent.json`도 상속 권한으로 거절.
  - 비Windows는 `skip: Windows ACL recheck runs on Windows only`를 출력하고 끝난다.
- status ACL 시간(Node 22.22.2, `node .devtools/rsi78/measure.mjs adapters/dist`: 시험과 같은 고정 장치 폴더에 `memberTransport` 7회):
  - 변경 전: `1863 1832 1460 1531 1558 1506 1578`ms, 중앙값 1558ms.
  - 변경 후 3회 실행: 첫 호출 482·470·494ms, 이후 호출 1~2ms(중앙값 1ms). 첫 호출은 PowerShell 시작 비용이라 300ms 아래로 내릴 수 없고, 실제 MCP 서버에서는 자동 수신 시작이 먼저 검사하므로 `knowslink_status`는 이후 호출(약 1ms)에 해당한다.
- `dist/inbox.test.js` 20개 동시 실행 2회(`node .devtools/rsi78/stress.mjs dist/inbox.test.js 20`): 0/20, 0/20 실패(이전 RSI 측정 40/40).
- `cd adapters; npm run check` 통과, `npm test` 27개 파일 전부 ok(Node 22.22.2, `.devtools/node-v22.22.2-win-x64`).
- 못 한 것: 비Windows에서 실행하지 않았다(변경은 bigint→Number 변환뿐). 변경 전 코드의 20개 동시 실행은 이 기계에서 다시 돌리지 않고 RSI 측정값을 인용했다.

## 되돌리기

- 캐시만 빼려면 `privatePaths`의 `passedACL.get(path) !== key` 조건을 없애 늘 검사하게 하면 된다(PowerShell 1회 묶음은 남는다). 전체는 이 커밋을 revert한다.
