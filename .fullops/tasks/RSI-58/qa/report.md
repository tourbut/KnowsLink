---
title: RSI-58 검증 보고
status: draft
updated: 2026-12-10
owner: web
tasks: [RSI-58]
summary: Mac/Linux에서 PATH 밖 사용자 설치 위치의 orca CLI 찾기
---

# RSI-58 검증 보고

## 변경

- `adapters/src/orca.ts` `orcaBin`: Unix 분기에서 PATH 각 폴더의 이름(`linux`=`orca-ide`, 그 밖=`orca`)을 먼저 찾고, 없으면 `$HOME/.local/bin/<이름>`(HOME은 `env` 인자)을 `existsSync`로 확인해 절대 경로를 돌려준다. 둘 다 없으면 이름 그대로. 플랫폼은 두 번째 인자(기본 `process.platform`)로 주입한다. shortcut 주석 제거. Windows 분기·환경 변수 우선순위는 그대로.
- 그 밖의 위치(`/opt`, 앱 번들)는 Orca 설치기가 그 자리에 CLI를 둔다는 근거를 레포에서 찾지 못해 더하지 않았다(옛 주석은 orca-helm이 `~/.local/bin`을 본다는 것만 적었다).
- 새 시험 `adapters/src/orca-bin.test.ts`, `adapters/run-tests.mjs`에 `orca-bin` 한 줄.

## 검증

- `cd adapters; npm test`: `all 19 test files passed`, `--- ok dist/orca-bin.test.js (0s)` / `orca-bin tests passed`. linux·darwin 각각 (1) PATH 우선 (2) `~/.local/bin` 절대 경로 (3) 둘 다 없으면 이름(빈 env 포함) (4) `KNOWSLINK_ORCA_BIN` 그대로.
- `npm run check`: 종료 코드 0.
- 못 한 것: 실제 Mac/Linux 호스트 확인 없음(Windows에서 플랫폼 주입으로만 시험). Node는 v24.13.0으로 돌렸고 22.22.2로는 돌리지 않았다.
