# SAR-MCP-RUST-API-001-DEV 리뷰 보고

- base: ce621503f2f49a7c6e4f5d0d38125c21c349994b
- head: dfad2770c4c6d06f8916db6d230e3cdd4fac1541
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-5c36a977
- 초점: 내부 API 보안 경계(공유 비밀, Bearer 전달·재검증, 헤더 신뢰, 엄격 디코딩, 오류 모양)와 Go `/mcp` 무변경. 코드와 시험을 읽고 `go test ./cmd/relay/ ./internal/relay/`(단위, `TestInternalServer` 포함)와 `go vet -tags integration ./internal/relay/`를 돌려 통과를 확인했다. integration 시험은 DB가 필요해 다시 돌리지 않았다.

## 요약

보안 경계는 지켜진다. high 0, medium 0, low 3.

1. **공유 비밀:** 헤더 값을 SHA-256 뒤 `subtle.ConstantTimeCompare`로 비교하고(remote_internal.go:35-36), 틀리면 403 `internal_auth`다. 비밀은 32자 미만이면 기동을 거부하고 오류에 값을 넣지 않는다. 로그는 리스너 유무 bool만 쓴다. 비밀이 없으면 리스너가 없다(main.go:157-159). 비밀 검사가 admission보다 앞서 비밀 없는 호출은 본문도 읽지 않는다.
2. **Bearer 재검증:** auth·tools·events list/poll은 `remotePrincipal`과 실행이 한 transaction이다(internalRun). subscribe·unsubscribe는 `/mcp`와 같이 확인 뒤 구독 transaction이 다시 본다. 실패는 `/mcp`와 같은 `remoteDenied`(401+`WWW-Authenticate`, 저장소 장애 503)를 쓴다. 회수 직후 거절을 `TestInternalMCPAPI`가 확인한다.
3. **헤더 신뢰:** `CF-Connecting-IP` 신뢰는 내부 리스너가 context에 넣는 표지로만 켜진다. 공개 리스너 요청은 이 표지를 만들 수 없다. 공개 mux에는 `/internal/*` 경로가 없다(시험 404 확인).
4. **엄격 디코딩·상한:** 도구는 `remoteCall`의 `Strict`와 경로·`params.name` 일치를 본다. 본문은 공개와 같은 `boundedHTTP`(32768바이트)를 지난다. admission은 `internalMCPPath`로 `/mcp`와 같은 member 버킷을 쓴다.
5. **Go `/mcp` 무변경:** `remoteDenied`·`remoteCall`·`remoteEventList`·`remoteErrorObject` 추출은 동작이 같다. `remoteSubscription`의 -32015/-32027 응답은 `remoteRefusal`로 같은 코드·메시지·`data.reason`을 낸다. `remoteReply`는 오류일 때 장식을 붙이지 않아 이전 `remoteResult` 직접 호출과 같다.

## 발견 사항

| # | 심각도 | 위치 | 내용 |
|---|---|---|---|
| F-01 | low | internal/relay/identity.go:167-181 | 내부 요청에 `CF-Connecting-IP`가 없으면 껍질 주소로 떨어져, 껍질을 거친 익명 요청 전부가 분당 30 IP 버킷 하나를 나눈다. 틀린 토큰 요청만으로 다른 사용자의 첫 401이 429가 될 수 있다. 지금은 껍질이 없어 영향 없다. 과제 2에서 껍질이 헤더를 늘 덮어써 전달하고 시험에 넣기를 권한다. |
| F-02 | low | cmd/relay/main.go:156-170 | 기본 `:8081`은 모든 인터페이스에 뜨고 relay는 cloudflared와 같은 `ingress` 망에 있다(compose.yaml:71). 비밀이 설정되면 의도(§10 `mcp-internal`만)와 달리 그 망에서도 닿는다. 지금 compose는 비밀이 없어 리스너가 없다. 과제 2에서 주소를 묶거나 도달 불가를 확인하기를 권한다. |
| F-03 | low | .fullops/docs/design-docs/interface-design.md:87 | '이 리스너에서만 CF-Connecting-IP를 믿는다'는 공개 리스너가 절대 안 믿는다고 읽힌다. 공개 리스너는 `KNOWSLINK_CLIENT_IP_HEADER` 설정에 따라 믿는다(같은 문서 :343). '내부 리스너는 설정과 무관하게 항상 믿는다'로 고친다. |

관찰(발견 아님): `remoteOrigin()`이 빈 값이면 internalRun은 op를 실행한 뒤 401을 낸다. 토큰 resource가 늘 origin을 포함해 `remotePrincipal`이 통과할 수 없으므로 도달 불가다. 블랙박스 시험의 `/internal/*` 404는 Go 공개 리스너만 보고 Rust 대상 주소는 보지 않는다. tunnel이 `/mcp`만 껍질로 보내므로 과제 2 ingress 시험에서 덮으면 된다. lint 기록(cb9a1400)과 리뷰 head(dfad2770) 사이 커밋은 문서·하네스 기록뿐이다.

## 결론

accept. high 없음. F-01·F-02는 과제 2(Rust 서비스·compose) 설계에 넘기고, F-03은 문서 한 문장 수정이다.
