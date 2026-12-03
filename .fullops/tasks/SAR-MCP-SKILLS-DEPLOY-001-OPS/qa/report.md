---
title: SAR-MCP-SKILLS-DEPLOY-001-OPS 배포 준비 보고
status: review
updated: 2026-12-03
owner: ops
tasks: [SAR-MCP-SKILLS-DEPLOY-001-OPS]
summary: MCP Skills 운영 배포 스크립트(mcp 이미지만 교체)·sha256·롤백을 준비했다. 로컬 Docker로 새 mcp와 롤백을 확인했다. 운영 접속·실행은 하지 않았다
---

# SAR-MCP-SKILLS-DEPLOY-001-OPS 배포 준비 보고

ops는 서버에 접속하지 않았다. 실행은 주인이 한다.## 대상
- 대상 `d54a108248f2abd5b58cc9f83d1bfc9ba8bc2067`(`fullops/ops`, `verify.py`에 `skills` 검사를 더한 커밋. Skills 병합 `c8a9edd0` 위). 직전 운영 `cb5ad3be5743013ad9079c0501aa0fac7c5a4920`. lead가 병합·푸시해 origin에 있어야 서버가 가져간다. squash·rebase하지 않는다.
- `cb5ad3be..대상`의 `.fullops/` 밖 변경은 11개다: `mcp/` 9(Skills·Cargo·Dockerfile 1줄), Go 블랙박스 시험 1, `verify.py` 1. 스크립트가 이 목록을 정확히 대조한다. `adapters/` 변경은 섞이지 않았다.
## 결정: mcp 이미지만 교체
- relay 이미지 컨텍스트(`.dockerignore`)에는 `internal/`의 시험 파일 하나만 들어와 relay 코드·compose·ingress·DB는 그대로다. 그래서 `docker compose up -d --build --no-deps --wait mcp`만 쓴다. relay는 다시 빌드·재시작하지 않는다(스크립트가 컨테이너 id·시작 시각 불변을 확인한다). 재시작 없이 `/mcp`만 컨테이너 교체 동안 몇 초 502다.
- 순서: 점검(HEAD cb5ad3be, 깨끗함, 목록 대조, 웹 UI on, 디스크 5GiB) → 백업 → rollback 태그 `knowslink-rollback:cb5ad3be-mcp-skills001`(실행 중 mcp 이미지) → 체크아웃 → 옛 이미지에서 `skills local off` → mcp 빌드·교체 → 검사(mcp-network·mcp 8090/8080·`skills local on`·local·webui on·relay 불변·mcp-public·`skills public on`·public·webui public on) → 상태 전후. 검사 실패 시 스크립트가 스스로 되돌린다.
- `verify.py skills local|public [on|off]` 추가(토큰 없이): Skills를 선언하고 `Mcp-Name` 없이 `resources/read`를 보내면 era 검사가 토큰 검사보다 먼저 400 `-32020`(Skills 빌드), 없는 쪽은 401이다. `skills/list`·미선언 요청은 어느 쪽이나 401+Bearer(이전과 같음). `skills/list` 본문은 토큰이 필요해 배포 뒤 쿠어가 실제 클라이언트로 확인한다.
## 로컬 Docker 검증(합성 DB, 실제 compose.ops.yaml, 서버와 같은 체크아웃 이동 흐름)
```text
옛 cb5ad3be 트리 up → rollback 태그 → 체크아웃 d54a1082 → up -d --build --no-deps --wait mcp (빌드 1분 20초)
새 mcp: relay same: yes, mcp image changed: yes ; skills local on: declared resources/read without Mcp-Name -> 400 ; mcp 8090·8080 401+Bearer -32022 ; mcp network ok
롤백:   태그→latest, 체크아웃 cb5ad3be, up --no-build --no-deps --wait mcp → image가 태그와 같음, 재시작 0 ; skills local off: ... -> 401 ; mcp 8090·mcp network ok
스크립트 `rollback` 모드 실행: image·head·mcp-network·mcp 8090·skills off 통과, `verify.py local`의 `ss`만 Windows라 실패(예상)
```
- 못 한 것: 서버 전체 실행, 공개 주소 검사, `verify.py local`·`free`(Linux 전용), 서버 Rust 빌드 시간, 토큰 있는 `skills/list`, Claude Code의 Skills 선언.
- 정리: `knowslink` 프로젝트 컨테이너 5·볼륨 1·망 3과 이 과제가 만든 이미지 4·dangling 1을 이름으로 지웠다. 기본 이미지는 남겼다. 시험 작업물은 `.devtools/kl-skillsdeploy/`(커밋 안 함).
## 스크립트·실행
- [deploy-d54a1082-r2.sh](deploy-d54a1082-r2.sh) SHA256 `527415ba6b15a0130f8a8ce3e129567240127a1e0d46b89a149268114ed49d85`. `bash -n` 통과, LF. 첫 실행 `deploy-d54a1082.sh`는 145행에서 멈춰 대체했다(삭제).
- 주인 실행: `scp .fullops/tasks/SAR-MCP-SKILLS-DEPLOY-001-OPS/qa/deploy-d54a1082-r2.sh shin@64.176.237.173:/tmp/ && ssh shin@64.176.237.173 'sha256sum /tmp/deploy-d54a1082-r2.sh && bash /tmp/deploy-d54a1082-r2.sh'`. 실행 전 서버 sha256 대조. 손 단계 없음.
- 롤백(서버, shin): `bash /tmp/deploy-d54a1082-r2.sh rollback`(태그 복원 + 체크아웃 cb5ad3be + mcp 재생성 + 이미지 일치·검사). ingress·relay·`.env` 그대로.  위험: 서버 Rust 컴파일(실패해도 옛 mcp 유지), Claude Code의 Skills 선언은 배포 뒤 쿠어 확인.
## 재실행 수정(D104 145행 `No such image`)
- 원인: containerd 저장소에서 `docker inspect <컨테이너> .Image`(config digest 359474eb)는 `docker tag` 원본으로 못 쓰고 `docker images` id(a2d9eba6)와 다르다.
- 고침: 이미지 이름 `knowslink-mcp:latest`(`IMG`) 기준. 컨테이너 `Config.Image`가 `IMG`인지 먼저 확인하고(아니면 중단), `docker tag "$IMG" "$TAG"` 뒤 `docker image inspect` id 일치를 확인한다.  비교는 같은 명령의 id끼리만 한다. 옛 이미지 그대로(88행)는 컨테이너 `.Image` 전후와 `image inspect $IMG` id 전후 둘 다 바뀌어야 통과한다. 롤백은 배포 전 저장한 두 id(`$W/mcp-container.old`, `mcp-name.old`)와 같아야 통과하고, 저장 파일이 없으면 이 비교만 건너뛴다.
- 재실행 전제: 새 작업 폴더 `…-r2`(첫 폴더는 그대로 둔다). 백업은 시각 이름이라 덮지 않고 새로 만든다. 롤백 태그가 이미 있으면 같은 이미지일 때만 통과하고 다르면 중단한다(덮지 않음). HEAD cb5ad3be는 그대로라 통과한다.
- 로컬 Docker(containerd 저장소, driver-type `io.containerd.snapshotter.v1`) 합성 이미지 시험: 이름 태그·id 일치·빌드 뒤 id 변경·태그로 복원 모두 통과. 이 로컬에서는 컨테이너 `.Image`와 `image inspect` id가 같아 서버의 불일치는 재현되지 않았다. 그래서 이름 기준 비교가 두 경우(같음·다름) 모두에서 성립한다는 근거다. 전체 서버 실행은 못 했다. 이 시험의 이미지·컨테이너는 지웠다.
## 배포 뒤 확인(주인 실행 뒤 채움)

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| mcp(Rust, Skills) | 배포본 | d54a1082, 새 이미지 digest | 주인 실행 뒤 채움 |
| relay·웹 UI | 배포본 | cb5ad3be 그대로 | 컨테이너 id·시작 시각 불변, 재시작 0, webui on |
| Claude Code의 Skills 선언·수신 | 설치본(원격 연결) | 변경 없음 | 배포 뒤 쿠어 확인 |
