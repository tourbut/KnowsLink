---
id: handover-ops
title: "RSI-84 — relay Go 툴체인을 1.27.5로, go-jose를 v4.1.4로 올려 호출 경로 취약점 닫기"
status: draft
updated: 2026-12-10
owner: ops
summary: "relay Go 툴체인을 1.27.5로, go-jose를 v4.1.4로 올려 호출 경로 취약점 닫기"
key: RSI-84
role: ops
goal: "relay Go 툴체인을 1.27.5로, go-jose를 v4.1.4로 올려 호출 경로 취약점 닫기"
base: f84e9581604375e225278c9c45c048f0e678c10b
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-84 — relay Go 툴체인을 1.27.5로, go-jose를 v4.1.4로 올려 호출 경로 취약점 닫기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / ops
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `go.mod`의 `go` 줄(1.27.1 → 1.27.5)과 `github.com/go-jose/go-jose/v4`(v4.1.3 → v4.1.4), 그에 따른 `go.sum`, `Dockerfile` 11행 build 이미지(태그 `golang:1.27.5-alpine`과 공식 digest), `.fullops/docs/design-docs/tech-stack.md` 41·77행의 판 표기. 추가 승인이 필요한 행위: 다른 Go 의존성 올림(`go get -u`·`go mod tidy`가 다른 모듈을 바꾸면 멈추고 보고), 코드 변경, 시험 수정, 운영 배포(하지 않는다 — 병합 뒤 lead가 결정 카드로 사람 승인에 올린다).
- 원천: RSI 레저 RSI-84. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/ops` / `fullops/ops`. 병합 책임자: coor / main.
- 배정 사유: Go 툴체인·Dockerfile은 ops 운영 소관. web은 RSI-83, dev 인박스는 보류 과제 점유.

## 현재 상황과 확인 근거

- `go.mod` `go 1.27.1`, `Dockerfile` `FROM golang:1.27.1-alpine@sha256:8a5910f3…`, go-jose v4.1.3.
- RSI의 govulncheck(1.27.1, 12-10): 호출 경로에 닿는 취약점 15건(net/http·http2, crypto/x509·tls, html/template, go-jose JWE panic GO-2026-4945). 1.27.2~1.27.5와 go-jose v4.1.4에서 수정.
- RSI-81 뒤 `lint-go`·`make fmt`는 `$(go env GOROOT)/bin/gofmt`를 쓴다. 툴체인이 바뀌면 gofmt 결과가 달라질 수 있으니 `make lint-go`로 확인하고, 포맷 위반이 나면 `make fmt` 결과(파일 목록)를 보고한 뒤 그 변경도 커밋한다(이 경우에만 Go 파일 포맷 변경 허용).

## 해야 할 일과 파일 소유권

- [ ] go 1.27.5 툴체인으로 `go get github.com/go-jose/go-jose/v4@v4.1.4`, `go.mod` go 줄 갱신. `git diff go.mod go.sum`에 그 둘 외 모듈 변경이 없는지 확인.
- [ ] Dockerfile build 이미지를 `golang:1.27.5-alpine@sha256:<공식 digest>`로. digest는 `docker buildx imagetools inspect golang:1.27.5-alpine`(또는 레지스트리 조회) 출력 그대로, 조회 명령을 보고에 남긴다. 런타임 이미지는 바꾸지 않는다.
- [ ] tech-stack.md 판 표기 두 곳을 1.27.5로(77행은 확인 출처·날짜를 오늘 것으로).
- [ ] `docker build`가 이 PC에서 되면 relay 이미지 빌드 성공을 확인한다(이미지·빌드 캐시는 끝나고 지운다). 안 되면 사유를 적는다.

## 완료 기준과 검증

- 1.27.5를 PATH 앞에 둔 `govulncheck ./...` 출력(전후, 호출 경로 기준)을 보고에 남긴다. 목표 `No vulnerabilities found`, 남으면 목록.
- `fullops lint --from f84e9581604375e225278c9c45c048f0e678c10b` ERROR 0(make lint·test 포함), `fullops rsi check RSI-84` 결과.
- 증거: `fullops doc stamp --path tasks/RSI-84/qa/report.md --task RSI-84`로 시작하고 끝낼 때 `--status review`를 붙인다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

하지 않는다. 운영 relay에 반영되려면 배포가 필요하고, 그건 병합 뒤 사람 승인이다.

## 갱신할 산출물

`.fullops/docs/design-docs/tech-stack.md`.

## 기대 산출물

`go.mod`, `go.sum`, `Dockerfile`, `tech-stack.md`, `.fullops/tasks/RSI-84/qa/report.md`.

## 제약·협업·후속

- 하위 에이전트는 쓰지 않는다. 범위 없는 파괴적 정리는 하지 않는다. 운영 서버에 닿지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-84/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

### 결과

- 브랜치 / SHA: `fullops/ops` / `dfb85ba8`.
- 변경 이유: relay 호출 경로 취약점 15건 닫기.
- 검토 필요: lite 범위. 병합 뒤 운영 배포는 사람 승인.
- 검증: govulncheck 15→0, lint ERROR 0(WARNING 1 DEP-001), `make test` exit 0, Docker 빌드 성공, rsi check 위반 0. 못 함: integration 태그 시험·런타임 기동.
- 선택과 되돌리기: Dockerfile은 index digest 고정. `git revert dfb85ba8`.
- 산출물: `tasks/RSI-84/qa/report.md`.
- 남은 일: 운영 relay는 아직 1.27.1 빌드.
