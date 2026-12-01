---
title: SAR-MCP-RUST-SVC-001-DEV QA
status: draft
updated: 2026-12-02
owner: dev
summary: "Rust /mcp 껍질(mcp/)이 블랙박스 호환 시험을 Go·Rust 두 대상에서 수정 없이 통과, compose F-02 도달 불가 확인"
---

# SAR-MCP-RUST-SVC-001-DEV QA

테스트 레벨 lite. 격리 Postgres(`kl-mcprustsvc-pg`)·Redis(`kl-mcprustsvc-redis`)와 compose 프로젝트 `klmcpsvc`로 확인했다. 끝난 뒤 컨테이너·망·볼륨·이미지를 정리했다.

## rmcp 사용 범위 결정

`rmcp =3.12.0`, `default-features = false`(feature 없음). model 타입(`Tool`·`ToolAnnotations`·`Implementation`·`ServerCapabilities`·`ProtocolVersion`·`ErrorCode`)만 쓰고 transport는 axum으로 직접 했다. 이유: 스파이크에서 rmcp transport의 기본 답(406 Accept, 413, text/plain 400, modern ping 404, `2024-11-05` 수용, 오류 문구, 키 순서)을 앞단이 거의 다 다시 만들어야 했고, 핸들러는 내부 API의 401 + `WWW-Authenticate`를 HTTP로 낼 수 없다. transport를 쓰면 본문을 두 번 파싱하고 rmcp 출력도 다시 인코딩해야 해서 이득 없이 표면만 늘어난다.

의존성(DEP-001): `rmcp`(주인 결정), `axum`(http1·tokio만, 서버), `tokio`, `hyper-util`(client-legacy, 내부 API 호출), `http-body-util`(응답 상한), `serde`·`serde_json`(`raw_value`: Go가 만든 결과를 바이트 그대로 전달), `base64`(`Mcp-Name` sentinel 해독; 손 구현 대신). reqwest·tracing은 넣지 않았다. `cargo tree -e features -i serde_json`에 `preserve_order` 없음(0건).

## 검증

```text
cargo test (mcp/)                        test result: ok. 12 passed; 0 failed
go test ./internal/relay/ ./cmd/relay/   ok / ok   (TestRemoteCatalogGolden 포함), go vet -tags integration 통과
TestMCPBlackbox* 대상 Go /mcp:   --- PASS: Legacy (1.08s) / Modern (0.63s) / AuthAndBoundary (0.31s)
TestMCPBlackbox* 대상 Rust:      --- PASS: Legacy (0.33s) / Modern (0.32s) / AuthAndBoundary (0.19s)
bash deploy/knowslink/test_public_config.sh   Public config: render-only, private, default deny, ...
fullops lint --from 503db15c                   통과: ERROR 0 / WARNING 7 (product-lint·product-test passed)
```

lint 경고: SIZE-002 추가 약 1,090줄(Rust 약 880줄로 예상 700~1,000 안, 나머지는 배포 구성·검사·문서; 시험과 서비스가 한 묶음이라 나누지 않음). SIZE-001 4건은 이 과제가 키운 `ops-guide.md`(+10줄) 외에는 기준 이후 다른 과제 변경이다. SLOP-004는 `check_compose.py`의 기존 결과 출력이다. `scripts/check_compose.py`·`scripts/check_public_ingress.py`는 mcp 서비스·규칙 순서 때문에 함께 고쳤다(F-02 단언 추가).

Rust 대상 실행: Windows에서 debug 빌드 `knowslink-mcp.exe`(`KNOWSLINK_MCP_ADDR=127.0.0.1:18090`, `KNOWSLINK_MCP_INTERNAL_URL=http://127.0.0.1:18081`)를 띄우고 `KNOWSLINK_MCP_URL=http://127.0.0.1:18090/mcp KNOWSLINK_MCP_INTERNAL_ADDR=127.0.0.1:18081 KNOWSLINK_MCP_INTERNAL_SECRET=<64 hex>`로 같은 시험을 수정 없이 돌렸다. cargo 위치: Windows 로컬 cargo 1.99.1(target은 `D:/workspace/KnowsLink/.devtools/sar-mcp-rust-svc-001/target`).

Rust 단위 시험: Go `json.Encoder` 골든 바이트, `preserve_order`가 켜지면 깨지는 키 정렬 시험, Go 쪽과 같은 `mcp/testdata/catalog.json`(도구 목록·instructions·serverInfo), Strict envelope(중복·중첩 중복·모르는 키·꼬리·외톨이 surrogate·잘못된 UTF-8), era 거절 바이트, modern 장식이 Go 구조체 필드 순서를 보존, 도구 경로 한 조각 고정, 가짜 내부 리스너로 Bearer 그대로 전달·`CF-Connecting-IP` 전달과 없을 때 상대 주소(F-01)·401 challenge 그대로 전달·비밀 불일치 503·본문 초과 422.

## compose 기동과 F-02

`docker compose up -d --build --wait relay mcp`(비밀 설정): relay·mcp healthy, relay 로그 `internal mcp listener=true`, mcp 이미지 8.59MB, `User 65532:65532`.

```text
== ingress 망(cloudflared 자리) → relay:8081
wget: can't connect to remote host (172.18.0.2): Connection refused
wget: bad address 'relay-internal:8081'
relay:8080 ok
== mcp-internal 망 → relay-internal:8081
HTTP/1.1 403 Forbidden            (닿음, 비밀 없어 거절)
== 호스트 → mcp:8090 POST /mcp (토큰 없음)
HTTP/1.1 401 Unauthorized + www-authenticate: Bearer resource_metadata=... , {"error":"invalid_token"}
GET /mcp 405
```

방법: relay가 `mcp-internal` 망에서만 별칭 `relay-internal`을 갖고 `KNOWSLINK_MCP_INTERNAL_ADDR=relay-internal:8081`로 그 망 IP에만 묶인다(Go 변경 없음). cloudflared는 mcp를 기다리지 않는다(mcp 장애가 `/mcp`만 502로 만들고 터널 전체를 막지 않게).

## Go와 다른 점(알려진 차이)

- `params.name`이 `[A-Za-z0-9._-]` 한 경로 조각이 아니면(빈 값 포함) `unsupported_method` 대신 `invalid_schema`. 둘 다 200 `-32602` 거절이다.
- envelope 키 대소문자를 정확히 요구한다(Go는 대소문자를 무시).
- 형식·era 오류는 내부 API에 닿지 않아 admission budget을 쓰지 않는다.

## 못 한 것

- mcp 컨테이너 이미지를 대상으로 한 블랙박스 실행(이미지는 compose 연결과 401 전달까지만 확인). 부하·지연.
- clippy·rustfmt(로컬 툴체인 profile minimal에 없음).
- `beta.sh up`은 relay만 올린다. mcp 기동·ingress 적용은 SAR-MCP-RUST-DEPLOY-001-OPS 몫이다.
- 격리 Postgres 컨테이너의 익명 볼륨 1개가 남았을 수 있다(다른 볼륨과 구분할 수 없어 prune하지 않음).
