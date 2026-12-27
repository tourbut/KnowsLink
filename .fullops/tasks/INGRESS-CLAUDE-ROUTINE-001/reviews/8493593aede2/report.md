# INGRESS-CLAUDE-ROUTINE-001 리뷰 보고

- base: d6d2aa8b0ca1e55a1b30fcb19963377365758de3
- head: 8493593aede2c15ad41c835a99158042a897fda0
- snapshot: D:/workspace/.fullops-review-295939c9

## 요약

- `deploy/knowslink/tunnel/public-ingress.yml`: relay 규칙의 `/web/api/home/(…)` 목록에 `claude-routine-(set|switch|remove)` 하나만 더했다. relay가 `internal/relay/human_http.go:93`에서 등록하는 세 경로와 같고, 다른 경로는 넓어지지 않는다. 세 경로는 이미 공개된 `routine-set`과 같은 `humanAction` 처리기를 탄다.
- `scripts/check_public_ingress.py`: `internal/relay/*.go`(테스트 제외)의 `"POST /home…"` 등록을 읽어 `/web/api` 주소가 규칙에 맞는지 본다. `"…"+name` 꼴은 바로 앞 `for _, name := range []string{…}` 목록을 펼치고, 읽지 못한 꼴은 `unread`로 실패시키며, 20개 미만이면 실패한다. 경계 음성 3개(`claude-routine-x`, `claude-routine-set/x`, `routine-setx`)도 막힘을 확인한다.
- `docs/operations.md`: 위 검사 설명 한 줄. `Makefile`의 `lint` → `lint-config` → `python3 scripts/check_public_ingress.py`로 실제 연결되어 있어 문장과 동작이 맞다.
- QA 스크립트(preset skipped)는 diff만 읽었다. 적용 전 조회 실패는 백업·live 쓰기 전에 `die`, 적용 뒤 조회 실패는 `unread`로 재시도 후 WARNING이며, 지시서의 두 결함(`?/?` 조기 종료, `|| true`로 빈 값)을 없앤다.

검증:
- snapshot에서 `python scripts/check_public_ingress.py` → 통과(rc=0).
- 음성: scratchpad 사본에서 규칙의 `|claude-routine-(set|switch|remove)`만 뺀 뒤 실행 → `AssertionError: web paths the relay registers but the ingress blocks: ['/home/claude-routine-set', '/home/claude-routine-switch', '/home/claude-routine-remove']`. 검사가 실제로 누락을 잡는다.

## 발견 사항

없음. 참고: 검사의 등록 정규식은 `"POST /home/"+path`(공백 없음) 꼴만 펼친다. 꼴이 바뀌면 `/home/`가 누락으로 잡혀 큰 소리로 실패하므로 조용히 통과하는 경로는 없다.

## 결론

accept. high 0.
