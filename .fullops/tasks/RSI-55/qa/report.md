---
title: RSI-55 검증 보고
status: draft
updated: 2026-12-10
owner: ops
tasks: [RSI-55]
summary: Linux에서 공백 든 폴더의 orca watch를 /proc cmdline으로 찾기
---

# RSI-55 검증 보고

## 결과

- 대상 커밋: 8589cad2 (base d5914e70). 바꾼 파일: `adapters/src/orca-host.ts`, `adapters/src/orca-watch-proc.test.ts`(새), `adapters/run-tests.mjs`(새 시험 등록).
- Linux `watchFolders`·`processInfo`는 `/proc/<pid>/cmdline`을 읽는다. `watchFolders`는 `/proc`를 읽을 수 없을 때, `processInfo`는 해당 pid의 cmdline을 읽을 수 없을 때만 `ps`를 쓴다. Windows 경로는 바꾸지 않았다.
- `processInfo`도 바꾼 이유: `ps` 줄을 공백으로 자르면 공백 든 node 경로의 watch가 node가 아닌 것으로 판정돼 live lock이 stale로 보인다.

## 시험 (Windows, Node 22.22.2)

```
npm run check  -> format·lint·typecheck 통과
npm test       -> all 17 test files passed
--- ok dist/orca-watch-proc.test.js : orca watch /proc: ok
--- ok dist/orca.test.js
```

## 실제 Linux 확인 (Docker `node:22`, v22.23.5, `--rm --network none`)

공백 든 폴더로 가짜 watch 프로세스 1개를 띄우고 빌드한 `dist/orca-host.js`를 호출했다.

```
watchFolders() -> ["/tmp/my agents/agent one"]
isWatch(processInfo(pid)) -> true
dist/orca-watch-proc.test.js -> orca watch /proc: ok
```

확인하지 못한 것: systemd 서비스로 설치한 실제 Orca watch, 다른 사용자 소유 pid의 권한 거부(고정값은 EISDIR·ENOENT로 대신).
