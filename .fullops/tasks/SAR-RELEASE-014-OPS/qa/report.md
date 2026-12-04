---
title: SAR-RELEASE-014-OPS 배포·게시 준비 보고
status: review
updated: 2026-12-04
owner: ops
tasks: [SAR-RELEASE-014-OPS]
summary: relay 허용 목록 배포(공개 ingress 정확 이름 규칙 교체 포함)와 설치 묶음 0.1.4(Windows 3·Linux 2) 게시 스크립트를 준비했다. 운영 접속·실행은 하지 않았다
---

# SAR-RELEASE-014-OPS 배포·게시 준비 보고
ops는 서버에 접속하지 않았다. 순서는 **배포(relay+ingress) → 게시 → 재설치**다.
## 대상과 변경 (운영 `ea47db7c`, D110 → 배포 SHA는 병합 뒤 40자)
- 근거 `fbce56ac`(dispatch 때 origin/main) + ops 커밋 `41089bf9`. `.fullops/` 밖 **17개**: relay 2(`install_files.go`+test), 설치기·패키저 2, adapters 10(0.1.4 버전·Orca host), docs 1, **ingress 2**(`public-ingress.yml`, `check_public_ingress.py`). mcp·db·compose·Dockerfile 무변경 → mcp 그대로.
- **발견**: 공개 ingress가 `knowslink-*.(ps1|zip)`만 열어 `.sh`·`.tar.gz`는 엣지 404였다. 코디 지시로 정확 이름 5개(`knowslink-setup.(ps1|sh)`·`knowslink-(claude|codex)-plugin.zip`·`knowslink-orca-linux.tar.gz`)로 고쳤다. 병합 SHA가 이 커밋을 포함해야 배포 스크립트의 목록 대조를 통과한다.
## 스크립트 (둘 다 `bash -n`·LF)
- [deploy-fbce56ac.sh](deploy-fbce56ac.sh) `26b5dcce0c86b5b9d7c5b2f03625265ee3039f253de89ed233d73b2908535c4a`: HEAD=`ea47db7c` 확인, 17개 목록 정확 대조, mcp·migrations diff 없음, 백업, 롤백 태그 `ea47db7c-relay-rel014`(덮어쓰기 금지), relay만 빌드·교체, 후보 ingress(라이브 규칙=옛 repo 규칙, 새 규칙=옛 규칙의 `/install` 꼬리만 변경) → 터널 이미지로 오프라인 검증·경로 25개 → 교체·cloudflared 재시작 → 공개 검사, 실패 시 ingress 파일과 relay 자동 롤백. ingress sha256 전·후와 후보를 출력. 공개·로컬에서 `/install/0.1.3/knowslink-setup.ps1` 200, `0.1.3/knowslink-setup.sh`·`.tar.gz`·`evil.sh` 404. `rollback` 모드는 ingress까지 되돌린다.
- [publish-0.1.4.sh](publish-0.1.4.sh) `0955191d510d9df06be8af872b0545ad9c9fb1d3df7e68f00560b4b665ce58b9`: `publish|check <폴더> <배포 SHA>`·`verify`·`abort`. 서버 HEAD가 배포 SHA 포함, 0.1.3·0.1.2·0.1.1 해시·개수 불변, 올린 5파일 해시, 설치기 LF·0.1.4 고정·상호 해시 고정, `mv -T` 한 번. 공개 주소에서 **5파일 모두** sha256·content-type 확인, `notes.txt` 404, 옛 설치기 불변.
## 묶음 0.1.4 (`--release`, 두 번 같은 해시, `--verify` 통과, CR 0, `$Version`·`VERSION`=0.1.4)
| 파일 | bytes | SHA256 | content-type |
|---|---|---|---|
| knowslink-setup.ps1 | 35267 | `82ce1e7b2b9291ffc2766d584613691b070208ec86204522cf8dcdbe54e4de63` | text/plain; charset=utf-8 |
| knowslink-claude-plugin.zip | 330155 | `83992f0b3f208bc05e4485279491abfd4f5059f59c0706c78f5274d66cba82e7` | application/zip |
| knowslink-codex-plugin.zip | 320887 | `ef84ade55e0b2f457d2932845810974459fd1a79ac6a4da5b68604d93ee0dc4a` | application/zip |
| knowslink-setup.sh | 5270 | `43388109fe31ba4864e8883f1f1c573992ee8165e9c34cdff474184ee71cd7c8` | text/plain; charset=utf-8 |
| knowslink-orca-linux.tar.gz | 283134 | `fe07a22d9b8b5bc0cde40cb09c0c06f852a41929fc7c4f4c9271fa88ed5b6860` | application/gzip |
- 산출물 `.devtools/SAR-RELEASE-014-OPS/r1/0.1.4/`(커밋 안 함). 설치 입력은 ingress 커밋이 건드리지 않아 병합 뒤 다시 만들어 해시가 다르면 알린다.
## 주인 실행 순서 (서버 `shin@64.176.237.173`, lead가 sha256 대조 뒤 승인)
1. 배포: `scp .fullops/tasks/SAR-RELEASE-014-OPS/qa/deploy-fbce56ac.sh shin@64.176.237.173:/tmp/` → `ssh … 'sha256sum /tmp/deploy-fbce56ac.sh && bash /tmp/deploy-fbce56ac.sh deploy <병합 SHA 40자>'`.
2. 게시: `ssh … 'mkdir -m 0700 /tmp/knowslink-0.1.4'` → 묶음 5파일과 `publish-0.1.4.sh`를 `scp` → `ssh … 'sha256sum /tmp/publish-0.1.4.sh && bash /tmp/publish-0.1.4.sh publish /tmp/knowslink-0.1.4 <병합 SHA>'`(`check`는 점검만).
3. 재설치: Windows 쿠어 봇은 0.1.4 설치본으로 `orca install`(또는 설치기), Linux 코디는 아래 절차.
## 코디 Linux 적용 절차
- 설치(봇 사용자 셸, root 금지): `curl -fsSL https://link.knowslog.com/install/0.1.4/knowslink-setup.sh | bash -s -- --bot <봇 이름>` → 출력된 Google 연결 링크로 연결.
- systemd 확인: `systemctl --user status knowslink-orca.service`, `journalctl --user -u knowslink-orca -n 50`. `systemctl`이 안 되면 detached watch이며 출력의 `systemd`가 `unavailable`이다.
- 마지막 줄 `orca bot tools add "..." --name knowslink`를 봇 채팅에서 한 줄 실행한다.
## D12 한 줄
`.fullops/docs/operations/ops-guide.md`에 "Linux 설치 파일 허용 relay 배포·설치 묶음 0.1.4 준비" 절을 더했다.
## 검증(lite)
- 로컬 compose(`kl-rel014`, 실제 `compose.ops.yaml`): 옛 relay(`ea47db7c`) `9.9.9/knowslink-setup.sh`·`.tar.gz` 404 → 새 relay 200(sha256 `43388109…`·`fe07a22d…` 일치, content-type `text/plain`·`application/gzip`), 허용 안 된 이름·없는 버전·`..%2f` 404 → 태그 복원 롤백 뒤 다시 404. Docker 자원(컨테이너·볼륨·망·이미지·태그)은 이름으로 지웠다.
- ingress: 후보 1줄만 변경, 실제 터널 이미지(2026.9.1) `validate` OK, 경로 25개 일치. `check_public_ingress.py`·`test_public_config.sh` 통과.
- 게시 스크립트: 가짜 서버(가짜 docker·로컬 HTTP·임시 git)로 check·publish·재게시 거부·변조 verify 실패·abort·0.1.2 변경 시 중단 11건 통과.
- **못 한 것**: 배포 스크립트 전체 실행(서버 컨테이너명·터널 필요, 후보 생성·검증·각 검사 함수는 따로 확인), 실제 재설치. 404는 속도 제한(429)이 있어 검사가 20초씩 재시도한다.
## 배포 뒤 확인(2026-12-04, D111 주인 승인·쿠어 실행)
| 대상 | 결과 |
|---|---|
| relay `5e146356`+ingress | sha256 일치, exit 0(183초), cloudflared 1회 재시작, mcp·postgres·redis 불변, 오류·재시작 0, 상태 전후 동일, ingress `958419ca`→`f62a2d33`(백업 `rel014-ops-20261204/config.yml.pre-rel014`) |
| install/0.1.4 | check 통과, PUBLISHED 0.1.4, 공개 5파일 sha256·content-type 일치, 옛 버전 불변 |
| 쿠어 봇(Windows) | dev 설치 0.1.4 수정본 사용 중(게시본과 같은 코드) |
| 코디(Linux) | 안내 전달(기존 agent 이어 연결, 주인 결정). 결과 대기 |
- 후속(낮음): 게시 직후 로컬 verify가 setup.sh 1건 429(rate limit, text/html)로 실패했고 재실행도 같았다. 직접 curl로는 로컬·공개 모두 200·해시 일치. verify가 relay rate limit에 걸리지 않게 요청 간격·재시도를 두거나 429를 구분해 보고해야 한다.
