---
title: SAR-PLUGIN-RELEASE-017-OPS 검증 보고
status: draft
updated: 2026-12-10
owner: ops
tasks: [SAR-PLUGIN-RELEASE-017-OPS]
summary: "플러그인 0.1.7 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)"
---

# SAR-PLUGIN-RELEASE-017-OPS 검증 보고

판정: 게시 전 준비 통과. 태그·GitHub 릴리스·서버 접속은 하지 않았다(lead 몫, [plugin-release](../../../docs/operations/plugin-release.md) 5.2~6절).

## 커밋과 경로

- `BUILT`: `e74cdc03e7131eefa4b757b8a7f1eac6bbab6cff` (버전 올림 커밋)
- 해시 기록 커밋: `bfb1f66665b75e001743bd78ea6216a5d98e8275` (`adapters/releases/0.1.7.sha256`)
- `$OUT`: `C:/Users/shin/orca/workspaces/KnowsLink/ops/.fullops/local/plugin-release/0.1.7-r1` (커밋 안 함, 지우지 않음)
- 묶음은 커밋 직전의 작업 트리에서 만들었다. 커밋 내용과 같다. 커밋 뒤 재생성은 하지 않았다.

## 1·2절

- node `v22.22.2`, 시작 시 `git status --porcelain` 출력 없음, 시작 HEAD `0aaed6fd`.
- `BASE`는 태그 `plugin-v0.1.6`(`0b196b17`). 묶음 대상 diff 5개 파일(RSI-57·58). 서버 diff(`install_files.go`·`public-ingress.yml`, `5e146356..HEAD`) 출력 없음.
- `plugin-v0.1.7` 태그(로컬·원격) 없음, 릴리스 `release not found`, 공개 `install/0.1.7/knowslink-setup.ps1` 404.
- 0.1.6 → 0.1.7: 8개 파일 16줄. `docs/hosts.md` 괄호는 "운영에는 0.1.5" → "0.1.6".

## 3·4절

- `npm ci`·`check`·`test` 종료 0, `all 20 test files passed`. `test_get_registered.py` 마지막 줄 `OK (Core 7.7.0)`.
- `package_plugin.py --verify` 종료 0:
  - `grok|claude|codex|claude-desktop|orca-linux extracted standalone MCP test exit=0` (5줄)
  - `grok|claude|codex preparation/private-folder boundaries PASS` (3줄)
- `REPRODUCIBLE`. `sha256.txt`:

```
d91720109138517d3d4d6be269797ec69b033578dc10cbe7f5013707fe32faba *knowslink-claude-plugin.zip
fb83bbf57d51ae317a3052338dce574bc14f1ceda5c7d3b364c23d45bae86f09 *knowslink-codex-plugin.zip
66c0721e58d16d9492c3beaa03ba69268a3fdb99750a1ccc2c5cb5886d79167d *knowslink-orca-linux.tar.gz
6607d2b27e66811c8be1fdbfc719e2e1546bbf04cd36c736af274b871d32d2fe *knowslink-setup.ps1
e798da0226e4f30367283053c80d294c04680efb482399f2aad0214513ceeae9 *knowslink-setup.sh
```

- 설치기: CR 0개, `$Version`/`$Base`·`VERSION`/`BASE` 모두 0.1.7.
- `claude plugin validate`(2.1.341): `x/knowslink`와 `x` 둘 다 종료 0, `✔ Validation passed with warnings`.

## 경고(합격 기준 허용, 고치지 않음)

- `x/knowslink`: 타입 경고 35건·20건(0.1.6과 같은 수, `adapters/hooks`는 `plugin-v0.1.6` 이후 변경 없음), 디렉터리 제출 점검 `LICENSE_MISSING` 등. GitHub 릴리스 설치 경로에는 영향 없다. 전문은 `$OUT/validate-*.log`.

## 남은 일 (lead)

`main` 병합·push 뒤 5.2(태그·릴리스, `BUILT=e74cdc03…`), 5.3 공개 확인, 6절 기록.

## 게시 결과 (lead, 5.2~5.3)

- 태그 `plugin-v0.1.7` → `4b7da3bf293724e97b7365b68e2aebf1219ab70f`(main). 게시 전 `RECORD-OK`, `BUILT..SHA` 묶음 대상 diff 없음, 게시 파일 5개 해시가 `SHA256SUMS`와 같음.
- GitHub 릴리스 https://github.com/tourbut/KnowsLink/releases/tag/plugin-v0.1.7 : `isDraft=false`, 자산 6개.
- 서버 가져오기: 공개 `install/0.1.7/knowslink-setup.sh` 200까지 3회(1분 간격) 대기, 공개 5파일 sha256 일치 → `PUBLIC-OK`. 서버 접속 없음.