---
id: handover-web
title: "SAR-MEMORY-001-WEB — 개인정보·약관의 백업 보관 문구를 실제 운영 백업 정리와 맞추고, 맞추는 데 필요한 운영 작업을 배포 자료에 적는다"
status: draft
updated: 2026-12-11
owner: web
summary: "개인정보·약관의 백업 보관 문구를 실제 운영 백업 정리와 맞추고, 맞추는 데 필요한 운영 작업을 배포 자료에 적는다"
key: SAR-MEMORY-001-WEB
role: web
goal: "개인정보·약관의 백업 보관 문구를 실제 운영 백업 정리와 맞추고, 맞추는 데 필요한 운영 작업을 배포 자료에 적는다"
base: 96134ae34e5620565e6bd495e0eef03f69f9635e
route: direct
from: lead
round: 1
budget: 2
test_level: lite
parallel: on
---
# SAR-MEMORY-001-WEB 1회차 수정 — 백업 보관 문구

- 작성일: 2026-12-11
- From / To: coor → web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on(작은 수정이라 하위 에이전트 없음)
- 승인된 범위: `internal/relay/policy/{privacy,terms}.{ko,en}.html`과 화면 안내 문구의 백업 문장, 관련 시험의 새 단언, `.fullops/docs/operations/ops-guide.md`의 메모리 배포 절, `tasks/SAR-MEMORY-001-WEB/qa/report.md`.
- 추가 승인이 필요한 행위: 운영 서버 확인·변경(하지 않는다), 기존 시험 기대 값 변경.
- 담당 / 워크트리 / 브랜치: KnowsLink / C:/Users/shin/orca/workspaces/KnowsLink/web / fullops/web
- 복귀: coor 터미널 term_954533e4-87fb-4300-9ed4-37874fa37860

## 현재 상황과 확인 근거

- 쿠어 요청(D134 답과 함께): "백업 최대 14일"이 실제 운영 백업 삭제 주기와 맞는지 확인하고, 지우는 장치가 없으면 병합 전에 문구를 고치거나 배포 자료에 필요한 작업으로 적는다.
- lead가 레포에서 확인한 것(운영 서버는 보지 않았다):
  - 백업은 배포 때만 만든다(`deploy/knowslink/beta.sh` `backup()`, `ops-guide.md` 131행). 정기 백업은 없다.
  - 정리 스크립트 `deploy/knowslink/prune-backups.sh`(D021, 14일)는 있지만 가장 최근 dump 1개는 항상 남긴다. 그래서 새 배포가 없으면 지운 메모리가 마지막 dump에 14일보다 오래 남는다.
  - 이 스크립트를 운영 cron에 등록하는 절차가 레포 문서에 없다. 운영에 등록됐는지는 레포로 알 수 없다(`ops-guide.md` 137행: "백업 삭제 보장을 제품 완료로 표시하지 않는다").
- 결론: 지금 문구 "백업에 최대 14일 더 남을 수 있습니다"는 보장되지 않는다.

## 해야 할 일과 파일 소유권

- [ ] 네 정책 문서와 화면 안내의 백업 문장을 실제와 맞게 고친다. 추천 뜻: "지운 메모리도 그 전에 만든 백업에는 남습니다. 백업은 보관 기간(14일)이 지나면 지우지만, 가장 최근 백업 1개는 다음 백업이 생길 때까지 남습니다." 숫자를 약속하려면 아래 운영 작업이 끝난 뒤여야 한다는 점을 배포 자료에 적는다. 한국어·영어 모두.
- [ ] `ops-guide.md` 메모리 배포 절에 '배포 전 필요한 운영 작업'으로: `prune-backups.sh`를 운영 cron에 등록(하루 1회, 로그 위치), 운영에 이미 등록됐는지 확인 명령, 백업이 같은 디스크에만 있다는 점. 메모리 공개 전에 이 작업이 끝나야 정책 문구가 맞다는 점.
- [ ] 정책 문서 시험에 새 문장 단언을 더한다(기존 단언 기대 값은 바꾸지 않는다. 옛 '최대 14일' 단언이 있으면 그 단언만 새 문장으로 바꾸고 보고에 적는다).
- [ ] 보고서의 '안내 문구 원문'을 새 문장으로 고친다.

## 완료 기준과 검증

- 네 문서의 백업 문장이 같은 뜻이고 레포에서 확인한 운영 사실과 어긋나지 않는다.
- 증명: `go test ./internal/relay -run TestPolicyPages`, `fullops lint --from origin/main` ERROR 0.

### UI 작업의 디자인 기준과 검증

문구만 바뀐다. 화면 배치 변경 없음, 캡처 불필요.

### 운영 배포 작업

해당 없음(배포 자료에 적기만 한다).

## 완료 보고

브랜치 / SHA / 고친 문장(한·영) / 배포 자료에 적은 운영 작업 / 검증. 상세는 `tasks/SAR-MEMORY-001-WEB/qa/report.md`.
