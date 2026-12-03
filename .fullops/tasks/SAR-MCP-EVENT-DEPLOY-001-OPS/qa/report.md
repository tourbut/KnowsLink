---
title: SAR-MCP-EVENT-DEPLOY-001-OPS 배포 준비 보고
status: review
updated: 2026-12-03
owner: ops
tasks: [SAR-MCP-EVENT-DEPLOY-001-OPS]
summary: "MCP Events 운영 배포 스크립트(relay·mcp 교체, ingress·DB 없음)·sha256·롤백을 준비했다. 로컬 compose로 새 이미지·롤백을 확인했다. 운영 접속·실행은 하지 않았다"
---

# SAR-MCP-EVENT-DEPLOY-001-OPS 배포 준비 보고
ops는 서버에 접속하지 않았다. 실행은 주인이 한다. **전제: D106 r2 실행 완료(운영 HEAD `2e52e6bb`)**. 아니면 스크립트가 사전 점검에서 중단한다.
## 대상과 범위
- 대상 `3cdab72a84ec2540e54203951d4fda9481cfcb4b`(Events 병합 `7538edeb` + low 수정 `ec84cba4` 포함). 인자로 받는 SHA는 lead가 병합한 origin/main 전체 40자다. `.fullops/`만 바뀌는 커밋은 괜찮고, 다른 파일이 섞이면 목록 대조에서 멈춘다.
- `2e52e6bb..대상`의 `.fullops/` 밖 변경 17개: relay Go 5·시험 5, mcp `shell.rs`·`shell_tests.rs`, adapters 5(로컬 설치 묶음 몫, 이미지 아님). db·compose·Dockerfile·go.mod·deploy·ingress·web 변경 없음. **ingress·DB 변경 불필요**(`/internal/mcp/events/stream`은 내부망, 공개 `/mcp`가 Rust 셸을 거쳐 넘긴다). 스크립트가 목록을 정확히 대조한다(이 17개와 로컬 일치, 다른 범위는 거부).
## 스크립트 흐름
- 점검(HEAD `2e52e6bb`, 깨끗함, 웹 UI on, 마이그레이션 동일, 변경 목록, Config.Image 이름 정규화, 디스크 5GiB, **공개 `/v1/contacts?names=1` 무토큰 401과 `/internal/mcp/*` 공개 404**) → 백업 → 롤백 태그 3개(`knowslink-rollback:2e52e6bb-{relay,migrate,mcp}-events001`) → `beta.sh deploy` → 검사 → 공개 검사 → 상태 전후 → 롤백 명령 출력. 검사가 실패하면 스스로 되돌린다.
- 검사(무토큰): local·mcp-network·mcp 8090/8080·skills on·webui on, `events/stream`(Events 선언, 무토큰·잘못된 토큰) 401+Bearer·스트림 아님(8090·8080·공개), `/v1/contacts?names=1` 401 유지(로컬 8080·공개), 새 이미지 id 변경, 체크아웃 = 대상, postgres·redis·cloudflared 컨테이너 id·시작 시각 불변, ingress 파일 sha256 불변.
- 한계: `server/discover`는 토큰이 필요해 무토큰으로 events 확장 광고를 볼 수 없다. 광고와 실제 스트림은 배포 뒤 쿠어가 토큰으로 확인한다(dev 통합 시험은 이미 통과).
## 로컬 검증(합성 DB, 실제 compose.ops.yaml, 프로젝트 `kl-eventdeploy`)
```text
옛 2e52e6bb up → 검사(events/stream 401 ×4, contacts 401) → 롤백 태그 → 체크아웃 3cdab72a → up --build relay mcp(1분 21초)
새:   relay·mcp image 변경 yes, postgres·redis 재시작 0, 같은 검사 통과
롤백: 태그→이름, 체크아웃 2e52e6bb, up --no-build --no-deps --wait → relay·mcp image가 옛 id와 같음, 검사 통과
```
- 못 한 것: 서버 전체 실행(`ss`·`free`·`df -BG`·서버 경로·공개 주소), 토큰 있는 events/stream 확인(주인 실행 뒤 쿠어). 무토큰 기대값은 옛·새 이미지 모두 401이라, 새 이미지 여부는 image id 변경과 체크아웃 = 대상으로 본다.
- 정리: `kl-eventdeploy` 컨테이너·볼륨·망·이미지는 이름으로 지웠다. 시험 작업물은 `.devtools/kl-eventdeploy/`(커밋 안 함).
## 스크립트·실행
- [deploy-3cdab72a.sh](deploy-3cdab72a.sh) SHA256 `e71dc3b1ba233b1c2dcf755e91803fe1418fc6bc3cd9f166d8bca3335ceaec8d`. `bash -n` 통과, LF.
- 주인 실행: `scp .fullops/tasks/SAR-MCP-EVENT-DEPLOY-001-OPS/qa/deploy-3cdab72a.sh shin@64.176.237.173:/tmp/ && ssh shin@64.176.237.173 'sha256sum /tmp/deploy-3cdab72a.sh && bash /tmp/deploy-3cdab72a.sh deploy <병합된 40자 SHA>'`. 실행 전 서버 sha256 대조. 손 단계 없음.
- 롤백(서버): `bash /tmp/deploy-3cdab72a.sh rollback`(태그 3개 복원, 체크아웃 `2e52e6bb`, relay→mcp 재생성, 검사). postgres·redis·cloudflared·ingress·`.env` 그대로. relay는 몇 초 재시작, `/mcp`는 mcp 교체 동안 502.
## 배포 뒤 확인(D107, 2026-12-03 주인 실행)
| 대상 | 배포본 | 결과 |
|---|---|---|
| relay·mcp | 3cdab72a | D107 exit 0(607초): 공개 events/stream 무토큰·잘못된 토큰 401(스트림 아님), /internal/mcp/* 공개 404, 오류·재시작 0, ingress·DB 불변, 상태 전후 동일. 토큰 있는 server/discover 광고·fast-agent 수신은 미확인 |
