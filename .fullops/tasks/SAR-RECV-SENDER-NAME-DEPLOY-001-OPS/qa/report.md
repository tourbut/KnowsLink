---
title: SAR-RECV-SENDER-NAME-DEPLOY-001-OPS 배포 준비 보고
status: review
updated: 2026-12-03
owner: ops
tasks: [SAR-RECV-SENDER-NAME-DEPLOY-001-OPS]
summary: 보낸 쪽 이름·이름으로 보내기 운영 배포 스크립트(relay·mcp 이미지 교체)·sha256·롤백을 준비했다. 로컬 Docker로 새 이미지와 롤백을 확인했다. 운영 접속·실행은 하지 않았다
---

# SAR-RECV-SENDER-NAME-DEPLOY-001-OPS 배포 준비 보고
## 대상
- ops는 서버에 접속하지 않았다. 실행은 주인이 한다.
- 대상 `a55cc2c739176754d0eb3163f1ac69156eb1ed26`(origin/main, SAR-RECV-SENDER-NAME-001-DEV 병합 위). 직전 운영 `d54a108248f2abd5b58cc9f83d1bfc9ba8bc2067`. 서버가 가져가려면 origin에 있어야 한다. squash·rebase하지 않는다.
- `d54a1082..대상`의 `.fullops/` 밖 변경은 22개다: relay Go 4(+시험 3), mcp `catalog.rs`·`catalog.json` 2, `adapters/` 13(서버 이미지에 안 들어감). db/migrations·compose·Dockerfile·go.mod·web·deploy·ingress 변경은 없다. 스크립트가 이 목록을 정확히 대조한다.
## 결정: relay·mcp 이미지 교체(`beta.sh deploy`)
- relay 코드와 mcp 설명이 함께 바뀌어 둘 다 다시 빌드한다. `beta.sh deploy <대상>`이 migration 변경 거부·백업·체크아웃·`up --build relay mcp`·`verify.py local`을 하고, 그 앞뒤를 스크립트가 감싼다. postgres·redis·cloudflared(ingress)·`.env`는 건드리지 않는다. relay는 몇 초 재시작, `/mcp`는 mcp 교체 동안 몇 초 502다.
- 순서: 점검(HEAD d54a1082, 깨끗함, 웹 UI on, 목록 대조, Config.Image 이름, 디스크 5GiB) → 상태 전 → 백업 → 롤백 태그 3개(`knowslink-rollback:d54a1082-{relay,migrate,mcp}-recvname001`) → deploy → 검사 → 상태 후·비교.
- 검사: `verify.py local`·`mcp 8090/8080`·`skills local on`·`webui local on`·`/v1/contacts?names=1` 무인증 401(local·public)·relay start 줄 `web app=true`·relay와 mcp 컨테이너·이름 이미지 변경·postgres·redis·cloudflared 컨테이너 id·시작 시각 불변·`mcp-public`·`skills public on`·`public`·`webui public on`. 실패하면 스크립트가 스스로 되돌린다. 이미지 비교는 D104 교훈대로 같은 명령의 id끼리만 쓰고 이름은 `norm()`으로 정규화한다.
- 한계: `?names=1` 401은 옛 relay도 같아 새 기능을 가려내지 못한다. 새 relay 증거는 이미지 변경·HEAD·deploy 통과다. 이름 해석 응답은 토큰이 필요해 배포 뒤 쿠어가 확인한다.
## 로컬 Docker 검증(합성 DB, 실제 compose.ops.yaml, containerd 저장소)
```text
옛 d54a1082 up → 롤백 태그 3 → 체크아웃 a55cc2c7 → up -d --build relay mcp(beta.sh up과 같은 명령)
새:   relay·mcp 컨테이너·이름 이미지 변경, postgres·redis 불변, web app=true, mcp 8090·8080 401+Bearer, skills on(400), webui on, /v1/contacts?names=1 401
롤백: 태그→이름 3개, 체크아웃 d54a1082, up --no-build --no-deps --wait relay, mcp → 이름·컨테이너 이미지가 옛 값과 같음, 재시작 0, mcp·skills·webui 검사 통과
```
- 스크립트의 변경 목록 대조·`norm`·`contacts_names`는 이 저장소에서 따로 돌려 통과했다. `bash -n` 통과, LF. 못 한 것: 스크립트 전체 실행(`ss`·`free`·`df -BG`·서버 경로는 Linux 전용), 공개 주소 검사, 서버 빌드 시간, 토큰 있는 이름 보내기 흐름.
- 정리: 이번에 만든 컨테이너 5·볼륨 1·망 3·이미지 이름 6을 이름으로 지웠다. 이름 없는(dangling) 이미지 5개는 출처를 구분할 수 없어 두었다. 시험 작업물은 `.devtools/kl-recvname/`(커밋 안 함).
## 스크립트·실행
- [deploy-a55cc2c7.sh](deploy-a55cc2c7.sh) SHA256 `fc8542e1317a4639b69329728d676929094c67f0dfd0cd051cf53f5f339b249c`.
- 주인 실행: `scp .fullops/tasks/SAR-RECV-SENDER-NAME-DEPLOY-001-OPS/qa/deploy-a55cc2c7.sh shin@64.176.237.173:/tmp/ && ssh shin@64.176.237.173 'sha256sum /tmp/deploy-a55cc2c7.sh && bash /tmp/deploy-a55cc2c7.sh'`. 실행 전 서버 sha256 대조. 손 단계 없음.
- 롤백(서버, shin): `bash /tmp/deploy-a55cc2c7.sh rollback`(태그 3개 복원 + 체크아웃 d54a1082 + relay·mcp 재생성 + 이미지 일치·검사). postgres·redis·ingress·`.env` 그대로.
## 로컬 adapter 재설치(주인 PC, 이번 과제에서 하지 않음)
- relay를 먼저 배포한다. 옛 relay는 `?names=1`을 무시해 이름 보내기가 `peer_not_found`이고 id 보내기는 된다.
- Orca 봇: `adapters`에서 `npm run build` 뒤 `node adapters\dist\plugin.js orca install <연결 폴더> --bot <봇 이름>`(plugin.js 교체).
- Claude Code·Codex: 서버가 내려주는 설치 묶음(`knowslink-state/install/0.1.1`)은 옛 plugin.js다. 새 plugin.js를 배포하려면 플러그인 버전을 올려(현재 0.1.1, 이번 변경에 없음) `scripts/package_plugin.py --release <install 폴더>`로 새 버전 폴더를 만들어 서버 `install/`에 올리고 화면 명령의 버전을 바꾸는 별도 과제와 승인이 필요하다. 게시한 버전 폴더는 바꾸지 않는다.
## 배포 뒤 확인(주인 실행 뒤 채움)
| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay·mcp(이름 받기·보내기) | 배포본 | a55cc2c7, 새 이미지 id | 주인 실행 뒤 채움 |
| 로컬 adapter(이름 보내기 실사용) | 설치본 | 재설치 필요 | 미확인 |
