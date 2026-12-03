---
title: SAR-PEER-NAME-DEPLOY-001-OPS 배포·게시 준비 보고
status: review
updated: 2026-12-03
owner: ops
tasks: [SAR-PEER-NAME-DEPLOY-001-OPS]
summary: "relay 배포 스크립트(relay만 교체, mcp 무변화 확인)와 설치 묶음 0.1.3 게시 스크립트를 준비했다. 로컬 compose로 새 relay 기동·롤백을 확인했다. 운영 접속·실행은 하지 않았다"
---

# SAR-PEER-NAME-DEPLOY-001-OPS 배포·게시 준비 보고
ops는 서버에 접속하지 않았다. 실행은 주인이 하며 순서는 **배포 → 게시 → 각 PC 재설치**다.
## 대상과 범위
- 운영 `3cdab72a`(D107) → `ea47db7c4ec802485f0df46f73d22ca61bc5c08c`. `.fullops/` 밖 변경 21개: relay Go 6, `web/src/i18n/dict.json` 1(이미지에 내장되어 relay와 함께 다시 빌드), adapters 13(이미지 아님), docs 1. **mcp·db·compose·Dockerfile·deploy 변경 없음 → mcp 이미지는 그대로**, ingress·DB 변경 불필요.
- 0.1.3 버전 상향 커밋은 adapters 파일을 바꾸므로 목록 대조에 걸린다. 그래서 배포 SHA는 위 `ea47db7c` 전체 40자로 준다(이미 origin/main에 있다. `.fullops/`만 다른 후손이면 괜찮다).
## 배포 [deploy-ea47db7c.sh](deploy-ea47db7c.sh) SHA256 `20ead8f5d1987b72bc40c1cf989962c9725fc8a3b7c8e93ccbe780a63e6d2c91`
- 사전 점검: HEAD=`3cdab72a`, 변경 목록 21개 정확 대조, `mcp/` diff 없음, 마이그레이션 동일, 컨테이너 Config.Image 이름 정규화(`:latest`), 롤백 태그 덮어쓰기 금지, 공개 `/v1/contacts?names=1` 무토큰 401·`/internal/mcp/*` 404, 상태 전(read-only).
- 백업 → 롤백 태그 1개(`knowslink-rollback:3cdab72a-relay-peername001`) → 체크아웃 → `build relay` → `up --no-build --no-deps --wait relay`(beta.sh `up`은 mcp까지 다시 빌드해서 쓰지 않음, 이력 줄은 같은 형식으로 남김).
- 검사: local·mcp-network·mcp 8090/8080·skills·webui·`events/stream` 무토큰 401(로컬 8090·8080, 공개)·contacts 401·`web app=true`, relay 이미지 변경, **mcp 이미지·컨테이너 id·시작 시각 불변**, postgres·redis·cloudflared 불변, ingress 파일 sha256 불변, 상태 전후 비교. 실패하면 스스로 롤백한다.
- 롤백(서버): `bash /tmp/deploy-ea47db7c.sh rollback`(태그 복원, 체크아웃 `3cdab72a`, relay만 재생성, 같은 검사). relay는 몇 초 재시작, 그동안 `/mcp`는 502.
- 한계: 이름 해석 규칙은 토큰이 있어야 보인다. 무토큰 검사는 옛·새가 같아서 새 이미지 여부는 image id 변경·체크아웃으로 본다. 규칙 동작은 배포 뒤 쿠어 계정으로 확인한다.
## 게시 [publish-0.1.3.sh](publish-0.1.3.sh) SHA256 `826d6841ff63bb124896803efe053a9abba1c8e2b81eee73b7a79b84ae2b7080`
- 사전 점검: **서버 HEAD가 `ea47db7c`를 포함**(아니면 중단 = 배포 먼저), relay healthy, `install/0.1.2`·`0.1.1`이 게시 해시 그대로, `install/0.1.3` 없음, 올린 3파일 해시·설치기 0.1.3 고정·두 ZIP 해시 고정. 0.1.2 해시는 D108 보고, 0.1.1은 SAR-AUTOSETUP-001-OPS 보고의 값이다.
- 배치는 스테이징 후 `mv -T` 한 번. 확인은 디스크·로컬 8080·공개 주소에서 sha256, `notes.txt` 404, 0.1.2·0.1.1 설치기 불변. 실패하면 `.0.1.3.failed-<시각>`으로 개명(삭제 없음). `check`·`verify`·`abort` 모드가 있다.
## 묶음 0.1.3 (`package_plugin.py --verify` 통과, `--release` 두 번 같은 해시, 설치기 LF·`$Version='0.1.3'`)
| 파일 | bytes | SHA256 |
|---|---|---|
| knowslink-setup.ps1 | 35267 | `edb8f639690528c8e3d8dac3e674a48f8165c061c0ea6a9ef3783f4f132376ad` |
| knowslink-claude-plugin.zip | 326659 | `6fdc59107b3a4c995d38a8659386f393de3fdb6e0593ed82bd555477421bc2c8` |
| knowslink-codex-plugin.zip | 317391 | `279432cf8eb743c4eb07f432d4b46d7c7f311a98a3dc4e94e7a8a01a67010f7e` |
- 버전: `adapters/.{claude,codex,cursor,grok}-plugin/plugin.json`, `manifest.json`, `src/mcp.ts`(serverInfo), `adapters/README.md`, `docs/hosts.md`(0.1.2 때와 같은 파일). 산출물은 `.devtools/SAR-PEER-NAME-DEPLOY-001-OPS/r1/0.1.3/`(커밋 안 함). 병합 뒤 다시 만들어 해시가 다르면 주인에게 알린다.
## 주인 실행 순서
1. 배포: `scp .fullops/tasks/SAR-PEER-NAME-DEPLOY-001-OPS/qa/deploy-ea47db7c.sh shin@64.176.237.173:/tmp/` → `ssh shin@64.176.237.173 'sha256sum /tmp/deploy-ea47db7c.sh && bash /tmp/deploy-ea47db7c.sh deploy ea47db7c4ec802485f0df46f73d22ca61bc5c08c'`.
2. 게시: `ssh … 'mkdir -m 0700 /tmp/knowslink-0.1.3'` → `scp` 묶음 3파일 + `publish-0.1.3.sh` → `ssh … 'sha256sum /tmp/publish-0.1.3.sh && bash /tmp/publish-0.1.3.sh publish'`(`check`는 점검만).
3. 각 PC 재설치: Orca 봇은 설치본 node로 `orca install`(SAR-ORCA-INSTALL-ERR-001: node.exe를 건드리지 않고 끝난다). Claude Code·Codex는 0.1.3 설치기 `& ([scriptblock]::Create((irm https://link.knowslog.com/install/0.1.3/knowslink-setup.ps1))) -App claude -Lang ko`(`-App codex` 가능).
## D12 한 줄
`.fullops/docs/operations/ops-guide.md`에 "이름 해석 relay 배포·설치 묶음 0.1.3 준비" 절을 더했다.
## 검증(lite)
- 로컬 compose(프로젝트 `kl-peername`, 실제 `compose.ops.yaml`): 옛 `3cdab72a` up → 검사 → 롤백 태그 → `ea47db7c` 체크아웃 → relay만 빌드(27초)·교체 → relay 이미지 변경, mcp 이미지·시작 시각·postgres·redis 불변, events 401×4·healthz 200·owner 401·web 200·`web app=true` → 태그 복원·체크아웃 `3cdab72a`·relay 재생성 → relay가 옛 id, mcp 불변, 같은 검사 통과.
- 게시 스크립트: 가짜 서버(가짜 docker·로컬 HTTP)로 check·publish·재게시 거부·변조 뒤 verify 실패·abort, 서버 HEAD에 대상이 없을 때 중단을 확인했다. `bash -n`, LF(CR 0), `npm run check`·묶음 `--verify` 통과.
- 정리: `kl-peername` 컨테이너·볼륨·망·이미지·롤백 태그는 이름으로 지웠다. 못 한 것: 서버 전체 실행, 실제 Claude Code·Codex·Orca 재설치.
## 배포 뒤 확인(2026-12-03, D110 주인 승인·쿠어 실행)
| 대상 | 결과 |
|---|---|
| relay `ea47db7c` | 서버 sha256 일치, deploy 종료 0, head=ea47db7c, relay healthy·재시작 0, mcp·postgres·redis·cloudflared 불변, 상태 전후 동일 |
| install/0.1.3 | 해시 4개 일치, check 통과, PUBLISHED 0.1.3, 로컬·공개 sha256 ok, notes 404, 0.1.2·0.1.1 불변 |
| 각 PC 재설치 | 쿠어 봇: 0.1.3 plugin.js로 `orca install`(401 조치 뒤). 이 PC는 설치기 이력이 없어 설치기 미실행. 결과는 쿠어 확인 뒤 |
