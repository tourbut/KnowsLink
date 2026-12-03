---
title: SAR-RECV-SENDER-NAME-DEPLOY-001-OPS 배포 준비 보고 (r2)
status: review
updated: 2026-12-03
owner: ops
tasks: [SAR-RECV-SENDER-NAME-DEPLOY-001-OPS]
summary: "D106 자동 롤백 원인(공개 ingress에 /v1/contacts 목록 경로 없음)을 고쳤고, ingress 반영까지 하는 r2 스크립트를 준비했다. 운영 접속·실행은 하지 않았다"
---

# SAR-RECV-SENDER-NAME-DEPLOY-001-OPS 배포 준비 보고 (r2)
## D106 결과와 원인
- r1(`deploy-a55cc2c7.sh`)은 576초 뒤 `/v1/contacts?names=1` 공개 무토큰 404로 relay·mcp를 스스로 되돌렸다. 운영은 `d54a1082` 그대로(검사 통과, 공개 /mcp GET 405).
- 원인: `public-ingress.yml` relay 규칙에 단건 `/v1/contacts/<id>`만 있고 목록 `/v1/contacts`가 없다. 기능이 공개 주소에서 막혀 있었다. 검사 기대값 오류가 아니다.
## 수정
- `public-ingress.yml`: 정규식에 `/v1/contacts`(그 경로만)를 더했다. cloudflared는 경로만 매칭하므로 `?names=1`은 영향이 없다. `scripts/check_public_ingress.py`도 같이 바꿨다(공개 허용 `/v1/contacts`, 거부 `/v1/contactsx`·`/v1/contacts-all`·`/V1/contacts` 추가).
- 인증: `GET /v1/contacts`는 `principal(bearer, "agent")`를 먼저 부른다(`http.go`, `store.go`). 토큰이 없으면 `invalid_auth` → 401. 목록은 `authority(agent, target)`이 통과한 상대만 낸다(`remoteContacts`). 남의 contacts를 볼 수 없다. D106이 로컬 `/v1/contacts?names=1` 무토큰 401을 확인했다.
## 로컬 검증
- 실제 cloudflared 이미지(2026.9.1, 오프라인): `ingress validate` OK. 통과 `/v1/contacts`, `/v1/contacts?names=1`, `/v1/contacts/agent_a`. 404 `/v1/contacts/`, `/v1/contactsx`, `/v1/contacts-all`, `/V1/contacts`, `/v1/contacts/Agent`, `/v1/contacts/a/b`. `/owner`·`/v1/agents`·`/healthz` 404, `/mcp`는 mcp 그대로.
- `check_public_ingress.py` 통과. 스크립트의 `make_candidate`를 OLD 규칙 live로 따로 돌려 통과, NEW=OLD이면 거부. `bash -n` 통과, LF. 못 한 것: 서버 전체 실행(`ss`·`free`·`df -BG`·서버 경로), 공개 주소 검사. Docker는 시험 이미지 실행만 했고 만든 컨테이너·볼륨은 없다(`--rm`).
## r2 스크립트
- [deploy-a55cc2c7-r2.sh](deploy-a55cc2c7-r2.sh) SHA256 `664518ce4303253586b336dbfd0a375807ffdbe3a28137d19098df70ac341568`. r1 흔적(작업 폴더·태그 `-recvname001`·백업)과 충돌하지 않게 접미사 `recvname002`를 쓴다.
- 순서: 점검(HEAD d54a1082, 변경 목록 24개 대조, 후보 ingress를 터널 이미지로 검증) → 백업·롤백 태그 3개 → `beta.sh deploy <대상>`·로컬 검사 → ingress(D103 방식: live 백업, 후보 교체, cloudflared 재시작, 연결 4개 등록 확인) → 공개 검사(`/v1/contacts?names=1` 무토큰 401 포함). 어느 단계든 실패하면 ingress 파일과 relay·mcp를 되돌리고 작업 폴더를 `.failed-<시각>`으로 비켜 다시 실행할 수 있게 한다.
- 대상 SHA는 인자다: 이 수정이 병합된 origin/main 전체 SHA 40자. 변경 목록이 `d54a1082..대상`의 `.fullops/` 밖 24개(r1의 22개 + ingress 조각 + 검사 스크립트)와 다르면 멈춘다. main에 다른 변경이 더 들어가면 목록 갱신이 필요하다.
- 주인 실행: `scp <스크립트> shin@64.176.237.173:/tmp/ && ssh shin@64.176.237.173 'sha256sum /tmp/deploy-a55cc2c7-r2.sh && bash /tmp/deploy-a55cc2c7-r2.sh deploy <SHA>'`. 실행 전 서버 sha256 대조.
- 롤백(서버): `bash /tmp/deploy-a55cc2c7-r2.sh rollback`(태그 3개·체크아웃·ingress 파일 복원). postgres·redis·`.env`는 그대로. cloudflared는 ingress 단계에서 한 번 재시작(1~2초 끊김).
- 한계: 로컬 이름 해석 응답은 토큰이 필요해 배포 뒤 쿠어가 확인한다. 로컬 adapter 재설치와 설치 묶음 0.1.2는 이 과제 밖이다.
## 배포 뒤 확인(D106 r2, 2026-12-03 주인 실행)
| 대상 | 배포본 | 결과 |
|---|---|---|
| relay·mcp·ingress | 2e52e6bb | D106 r2 exit 0: 공개 contacts?names=1 무토큰 401, relay·mcp 오류·재시작 0, cloudflared ingress 반영 재시작 1회, postgres·redis 불변, 상태 전후 동일. 첫 실행(r1)은 ingress 누락으로 자동 롤백 |
