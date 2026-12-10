---
title: RSI-84 검증 보고
status: review
updated: 2026-12-10
owner: ops
tasks: [RSI-84]
summary: "relay Go 툴체인을 1.27.5로, go-jose를 v4.1.4로 올려 호출 경로 취약점 닫기"
---

# RSI-84 검증 보고

## 변경 (dfb85ba8)

- `go.mod` `go` 1.27.1 → 1.27.5, `go-jose/v4` 4.1.3 → 4.1.4, `go.sum` 두 줄 추가. 다른 모듈 변경 없음(`go mod tidy` 미실행). 옛 4.1.3 `go.sum` 두 줄은 남음.
- `Dockerfile` build 이미지 `golang:1.27.5-alpine@sha256:373193bcdbf03ded14f4fce730caddd5fd877bebf719d7829c50a75589e45c8d`(index digest). 조회: `docker buildx imagetools inspect golang:1.27.5-alpine`. 런타임 이미지는 그대로.
- `tech-stack.md` 41·77행 판 표기. 104·105행의 1.27.1은 당시 확인 기록이라 그대로.
- DEP-001: 새 의존성 없음. go-jose는 취약점 수정판으로 올림이 필요(JWE 처리는 표준 라이브러리 대안 대상이 아님).

## govulncheck (Windows, `.devtools/bin/govulncheck.exe` v1.10.0)

`GOTOOLCHAIN`별 GOROOT `bin`을 PATH 앞에 두고 `govulncheck -show verbose ./...` 실행. 전은 base `f84e9581` export, 후는 `dfb85ba8` 내용.

| | 툴체인 | 호출 경로 취약점 | 종료코드 |
|---|---|---|---|
| 전 | go1.27.1 | 15 (표준 라이브러리 + go-jose) | 3 |
| 후 | go1.27.5 | `No vulnerabilities found.` | 0 |

원문: `D:/workspace/KnowsLink/.devtools/rsi84/govuln-{before,after}.txt`.

## 검사

- `fullops lint --from f84e9581604375e225278c9c45c048f0e678c10b`: head dfb85ba8, ERROR 0, WARNING 1(DEP-001). `product-lint`(make lint) 통과. `product-test`는 "코드 파일 변경 없음"으로 건너뜀.
- 건너뛴 test는 직접 실행: `python3 scripts/make.py test` exit 0 (`go test -race` 포함, 툴체인 go.mod 기준 1.27.5).
- `make lint-go` 포함 lint 통과: 1.27.5 gofmt 위반 없음, Go 파일 변경 없음.
- `docker buildx build --builder kl-rsi84 --platform linux/amd64 --output type=cacheonly .` exit 0. 임시 builder `kl-rsi84`는 `docker buildx rm`으로 캐시와 함께 삭제, 로드한 이미지 없음.
- `fullops rsi check RSI-84`: 위반 0건.

## 못 한 것·남은 일

- 운영 배포 안 함. 운영 relay는 아직 1.27.1 빌드다. 병합 뒤 사람 승인 필요.
- Postgres integration 태그 시험·런타임 기동 확인 안 함(범위: lite).
- base export `D:/workspace/KnowsLink/.devtools/rsi84/base`는 보존(삭제 작업 금지 규칙).

## 되돌리기

`git revert dfb85ba8`.
