---
title: FullOps Squad 하네스 지도
status: draft
updated: 2026-12-25
owner: coor
tasks: [FULLOPS-UPDATE-098, FULLOPS-UPDATE-099, FULLOPS-UPDATE-0.9.10, FULLOPS-UPDATE-0.9.14, FULLOPS-UPDATE-1.2.0, FULLOPS-UPDATE-1.3.0, FULLOPS-UPDATE-1.4.2, FULLOPS-UPDATE-1.4.4, FULLOPS-UPDATE-1.24.0, FULLOPS-UPDATE-2.10.0, FULLOPS-UPDATE-2.14.0]
summary: FullOps 규약 지도와 coor/lite 및 1.2.0 운영 계약
---

<!-- fullops-mode:start -->
## 운영 모드와 작업 범위

`fullops.json`의 mode·primary_role·primary_branch·test_level·subagent_level이 정본이다. mode 누락은 coor, 테스트 레벨 누락은 standard, 하위 위임 레벨 누락은 off다.
coor에서는 기존 조율·배정 책임을 유지한다. dev에서는 주 담당자가 직접 기술 계획·구현·검증을 수행하고 필요한 전문가를 배정·통합한다.
dev 주 담당자는 제품 범위 판단을 사용자/기획 담당과 확인하고, 작성자와 다른 세션의 고정 SHA 리뷰를 받는다. 부모 dispatch나 가짜 worker_done은 만들지 않는다.
아래 coor 전용 배정/직접 설계 제한은 dev 주 담당자의 직접 개발에 적용하지 않는다. 라우팅·인박스·독립 리뷰·통합·산출물 보존은 두 모드에서 유지한다.
테스트 범위는 rules/common/testing.md, 선택형 하위 위임은 rules/delegation.md의 레벨을 따른다. 두 레벨은 독립적이다. 모드 전환 뒤에는 새 세션을 시작한다. 기존 worker 공간과 기록은 보존하며 다음 배정 전에 동기화한다.
<!-- fullops-mode:end -->


# FullOps Squad — 하네스 지도

현재 레포 루트의 `.fullops/fullops.toml`이 있을 때만 이 규약을 적용한다.
규약은 한국어로 관리하고 식별자·코드베이스의 기존 언어 규칙은 유지한다.
세션을 시작하면 `fullops status`만 실행한다. 아래 표의 문서는 미리 읽지 않고 그 작업을 할 때 연다. 지켜야 할 조건은 hook·lint·리뷰 판정이 코드로 검사한다.

| 작업 | 그 작업을 할 때 읽을 문서 (`.fullops/` 기준) |
|---|---|
| 코드를 바꾸거나 검토할 때의 공통 코딩·테스트·보안 기준과 우선순위 | [guide/rules/common/README.md](rules/common/README.md) 및 연결된 세 규칙 |
| 문서를 쓰거나 고치거나 검토할 때 | [guide/agents/document-writing.md](agents/document-writing.md) |
| 기술 기준·검증 명령·주요 흐름·자주 틀리는 것·문서 정본 | `guide/project.md` |
| 이 레포의 역할·워크트리·에이전트 배정 규칙 | `guide/orca-agents.md` |
| 역할·책임·모델 후보 | `fullops.toml`의 `[roles]`·`[models]` · `fullops-orca` 스킬 |
| 병렬 진행(하위 에이전트·하위 배정)과 결과 취합 | [guide/rules/delegation.md](rules/delegation.md) |
| FullOps update 요청과 릴리스별 레포 적용 | `update-fullops` 스킬 |
| 역할·현재 인박스·병렬 방침·할 일과 우선순위 | `fullops status` · `fullops plan ready`. 행을 고칠 때만 `PLANS.md` |
| 역할별 작업 명세와 완료 처리 | `inbox/to_<역할>.md`(틀은 `templates/handover.md`) · `fullops-work` 스킬 |
| 끝난 과제의 기록(분류·지시서와 완료 보고·리뷰·QA) | `tasks/<KEY>/` |
| Orca 착수 확인·회신·검토 | `fullops-orca` 스킬 |
| 코드 변경의 lint 게이트 | `guide/lint.md` · `config/lint.json` |
| 병합 전 독립 코드·문서 검토 | `config/review.json` · `fullops-review` 스킬 |
| 과거 결정·교훈 | `guide/roles/<role>.md` |
| 산출물과 원천 매핑 | `docs/deliverables/README.md` |
| 1.24.0의 옛 기록(읽기 전용) | `archive/` |

작업의 흐름은 요구사항 → 설계 → 역할별 지시서 → worker 구현·검증 → 완료 보고 → 검토·기본 브랜치 병합 → 원격 push → 하위 워크트리 동기화다. lead는 완료 보고를 모아 두지 않고 바로 병합하거나 사유·담당·재개 조건을 적어 보류한다.
코드 탐색은 지시서의 `먼저 읽을 문서`에서 시작하고 필요한 범위만 찾아 읽는다. 문서에 적힌 코드·API·브랜치·도구가 실제로 있는지 작업 전에 확인한다.
라이브러리·SDK·프레임워크의 API나 설정은 프로젝트 버전을 기준으로 Context7(`resolve-library-id` → `query-docs`)에서 확인하고, 안 되면 공식 문서로 확인한다. library ID·버전·출처와 필요한 API 근거를 지시서에 남기고 재사용한다. 버전이 바뀌거나 근거가 모자라면 다시 조회한다. 비공개 코드·비밀값을 조회문에 넣지 않는다.
이미 허가된 작업은 다시 승인받지 않는다. 미승인 외부 발송·배포 등은 실행 직전에 따로 확인한다.
프로젝트 보안·아키텍처·테스트 기준이 외부 스킬보다 우선하고 충돌은 지시서에 적는다. 보안·권한·미해결 critical/high 차단을 임의로 완화하지 않는다.
ponytail full을 적용하되 검증·산출물·지시서 기록은 생략하지 않는다.
하네스 플러그인 캐시는 읽기만 한다. 개발 산출물은 이 레포에 Git으로 관리한다.

## 제품 기획과 기술 계획의 책임

제품 기획 역할은 designer다. 기술 계획 역할은 dev다. coordinator는 coor다.
designer는 제품 목표·규칙·수치·방향·우선순위·사용자 완료 조건을 결정한다.
dev는 기존 제품 요구 안의 기술 계획·구조/API·버그 분석·구현·테스트·기술 문서 갱신을 같은 과제에서 수행한다.
coor는 요청 분류·인계·질문 전달·진행 관리·병합을 조정한다. 제품 판단이나 기술 판단을 대신하지 않는다.
신규 개발 요청은 `fullops route <KEY> --request "<요청>" --class <direct|design|product|unresolved> --role <역할> --reason "<근거>"`로 직접 분류해 적는다. setup 갱신·동기화·현황판 정리는 직접 처리한다.
독립 코드 리뷰는 구현자와 다른 검토자의 별도 세션과 고정 SHA의 깨끗한 detached snapshot을 사용한다.
snapshot은 읽기 전용으로 유지한다. 리뷰 결과는 별도 기록 체크아웃에 작성한다.
tester의 독립 동작 QA와 필요한 직접 시각 검수를 유지한다. 미해결 critical/high는 수락·병합을 차단한다.
전환 전 지시서·원천·리뷰·검증 기록은 보존한다. 상세 책임과 인계는 `orca-agents.md`를 따른다.

## 완료 결과의 통합과 역할 인박스 — FullOps 0.9.12

실행 지시서는 역할별 `.fullops/inbox/to_<역할>.md` 하나로 고정하고 `fullops task new`로만 만든다. 다른 과제로 사용 중인 인박스를 덮어쓰지 않는다. 다음 과제는 `fullops plan add`로 PLANS.md에 대기시킨다. 과제명 파일·pending·logs는 참조 자료이며 배정 지시서로 사용하지 않는다. 역할 작업 완료 시 `fullops done`이 지시서와 완료 보고를 보존하고 인박스를 없앤다.

coor는 worker_done을 받으면 고정 SHA의 필수 검토·검증을 확인하고 실제 기본 브랜치 main에 병합한다. 원격 origin/main에 일반 push한 뒤 완료 SHA의 로컬·원격 조상 관계를 확인한다. 역할 브랜치 push만으로 통합을 완료하지 않는다. 전체 제품 수락과 개별 문서 결과의 통합은 구분한다. 미해결 critical/high와 필수 검증 실패는 계속 차단한다.

병합 뒤 coor를 포함한 모든 등록 역할의 실제 worker 상태와 작업 트리를 확인한다. 쉬고 있으며 깨끗한 역할만 최신 main으로 동기화한다. 진행 중·미커밋 변경·상태 확인 불가인 역할은 PLANS.md에 최신 기본 SHA와 예약을 남긴다. 다음 dispatch 전에 최신 로컬·원격 main 포함을 확인한다. 진행 중 체크아웃과 사용자 자료를 덮어쓰지 않는다.

완료 보고는 `fullops wait`로 받고, 기계 상태는 Git 공용 디렉터리의 `fullops/state.json`에 있다. `fullops status`로 미통합 결과를 확인한다. 검수 대기·실패·충돌·원격 오류·사용자 제한은 PLANS.md에 메시지 ID·SHA·사유·담당·재개 조건을 기록한다. 같은 내용을 `fullops hold`로 남긴다. 조건 충족 시 `fullops resume`하고 `fullops merge`로 병합·push를 이어간다. `fullops merge`가 완료 보고의 처리 표시까지 한 뒤 다음 독립 과제를 배정한다. 사용자의 현재 과제 완료 뒤 중지 지시는 유지한다.

기존 활성 과제명 지시서는 작업 중 이동하지 않는다. 해당 과제 완료 뒤 logs에 보존하고 다음 과제부터 정규 역할 인박스를 사용한다.

## FullOps 0.9.14 검사와 보드

공통 기준은 `fullops-common-0.3.3`이다. 기존 lint·포맷·타입 검사를 유지하며 테스트를 `kind: test`로 연결한다. 변경 규모·의존성·디자인 검토는 lint 안내와 핸드오버·리뷰 양식을 따른다. 현황판 원천 문서 뷰어는 board.py가 제공하는 고정 HTML을 사용한다.

## FullOps 1.2.0 적용

현재 레포는 사용자 2026-10-09 지시에 따라 coor/lite를 사용한다. 1.0.0 이후의 고정 기준 SHA·attempt·탐색 패킷·전송 receipt·독립 리뷰 계약은 [역할 운영 문서](orca-agents.md)의 해당 절을 따른다. 업데이트만으로 운영 모드를 바꾸거나 테스트 범위를 줄이지 않는다.
선택형 GitHub 이슈 작업은 사용자 요청 때만 활성화한다. 모션그래픽 요청이 있을 때만 fullops-motion을 사용한다. 기존 제품 보류·실패·진행 중 인박스는 유지한다.

## FullOps 1.4.0 적용

UI 작업은 fullops-frontend와 docs/agents/frontend.json의 기존 디자인 정본을 따른다. 1.4.0 업데이트 당시에는 UI 작업이 없어 프런트엔드 실행을 비활성으로 보존했다. 후속 UI 과제에서 정한 현재 설정은 frontend.json을 따른다. 다음 UI 과제에서 기존 역할의 host/model/effort를 인박스에 고정한 뒤 준비 상태를 검사한다. 선택형 도구는 설치하지 않는다.
웹 실행은 fullops-test/web-engine.md와 docs/evaluations/scenarios/README.md를 따른다. covers와 독립 checks, 격리 fixture와 정확한 origin/동작/요청을 선언한다.

## FullOps 1.4.3·1.4.4 적용

검사 실행 결과는 작업 트리별 Git 디렉터리에 보존하고 리뷰 prepare의 `--lint`는 같은 base·HEAD·설정의 원본 증거를 가져온다. 검토자는 관련 환경·의존성 동일성·검사 약화·지시 범위와 실제 diff를 확인한다. review check는 모든 등록 검사 명령의 누락·중복·추가·종료코드를 확인한다. 기존 테스트 수준과 필수 명령·실패·예외·critical/high 차단을 유지한다. 실제 전체 검사와 변경 경로 검사의 담당·시점은 project.md와 공통 테스트 기준을 따른다.

2.x hook은 같은 실행본의 `fullops hook <호스트>`를 호출한다. `fullops install`이 실행본을 고정 위치(`~/.fullops/bin/`)에 복사하고 호스트 플러그인을 등록한다. 업데이트만으로 이미 열린 세션의 hook 명령은 바뀌지 않는다. 실제 새 세션의 hook 실행 표식은 `fullops why`로 조회한다. 파일 존재나 status 조회 자체로 실행 성공을 주장하지 않는다.

이 업데이트 세션에서는 운영 적용과 이미 완료된 결과의 검토만 수행한다. 사용자 중지 상태의 UI 수정·검수·제품 통합·배포는 재개하지 않는다. 이후 제품 개발은 최신 hook을 로드한 새 coordinator 세션에서 사용자 재개 지시를 받아 진행한다.

## FullOps 1.4.2 적용 이력

명시적 업데이트마다 `fullops install`로 의존 플러그인·스킬을 갱신하고 `fullops install --check`와 `fullops doctor`로 현재 호스트를 확인한다. 과거 검사 통과를 이번 갱신으로 대체하지 않는다.
선택형 프런트 도구는 frontend.json의 tools에 등록한 것만 로컬 설치한다. 현재 tools는 비어 있다. 기존 디자인 정본을(모델은 2026-10-17 Claude로 전환) 유지하며 설정 준비·인증·브라우저 QA를 구분한다.
1.4.2의 lint 경로 정규화와 Jev 입력·Enter·허용 동작 보완은 새 패키지 실행기로 적용한다. 위험·confidence·입력 예산을 낮추지 않는다. Windows의 실제 검사 cwd는 `.`이며 macOS 별칭 설정은 없다.
업데이트 세션에서는 운영 갱신과 완료된 결과의 검토·통합만 수행한다. 새 제품 worker는 새 coordinator 세션에서 시작한다. [업데이트 기록](../docs/exec-plans/phases/FULLOPS-UPDATE-1.4.2.md)에 적용·검증·동기화 예약을 남긴다.
