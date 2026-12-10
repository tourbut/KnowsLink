---
title: RSI-64 검증 보고
status: draft
updated: 2026-12-10
owner: ops
tasks: [RSI-64]
summary: watch 잠금 pid가 다른 폴더의 watch면 살아 있다고 보지 않기
---

# RSI-64 검증 보고

## 변경

- `liveWatch`: 잠금 pid 명령줄의 폴더가 이 폴더와 다르면 null. 비교 key는 `sameAgentWatches`와 같은 `resolve().toLowerCase()`(`folderKey`로 올려 공유). shortcut 주석 삭제.
- 스스로 정한 선택: 폴더를 읽지 못하거나 **상대 경로**면 지금처럼 판정(옛 watch 호환. 상대 경로는 그 프로세스의 cwd를 모른다). 되돌리기: `watchesOther`의 조건 수정.
- 스스로 정한 선택: `/proc`·`ps` argv는 따옴표 없이 이어 붙으므로 공백 든 폴더가 잘려 읽힌다. 명령줄에 `watch <이 폴더>`가 통째로 있으면 같은 폴더로 본다(조회 방식은 안 바꿈).

## 시험 (Windows, Node 22.22.2)

- `cd adapters; npm test`: `all 22 test files passed` (`ok dist/orca-watch-folder.test.js`, `ok dist/orca.test.js`, `ok dist/orca-watch-proc.test.js`).
- `npm run check`: prettier `All matched files use Prettier code style!`, eslint·`tsc --noEmit` 오류 없음.
- `orca-watch-folder.test.ts`: 다른 폴더 3종 → null, 같은 폴더(따옴표·대소문자·공백·끝 구분자) → 잠금, 읽을 수 없거나 상대인 명령줄 → 잠금. 고정값 probe, 프로세스 생성·종료 없음.

## 확인 못 한 것

- 실제 두 폴더 watch로는 확인하지 않았다. Linux 실행도 하지 않았다.
- 같은 폴더를 symlink·junction·8.3 짧은 이름·`subst`로 다르게 적어 띄운 watch는 다른 폴더로 본다(realpath 미사용, 새 정규화 규칙을 만들지 말라는 지시). 그 경우 watch가 둘 뜰 수 있다.
