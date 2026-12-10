---
title: SAR-PLUGIN-RELEASE-015-OPS 검증 보고
status: draft
updated: 2026-12-10
owner: ops
tasks: [SAR-PLUGIN-RELEASE-015-OPS]
summary: "플러그인 0.1.5 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)"
---

# SAR-PLUGIN-RELEASE-015-OPS 검증 보고

판정: 게시 전 준비 통과. 태그·GitHub 릴리스·서버 접속은 하지 않았다(lead 몫, [plugin-release](../../../docs/operations/plugin-release.md) 5.2~6절).

## 커밋과 경로

- `BUILT`: `426bdd508dabe97810dcf7601bdc4fe971382955` (버전 올림 커밋)
- 해시 기록 커밋: `55c172f86cf8aab5c906a3378aba616c7a25611f` (`adapters/releases/0.1.5.sha256`)
- `$OUT`: `C:/Users/shin/orca/workspaces/KnowsLink/ops/.fullops/local/plugin-release/0.1.5-r1` (커밋 안 함, 지우지 않음)
- 묶음은 커밋 직전의 작업 트리에서 만들었다. 커밋 내용과 같다(커밋 뒤 `git status` 깨끗). 커밋 뒤 재생성은 하지 않았다.

## 1·2절

- node `v22.22.2`, 시작 시 `git status --porcelain` 출력 없음.
- `BASE`는 `DEPLOYED=5e146356`(태그 `plugin-v0.1.4` 없음). 묶음 대상 diff는 RSI-47·RSI-48 파일 14개. 서버 diff(`install_files.go`·`public-ingress.yml`) 출력 없음.
- `plugin-v0.1.5` 태그(로컬·원격) 없음, 릴리스 `release not found`, 공개 `install/0.1.5/` 404.
- 0.1.4 → 0.1.5: 8개 파일 16줄. `docs/hosts.md` 괄호는 "운영에는 0.1.3" → "0.1.4"(공개 `install/0.1.4/` 200 확인).

## 3·4절

- `npm ci`·`check`·`test` 종료 0, `all 15 test files passed`. `test_get_registered.py` 마지막 줄 `OK (Core 7.7.0)`.
- `package_plugin.py --verify` 종료 0:
  - `grok|claude|codex|claude-desktop|orca-linux extracted standalone MCP test exit=0` (5줄)
  - `grok|claude|codex preparation/private-folder boundaries PASS` (3줄)
- `REPRODUCIBLE`. `sha256.txt`:

```
a76dfa2331eae92ad7530e9eaa22643345d5e0cf5a3f5165d4de123ed0f13ab3 *knowslink-claude-plugin.zip
5d7c359263440b66687c1ebb7de596354c84afe60031fbac72f83dd1a53f31af *knowslink-codex-plugin.zip
7a62f4204eb2b03b4a36843b89e79bb0d1ce03401ed3a0c216ced77deafb9566 *knowslink-orca-linux.tar.gz
dd4f918648aeb42627e6f0f5f58a4ff26d15ee39fd512b6484d719755212ac5c *knowslink-setup.ps1
6e5368c0e0824437b2148c57367a44c8467394ad9b34669a068b1986ee0f08fc *knowslink-setup.sh
```

- 설치기: CR 0개, `$Version`/`$Base`·`VERSION`/`BASE` 모두 0.1.5.
- `claude plugin validate`(2.1.341): `x/knowslink`와 `x` 둘 다 `✔ Validation passed with warnings`.

## 경고(합격 기준 허용, 고치지 않음)

- `x/knowslink`: `register.ts` 20건·`register.test.ts` 35건의 타입 경고. 두 파일은 `DEPLOYED` 이후 변경 없음.
- 같은 대상: 플러그인 디렉터리 제출용 점검에서 `LICENSE_MISSING`(거부 사유)·`ICON_MISSING`. GitHub 릴리스 설치 경로에는 영향 없고, 디렉터리에 제출하려면 먼저 해결해야 한다.
- `x`: marketplace `description` 없음.

## 게시 결과 (lead, 5.2~5.3)

- 태그 `plugin-v0.1.5` → `30fa4508e02071ec349d6de1d314c01deaa456e8`(main). 게시 전 `RECORD-OK`, `BUILT..SHA` 묶음 대상 diff 없음, 게시 파일 5개 해시가 `SHA256SUMS`와 같음.
- GitHub 릴리스 https://github.com/tourbut/KnowsLink/releases/tag/plugin-v0.1.5 : `isDraft=false`, 자산 6개. auto mode에서 `gh release create` 통과.
- 서버 가져오기(plugin-puller): 공개 `install/0.1.5/knowslink-setup.sh` 200까지 10회(1분 간격) 대기, 공개 5파일 sha256이 `SHA256SUMS`와 같음 → `PUBLIC-OK`.
- 첫 GitHub 릴리스 경로 게시다. 서버 접속은 하지 않았다.