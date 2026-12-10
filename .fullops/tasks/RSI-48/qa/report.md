---
title: RSI-48 검증 보고
status: draft
updated: 2026-12-10
owner: ops
tasks: [RSI-48]
summary: Orca 설치 경로에 공백이 있을 때 bot tools add 명령줄이 깨지지 않게 확인·수정
---

# RSI-48 검증 보고

## 병합 전 확인

기존 시험 `adapters/src/orca.test.ts`의 단언 1개를 바꿨다. 사람 승인은 lead가 연 결정 D115이며 **승인 전 병합하지 않는다**(거절되면 형식 유지안으로 재작업). `fullops rsi check RSI-48`은 이 변경 때문에 위반 1건을 낸다.

```text
RSI-48 검사(86b614a10a24..9a7caebe31f0): 위반 1건
- 기존 시험 변경(M): adapters/src/orca.test.ts(시험은 더하기만 한다)
```

전후(`C:\Program Files\K` 사례의 기대 문자열, `<n>`=node 경로, `<p>`=plugin.js 경로):

```text
전  orca bot tools add '"<n>" "<p>"' --name knowslink
후  orca bot tools add "'<n>' '<p>'" --name knowslink
```

## Orca 파싱 규칙 근거

Orca 1.4.301(`orca --version`), `%LOCALAPPDATA%\Programs\orca\resources\`. 읽기만 했고 사용자 봇에 `tools add`를 실행하지 않았다.

- CLI `app.asar.unpacked/out/cli/bots/bot-tools.js`: `--source` 문자열을 그대로 `bots.tools.add` RPC로 보낸다.
- 앱 `app.asar` → `out/main/chunks/main-lazy-misc-BYs75Bn1.js`(`bots.tools.add`) → `main-lazy-integrations-WoXbnH5p.js`의 `f5`:

  ```js
  let o=u.jd(i,t===`win32`?`literal`:`escape`);if(!o.ok||o.spans.some(e=>e.divergesFromShell)||/[\r\n]/.test(i))throw ...
  ```

- 분리 함수 `u.jd`: `app.asar.unpacked/out/main/chunks/node-scanner-startup-DKa4ec9I.js`의 `Kt`. `'`·`"`가 따옴표이고, 따옴표 밖 공백에서 나눈다. win32는 백슬래시가 글자 그대로다. 따옴표 밖 `;&|<>` 등과 큰따옴표 안 `$(`·백틱은 거부한다.

## 발견

| 입력 | 수정 전 | 원인 |
|---|---|---|
| 공백 경로, pwsh 7.7·bash | 정상 | |
| 공백 경로, Windows PowerShell 5.1 | 인자가 `C:\Program` / `Files\...`로 쪼개짐 | 5.1은 네이티브 인자의 큰따옴표를 버린다 |
| `O'Brien` 경로 | 두 경로가 한 토큰 | `'`를 따옴표로 읽는다 |
| 공백 없는 `A&B` 경로 | Orca가 거부 | 따옴표 밖 `&` |

## 수정 후 실측

`toolsAdd` 출력 줄의 `orca bot tools add`만 argv 출력 스크립트로 바꿔 각 셸에서 실행하고, 받은 인자를 설치된 Orca의 `Kt`로 나눠 node·plugin.js 경로와 비교했다. `bash`는 Git Bash다.

```text
C:\K\orca pwsh=ok ps5.1=ok bash=ok cmd=ok
C:\Users\Hong Gil\K pwsh=ok ps5.1=ok bash=ok cmd=ok
C:\Users\A&B\K pwsh=ok ps5.1=ok bash=ok cmd=ok
C:\Users\Hong O'Brien\K pwsh=ok ps5.1=BROKEN bash=BROKEN cmd=BROKEN
C:\Users\A$B C\K pwsh=ok ps5.1=BROKEN bash=ok cmd=BROKEN
```

## 시험

`cd adapters; npm test`(Node 24.13.0. `package.json` engines는 22.x라 22에서는 돌리지 않았다):

```text
--- ok dist/orca-tools-add.test.js (0s)
--- ok dist/orca.test.js (7s)
all 15 test files passed
```

새 시험 `adapters/src/orca-tools-add.test.ts`는 Orca 분리 규칙을 옮긴 함수로 공백 없음·공백·`'`·`'`+공백·`&`·`$` 경로를 win32·linux 셸 형식에서 확인한다. `run-tests.mjs` 목록에 더했다.

`fullops lint --from 9550d4ebde973b876e45d8fb70728457fe6520a8`:

```text
통과: head 9a7caebe31f0 / ERROR 0 / WARNING 2 / 실행 불가 0
```

WARNING은 SIZE-001(`orca-host.ts` 435줄, 이전 431)과 LINT-002(product-test 156초)다.

## 남은 한계

- 경로에 `'`가 있으면 PowerShell 7(Linux는 sh)에서만 맞다. `$`가 있으면 PowerShell 7과 Git Bash에서 맞다. Windows PowerShell 5.1·cmd는 이 두 경우를 처리하지 못한다.
- 봇 채팅이 실제로 어느 셸로 명령을 실행하는지는 확인하지 않았다. 실제 `orca bot tools add`와 Linux 실기기 실행도 하지 않았다.
