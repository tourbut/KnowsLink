---
title: RSI-92 검증 보고
status: draft
updated: 2026-12-10
owner: tester
tasks: [RSI-92]
summary: test-autosetup이 scripts/autosetup/test_*.py를 전부 돌려 빠진 설치기 시험 2개를 lint 게이트에 넣기
---

# RSI-92 검증 보고

판정: 통과. `Makefile`의 `test-autosetup`이 `scripts/autosetup/test_*.py`를 이름 목록 없이 차례로 돌고, 첫 실패에서 멈춘다.

## 검증 (Windows 11, 대상 SHA f2005730, base 7e00044f)

- 변경 전 `python3 scripts/make.py test`: exit 0, 87초.
- 변경 후 같은 명령: exit 0, 104초(+17초). `test_console_encoding` PASS 5건·OK, `test_get_registered` OK(5.1·7), `test_linux_fresh` PASS 5건·OK. 커밋 전 실행이며 `Makefile` 내용은 f2005730과 같다.
- 두 실행 모두 `go test`는 캐시(`cached`)다.
- 실패 경계: `make.py -C <사본> test` exit 2. `test_a` OK 뒤 `test_b` 실패에서 멈췄고 `test_c`는 돌지 않았다.
- `fullops lint --from 7e00044f`: exit 0, `통과: head f20057301332 / ERROR 0 / WARNING 0`.
- `fullops rsi check RSI-92`: `검사(e68ca08a67aa..f20057301332): 위반 0건`.
- 기존 시험·설치기 파일 변경 없음(f2005730의 변경 파일은 `Makefile` 하나).

## 지시서와 다르게 한 것

- 실패 시험을 작업 트리에 심지 않았다. `AGENTS.md`가 worker의 삭제·이동 정리를 금지해 되돌릴 수 없기 때문이다.
- 대신 `D:/workspace/KnowsLink/.devtools/RSI-92/planted/`에 `Makefile` 사본을 두었다. 사본은 `test-autosetup` 외 test 묶음만 `@true`로 덮었고, `test`와 `test-autosetup` recipe는 그대로다. 이 폴더는 남겨 두었다.

## 한계

- `Makefile`만 바뀌면 `fullops lint`는 `product-test`를 건너뛴다(`코드 파일 변경 없음`). 위 `make test`는 직접 실행한 것이다.
- Linux·macOS에서는 실행하지 않았다. `test_console_encoding`은 Windows가 아니면 SKIP하고, `test_linux_fresh`는 Windows의 Git bash와 가짜 도구로만 돌렸다.
