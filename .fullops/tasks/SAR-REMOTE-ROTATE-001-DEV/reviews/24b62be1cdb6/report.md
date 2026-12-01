# SAR-REMOTE-ROTATE-001-DEV 리뷰 보고

- base: 0f59bb3840b41e71562dbdff6045ed60f00d8bdf
- head: 24b62be1cdb69f31624ff1272b6e461dbdf0d54e
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-b033894d

## 요약

웹 `mode=rotate` 완료가 이제 `rotateLocal`로 로컬 키만 철회한다. live 원격 install의 kid(`remoteKids`)는 남아서 sweep이 install·토큰·routine·에이전트를 지우지 않는다. 재연결 `rekey`는 `dropInstalls` 뒤 같은 함수를 불러 이전과 같은 결과(모든 키 철회, live grant는 새 kid만)를 낸다. 문구 ko·en와 설계 문서 3건이 동작과 맞다.

보안 점검:
- 옛 로컬 키: `Revoked`가 서고 `Changed`는 첫 철회 시각만 쓴다. 테스트가 옛 credential `principal`과 옛 키 서명 ingest 거부를 확인한다.
- 원격 kid 판정: `remoteInstall` 검사(만료·owner 활성·agent 미철회·키 활성·개인키와 공개키 일치)를 통과한 install만 남긴다. 만료 install의 키는 로컬로 보고 철회한다.
- grant 범위: live grant만 모으고, `grantLive`가 모든 스냅샷 kid 활성을 요구하므로 원격 kid만 담은 grant는 그대로다. 로컬 kid가 있던 grant만 그 자리에 새 kid를 받는다. 새 kid는 5분 재인증 owner의 지문 승인을 거친 키다(interface-design `/home/connect`).
- 합성 owner API `/v1/.../keys` 회전은 계속 전체 철회한다. architecture.md 194행의 "합성 키 회전은 기존 전체 철회 동작"과 맞다.

검증: lint.json(head 37ba7084, product-lint·product-test 통과). 리뷰 사본에서 `go test ./internal/relay -run 'Rotate|Reattach|Remote|Revoked|Grant' -count=1` 통과. 37ba7084 뒤 커밋은 `.fullops` 기록만 바꾼다.

## 발견 사항

없음. SIZE-001 경고(connections.go 303줄, remote_auth.go 574줄)는 이전부터 상한 근처·초과였고 이번 변경의 결함이 아니다.

## 결론

accept. high 0.
