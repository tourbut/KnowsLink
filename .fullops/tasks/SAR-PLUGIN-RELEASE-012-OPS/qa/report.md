---
title: SAR-PLUGIN-RELEASE-012-OPS 로컬 adapter 설치 묶음 0.1.2 게시 준비 보고
status: review
updated: 2026-12-03
owner: ops
tasks: [SAR-PLUGIN-RELEASE-012-OPS]
summary: "플러그인 0.1.1→0.1.2 갱신, 0.1.2 묶음 해시, 서버 install/0.1.2 게시 스크립트를 준비했다. relay 재배포는 필요 없다. 운영 접속·실행은 하지 않았다"
---

# SAR-PLUGIN-RELEASE-012-OPS 게시 준비 보고
ops는 서버에 접속하지 않았다. 게시는 주인이 실행하며 순서는 D106 → D107 → 0.1.2다.
## 바꾼 파일 (커밋 `b00d626d`)
- 버전: `adapters/.{claude,codex,cursor,grok}-plugin/plugin.json`, `adapters/manifest.json`, `adapters/src/mcp.ts`(MCP serverInfo). `package_plugin.py`는 claude plugin.json에서 버전을 읽으므로 코드 변경이 없다.
- 문서: `adapters/README.md`(현재 버전·validate 기대값 3곳), `docs/hosts.md`(설치 명령 `install/0.1.2`, 고정 버전 문구). 버전을 검사하는 시험은 없었다.
- 0.1.1로 남긴 곳: `docs/operations.md`의 과거 기록(0.1.1 게시 사실)과 `web/package-lock.json`의 무관한 패키지.
## relay 재배포가 필요한가: 아니오
- 회원 화면은 더 이상 설치 명령을 보이지 않는다(`autosetup_guide_test.go`가 `knowslink-setup.ps1`·PowerShell 노출을 금지). relay Go·web 코드에 `0.1.x`가 없다. 따라서 D107 다음 배포에 묶을 relay 변경이 없다.
- 공개 ingress는 `/install/<semver>/knowslink-*.(ps1|zip)`를 이미 허용한다. relay는 `install/` 아래 어떤 semver 폴더든 읽기 전용으로 낸다. 새 폴더만 두면 되고 재시작·ingress·DB 변경이 없다.
## 묶음 (`package_plugin.py --verify` 통과, `--release` 두 번 같은 해시)
| 파일 | bytes | SHA256 |
|---|---|---|
| knowslink-setup.ps1 | 35267 | `21adc1e40ccf55811ade824e81b51e25bb3d023a11c9fdbeabfdee3cf248a320` |
| knowslink-claude-plugin.zip | 325421 | `2d1886db9983423fb8d59b96d809f64ddc218710dbf5fee001967c8465a4f61f` |
| knowslink-codex-plugin.zip | 316154 | `037eb37130a9991b455619a82a25aaa98f72807dde9bd081e8e2a3d92ffa0991` |
- 설치기는 LF(CR 0), `$Version='0.1.2'`, `$Base=…/install/0.1.2`이고 두 ZIP 해시를 안에 고정한다. 산출물은 `.devtools/SAR-PLUGIN-RELEASE-012-OPS/r1/0.1.2/`에 있고 커밋하지 않았다. 바이트는 병합 커밋과 무관하게 소스 내용으로 정해진다(고정 ZIP 시각). 병합 뒤 다시 만들 경우 위 해시와 같아야 하며 다르면 주인에게 알린다.
## 게시 스크립트 [publish-0.1.2.sh](publish-0.1.2.sh) SHA256 `d789656d83901f36332e6861be791096c9c9469ef881e0617a55733eabec469e`
- 주인 실행: 묶음 3파일을 올린다. `ssh shin@64.176.237.173 'mkdir -m 0700 /tmp/knowslink-0.1.2'` → `scp` 3파일 + 스크립트 → `ssh … 'sha256sum /tmp/publish-0.1.2.sh && bash /tmp/publish-0.1.2.sh publish'`(`check`는 점검만).
- 사전 점검: 서버 checkout에 D107 `3cdab72a`가 조상(아니면 중단), relay healthy, `install/0.1.1` 3파일이 게시 해시 그대로(0.1.1 해시는 SAR-AUTOSETUP-001-OPS 보고), `install/0.1.2` 없음, 올린 폴더가 정확히 3파일·기대 해시·설치기 고정 문구(0.1.2, 두 ZIP 해시).
- 배치: `install/.0.1.2.stage.<pid>`에 복사(0755/0644) → 해시 대조 → `mv -T`로 한 번에 `install/0.1.2`. 일부만 보이는 순간이 없다.
- 확인: 디스크, relay 로컬 `127.0.0.1:8080`, 공개 주소 모두에서 3파일 sha256 일치, `notes.txt` 404, 설치기 `text/plain; charset=utf-8`, 0.1.1 설치기 바이트 그대로.
- 롤백: 게시 확인이 실패하면 스크립트가 `install/0.1.2`를 `.0.1.2.failed-<시각>`으로 개명한다(삭제 없음, 공개는 404, 다시 실행 가능). 성공한 뒤의 되돌리기는 폴더를 건드리지 않고 안내(docs·공지)를 0.1.1로 되돌리는 것이다. 사용자가 이미 받은 0.1.2는 고정 해시라 바뀌지 않는다. 불가피하면 `abort`로 개명한다. 0.1.1·0.1.0은 어떤 경로로도 쓰지 않는다.
## 로컬 검증
- `npm run build`·format·lint·typecheck 통과. 묶음 `--verify`(grok·claude·codex·desktop의 추출 MCP 시험, 준비·개인 폴더 경계) 통과. 추출한 claude·codex 묶음의 `package.json`·plugin.json·MCP `serverInfo` = 0.1.2. `claude plugin validate`는 통과(경고만).
- 스크립트: `bash -n` 통과, LF. 가짜 서버 상태(0.1.1 대역·가짜 docker·로컬 HTTP)로 게시 성공, 재게시 거부, 확인 실패 시 개명, 변조 후 verify 실패, abort를 확인했다. 시험 작업물은 `.devtools/SAR-PLUGIN-RELEASE-012-OPS/`에 있다.
- Orca 봇: 설치는 저장소 checkout에서 빌드하는 절차(`orca install`, `sh scripts/install_bot_mcp.sh`)라 `install/0.1.2`와 무관하다. 병합 커밋을 checkout해 다시 설치하면 0.1.2가 된다. 절차 문서 변경은 없다.
- 못 한 것: 실제 Claude Code·Codex 호스트에 설치기 실행(사용자 설정을 바꾼다). Codex 0.169.0은 있으나 `codex plugin` 설치는 격리 홈 없이 하지 않았다. 서버·공개 주소 실행. D106·D107 배포 여부는 서버 HEAD 점검에 맡겼다.
## 게시 뒤 확인(D108, 2026-12-03 주인 실행)
| 대상 | 결과 |
|---|---|
| install/0.1.2 3파일 공개 sha256 | D108 exit 0: 로컬 8080·공개 주소 3파일 sha256 일치, notes.txt 404, 0.1.1 그대로. 실제 호스트 재설치는 쿠어 PC부터 진행 중 |
