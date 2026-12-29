---
title: 산출물 인덱스
status: draft
updated: 2026-12-30
owner: coor
tasks: [SAR-SETUP-001, SAR-PREP-002, SAR-PUBLISH-001-DEV, FULLOPS-UPDATE-2.10.0, FULLOPS-UPDATE-2.11.0, FULLOPS-UPDATE-2.17.0]
summary: 산출물 원천과 현재 MVP 정본 및 초기 구성 보존 이력을 관리한다
---

# 산출물 인덱스

아래 경로는 `.fullops/` 기준 기본 매핑이다. 기존 원천이 있으면 실제 경로로 바꾼다.
원천 문서는 필요할 때 작성한다. 생성 전 링크를 완료 산출물로 보고하지 않는다.

| ID | 단계 | 산출물 | 원천 | 상태 |
|---|---|---|---|---|
| D01 | 착수 | 사업계획서 | `docs/planning/business-plan.md` | review |
| D02 | 분석 | 요구사항정의서 | `docs/planning/product-specs/` | review |
| D03 | 설계 | 아키텍처설계서 | `docs/design-docs/architecture.md`, `docs/design-docs/tech-stack.md` | review |
| D04 | 설계 | 화면설계서 | `docs/design-docs/mockups/SAR-MVP-001-UI.md`, `docs/design-docs/mockups/service-member-ui.md` | review |
| D05 | 설계 | 인터페이스설계서 | `docs/design-docs/interface-design.md` | review |
| D06 | 분석 | 엔티티정의서 | `docs/design-docs/data-model.md` 엔티티 절 | review |
| D07 | 설계 | 데이터베이스설계서 | `docs/design-docs/database-design.md` | review |
| D08 | 구현 | 테이블정의서 | `docs/generated/db-schema.md` | review |
| D09 | 설계 | CRUD정의서 | `docs/design-docs/crud-design.md` | review |
| D10 | 설계·구현 | 프로그램설계서 | `docs/design-docs/module-design.md` | review |
| D11 | 이행 | 사용자설명서 | `docs/operations/user-guide.md` | review |
| D12 | 이행 | 운영자설명서 | `docs/operations/ops-guide.md` | draft |
| D13 | 이행 | 인수인계서 | `docs/operations/transition.md` | draft |

## SAR-PREP-002의 현재 정본과 보존 이력

D01은 [KnowsLink 서비스 개요](../planning/business-plan.md)다.
D02의 현재 전체 MVP 정본은 [SAR-MVP](../planning/product-specs/SAR-MVP.md)다.
[SAR-SETUP-001](../planning/product-specs/SAR-SETUP-001.md)은 초기 구성과 lint의 D02 이력으로 보존한다.
[SAR-SCHEDULE-001](../planning/product-specs/SAR-SCHEDULE-001.md)은 실제 일정 API 연동의 D02 원천이며 철회됐다(D018, 2026-10-21). 현행 정본은 그 문서의 '철회 — D018' 절이다. D009·D010 범위와 수치는 철회 전 기록이다.
[SAR-PUBLISH-001](../planning/product-specs/SAR-PUBLISH-001.md)은 앱 공개 게시(D017)용 `/privacy`·`/terms` 문안의 D02 정본이다. 법률 검토 전 초안이다.
D02 폴더 매핑은 두 원천의 메타데이터를 함께 검사한다. 초기 구성 이력을 새 MVP 완료로 해석하지 않는다.
기능 우선순위·미정 결정과 인계는 [백로그](../planning/SAR-MVP-backlog.md)를 따른다.
D01/D02의 review는 검토 상태다. 제품 MVP 구현·수락이나 운영 배포 상태가 아니다.
D03과 D05–D10의 실제 기능 기술 정본은 후속 dev가 갱신한다. D04·D05–D13의 미작성 상태를 이번 기획으로 완료 처리하지 않는다.

D04에는 `| 화면 | 쓰는 기기 | 정한 이 | 근거 |` 표를 한 번 둔다. `전체` 줄에 `PC 전용`·`PC와 모바일`·`모바일 전용` 가운데 하나를 적고, 다른 화면만 줄을 더한다.

원천 문서 맨 위에는 front matter를 둔다. 원천이 여러 파일이거나 폴더면 각 문서에 같은 `id`를 적는다.
**front matter는 손으로 쓰지 않고 `fullops doc stamp`로만 쓴다.** 필드 순서와 목록 표기가 고정되고, `updated`는 오늘 날짜, 과제 키는 `tasks`에 추가되며, 이 표의 상태도 같은 값으로 맞춰진다.

```text
fullops doc stamp --path <원천 문서 경로> --task <과제 키> [--status draft|review|approved]
  처음 쓸 때: --owner <역할> --summary "<한 줄 요약>" [--title ...] [--upstream D02] [--downstream D05,D10]
  원천이 폴더이거나 여러 파일일 때: --path <.fullops 기준 문서 경로>
  무엇을 설명하는지: --describes <코드 경로나 ID>
fullops doc check --changed | --stale
```

결과는 아래 형식이다. 바뀐 원천 문서가 이 형식과 글자 그대로 같지 않으면 lint가 `DOC-002` ERROR로 막는다.

```yaml
---
id: D03
title: 아키텍처설계서
status: draft
updated: 2026-09-24
owner: arch
tasks: [JUMP-3]
upstream: [D02]
downstream: [D05, D10]
summary: 한 줄 요약
---
```

필수 필드는 `id`·`title`·`status`·`updated`·`owner`·`summary`다. 현황판이 `title`·`summary`를 읽는다. 문서는 평소 검색 도구로 찾는다. 개정이력은 본문에 기록한다.
산출물 `DNN_<slug>.md`는 원천 절 링크와 상태를 조립하는 인덱스다. 원문 수정은 원천에서 한다.
목업 승인이 필요한 프로젝트는 구현 전에 승인 근거를 확인한다. 미승인·미확정 내용은 그대로 표시한다.
`--changed`는 이번 변경에 영향받는 산출물을, `--stale`은 정리 후보를 보인다. 쓰는 법은 `fullops-deliverables` 스킬에 있다.
요구사항 → 화면/API/CRUD → 모듈 → QA 결과의 추적성을 확인한다. 테스트 결과는 `docs/evaluations/qa-reports/`에 기록한다.
테이블 정의는 실제 스키마에서 생성한다. 생성 도구가 없으면 미구현으로 표시하며 가짜 검증 결과를 쓰지 않는다.
