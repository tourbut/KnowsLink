---
title: FULLOPS-UPDATE-2.9.15
status: approved
updated: 2026-12-10
owner: coor
tasks: [FULLOPS-UPDATE-2.9.15]
summary: 레포 적용 2.9.13에서 2.9.15로 올린 기록(2.9.14 건너뜀)
---

# FULLOPS-UPDATE-2.9.15

- 지시: 쿠어 경유 handoff `msg_6366a4def3b4`. lead 워크트리(`fullops/coor`)에서 적용 뒤 main 병합. npx 설치·`fullops install`은 부르지 않았다(쿠어 지시).
- 갱신 전: 고정 위치 실행본 2.9.15(쿠어가 설치, `--version` 정상), 레포 `applied_version` 2.9.13. 대상 2.9.15. 2.9.14 실행본은 이 PC에서 시작하지 못해(KL-UP-1210) 건너뛰었다.
- 필수 적용: 없음(2.9.14·2.9.15 모두 같은 2.9 패치).
- 템플릿: 새 판 없음.
- 릴리스 항목 판정: 2.9.14 `rsi check` 끼어든 과제 커밋 제외·`wait`의 미시작 worker 화면 원인, 2.9.15 `install` 스킬 묶음 재다운로드 생략·실행본 교체 뒤 `--version` 확인과 자동 되돌림은 모두 실행본 동작이라 레포 변경 없음(해당 없음).
- 검증: `fullops upgrade --verify` 통과(applied_version 2.9.15), `fullops lint --from origin/main`.
- 보류: 없음.