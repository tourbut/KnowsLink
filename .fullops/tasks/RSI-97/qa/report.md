---
title: RSI-97 검증 보고
status: draft
updated: 2026-12-11
owner: tester
tasks: [RSI-97]
summary: make test 문서 행과 Makefile test 묶음 대조 시험
---

# RSI-97 검증 보고

## 결과 — 통과 (코드 SHA `80004aa32f94`, Windows 11)

변경: `docs/development.md`의 `make test` 행, `adapters/src/development-test-targets.test.ts`, `adapters/run-tests.mjs` 한 줄. 제품 코드·`Makefile`·기존 시험 변경 없음.

| 확인 | 결과 |
|---|---|
| `python3 scripts/make.py test` | exit 0, `--- ok dist/development-test-targets.test.js`, `all 28 test files passed` |
| `Makefile` `test` 묶음에 `test-fake`(빈 목표) 임시 추가 후 `make.py test` | exit 2, `FAILED: dist/development-test-targets.test.js`, 누락 `[ 'test-fake' ]`. 원복 뒤 `git diff --exit-code Makefile` 통과 |
| `docs/development.md`의 `-j4`·`14개` | 0건 |
| `fullops lint --from 0316635c46f7eed1bf3bc6ff139841467f8b025a` | 2회차 `통과: ERROR 0 / WARNING 1 / 실행 불가 0` (1회차는 아래) |
| `fullops rsi check RSI-97` | `위반 0건` |

- lint 1회차: product-test의 `test-adapters`가 `Error 1`로 실패(ERROR 1). 로그에 시험별 `--- ok/FAIL` 줄이 없어 원인 시험은 특정하지 못함. 같은 head에서 `make.py test-adapters` 단독 28/28 통과, lint 재실행 통과. 병렬 부하 간헐 실패로 추정하나 확인 안 함.
- WARNING `DESIGN-003`: 새 시험의 정규식 `[\w-]`를 Tailwind 임의 값으로 본 오탐.
- 가짜 목표 1차 시도는 치환이 `.PHONY` 줄에 들어가 무효였고, 묶음 줄에 다시 넣어 위 결과를 얻음.
- 대조 범위: 문서 행에 목표 이름이 있는지만 본다. 설명 내용과 묶음에서 빠진 목표가 문서에 남은 경우는 잡지 않는다.
- 못 한 것: Linux·macOS 실행.
