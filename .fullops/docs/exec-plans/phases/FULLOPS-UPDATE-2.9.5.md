---
title: FULLOPS-UPDATE-2.9.5
status: approved
updated: 2026-12-10
owner: coor
tasks: [FULLOPS-UPDATE-2.9.5]
summary: 레포 적용 2.9.4에서 2.9.5로 올리고 지시서 양식 완료 안내 한 줄을 옮긴 기록
---

# FULLOPS-UPDATE-2.9.5

- 지시: 쿠어 경유 RSI 세션(eb5565d9) handoff `msg_1c6fcdeac07a`. lead 워크트리(`fullops/coor`)에서 적용 뒤 main 병합.
- 갱신 전: 고정 위치 실행본 2.9.5(설치 완료), 레포 `applied_version` 2.9.4. 대상 2.9.5.
- 필수 적용: 없음(`fullops upgrade` 출력 "필수 적용: 남은 것이 없다").
- 릴리스 항목 판정:
  - 지시서 양식 완료 안내("완료 보고 전문을 채워 커밋한 뒤 `fullops done`"): 적용. `.fullops/templates/handover.md` 본문 한 줄을 새 양식대로 고쳤다. front matter는 레포 것을 유지하고 tasks에 이 기록 키를 더했다.
  - RSI 후보 집계(`rsi gate` 종료 2·merge M-04 안내 제외), 사용량 M-04 사유 구분, `rsi set --status adopted --evidence`, 보고 전 `rsi check`, 분리 HEAD 안내, hook T-18 읽기 허용, RSI 넘기는 본문 문구: 실행본 동작이라 레포 변경 없음(해당 없음).
  - 넘기는 본문 문구는 이 레포 RSI 제안(GitHub 릴리스는 배포본)과 같은 뜻이라 `plugin-release.md` 0절과 맞는다. 문서는 그대로 둔다.
- 검증: `fullops upgrade --verify` 통과(applied_version 2.9.5), `fullops lint --from origin/main`.
- 보류: 없음.