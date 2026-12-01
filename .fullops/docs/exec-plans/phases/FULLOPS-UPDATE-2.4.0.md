---
title: FULLOPS-UPDATE-2.4.0
status: draft
updated: 2026-12-01
owner: coor
summary: fullops 2.4.0 적용 기록
---

# FULLOPS-UPDATE-2.4.0

- 날짜: 2026-12-01, lead(coor) 세션
- 갱신 전: 설치 fullops 2.4.0, 레포 applied_version 2.3.3. `install --check` 빠진 것 없음, `doctor` lint 명령 등록 2개 정상, autoMode 설정 없음.
- 적용:
  - `.fullops/templates/handover.md`에 `### 운영 배포 작업`·`#### 배포 뒤 확인`(표) 두 절을 새 판 템플릿에서 옮겨 넣음. 다른 부분은 그대로.
  - `fullops.toml`에 `[decision] relay = ["orca_session_id:3e9b5024-d99a-409f-985c-364a6a103c4e"]`(쿠어 현재 채팅). 쿠어 handoff msg_038fa5963cb2의 예시 값(5c842aaf…)은 이전 채팅이라 넣지 않음.
- 흐름 변화: `done`이 역할 브랜치를 push하지 않는다. 원격 반영은 `merge`의 push 한 번. 지시서의 "push 승인 전이라 done 미실행" 예외는 더 쓰지 않는다.
- 필수 적용 검사: 없음.
