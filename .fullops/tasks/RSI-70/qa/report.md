---
title: RSI-70 검증 보고
status: review
updated: 2026-12-10
owner: ops
tasks: [RSI-70]
summary: orca-host.ts를 watch 감지와 watch 수명 관리로 나누기(동작 무변경)
---

# RSI-70 검증 보고

## 변경

커밋 `b1877d46`. `adapters/src/orca-host.ts`(538줄)를 두 파일로 나눴다.

| 파일 | 줄 수 | 내용 |
| --- | --- | --- |
| `adapters/src/orca-watch.ts`(새 파일) | 213 | watch 감지: 프로세스 조회, 폴더 판정, 잠금 |
| `adapters/src/orca-host.ts` | 351 | watch 시작·정지, 설치, 자동 시작. 옮긴 공개 이름은 다시 내보낸다 |

- 옮긴 공개 이름: `ProcessInfo`, `processInfo`, `isWatch`, `watchFolder`, `watchFolders`, `sameAgentWatches`, `watchLock`, `liveWatch`, `claimWatch`, `releaseWatch`, `execAsync`.
- 옮긴 내부 이름: `runPs`, `procArgv`, `folderKey`, `watchesOther`, `WatchLock`, `quiet`.
- 공유 helper: `execAsync`·`quiet`는 `orca-watch.ts`에만 둔다. `argValue`·`flag`·`say`는 감지 쪽이 쓰지 않아 `orca-host.ts`에 그대로 둔다. `orca-watch.ts`는 `orca-host.ts`를 import하지 않으므로 순환이 없다.
- `orca.ts`와 기존 시험 파일은 바꾸지 않았다.

## 검증

Node 22.22.2, Windows. 로그는 이 워크트리의 `.devtools/rsi70/`(커밋하지 않음).

| 명령 | 결과 |
| --- | --- |
| 원본과 두 새 파일의 줄 비교 | 차이는 import·export 줄, 새 파일 머리 주석, `quiet`의 `export`뿐 |
| `npm run check` | exit 0 |
| `npm test` 1회차 | 24개 통과, `dist/inbox.test.js` 1개 실패(`inbox.test.js:227`의 `Date.parse(status.nextPollAt) - Date.now() > 10000`) |
| `node dist/inbox.test.js` 단독 2회 | 2회 모두 exit 0 |
| `npm test` 2회차 | 25개 파일 전부 통과 |
| `python scripts/package_plugin.py --verify` | exit 0. `dist/plugin.js`에 `src/orca-watch.ts`가 들어감 |

`inbox.test.ts`는 `orca-host.ts`를 import하지 않는다. 1회차 실패는 시각에 의존하는 단언의 간헐 실패로 판단하며, 원인을 더 조사하지 않았다.

확인하지 못한 것: Linux 실기와 실제 `orca install`은 실행하지 않았다.
