---
id: handover-dev
title: "SAR-REMOTE-KEY-SEAL-001-DEV — 원격 설치 개인키 봉인(설치 ID AAD), 평문·봉인 둘 다 읽기, 열쇠 없으면 원격 MCP 시작 거부, 메모리 리뷰 low 2건"
status: draft
updated: 2026-12-11
owner: dev
summary: "원격 설치 개인키 봉인(설치 ID AAD), 평문·봉인 둘 다 읽기, 열쇠 없으면 원격 MCP 시작 거부, 메모리 리뷰 low 2건"
key: SAR-REMOTE-KEY-SEAL-001-DEV
role: dev
goal: "원격 설치 개인키 봉인(설치 ID AAD), 평문·봉인 둘 다 읽기, 열쇠 없으면 원격 MCP 시작 거부, 메모리 리뷰 low 2건"
base: 2acbb317e0bc9a506ed4040ea3f101fec4823fbd
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-REMOTE-KEY-SEAL-001-DEV — 원격 설치 개인키 봉인

- 작성일: 2026-12-11
- From / To: coor → dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `remoteInstall.Private`를 relay_state에 봉인해 저장, 읽기 호환, 시작 검사, 시험, 설계·ops-guide 문서. 아래 메모리 리뷰 low 2건. 쿠어 승인(메모리·파일 설계 승인 메시지의 암호화 추가 요구, 별도 dev 과제).
- 추가 승인이 필요한 행위: 운영 배포, 운영 DB 변경, 열쇠 교체(새 kid)·옛 백업 처리(범위 밖, 배포 때 주인 결정), 기존 시험 기대 값 변경.
- 상위 의도: `.fullops/docs/planning/intents/SAR-MEMORY-001.md`·`SAR-FILES-001.md`의 `## 암호화 추가 요구`
- 담당 / 워크트리 / 브랜치: KnowsLink / C:/Users/shin/orca/workspaces/KnowsLink/dev / fullops/dev
- 복귀: coor 터미널 term_954533e4-87fb-4300-9ed4-37874fa37860

## 현재 상황과 확인 근거

- 원격 MCP 설치의 개인키 `remoteInstall.Private`가 relay_state JSON에 평문으로 저장된다(`internal/relay/remote_auth.go:42`·`:472`, `store.go:228`, refresh token 처리 `:510`·`:567`에서 사용). relay_state는 pg_dump 백업에 들어가므로 백업에도 평문으로 남는다.
- 봉인 장치는 이미 있다: `internal/relay/seal.go`(AES-256-GCM, AAD), 메모리·파일이 쓰는 `sealed:v2`·열쇠 번호(`KNOWSLINK_DATA_KEYS`) 또는 `KNOWSLINK_SEAL_KEY`. 같은 장치를 쓴다.
- 메모리 독립 리뷰(`.fullops/tasks/SAR-MEMORY-001-DEV/reviews/226a485ec81c/report.md`) low 2건:
  - low 1 `cmd/relay/main.go:166`: 번호 붙은 `KNOWSLINK_SEAL_KEY`가 `KNOWSLINK_DATA_KEYS`의 열쇠와 같은 열쇠여도 잡아내지 못한다.
  - low 2 `internal/relay/owner_storage.go:143`: 지운 routine의 빈 Key를 못 여는 값으로 센다(Reseal 집계).

## 해야 할 일과 파일 소유권

- [ ] 저장할 때 `Private`를 봉인한다(AAD = 설치 ID). 읽을 때는 평문과 봉인 값을 둘 다 읽고, 다음 쓰기 때 봉인 값으로 바꾼다. 기존 `Reseal` 흐름이 있으면 거기에 붙인다.
- [ ] 봉인 열쇠가 없으면 원격 MCP를 켠 relay가 시작을 거부한다(명확한 오류).
- [ ] 시험: 평문 → 봉인 이행, 다른 설치 ID로 열면 실패(AAD), 열쇠 없음 시작 거부, 기존 원격 OAuth·refresh 흐름 회귀.
- [ ] low 1, low 2 수정과 시험.
- [ ] ops-guide에 배포 자료: (1) 되돌리기 대비로 봉인 값을 읽기만 하는 판을 먼저 배포할지(또는 이 판을 되돌리면 봉인된 값을 못 읽는다는 사실과 대처), (2) 열쇠 준비를 먼저 하는 배포 순서, (3) 옛 백업에는 평문이 보관 기간 동안 남는다는 사실. 열쇠 교체는 범위 밖으로 적는다.

## 완료 기준과 검증

- 증명: `go test -tags integration ./internal/relay ./cmd/...`(다른 시험과 같은 Postgres·Redis를 겹쳐 돌리지 않는다), `fullops lint --from origin/main` ERROR 0. 합격 줄을 보고에 붙인다.
- 증거 문서: `fullops doc stamp --path tasks/SAR-REMOTE-KEY-SEAL-001-DEV/qa/report.md --task SAR-REMOTE-KEY-SEAL-001-DEV`.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음(문서만).

## 완료 보고

브랜치 / SHA / 고친 것 / 배포 순서·되돌리기 요약 / 검증. 상세는 `tasks/SAR-REMOTE-KEY-SEAL-001-DEV/qa/report.md`.
