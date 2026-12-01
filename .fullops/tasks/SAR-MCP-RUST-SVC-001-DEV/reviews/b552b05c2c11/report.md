# SAR-MCP-RUST-SVC-001-DEV 리뷰 보고

- base: cbeeae3fed6d4b393758b114b6c9c5aae6cf18a4
- head: b552b05c2c1148086c53055eaa71dd80ebfce111
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-79bc1207
- 초점: 보안 독립 리뷰(SAR-MCP-RUST-001). Rust 껍질의 신뢰 경계(공유 비밀, Bearer 전달, `CF-Connecting-IP`, 내부 경로 구성), 본문 상한·시간 제한, compose 망 분리(F-02), ingress 순서·rollback, 문서. 코드와 시험을 읽고 snapshot에서 `cargo test --locked`(mcp/, target은 scratchpad) 12 passed, `go test ./internal/relay -run TestRemoteCatalogGolden` ok를 확인했다. 블랙박스·compose 기동은 다시 돌리지 않고 QA 보고 증거를 읽었다.

## 요약

보안 경계는 지켜진다. high 0, medium 0, low 1.

1. **공유 비밀:** 32자 미만·헤더 불가 값이면 기동 거부, 값은 출력하지 않고 `set_sensitive`. 내부 호출에만 붙이고 클라이언트가 보낸 `X-KnowsLink-Internal-Secret`은 넘기지 않는다(전달 헤더는 `Authorization`·`CF-Connecting-IP`·`Content-Type`뿐). 내부 403은 503 `unavailable`로 바꿔 비밀 불일치를 클라이언트에 드러내지 않는다.
2. **Bearer:** 해석·캐시 없이 그대로 전달한다. 모든 요청(알림·직접 답하는 메서드 포함)이 내부 `auth`·`tools`·`events` 중 하나를 거쳐 relay transaction에서 검증된다. 401+`WWW-Authenticate`·429·503은 상태·헤더·본문 그대로 전달한다(hop-by-hop·length·date만 뺌).
3. **경로 구성:** `tools/{name}`은 `[A-Za-z0-9._-]` 한 조각만, `.`·`..`·빈 값은 `-`로 바꿔 경로 이탈이 없다(`tool_paths_stay_one_segment`). events는 고정 4개 문자열만 경로가 된다.
4. **F-01 해결:** `CF-Connecting-IP`가 없으면 TCP 상대 주소로 늘 채운다. 공개 경로에서는 Cloudflare edge가 값을 정한다. 껍질은 호스트 `127.0.0.1:8090`과 `ingress` 망에서만 닿으므로 위조 가능 범위는 기존 relay `127.0.0.1:8080`과 같다.
5. **F-02 해결:** relay 내부 리스너는 `mcp-internal`(internal) 망 별칭 `relay-internal:8081`에만 묶이고 cloudflared는 그 망에 없다. `check_compose.py`가 망·별칭·주소·cloudflared 비참여를 단언하고 QA가 ingress 망에서 연결 거부를 보였다.
6. **F-03 해결:** D05 101행이 '내부 리스너는 설정과 무관하게 항상 믿는다'로 고쳐졌다.
7. **상한:** 요청 본문 32768바이트·10초, 내부 답 4MiB·10초. 형식·era 오류는 내부 API에 닿지 않아 admission을 쓰지 않는다(문서에 적힌 의도된 차이). 본문 수신이 슬롯 앞인 점은 Go `boundedHTTP`와 같다.
8. **배포 구성:** 이미지 digest 고정, distroless nonroot 65532, ops override 읽기 전용·cap 없음·64m. ingress `^/mcp$`가 relay 규칙 앞이고 relay 규칙에 `/mcp`가 남아 rollback은 규칙 하나 삭제다. `beta.sh deploy`는 ingress를 바꾸지 않으므로 병합만으로 `/mcp`가 끊기지 않는다.

## 발견 사항

| # | 심각도 | 위치 | 내용 |
|---|---|---|---|
| F-01 | low | .fullops/docs/design-docs/interface-design.md:106-107 | '끝 `\n`'을 쓰려던 인라인 코드에 실제 줄바꿈이 들어가 106행이 '끝 `'로 끝나고 107행이 '`). 판정은…'으로 시작한다. 렌더링하면 코드 조각이 공백으로 보여 끝 개행이라는 뜻이 사라진다. 두 줄을 합치고 '`\n`'으로 적는다. |

관찰(발견 아님): 블랙박스 시험은 Windows debug 빌드 대상이고 컨테이너 이미지 대상 실행은 없다(QA '못 한 것'). `.env.example`에 `KNOWSLINK_MCP_INTERNAL_SECRET`이 없어 서비스 이름 없이 `docker compose up --wait`를 하면 mcp가 기동 거부로 실패하지만, 문서화된 기동 명령은 모두 `relay`만 지정한다. OPS 과제에서 키 추가와 함께 다루면 된다.

## 결론

accept. high 없음. F-01은 문서 두 줄 합치기다.
