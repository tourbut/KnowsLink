---
id: handover-designer
title: SAR-WEB-ASTRYX-ART-001 — 새 Astryx 웹 UI를 시안 B 기준으로 시각 검수하고 수락 여부를 정한다
status: draft
updated: 2026-12-02
owner: designer
summary: 새 Astryx 웹 UI를 시안 B 기준으로 시각 검수하고 수락 여부를 정한다
key: SAR-WEB-ASTRYX-ART-001
role: designer
goal: 새 Astryx 웹 UI를 시안 B 기준으로 시각 검수하고 수락 여부를 정한다
base: 39164ced588c92bd204d637d07316c6704eb5e9d
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-WEB-ASTRYX-ART-001 — 새 Astryx 웹 UI를 시안 B 기준으로 시각 검수하고 수락 여부를 정한다


현재 과제는 이 역할 인박스에서 관리한다. 끝나면 `fullops done` → `worker_done` 한 번.

- 작성일: 2026-12-02
- From / To: lead(coor) / designer
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: 시각 검수와 보고서 작성. 로컬 Docker로 web 브랜치를 띄움(이번에 만든 자원만 정리). 코드 수정 없음.
- 추가 승인이 필요한 행위: 제품 코드·디자인 토큰 수정(지적만 하고 web이 고친다), 운영 접근.
- 상위 의도: `docs/planning/intents/SAR-WEB-ASTRYX-001.md`

## 현재 상황과 확인 근거

- 대상: `fullops/web` 브랜치 SHA `493507d5`(WIRE). 아직 main에 병합 전이라 그 SHA를 체크아웃한 사본(예: `git worktree add --detach <scratch> 493507d5`, 끝나면 `git worktree remove`)이나 web 워크트리를 읽기 전용으로 쓴다.
- 띄우는 법: WIRE 보고 `.fullops/tasks/SAR-WEB-ASTRYX-WIRE-001-DEV/qa/report.md`(web 브랜치)에 Docker 빌드·기동 방법이 있다. `KNOWSLINK_WEB_UI=1`이면 새 UI, 비우면 지금 템플릿.
- 시안: https://claude.ai/artifact/LaNuxQfswgh7yS29zwhbWL (기준 B, KnowsLink 청록 토큰, 라이트·다크). 시안 소스 `C:/Users/shin/orca/workspaces/KnowsLink/shipworm/.devtools/kl-astryx/`.
- UI 보고: `.fullops/tasks/SAR-WEB-ASTRYX-UI-001-DEV/qa/report.md`(22화면 목록).
- 로그인 화면 뒤는 로컬 fixture(테스트 계정)로 본다. 실제 Google 로그인은 쓰지 않는다.

## 적용 기준과 예외

- `.fullops/guide/roles/designer.md`. 판정: critical/high/medium/low, 수락 = critical·high·medium 0.

## 해야 할 일과 파일 소유권

- [ ] 22화면을 라이트·다크 × ko·en × 폭 3개(넓음·태블릿·좁은 모바일 375px)에서 본다. 랜딩, 로그인·재인증, 원격·로컬 동의(이어 쓰기 경고), 내 에이전트(Dots 없음, 로컬 설치는 이전 방식 링크 하나), 사전 승인, 도착 알림, 친구·대화 우선.
- [ ] 시안 B와 다른 곳, 넘침·잘림, 대비, 포커스 표시, 빈 상태·오류 상태, 번들 분할로 인한 첫 화면 깜빡임.
- [ ] 보고서 `.fullops/tasks/SAR-WEB-ASTRYX-ART-001/qa/report.md`: 지적 표(ID·심각도·화면·폭·테마·언어·내용·제안), 수락 여부. 캡처는 판정에 필요한 것만 `.fullops/tasks/SAR-WEB-ASTRYX-ART-001/qa/`에 넣고 보고서에서 링크한다.

## 완료 기준과 검증

- 보고서와 링크된 캡처 커밋, `fullops lint --from <base>` 통과.

### UI 작업의 디자인 기준과 검증

- 디자인 문서 / 테마·토큰 정본 경로: 시안 B, `web/src/themes/`.
- 피할 스타일 확인: 크림 배경, 알약 버튼 남발, 모노스페이스 라벨 장식, 그라디언트·글래스.

### 운영 배포 작업

해당 없음.

#### 배포 뒤 확인

| 대상 | 배포본/설치본 | 버전·빌드 SHA | 결과 |
|---|---|---|---|
| relay(새 UI) | 배포본 | 해당 없음(검수만) | - |

## 갱신할 산출물

없음.

## 기대 산출물

- 시각 검수 보고서와 캡처.

## 제약·협업·후속

- 같은 시각 reviewer가 같은 SHA로 보안 리뷰를 한다. 지적은 lead가 모아 web 수정으로 넘긴다.

## 완료 보고

수락 여부 / 지적 수(심각도별) / 보고서 링크. `fullops done` 출력 한 줄을 worker_done 본문으로.
