---
title: FullOps 2.5.0 업데이트 기록
status: approved
updated: 2026-12-08
owner: coor
tasks: [FULLOPS-UPDATE-2.5.0]
summary: 레포 적용 2.4.2에서 2.5.0으로 올린 기록. lead 병목 완화 명령 추가라 레포 파일 변경은 applied_version뿐이다
---

# FullOps 2.5.0 업데이트 (2026-12-08)

- 지시: 쿠어(채팅 eb5565d9) 경유, lead 세션 부재로 dev worker가 기본 체크아웃(main)에서 적용. coor 워크트리는 웹 개편 worker가 사용 중이라 건드리지 않음. 고정 위치 실행본 2.5.0, `install --check` 빠진 것 없음(grok만 신뢰 대기). 레포 `applied_version` 2.4.2.

## 릴리스별 판정

| 릴리스 | 내용 | 판정 | 근거·변경 |
|---|---|---|---|
| 2.5.0 | `status --summary`, 여러 과제 `merge`·`--background`, `hold/resume --all`, `lead handover` | 해당 없음 | 새 명령. 레포 파일 변경 없음 |
| 2.5.0 | `[integration] auto_merge_on_accept`(기본 false) | 보류 | 자동 병합 여부는 lead·주인이 정한다. 넣지 않음 |
| 2.5.0 | `dispatch --reason`, `--wait-until` 재배정 원인 | 해당 없음 | 레포 파일 변경 없음. 호환 주의: 새 원인이 state.json에 들어가면 2.4.x 실행본이 못 읽으므로 이 레포를 쓰는 모든 세션을 2.5.0으로 |
| 2.5.0 | X-02 규칙 삭제 | 해당 없음 | 레포 파일 변경 없음 |

## 검증

- `fullops upgrade --verify` 필수 적용 0, `applied_version` 2.5.0. `fullops lint` ERROR 0.
- `[decision] relay`는 바꾸지 않음.
