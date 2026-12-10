---
title: SAR-PLUGIN-RELEASE-016-OPS 검증 보고
status: draft
updated: 2026-12-10
owner: ops
tasks: [SAR-PLUGIN-RELEASE-016-OPS]
summary: "플러그인 0.1.6 릴리스 준비(버전 올림·시험·묶음·해시 기록, 게시 전까지)"
---

# SAR-PLUGIN-RELEASE-016-OPS 검증 보고

판정: 게시 전 준비 통과. 태그·GitHub 릴리스·서버 접속은 하지 않았다(lead 몫, [plugin-release](../../../docs/operations/plugin-release.md) 5.2~6절).

## 커밋과 경로

- `BUILT`: `f888bf3996b87296ead934d7af72130845974a54` (버전 올림 커밋)
- 해시 기록 커밋: `5fedf3448a683ae21ed5c5d1967efe7ba58486fc` (`adapters/releases/0.1.6.sha256`)
- `$OUT`: `C:/Users/shin/orca/workspaces/KnowsLink/ops/.fullops/local/plugin-release/0.1.6-r1` (커밋 안 함, 지우지 않음)
- 묶음은 커밋 직전의 작업 트리에서 만들었다. 커밋 내용과 같다. 커밋 뒤 재생성은 하지 않았다.

## 1·2절

- node `v22.22.2`, 시작 시 `git status --porcelain` 출력 없음, 시작 HEAD `378b96ad`.
- `BASE`는 태그 `plugin-v0.1.5`(`30fa4508`). 묶음 대상 diff 10개 파일(RSI-53·55·56). 서버 diff(`install_files.go`·`public-ingress.yml`, `5e146356..HEAD`) 출력 없음.
- `plugin-v0.1.6` 태그(로컬·원격) 없음, 릴리스 `release not found`, 공개 `install/0.1.6/` 404(`0.1.5`는 200).
- 0.1.5 → 0.1.6: 8개 파일 16줄. `docs/hosts.md` 괄호는 "운영에는 0.1.4" → "0.1.5", 조사 2곳(`0.1.6이`, `0.1.6은`)을 맞췄다.

## 3·4절

- `npm ci`·`check`·`test` 종료 0, `all 18 test files passed`. `test_get_registered.py` 마지막 줄 `OK (Core 7.7.0)`.
- `package_plugin.py --verify` 종료 0:
  - `grok|claude|codex|claude-desktop|orca-linux extracted standalone MCP test exit=0` (5줄)
  - `grok|claude|codex preparation/private-folder boundaries PASS` (3줄)
- `REPRODUCIBLE`. `sha256.txt`:

```
ae8985b9ec5772e18e80d4057b8be5510f350870911ff5b49d8e4c6af2f62fd4 *knowslink-claude-plugin.zip
27b264b9ff5b6b6a0d51bccaa1256c2ebbaf5810bbaef80ca09729bdb01c731c *knowslink-codex-plugin.zip
498ba57089ad07892a712c6577278b30ff898fb6f7152fda8aa9b6a20a3b05b1 *knowslink-orca-linux.tar.gz
3a0669489c9b16053f3e43802e63cef61a682eaa634392bd3044b238c6c3ba43 *knowslink-setup.ps1
a7b871b0bed129903559d664bcbedb7f374985767e4e2e9320e405fbbabd79e7 *knowslink-setup.sh
```

- 설치기: CR 0개, `$Version`/`$Base`·`VERSION`/`BASE` 모두 0.1.6.
- `claude plugin validate`(2.1.341): `x/knowslink`와 `x` 둘 다 종료 0, `✔ Validation passed with warnings`.

## 경고(합격 기준 허용, 고치지 않음)

- `x/knowslink`: `register.ts` 20건·`register.test.ts` 35건의 타입 경고. `adapters/hooks`는 `plugin-v0.1.5` 이후 변경 없음.
- 같은 대상: 디렉터리 제출용 점검의 `LICENSE_MISSING`·`ICON_MISSING`. GitHub 릴리스 설치 경로에는 영향 없다.
- `x`: marketplace `description` 없음.

## 남은 일 (lead)

`main` 병합·push 뒤 5.2(태그·릴리스, `BUILT=f888bf39…`), 5.3 공개 확인, 6절 기록.

## 게시 결과 (lead, 5.2~5.3)

- 태그 `plugin-v0.1.6` → `0b196b17cb0892e57bd6e3a2872dfde7cbb77dec`(main). 게시 전 `RECORD-OK`, `BUILT..SHA` 묶음 대상 diff 없음, 게시 파일 5개 해시가 `SHA256SUMS`와 같음.
- GitHub 릴리스 https://github.com/tourbut/KnowsLink/releases/tag/plugin-v0.1.6 : `isDraft=false`, 자산 6개.
- 서버 가져오기: 공개 `install/0.1.6/knowslink-setup.sh` 200까지 7회(1분 간격) 대기, 공개 5파일 sha256 일치 → `PUBLIC-OK`. 서버 접속 없음.