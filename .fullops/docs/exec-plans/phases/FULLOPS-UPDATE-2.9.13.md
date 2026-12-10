---
title: FULLOPS-UPDATE-2.9.13
status: approved
updated: 2026-12-10
owner: coor
tasks: [FULLOPS-UPDATE-2.9.13]
summary: 레포 적용 2.9.12에서 2.9.13으로 올리고 지시서 양식의 증거 문서 안내 한 줄을 옮긴 기록
---

# FULLOPS-UPDATE-2.9.13

- 지시: 쿠어 경유 handoff `msg_dfa5f011c43d`. lead 워크트리(`fullops/coor`)에서 적용 뒤 main 병합.
- 갱신 전: 고정 위치 실행본 2.9.13(설치 완료), 레포 `applied_version` 2.9.12. 대상 2.9.13.
- 필수 적용: 없음.
- 템플릿: `.fullops/templates/handover.md`의 증거 문서 안내에 "끝낼 때는 같은 명령에 `--status review`를 붙인다(status는 draft·review·approved만 된다)"를 옮겼다(적용). 남은 차이는 레포 사본 front matter뿐이다.
- 릴리스 항목 판정: lint 실패 기록 보존, `done`의 완료 기록 SHA 이동, 새 플러그인 판 알림 hook은 실행본 동작이라 레포 변경 없음(해당 없음).
- 검증: `fullops upgrade --verify` 통과(applied_version 2.9.13), `fullops lint --from origin/main`.
- 보류: 없음.