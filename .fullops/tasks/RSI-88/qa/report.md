---
title: RSI-88 검증 보고
status: review
updated: 2026-12-10
owner: ops
tasks: [RSI-88]
summary: 설치기가 내려받는 Node 런타임을 22.22.2에서 보안 판 22.24.0으로 올리기
---

# RSI-88 검증 보고

## 변경

커밋 `f513b525`. `scripts/autosetup/knowslink-setup.ps1`, `scripts/autosetup/knowslink-setup.sh`, `scripts/install_bot_mcp.sh`의 Node 판과 SHA-256만 22.24.0으로 바꿨다.

## SHASUMS256.txt

출처: `https://nodejs.org/dist/v22.24.0/SHASUMS256.txt`

```
c43161714546e5d65752727747aa2cec49248b03429bc26d406a8c1b097cee85  node-v22.24.0-linux-arm64.tar.gz
041b90ba23e6cdf953295aa9eb437e4eba1e161eb492d52b63c1860ae428a463  node-v22.24.0-linux-x64.tar.gz
05f458a6f16a9f035b1ee8e007416892b081fc3e3ce89f8f60feba99a8efae61  node-v22.24.0-win-arm64.zip
4263b6f719b291ceec663d4416100e745429f3981e76eb97d362409e635e3366  node-v22.24.0-win-x64.zip
```

## 검증

- 네 URL을 각각 내려받아 `sha256sum -c`: 4개 모두 `OK`. `.sh`와 `install_bot_mcp.sh`는 같은 linux `.tar.gz` 두 개를 쓴다.
- 설치기가 꺼내는 항목(`node.exe`, `bin/node`)이 네 묶음에 모두 있다. win-x64 `node.exe --version`은 `v22.24.0`이다.
- `test_linux_fresh.py`, `test_get_registered.py`, `test_console_encoding.py`: 모두 통과. `.sh` 두 개 `bash -n` 통과.
- `fullops lint --from b3da2426`: ERROR 0, WARNING 0 (`make.py lint`, `make.py test` 통과).
- `fullops rsi check RSI-88`: 위반 0건.
- 못 한 것: 설치기를 처음부터 끝까지 실제 실행하지 않았다. linux·arm64의 Node는 실행하지 않았다.

## 남은 `22.22.2` (`git grep -n '22\.22\.2' -- scripts`)

| 위치 | 이유 |
|---|---|
| `knowslink-setup.sh:15`, `:63` | engines 하한 안내. 의도 |
| `package_plugin.py:37` | engines 하한. 변경은 추가 승인 대상 |
| `test_linux_fresh.py:27` | engines 안의 시스템 node 흉내. 기존 시험은 수정하지 않음 |
| `make.py:17` | 빌드 호스트 도구 경로. 설치기 아님 |

## 낡은 문서 (승인 범위 밖이라 고치지 않음)

- 병합 즉시 틀림(`install_bot_mcp.sh`): `docs/hosts.md:117`, `adapters/README.md:198`, `:205`.
- 다음 릴리스부터 틀림(배포 설치기): `docs/hosts.md:89`, `:200`, `:230`, `adapters/README.md:58`, `:513`.

## 남긴 임시 파일

`.fullops/local/rsi-88/`(받은 묶음 4개, `SHASUMS256.txt`, `want.txt`, 풀어 본 `node-v22.24.0-win-x64/node.exe`)을 지우지 않았다. 삭제 명령은 `scripts/shell_guard.py`가 거부했고, `AGENTS.md`는 worker의 삭제 정리를 금지한다.
