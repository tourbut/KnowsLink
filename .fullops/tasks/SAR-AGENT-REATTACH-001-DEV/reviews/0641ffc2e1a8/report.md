# SAR-AGENT-REATTACH-001-DEV 리뷰 보고

- base: bd377fe99f6b4285db547510bf889da701689821
- head: 0641ffc2e1a811906ee57a7cf6fdb434f0b030c3
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-ecc4247d
- 초점(lead 지정): a0a3688(accept, `reviews/a0a3688fbc2e/report.md`)에서 0641ffc까지의 수정분만 본다. 나머지 범위는 다시 보지 않았다. 테스트는 돌리지 않았다.

## 요약

이전 발견 F-01·F-02·F-03이 모두 처리되었다. 새 결함 없음. high 0, medium 0, low 0.

1. **F-01 원격 동의 기본값:** `remoteConsent` GET은 이제 `view["Reattach"]`를 넣지 않는다(remote_auth.go:365-366). 템플릿 `reattach`는 `{{if not .Reattach}} checked`라 '새 에이전트'가 기본 선택된다. 서버가 이어 쓰기를 수행하는 유일한 경로는 POST의 `r.PostForm.Get("reattach")`(:389)다. 명시 선택 없이는 빈 값이라 새 agent가 된다. 422 재표시(:392, :398)는 주인이 직접 제출한 값만 되돌려 보인다. `reattachDefault`는 이제 로컬 `device.go:182`에서만 쓰인다. 로컬은 지문 비교가 있어 지시서대로다.
2. **경고 문구 ko/en:** `reattach` 템플릿에 '이 연결 요청을 직접 시작한 경우에만 이어 쓰세요. 기존 연결은 끊깁니다.'가 있고(remote_auth.go:328), `enMember`에 같은 키의 영어 번역이 있다(i18n_en_member.go:272). CSS `fieldset:has(input[name=reattach][value=""]:checked) .reattach-warn{display:none}`은 '새 에이전트' 선택 시 숨긴다. `:has`를 모르는 브라우저에서는 항상 보이므로 실패 쪽으로 안전하다. 테스트가 원격 기본 선택과 경고 문구를 확인한다(reattach_test.go:213-218).
3. **F-02 D07 기록:** database-design.md에 원격 교체가 동의 시점에 일어나고 교환 실패 시 토큰 없는 install만 남는다는 점, 영향이 가용성뿐이라는 판단이 기록되었다. 코드(`approveRemote` → `rekey`)와 맞다.
4. **F-03 주석·D05:** `Grant` 주석과 interface-design.md '유지'에 재확인한 이어 쓰기가 생성 규칙의 유일한 예외라는 점이 들어갔다. `rekey` 동작과 맞다.
5. **새 보안 문제:** 없다. 수정은 기본값 제거, 정적 문구, CSS뿐이다. 서버 측 owner·철회·`reauthWindow`·CSRF 검사는 그대로다.

## 발견 사항

없음.

관찰(발견 아님): 경고는 공유 템플릿이라 로컬 기기 동의 화면에도 나온다. 로컬은 이어 쓰기가 기본 선택이라 경고가 처음부터 보인다. 내용이 로컬에도 맞아 문제없다.

## 결론

accept. high 없음. 배포 뒤 실제 이어 쓰기 확인은 이전 보고대로 남는다.
