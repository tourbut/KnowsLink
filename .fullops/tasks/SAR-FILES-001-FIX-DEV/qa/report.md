---
title: SAR-FILES-001-FIX-DEV 검증 보고
status: draft
updated: 2026-12-11
owner: dev
tasks: [SAR-FILES-001-FIX-DEV]
summary: 파일 리뷰 medium 3건과 low 2건을 고치고 low 1건은 남긴 이유를 적은 검증 결과
---

# SAR-FILES-001-FIX-DEV 검증 보고

리뷰 발견은 [리뷰 보고](../../SAR-FILES-001-DEV/reviews/fb291e8f7bc3/report.md)에 있다. 제품 변경은 커밋 `01423c3b`다.

## 발견별 결과

| 발견 | 고친 것 | 시험 |
|---|---|---|
| medium `files.go` 전송 잠금 | 내려받기 주소는 받는 유저, 올리기 주소는 보낸 유저의 칸을 쓴다(`File.ToOwner`) | `TestFileTransferOwner` |
| medium `files.go` 쓴 주소 | 마지막 커밋의 사본(`s.live`)이 이미 거절하는 주소는 트랜잭션 없이 거절한다. 주소에 발급 시각을 넣어, 그보다 오래된 사본이면 지금처럼 트랜잭션이 판단한다. 크기가 틀린 PUT도 같은 문제라 함께 막았다 | `TestFileAddressRefusalsAreFree` |
| medium `shell.rs` 큰 본문 | 토큰을 확인한 뒤에 칸을 잡는다. 거절할 때는 칸 없이 본문을 읽어 버리고 relay 응답(401 등)을 그대로 준다 | `an_unauthorized_large_body_takes_no_permit` |
| low 사용량 조회 | 트랜잭션 대신 마지막 커밋의 사본으로 센다(최대 약 1초 늦다) | `TestFileAddressRefusalsAreFree` 끝 |
| low ops-guide | 끄거나 롤백할 때 볼륨을 지우는 절차와 확인 방법. 실행해 보지 않았다 | 없음 |
| low 올리지 않은 예약 | **고치지 않았다**(아래) | 없음 |

올리지 않은 예약을 남긴 이유: 더 작은 상한은 승인이 필요한 유저당 20·전체 100을 바꾸는 일이다. 막는 효과도 작다. 1바이트 파일을 실제로 보내면 12분이 아니라 1시간 동안 같은 상한을 채울 수 있다. 예약은 12분 뒤 저절로 풀린다.

## 실패를 먼저 본 기록

수정 전 시험만 넣고 실행했다.

```text
--- FAIL: TestFileTransferOwner
    GET: 200 x, want 429
    GET: 429 {"error":"capacity"}, want 200
--- FAIL: TestFileAddressRefusalsAreFree
    PUT answered 422 after 3 transactions
    PUT answered 404 after 3 transactions
    GET answered 404 after 3 transactions
    GET answered 404 after 3 transactions
    counting files took the relay row lock
cargo: assertion `left == right` failed  left: 503  right: 401
```

## 합격 줄

격리 Docker Postgres 17·Redis 8(운영 compose와 같은 digest), 겹친 실행 없음. 컨테이너는 지웠다.

```text
go test -tags integration ./internal/relay ./cmd/...
ok  	github.com/tourbut/KnowsLink/internal/relay	114.783s
ok  	github.com/tourbut/KnowsLink/cmd/migrate	0.064s
ok  	github.com/tourbut/KnowsLink/cmd/relay	4.875s
go test -race -tags integration ./internal/relay -run 'File|OwnerStorage|Memory'  (실제 Rust mcp를 붙임, DATA RACE 없음)
ok  	github.com/tourbut/KnowsLink/internal/relay	9.610s
cd mcp && cargo test --locked
test result: ok. 19 passed; 0 failed
```

로그는 `D:/workspace/KnowsLink/.devtools/sar-files-001-fix/`에 있다.

## 알아 둘 것

- 기존 시험의 기대 값은 그대로다. `only_a_file_passes_the_body_limit`는 요청에 토큰을 싣고, 가짜 relay가 그 토큰만 통과시키게 fixture만 바꿨다.
- 32 KB를 넘는 파일 인자 보내기 한 번이 이제 요청 제한(유저당 분당 40)에서 2회로 센다.
- 토큰 없는 큰 본문이 파일 보내기가 아니어도 이제 422 대신 401을 받는다.
- 토큰이 유효한 느린 요청 8개는 여전히 큰 본문 칸을 다 채울 수 있다. 리뷰 수정안의 범위 밖이다.
- 이 판 이전에 만든 파일 기록에는 받는 유저가 없어 그 파일들의 내려받기가 한 칸을 나눠 쓴다. 파일 기능은 아직 운영에 없어 실제 영향은 없다.
- 문서를 쓰는 heredoc 한 번을 `shell_guard.py`가 막았다(문구 속 삭제 명령). 실행된 것은 없고 전용 편집 도구로 썼다.
