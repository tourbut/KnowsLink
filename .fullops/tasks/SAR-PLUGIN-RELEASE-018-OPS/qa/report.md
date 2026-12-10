---
title: SAR-PLUGIN-RELEASE-018-OPS 검증 보고
status: draft
updated: 2026-12-10
owner: ops
tasks: [SAR-PLUGIN-RELEASE-018-OPS]
summary: "플러그인 0.1.8 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)"
---

# SAR-PLUGIN-RELEASE-018-OPS 검증 보고

## 결과

[plugin-release.md](../../../docs/operations/plugin-release.md) 1~4절, 5.1 커밋까지 통과(`OLD=0.1.7`, `NEW=0.1.8`). 태그·릴리스·push·서버 접속·배포 없음.

| 항목 | 값 |
|---|---|
| `BUILT`(버전 올림 커밋) | `83dae1a10328fe31ee9d16d7498ba60ea6a5245a` |
| 해시 기록 커밋 | `ae55bef3bc3a32b30dde73b42abcdeae31a79fa7` |
| `$OUT` | `C:/Users/shin/orca/workspaces/KnowsLink/ops/.fullops/local/plugin-release/0.1.8-r1` |
| 환경 | node v22.22.2, Windows Git Bash |

묶음은 커밋 직전 작업 트리에서 만들었고, 그 트리를 그대로 `83dae1a1`로 커밋했다(커밋 뒤 다시 만들지 않음).

## 확인

- 1절: 작업 트리 깨끗. `plugin-v0.1.7`(4b7da3bf) 대비 묶음 대상 diff 7개 파일, 서버 diff(`install_files.go`·`public-ingress.yml`, 기준 `5e146356`) 출력 없음.
- 2절: 태그 `plugin-v0.1.8` 없음, `gh release view` `release not found`, 공개 `install/0.1.8/knowslink-setup.ps1` 404. 8개 파일 16줄 변경, 남은 `0.1.7`은 `docs/hosts.md`의 "운영에는 0.1.7" 한 곳(의도).
- 3절: `npm ci`·`check`·`test` exit 0, `all 23 test files passed`. `test_get_registered.py` exit 0, `OK (Core 7.7.0)`.
- 4절: `--verify` exit 0, 아래 줄. 두 번 생성 `REPRODUCIBLE`. 설치기 두 개 CR 0개, `Version`/`VERSION`·`Base`/`BASE`가 0.1.8.

```text
grok extracted standalone MCP test exit=0
claude extracted standalone MCP test exit=0
codex extracted standalone MCP test exit=0
claude-desktop extracted standalone MCP test exit=0
orca-linux extracted standalone MCP test exit=0
grok preparation/private-folder boundaries PASS
claude preparation/private-folder boundaries PASS
codex preparation/private-folder boundaries PASS
```

`sha256.txt` 5줄과 크기(byte):

```text
cf73796acd42052403340527fb8a07f455d9476e11dc54b5397341723754d0da  knowslink-claude-plugin.zip   332361
fbf874a7cef8d0865dd82428ea4ec0e9ab81954035bc60a869a44666b3fa67b3  knowslink-codex-plugin.zip    323093
633e24fb7e67127daaa14d530b71e3ebcdb56f7bddc02ea6f450a1d9c8f2e2c3  knowslink-orca-linux.tar.gz   285144
6a5bc6b23eec97b4e8ef8e56e0fd72e3cfd7dd8b7ad576f74857b9fedd958ab3  knowslink-setup.ps1           35267
8a4e554839aee995a83c09765c97d92d7b1b42531beaece0e2d23fc9fd698f55  knowslink-setup.sh            5270
```

`claude plugin validate` 두 결과:

- `x/knowslink`: `✔ Validation passed with warnings`. 경고는 `hooks/register.ts`·`register.test.ts`의 TS 타입 경고(이 판에서 두 파일 변경 없음), 디렉터리 제출 전용 `LICENSE_MISSING`·`ICON_MISSING`.
- `x`(marketplace): `✔ Validation passed with warnings`. 마켓 `description` 없음 1건.

## 남은 일(lead)

병합·push 뒤 5.2(태그·`gh release create`, 자산은 `$OUT/a/0.1.8/knowslink-*`와 `$OUT/SHA256SUMS`), 5.3(`PUBLIC-OK`), 6절 기록(RSI-63·RSI-64 `fullops rsi release`). `$OUT`은 지우지 않는다.

## 게시 결과 (lead, 5.2~5.3)

- 태그 `plugin-v0.1.8` → `f2da7aa21850565f3c4828f8fddbc36a03e02660`(main). 게시 전 `RECORD-OK`, `BUILT..SHA` 묶음 대상 diff 없음, 게시 파일 5개 해시가 `SHA256SUMS`와 같음.
- GitHub 릴리스 https://github.com/tourbut/KnowsLink/releases/tag/plugin-v0.1.8 : `isDraft=false`, 자산 6개.
- 서버 가져오기: 공개 `install/0.1.8/knowslink-setup.sh` 200까지 10회(1분 간격) 대기, 공개 5파일 sha256 일치 → `PUBLIC-OK`. 서버 접속 없음.