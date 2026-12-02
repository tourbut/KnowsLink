---
title: SAR-WEB-ASTRYX-DEPLOY-001-OPS 배포 준비 보고
status: review
updated: 2026-12-02
owner: ops
tasks: [SAR-WEB-ASTRYX-DEPLOY-001-OPS]
summary: Astryx 웹 UI 운영 배포 스크립트와 sha256을 준비했다. 공개 ingress에 앱 경로 두 묶음이 추가된다. 로컬 Docker로 켬·끔·롤백을 확인했다. 운영 접속·실행은 하지 않았다
---

# SAR-WEB-ASTRYX-DEPLOY-001-OPS 배포 준비 보고

ops는 서버에 접속하지 않았다. 실행은 주인이 한다.

## 대상
- 대상 `cb5ad3be5743013ad9079c0501aa0fac7c5a4920`(`fullops/ops`, 이 과제의 compose·ingress·verify 변경 커밋). 직전 운영 `20513fa515d47d3f4d4f492ab233fb8948221fc4`. lead가 병합·푸시해 origin에 있어야 서버가 가져간다. squash·rebase하지 않는다.
- `20513fa5..대상` 인프라 변경 11개(Dockerfile Node 단계, `.dockerignore`, `web/` 빌드 파일 6, compose, ingress, verify.py). `db`·go.mod·go.sum·`mcp/` 0이라 migration 없음. 스크립트가 목록을 정확히 대조한다.

## 결정·변경 (ingress가 바뀐다)
- compose가 `KNOWSLINK_WEB_UI`를 relay에 넘기지 않아 한 줄을 더했다(기본 비움 = 꺼짐).
- **공개 ingress 변경(coordinator 승인):** 지난 규칙은 `/assets/*`·`/web/api/*`를 404로 막아, 켜면 셸만 뜨고 스크립트·API가 404였다. relay 규칙에 해시 js/css와 `/web/api/` 아래 실제 경로 목록만 더했다(와일드카드 없음, `/auth/google/callback`·owner·`/v1` 제외). 허용·거부 예를 `check_public_ingress.py`에 넣었다. 앱을 끄면 relay가 두 경로에 404로 답해 규칙이 남아도 무해하다.
- 스크립트는 D102 방식 그대로 live config를 백업하고, live 규칙이 옛 repo 규칙과 같을 때만 relay 규칙 한 줄을 바꾼 후보를 만든다. 고정 cloudflared 이미지로 validate와 `ingress rule` 21개(허용 11·404 10)를 확인하고, 연결 4개 미등록이나 공개 시험 실패면 자동 복원한다.
- 순서: 점검 → 백업·rollback 태그 → `beta.sh deploy`(앱 끈 채 Node 포함 빌드) → ingress → `.env` 백업 후 `KNOWSLINK_WEB_UI=1`(0600) → `beta.sh up` → local·mcp·public·webui 검사 → 상태 전후. 켠 뒤 검사가 실패하면 스크립트가 스스로 `0`으로 되돌리고 relay를 다시 올린다.
- `verify.py webui local|public [on|off]` 추가: 셸·CSP `script-src 'self'`·스크립트 200·`/web/api/` JSON `page=start`·미등록 경로 404(끔은 템플릿 복귀·`/assets` 404).

## 로컬 Docker 검증(합성 DB, 실제 `beta.sh up`과 compose.ops.yaml, 끝난 뒤 이 과제 자원만 삭제)
```text
끔(기본): webui local off: / is the server-rendered page, no script-src, /assets 404 ; mcp 8090 401+Bearer
켬(=1):   webui local on: shell + script-src 'self' + app script 200 + /web/api/ page=start + unknown paths 404
켬:       mcp 8090·8080 모두 401+Bearer(-32022) ; relay 재생성 뒤 mcp StartedAt 그대로, 재시작 0
롤백 1:   KNOWSLINK_WEB_UI=0 + beta.sh up -> webui local off 통과, mcp 재시작 없음
ingress:  후보 validate OK, rule 21개 기대대로(/assets 해시·/web/api 경로 relay, x.html·/web/api/unknown 등 404, /mcp mcp:8090)
```
- 못 한 것: 서버 전체 실행, 공개 주소 `webui public`(Tunnel 통과), 서버의 Node 빌드 시간(`npm ci` 네트워크), live config 모양 불일치(스크립트가 변경 전에 멈춤), `beta.sh deploy <옛 SHA>` 롤백 3단계 실행, 화면 시각 확인.
- 정리: `knowslink`·`astryxdeploy` 프로젝트 컨테이너·볼륨·망과 이 과제가 만든 이미지 6개를 지웠다. 기본 이미지(node·golang·alpine·rust)는 다른 과제와 공유해 남겼다.

## 스크립트·실행
- [deploy-cb5ad3be.sh](deploy-cb5ad3be.sh) SHA256 `3881bb30d28900e412108e522066904c9cf6dec4dc9dd7a4e7b0dec6fa708e69`. `bash -n` 통과, LF.
- 주인 실행: `scp .fullops/tasks/SAR-WEB-ASTRYX-DEPLOY-001-OPS/qa/deploy-cb5ad3be.sh shin@64.176.237.173:/tmp/ && ssh shin@64.176.237.173 'sha256sum /tmp/deploy-cb5ad3be.sh && bash /tmp/deploy-cb5ad3be.sh'`. 실행 전 서버 sha256 대조. 손 단계 없음.
- 롤백(서버, 순서대로): ① 웹 UI 끄기: `sed -i 's/^KNOWSLINK_WEB_UI=.*/KNOWSLINK_WEB_UI=0/' /home/shin/deploy/knowslink-state/.env && bash /home/shin/deploy/knowslink/deploy/knowslink/beta.sh up` ② 필요할 때만 ingress 복원: `cp -p /home/shin/deploy/knowslink-state/webui001-ops-20261202/config.yml.pre-webui001 /home/shin/deploy/knowslink-state/tunnel/config.yml && docker restart knowslink-cloudflared-1` ③ 필요할 때만 이미지: `bash /home/shin/deploy/knowslink/deploy/knowslink/beta.sh deploy 20513fa515d47d3f4d4f492ab233fb8948221fc4`.
- 위험: 서버의 첫 Node 빌드와 Go 재빌드 시간(Rust는 이미 캐시). 새 화면 한·영·라이트·다크·로그인·연결·grant는 배포 뒤 쿠어 확인.

## 배포 결과(D103, 2026-12-02)

주인 승인, 쿠어 실행. 서버 sha256 `3881bb30…708e69` 일치, 종료 코드 0. 출력 전체는 메인 체크아웃 `.devtools/d103-deploy-output.txt`(커밋 안 함).

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay(새 웹 UI) | 배포본 | cb5ad3be, `KNOWSLINK_WEB_UI=1` | webui local·public on 통과(셸, `script-src 'self'`, 앱 스크립트 200, `/web/api/` page=start, 모르는 경로 404), 재시작 0 |
| mcp(Rust) | 배포본 | 이미지 sha256:359474eb…d3b9 그대로 | 다시 빌드됐지만 캐시로 같은 이미지, 컨테이너 재생성 없음(Up 약 1시간), 재시작 0. 공개 /mcp 401+Bearer·-32022 |
| ingress | 배포본 | live 96dc4ca6…, 백업 `webui001-ops-20261202/config.yml.pre-webui001` | 연결 4개 등록, cloudflared 재시작 0 |
| 상태 | — | 백업 2개(0600), rollback 태그 `20513fa5-relay-webui001`·`-migrate-webui001` | 전후 같음(에이전트 31, grant 3, routine 1) |
| 웹 화면(한·영, 라이트·다크, 로그인·연결·grant) | 배포본 | cb5ad3be | 쿠어 확인(2026-12-02): 로그인 뒤 내 에이전트 화면 ko·en·라이트·다크 정상, 마지막 사용·사전 승인 3건 표시, 오류 없음 |
