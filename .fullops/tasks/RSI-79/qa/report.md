---
title: RSI-79 검증 보고
status: review
updated: 2026-12-10
owner: ops
tasks: [RSI-79]
summary: RSI-79 make lint 그룹 병렬 실행 측정·실패 판정 검증
---

# RSI-79 검증 보고

## 변경

`Makefile`의 `lint:`를 `$(MAKE) -j3 --output-sync=target lint-go lint-adapters lint-config`로 바꿨다. 세 그룹의 명령, `test` 대상, `.fullops/config/lint.json`은 바꾸지 않았다.

## 산출물 겹침

세 그룹은 같은 산출물에 쓰지 않는다. `lint-go`(gofmt -l, go vet, go mod verify)는 Go 파일과 Go 캐시를 읽는다. `lint-adapters`(prettier --check, eslint, `tsc --noEmit`)는 읽기만 한다. `lint-config`는 임시 폴더와 `scripts`·`deploy`의 `__pycache__`에만 쓴다. `adapters/node_modules`는 두 그룹이 읽기만 한다.

## 측정

Windows 11 같은 기계에서 `python3 scripts/make.py lint`를 실행했다. 변경 전에 캐시를 데우는 실행을 1회 했고(42.9초) 아래 값에는 넣지 않았다.

| 구분 | 1회 | 2회 | 평균 |
|---|---|---|---|
| 변경 전 | 29.8초 | 26.2초 | 28.0초 |
| 변경 후 | 15.8초 | 13.5초 | 14.7초 |

평균 48% 줄었다. 과제의 약 98초는 이번 측정(데운 캐시)에서 재현되지 않았다. Linux에서는 재지 않았다.

## 검사 집합

변경 전·후 2회차 출력을 정렬해 비교했다. 다른 줄은 새 하위 `make` 호출 1줄뿐이다.

## 실패 판정

추적 중인 파일에 위반 줄을 잠깐 덧붙이고 `git checkout --`로 되돌렸다. 새 임시 파일은 만들지 않았다(저장소 `AGENTS.md`가 worker의 삭제를 금지한다).

| 위반 | 결과 |
|---|---|
| `cmd/relay/main.go` gofmt 위반 | rc=2, `lint-go Error 1` |
| `adapters/src/defaults.ts` prettier 위반 | rc=2, `lint-adapters Error 1` |

한 그룹이 실패해도 이미 시작한 다른 그룹은 끝까지 돈 뒤 make가 비0으로 끝난다. 출력 로그는 `D:/workspace/KnowsLink/.devtools/rsi79/`에 남겼다.

## 게이트

- `fullops lint --from 338a1633f0f6a95f6ca3f59a670e647edbf3ac53` (head 77c4043c): ERROR 0, WARNING 0, product-lint 25.7초(`go vet`에 새 tags 캐시가 없던 실행이 아니라 바로 이어서 돈 값이다).
- `fullops rsi check RSI-79` (4996b747..77c4043c): 위반 0건.

## 되돌리는 방법

커밋을 revert하거나 `lint:`를 `lint: lint-go lint-adapters lint-config` 한 줄로 되돌린다.
