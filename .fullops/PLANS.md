---
title: KnowsLink 현재 계획
status: draft
updated: 2026-12-10
owner: coor
tasks: [FULLOPS-UPDATE-098, SAR-SETUP-001, SAR-SETUP-001-DEV, FULLOPS-UPDATE-0.9.10, SAR-PREP-002, SAR-MVP-002-INSTALL-FIX-DEV, FULLOPS-UPDATE-0.9.14, SAR-PUBLIC-AGENTS-001-DEV, SAR-PUBLIC-AGENTS-001-POLICY, SAR-PUBLIC-AGENTS-001-UI-FIX, SAR-PUBLIC-AGENTS-001-COOR, FULLOPS-WORKTREE-CLEANUP-2026-10-06, SAR-PUBLIC-MESSAGES-001-DEV, SAR-PUBLIC-MESSAGES-001-REVIEW, SAR-PUBLIC-MESSAGES-001-UI, SAR-PUBLIC-MESSAGES-001-UI-FIX, SAR-PUBLIC-MESSAGES-001-DEV-FIX-2, SAR-PUBLIC-SERVICE-OPEN-PREP, SAR-PUBLIC-MESSAGES-001-FIX-3-REVIEW, SAR-PUBLIC-MESSAGES-001-DEV-FIX-3, SAR-PUBLIC-MESSAGES-001-UI-FIX-2, SAR-GOOGLE-LOGIN-001-DEV, FULLOPS-UPDATE-1.2.0, FULLOPS-UPDATE-1.3.0, SAR-GOOGLE-CONNECT-001-DEV, SAR-REFACTOR-001-OPS, SAR-REPO-DOCS-001-DEV, FULLOPS-UPDATE-1.4.2, SAR-SYSTEM-DIAGRAM-001-DEV, SAR-REFACTOR-002-OPS, SAR-LANDING-GUIDE-001, FULLOPS-UPDATE-1.4.4, SAR-CI-001, BOARD-CLEANUP-2026-10-18, SAR-UX-ISSUES-002-NAMES-DEV, SAR-UX-ISSUES-002-NAMES-TESTER, SAR-UX-ISSUES-002-NAMES-CODE-REVIEW, SAR-UX-ISSUES-002-NAMES-VISUAL, SAR-UX-ISSUES-002-APPROVAL-DEV, SAR-UX-ISSUES-002-APPROVAL-CODE-REVIEW, SAR-UX-ISSUES-002-APPROVAL-TESTER, SAR-UX-ISSUES-002-APPROVAL-VISUAL, SAR-UX-ISSUES-002-HOSTS-DESIGN, SAR-UX-ISSUES-002-CONNECT-DEV, SAR-UX-ISSUES-002-CONNECT-CODE-REVIEW, SAR-UX-ISSUES-002-CONNECT-TESTER, SAR-UX-ISSUES-002-CONNECT-VISUAL, SAR-UX-ISSUES-002-CONNECT-FIX-REVIEW, SAR-UX-ISSUES-002-LANG-DEV, SAR-UX-ISSUES-002-LANG-CODE-REVIEW, SAR-UX-ISSUES-002-LANG-TESTER, SAR-UX-ISSUES-002-LANG-VISUAL, SAR-UX-ISSUES-002-LOWS-DEV, SAR-RELEASE-002-OPS, SAR-SCHEDULE-001-DESIGN, SAR-CI-002-DEV, SAR-SCHEDULE-001-DEV, SAR-HOST-VERIFY-001-LIVE, SAR-CONNECT-SIMPLE-001, SAR-REFACTOR-003, SAR-DB-WAIT-001, SAR-VULTR-MIGRATE-001, SAR-MSG-EPHEMERAL-001, FULLOPS-UPDATE-1.24.0, RSI-18]
summary: 기존 제품 계획 보존과 Google 연결 구현의 독립 검토 및 운영 인계
---

# KnowsLink 현재 계획

진행 상태와 우선순위의 정본이다. 작업 명세는 handovers, 상세 이력은 logs와 아래 과제별 절에 둔다. 2026-11-19 FULLOPS-UPDATE-1.24.0에서 아래 절의 살아 있는 대기 항목을 이 표로 옮겼다.

| 과제 키 | 목표 | 담당 | 상태 | 지시서·원천 링크 |
|---|---|---|---|---|
| SAR-RELEASE-004-OPS | 운영 `40aafe6f`의 실계정 QA | tester | 대기(사람: 실계정 QA 착수 지시) | 아래 `Vultr 운영 적용 — SAR-RELEASE-004-OPS` 절 `남은 일` |
| SAR-RELEASE-004-OPS | 리뷰 medium 2(Redis noeviction 축소 쓰기) 축소 경로 설계 | dev | 대기(사람: 착수 지시) | 아래 `메시지 휘발성 Redis 보관 — SAR-MSG-EPHEMERAL-001` 절 `리뷰 결과` |
| SAR-RELEASE-004-OPS | host key 지문을 Mac·Vultr 콘솔과 대조 | 사용자 | 대기(사람: 지문 대조) | 아래 `Vultr 운영 적용 — SAR-RELEASE-004-OPS` 절 `남은 일` |
| SAR-RELEASE-004-OPS | 이전 백업 보존, 개인정보처리방침 시행일·고지 | 사용자 | 대기(사람: 결정) | 아래 `Vultr 운영 적용 — SAR-RELEASE-004-OPS` 절 `남은 일` |
| SAR-DB-WAIT-001 | 개선 4(입장·해제 분리)·5(잠금 없는 읽기)·6(정규화) | dev | 대기(사람: 재개 지시) | 아래 `relay DB 대기 축소 — SAR-DB-WAIT-001` 절 `대기` |
| SAR-MSG-EPHEMERAL-001-REVIEW | 리뷰 snapshot 정리(`review.py cleanup --finished`) | coor | 보류(사용자가 snapshot의 `.fullops/local/outputs/`를 지운 뒤 재개) | 아래 `메시지 휘발성 Redis 보관 — SAR-MSG-EPHEMERAL-001` 절 `보류` |

행은 표 구분선 바로 아래부터 이어 적는다. 착수 전 상태 칸은 아래 셋 중 하나로 시작한다.
- `대기`: 선행 과제가 모두 report 노드 이상이면 배정한다. 선행 과제는 같은 칸에 `선행: <과제 키>, <과제 키>`로 적는다.
- `대기(사람: <무엇>)`: 사람을 기다린다(배포, 운영, 결정 D<번호>, 시안 검토 등). 자동 배정하지 않고 뒤 행을 막지 않는다.
- `보류(<사유>)`: 일부러 멈춘 행이다.
지시서·원천 링크 칸이 빈 행은 위임된 일이 아니다. 사용자 지시와 날짜나 승인된 의도를 적는다.

## 위임 범위

사용자가 묻지 않고 이어 가도 된다고 한 범위를 사용자 원문·날짜·끝 조건으로 적는다. 배포와 운영 작업(부하 테스트·backfill·데이터 정리)은 위임하지 않는다.

- 2026-11-19 기준 상시 위임은 없다. 과거 "권장대로 진행해"(SAR-DB-WAIT-001) 같은 답은 그 과제 범위에만 적용한다.

## Vultr 운영 적용 — SAR-RELEASE-004-OPS (2026-11-14~)

- **요청:** 사용자가 "운영서버에 적용해"라고 지시했다. 결정 D056(기록 키는 `SAR-RELEASE-003-OPS`로 잘못 적혔고, 이 과제를 뜻한다)이다.
- **범위:** main `40aafe6f`를 Vultr `knowslink-relay-01`에 D12 수동 절차로 적용한다. SAR-REFACTOR-003, SAR-DB-WAIT-001 migration 3, SAR-MSG-EPHEMERAL-001 migration 4와 Redis가 함께 들어간다. 이행 직후 새 백업을 만들고, Redis 크기를 실측한다(리뷰 medium 2).
- **배정:** ops, `claude` `claude-opus-5-5` `high`, fresh 세션. dispatch는 `ctx_faeb043e4f1e`이고, 완료 뒤 release했다.
- **결과(2026-11-14):** 운영은 `40aafe6f`, goose 4, Redis 휘발성 설정이다. 쓰기 중단은 15:39:19Z~15:39:47Z(약 28초)다. 이행 전·후 dump가 있다(`message_state_rows` 1→0). 공개 smoke와 `verify.py local/public`이 통과했다. Redis `used_memory`는 1.43 MiB이고, 이행 직전 메시지 기록은 0건이었다. 상세는 [보고](archive/qa-reports/SAR-RELEASE-004-OPS-test/report.md)와 D12에 있다.
- **도구 문제:** 1차 시도는 git 밖으로 복사한 `beta.sh`의 `SRC` 계산 실패로 백업 전에 멈췄고, 원래 relay를 다시 띄웠다(DB 변경 없음). `ssh 'bash -s'` heredoc을 `docker compose exec`가 stdin으로 먹는 문제도 있었다. 둘 다 운영 절차 보완 후보다.
- **통합:** 문서만 바뀌었다(`review.py need` false). main을 fast-forward해 `270d9426`을 push했고, 역할 워크트리를 동기화했다.
- **남은 일:**
  - tester 실계정 QA
  - dev 리뷰 medium 2 축소 경로 설계(현재 규모에서는 낮은 위험)
  - host key 지문 `SHA256:3InoMmjs4Pcs7TEkhvW98vWAiQLh/FfQNzpGE+O5xSs`를 Mac·Vultr 콘솔과 대조
  - 사용자 판단: 이전 백업 보존, 개인정보처리방침 시행일·고지

## 메시지 휘발성 Redis 보관 — SAR-MSG-EPHEMERAL-001 (2026-11-12~)

- **요청:** 사용자가 "메시지를 postgre에 저장하지말고 redis에만 임시저장시키는 방식으로하자 db에 영구저장은 필요없을꺼같고 저장도 안한다고 명시하자"라고 지시했다.
- **사용자 결정:**
  - D049: 웹 대화 사본 1시간, 전달 180초.
  - D050: Dots 원격 Inbox도 Redis로 옮긴다.
  - D051: Redis는 디스크 저장 없는 휘발성이고, 문구는 "영구 저장하지 않음"이다.
  - D052: 전환 때 기존 DB 메시지를 삭제한다.
- **분류:** route는 product→designer였다. 제품 규칙을 사용자가 직접 확정했으므로 근거를 남기고 dev로 재지정했다.
- **배정:** `claude` `claude-opus-5-5` `high`, fresh 세션. 사용자 지정 tuple이다. 기준은 `17acfa5e`이고, 지시서는 `handovers/to_dev.md` (보관 안 됨)다.
- **승인 필요:** 운영 이행(Redis 기동, migration, 기존 메시지 삭제), main 병합·push, 이전 백업 처리.
- **배정 기록:** run `run_365476c60b4b`, task `task_1f18e7fe1a80`, dispatch `ctx_c40fd22b793d`, terminal `term_3177ccba-d8ce-426a-b9c5-46a5686911e8`. 이전 dev 세션은 종료돼 fresh로 띄웠다. 패킷은 dev HEAD 기준으로 다시 만들어 미커밋으로 두었다.
- **dev 완료:** `9a5a07bd`(코드 `6fe42d32`). `review.py need`는 required/ask(코드 51개 파일, 796줄)였고, 사용자가 D053 "독립 리뷰 진행"을 골랐다.
- **독립 리뷰 `SAR-MSG-EPHEMERAL-001-REVIEW`:** 배정했다. dispatch `ctx_592d868353c9`, task `task_baf8b8d55afd`, terminal `term_15404fa3-0be1-4caf-9a98-955782124d61`.
  - 대상과 tuple: `claude` `claude-opus-5-5` `high`, snapshot `.fullops-review-f5a78d43818847f8b93d24a053d98c40`, 기준 `17acfa5e`에서 head `9a5a07bd`까지다.
  - spec의 Task key: 병합 대기 훅 때문에 원래 키 `SAR-MSG-EPHEMERAL-001`을 적고, 리뷰 키는 따로 적었다.
  - lint 사본: Windows lint가 실행 불가 사유를 비워 둬서, 리뷰 폴더의 사본에 coor가 Linux 로그 근거를 채웠다.
- **리뷰 결과:** 조건부 수락(critical/high 0). 지적과 처분은 다음과 같다.
  - medium 1(개인정보 문구의 승인 요청 metadata): D054 "문구를 사실대로 수정". 같은 키를 reopen해 dev가 병합 전에 고친다.
  - medium 2(Redis가 128mb noeviction에 닿으면 ACK·sweep 같은 축소 쓰기도 거부되어 최대 1시간 unavailable): 후속이다. 운영 이행 전에 크기와 lock 시간을 측정하고, 축소 경로(relay 쪽 사본 크기 상한 또는 메시지별 키)를 dev 후속 과제로 설계한다. 재개 조건은 운영 이행 계획 수립이다.
  - low 1(interface-design 장애 범위 문장): reopen 범위에 넣었다. low 2(board note): coor가 병합 때 고친다.
- **리뷰 수정:** dispatch `ctx_e65c2f94f185`, `12cbf840`(정책 ko·en, 시험, 문서). 완료 SHA는 `69626105`다. `review.py need` 9a5a07bd..69626105는 false(코드 3개 파일, 13줄)라 coor가 diff와 lint(ERROR 0)를 직접 확인했다.
- **통합(2026-11-12):** D055 "병합·push". coor에서 `69626105`를 병합(`84214efd`)하고 main을 fast-forward해 origin에 push했다(075778d4..84214efd). 병합 결과 lint는 ERROR 0이다. make 2건은 Windows 실행 불가이고, `6fe42d32` 이후 제품 변경은 정책 HTML과 시험 3개 파일뿐이다. 역할 워크트리 4개를 동기화했다.
- **보류:** 리뷰 snapshot 정리. `review.py cleanup`이 snapshot의 `.fullops/local/outputs/`(FullOps 출력 축약 사본, 17 KB)를 이유로 멈췄다. 작업공간 밖이라 guard가 삭제를 막는다. 담당은 사용자다. 재개 조건은 그 폴더를 지운 뒤 coor가 `review.py cleanup --finished`를 다시 실행하는 것이다.

## 운영 서버 Vultr 이전 — SAR-VULTR-MIGRATE-001 (2026-11-12, 완료)

- **요청:** 사용자가 운영 서버를 홈서버에서 Vultr로 옮기라고 지시했다. 홈서버 스택을 내리고 도메인도 옮기라고 했다. Windows에서는 Vultr에 접속할 수 없어 Mac ops 세션이 직접 수행했다.
- **결정:** 새 서버는 `vc2-1c-2gb`(서울)다. 제품은 `c6dfc39a`를 그대로 옮긴다. migration 3(SAR-DB-WAIT-001)과 SAR-MSG-EPHEMERAL-001은 이번 이전과 분리한다.
- **결과:** Vultr `knowslink-relay-01`에서 서비스한다. 중단은 약35초였다. DB 대조와 공개 smoke가 통과했다. 홈서버 스택은 정지했고 볼륨·state는 보존했다. 기록은 [D12](docs/operations/ops-guide.md#sar-vultr-migrate-001-운영-서버-vultr-이전-2026-11-12)에 있다.
- **이후 배포:** 운영 배포·migration 3 이행은 Vultr 서버에서 수행한다. Vultr SSH는 관리 IP 한 곳만 허용한다. 홈서버 정리(볼륨·이미지·cron 삭제)는 사용자 확인 뒤 한다.

## relay DB 대기 축소 — SAR-DB-WAIT-001 (2026-11-07~)

- **요청:** 사용자가 DB 대기를 최대한 줄일 방향을 요청했고, coor 제안에 "권장대로 진행해"라고 답했다.
- **범위:** dev가 개선 1(타임아웃), 개선 2(연결 수)를 구현한다. 개선 3(`json`+lz4)은 실제 `transaction()` 재측정이 통과하면 진행한다. 지시서는 `handovers/to_dev.md` (보관 안 됨)다.
- **배정:** `claude` `claude-opus-5-5` `high`, fresh 세션. 여러 모듈과 migration을 다뤄 고른 후보다. 기준은 `ebba73c5`이고 dev는 main으로 fast-forward했다(미추적 파일 보존).
- **확정한 사용자 결정(개선 4·5 착수 때 적용, 이번 미구현):**
  - `/`, `/privacy`, `/terms`의 세션 시각은 수 분에 한 번만 갱신한다.
  - 입장용 작은 행은 `synchronous_commit=off`를 허용하고, 장애 때 최근 요청 예산 기록 유실을 받아들인다.
- **대기:** 개선 4(입장·해제 분리), 개선 5(잠금 없는 읽기), 개선 6(정규화)은 사용자 재개 지시를 기다린다.
- **승인 필요:** 운영 이행은 별도 승인이 필요하다.
- **측정 근거:** `D:/workspace/KnowsLink/.devtools/db-wait/`와 `.devtools/rust-eval/results/`(gitignore)다.
- **dev 결과(2026-11-07):** 개선 1·2·3 구현 완료(코드 `bcd79203`). 판정은 사용자 결정 D046대로 2회로 통과했다. 독립 리뷰, main 병합, 운영 이행은 대기다. [보고](archive/qa-reports/SAR-DB-WAIT-001-DEV-test/report.md).
- **배정 기록:** run `run_64d85025b0a3`, task `task_c38013526dc4`, dispatch `ctx_ba3482281773`. worker는 종료됐고 터미널은 해제됐다.
- **사용자 결정:**
  - D046 "2회 결과로 판정". 전제였던 "3회차 5셀만 완료"는 dev의 오보였고 실제로는 27셀이 끝났다. 세 회차 모두 결론이 같다(p50 0.37~0.42배, 처리량 1.81~1.91배).
  - D047 "리뷰 생략". `review.py need`가 required/ask(코드 19개 파일, 648줄)였고 사용자가 생략했다. 기록은 `docs/evaluations/qa-reports/SAR-DB-WAIT-001-review/waiver.json`이다.
  - D048 "병합·push".
- **통합(2026-11-08):** `9e84b4a5`를 origin/main에 fast-forward로 push했다(ebba73c5..9e84b4a5). worker lint(ERROR 0, make 불가 2건은 Linux 결과로 대체)를 재사용했다. 본 체크아웃·coor·dev·designer·ops·tester를 동기화했다.
- **남은 일:** 운영 이행은 사용자 승인 뒤 ops가 D12 절차로 수행한다. `beta.sh deploy`는 migration 변경을 거부하므로 쓰지 않는다. 이행 후 구 코드로 복귀할 수 없다.
- **미확인:** HTTP 경로 부하는 측정하지 않았다. 11-07 15:29:32에 Docker 이미지 10개가 외부에서 삭제됐고 주체를 모른다.

## 전반 리팩터링·코드 정비·불필요 파일 정리·로직 점검 — SAR-REFACTOR-003 (2026-11-04~05)

- **요청과 수행 방식:** 사용자가 "다른 워커에게 지시하지말고 너가 직접 수행해"라고 지시했다. 그래서 역할 worker 배정과 `jev_route` 없이 coor가 직접 수행했다. 하위 에이전트 effort는 사용자 지시로 high 이하로 두었다. 기준 main은 `952f6eaa`다.
- **점검:** 영역 8곳을 점검해 162건이 나왔다. 확인 159건, 이견 1건, 반박 2건이다.
- **구현:** 영역 7곳을 격리 worktree에서 반영한 뒤 병합했다. 이어서 죽은 handler rate 코드를 제거했다(`51b3eb52`).
- **리뷰:** `3140acde`의 독립 리뷰에서 low 1건이 확인되어 `97195a76`에서 고쳤다. 그 변경분을 다시 리뷰해 `e4ba2edc`에서 마저 정리했다. critical·high·medium은 0건이다.
- **결과:** 120개 파일, 1,107줄 추가, 2,023줄 삭제다.
- **기록:** [실행 계획](docs/exec-plans/phases/SAR-REFACTOR-003.md), [QA 보고](archive/qa-reports/SAR-REFACTOR-003/report.md).
- **검증:** Linux 컨테이너에서 `29ce3d47`·`3140acde`·`97195a76`의 `make lint`·`make test`·race integration이 모두 0이다. FullOps lint는 ERROR 0이다. make 실행 불가 2건은 Windows 사유이고 Linux 결과로 대체했다. 최종 SHA 결과는 QA 보고에 있다.
- **사용자 판단 대기(미반영):**
  - F017: 친구 요청 반복에 대한 회원당 상한
  - F001: 원격 설치 종료 때 로컬 키까지 철회하는 범위
  - F003: 익명 DCR 상한
  - F055: AGENTS.md 삭제 금지 해제 조건
  - F131·F138: 설치기 수정(다음 버전)
  - F147: 'node-local' 표시
  - F056: 이전 영상 렌더 보존
  - F057·F160·F139·F043: 보존 또는 효과가 작은 항목
- **통합(2026-11-05):** D045 사용자 답 "병합·push". `df3fec7e`를 origin/main에 fast-forward로 push했다(952f6eaa..df3fec7e). 본 체크아웃·designer·ops·tester는 df3fec7e로 동기화했다. dev는 추적 안 된 모션 작업(`videos/service-intro/`, SAR-MOTION-INTRO-001 캡처)이 있어 동기화하지 않았다. dev는 c5d8f018에 있고, 다음 dispatch 전에 최신 main df3fec7e로 맞춘다.
- **남은 일:**
  - 운영 relay 배포는 별도 승인이 필요하다.
  - adapter 변경은 다음 플러그인 릴리스(0.1.2) 때 게시한다.
- **사용자 정리 대상(레포 밖·guard 범위 밖):**
  - Docker 컨테이너 `kl-refactor003-pg`(DB `kl_*` 6개)
  - 볼륨 `kl-refactor003-gomod`·`kl-refactor003-gocache`, 이미지 `kl-refactor003-linux`, 네트워크 `kl-refactor003-net`
  - `.devtools/refactor003/`(scratch 복사본 포함)

지난 이력 절(2026-10-03~2026-10-28 기록)은 [docs/exec-plans/archive/plans-history-2026-10-1.md](docs/exec-plans/archive/plans-history-2026-10-1.md)부터 `-6.md`까지 보관했다(RSI-18).

## FullOps 0.9.12 업데이트 — 2026-10-03

Codex 실제 설치는 업데이트 전후 0.9.12다. 시작 시 coor 레포 적용 버전은 0.9.11이고 main은 0.9.10이다. 0.9.11은 글로벌 설치기 기능으로 제품 변경 해당 없음이다. 0.9.12의 즉시 main 병합·원격 공유와 역할 인박스 수명주기를 FULLOPS.md·orca-agents.md·핸드오버 템플릿에 적용한다. 업데이트 운영 문서는 main 기준의 별도 준비 브랜치에서 통합하며 미수락 제품 코드를 함께 올리지 않는다.

| 과제/역할 | 완료 SHA 또는 상태 | 판정·담당·재개 조건 |
|---|---|---|
| SAR-MVP-001-DEV | a6a10c7 / msg_bcf340cb7ce8 | coor 통합 후보 포함, main 미병합. 독립 리뷰·UI 검수 미완료로 hold. coor가 필수 수락 조건 확인 뒤 병합·push한다. |
| SAR-MVP-001-TESTER | c59537b / msg_d2d32881ffc3 | coor 통합 후보 포함, main 미병합. 미수락 제품 조상을 포함해 hold. coor가 DEV 수락과 필수 held 판정 뒤 병합·push한다. |
| SAR-MVP-PUBLIC-POLICY-001 | 69dbec4 / msg_8bd2e3ced6fc | coor 통합 후보 포함, main 미병합. 별도 기획 검토 결론 미완료로 hold. coor가 문서 검토 뒤 제품 전체 수락과 분리해 통합한다. |
| SAR-MVP-001-REVIEW | ctx_005e493d18f5 failed/exited | 작업명 지시서 보존. 보고서는 미완성 템플릿이다. coor가 새 세션에서 같은 과제 리뷰를 재개한 뒤 보존·정규 inbox 전환한다. |
| SAR-MVP-001-UI | ctx_b7d073da41ef failed, liveness unverifiable | designer 과제. 미추적 UI 증거 보존. coor가 실제 상태·완료 검수 확인 후 수락한다. 워크트리 동기화 보류다. |
| SAR-DEPLOY-001-OPS | 8a03b34, ctx_78873a1ba765 failed/exited | ops 과제. 미커밋 문서·아카이브 보존. coor가 기존 기록 마무리·검토 후 통합한다. 실제 배포는 시작하지 않는다. |
| dev | 830131a, clean | 해당 워크트리의 실제 유휴 확인 후 운영 업데이트 main 동기화한다. |
| tester | c59537b, clean, liveness unverifiable | 깨끗함만으로 유휴 판정하지 않는다. 실제 상태 확인 뒤 동기화한다. |
| coor | 5b94be5, 미추적 리뷰 증거 | 누적 미수락 제품 조상을 main에 일괄 병합하지 않는다. 운영 준비 main을 merge하고 미추적 증거는 보존한다. |
| MEMO-TIDY-20261127 | 대기 | dev |
| SAR-ORCA-BOT-002-DEV | 완료(ca133a3) | dev |
| SAR-ORCA-BOT-001-OPS | 완료(3a1df15) | ops |
| SAR-GROK-INSTALL-002-DEV | 대기 선행: SAR-ORCA-BOT-001-OPS | dev |
| SAR-MCP-UPGRADE-001 | 완료(6881d23) | dev |
| SAR-ORCA-GRANT-UX-001-DEV | 완료(3fb376e) | dev |
| SAR-ORCA-HOST-001-DEV | 완료(6943ee6) | dev |
| SAR-ORCA-HOST-002-DEV | 완료(877ecf8) | dev |
| SAR-MSG-TTL-1H-001-DEV | 완료(1bb4ae6) | dev |
| SAR-MCP-SKILLS-001-DEV | 완료(fb6b7de) | dev |
| SAR-MCP-STDIO-SDK2-001-DEV | 완료(39a24ce) | dev |
| SAR-MSG-TTL-1H-002-DEV | 대기(2026-12-28 이후) 선행: SAR-MSG-TTL-1H-001-DEV | dev |
| SAR-MSG-TTL-1H-003-DEV | 준비 | dev |
| SAR-REDIS-CAP-001-DEV | 완료(772de5b) | dev |
| SAR-GROK-WAKE-002-DEV | 완료(932a4df) | dev |
| SAR-EVENTS-SECRET-001-DEV | 완료(ed4efef) | dev |
| SAR-GROK-WAKE-003-DEV | SAR-ORCA-BOT-002-DEV에 합쳐 진행 | dev |
| SAR-ORCA-BOT-002-DEPLOY-OPS | 완료(98c32bf) | ops |
| SAR-README-REVAMP-001-DEV | 완료(217895f) | dev |
| SAR-GRANT-UX-DEPLOY-001-OPS | 완료(0b7e2c3) | ops |
| SAR-README-MCP-ONLY-001-DEV | 완료(8191da2) | dev |
| SAR-REMOTE-ROTATE-001-DEV | 완료(24b62be) | dev |
| SAR-WEB-ASTRYX-API-001-DEV | 완료(e8773d9) | web |
| SAR-WEB-ASTRYX-UI-001-DEV | 완료(47c23cb) | web |
| SAR-MCP-RUST-API-001-DEV | 완료(dfad277) | dev |
| SAR-MCP-RUST-SVC-001-DEV | 완료(b552b05) | dev |
| SAR-WEB-ASTRYX-WIRE-001-DEV | 완료(493507d) | web |
| SAR-INTEG-TEST-FIX-001-DEV | 완료(8a64fe2) | tester |
| SAR-WEB-NO-DOTS-001-DEV | 완료(72c5ade) | web |
| SAR-WEB-NO-DOTS-002-DEV | 완료(d444693) | dev |
| SAR-MCP-RUST-DEPLOY-001-OPS | 완료(5207447) | ops |
| SAR-WEB-ASTRYX-ART-001 | 완료(c757856) | designer |
| SAR-WEB-ASTRYX-FIX-001-DEV | 완료(434a9ef) | web |
| SAR-WEB-ASTRYX-ART-002 | 완료(b9b397d) | designer |
| SAR-WEB-ASTRYX-LOW-001-DEV | 완료(0954252) | web |
| SAR-WEB-ASTRYX-DEPLOY-001-OPS | 완료(운영 cb5ad3be, D103) | ops |
| SAR-MCP-SKILLS-DEPLOY-001-OPS | 완료(9dc2903) | ops |
| SAR-MCP-EVENT-RECV-001-DEV | 완료(7538ede) | dev |
| SAR-PLUGIN-RELEASE-012-OPS | 완료(5b36886) | ops |
| SAR-ORCA-LINUX-BUNDLE-001-DEV | 완료(6d492f3) | dev |
| SAR-PUBLISH-VERIFY-429-001-OPS | 대기(다음 게시 전) | ops |
| SAR-SEND-REJECT-REASON-001-DEV | 대기(낮음) | dev |
| RSI-1 | 닫힘(RSI 레저 dropped, msg_9a9af9f7a345: fullops 레포 과제로 넘김) | ops |
| SAR-PLUGIN-RELEASE-DOC-001-OPS | 완료(1645e05) | ops |
| SAR-PLUGIN-GH-RELEASE-001-OPS | 완료(c67582b) | ops |
| RSI-48 | 완료(dc81fd0) | ops |
| RSI-55 | 완료(539b551) | ops |
| RSI-74 | 완료(ab043a2) | web |
| RSI-75 | 완료(8a01be1) | web |
| RSI-73 | 완료(e30963c) | ops |
| RSI-69 | 완료(ea5d459) | web |
| RSI-70 | 완료(51b1bcd) | ops |
| RSI-71 | 완료(e6c3a2a) | web |
| RSI-79 | 완료(23309f7) | ops |
| RSI-85 | 완료(b5c8217) | web |
| RSI-91 | 완료(2a40959) | tester |
| RSI-92 | 완료(7176900) | tester |
| RSI-94 | 완료(bf508b6) | tester |
| RSI-97 | 완료(5e088a0) | tester |
| RSI-99 | 보류: 12-11 주인 RSI 중지, 새 RSI 배정 안 함 | ops |
| RSI-98 | 보류: 12-11 주인 RSI 중지, 새 RSI 배정 안 함 | ops |
| RSI-102 | 보류: 12-11 주인 RSI 중지, 새 RSI 배정 안 함 | web |
| SAR-MEMORY-001-WEB | 완료(47f8c48) | web |
| SAR-FILES-001-DEV | 완료(fb291e8) | dev |
| SAR-REMOTE-KEY-SEAL-001-DEV | 완료(576e452) | dev |
| SAR-MEMORY-001-WEB-LOW | 완료(dc1787c) | web |
| SAR-FILES-001-WEB | 완료(edf2674) | web |
| SAR-DEPLOY-BETA-MCP-FIX-001-DEV | 완료(bea7b0f) | dev |
| SAR-MEMFILES-UX-001-DEV | 완료(f0ef932) | dev |
| SAR-REMOTE-KEY-ROTATE-LOW-001-DEV | 대기 | dev |

과거 완료 메시지 세 건을 기존 PLANS의 실제 메시지 ID와 SHA로 공용 integration 기록에 회수했다. 사유·담당·재개 조건을 갖춘 hold를 적용했다. pending이 비어도 hold의 제품 작업이 통합 완료됐다는 의미는 아니다. 다른 오래된 역할 SHA의 main 미포함 이력도 보존한다. 상설·임시 워크트리와 기존 Run run_8ca8bc058ab7을 유지한다. 새 제품 worker는 시작하지 않는다. 전체 제품 수락·실제 배포·새 기능은 이번 업데이트 범위 밖이다.

[업데이트 기록](docs/exec-plans/phases/FULLOPS-UPDATE-0.9.12.md)을 따른다. 다음 운영은 새 coordinator 세션에서 이어간다.

운영 main 반영 SHA 66f7ffc와 origin/main 일반 push를 확인했다. coor c9b2a8e·유휴 dev 25f03ad 동기화 완료다. designer/ops는 미커밋 자료, tester 및 임시 체크아웃은 실제 상태 불명으로 동기화를 예약한다. coor가 다음 배정 전 처리한다. 제품 hold와 현재 작업 완료 뒤 중지 지시는 유지한다.

## 완료 보고 후속 요청
- [x] SAR-SCHEDULE-001-VISUAL → dev: V1(미연결 조회 상세 승인 불가 한 줄)·V2(EN 320 summary 기호 줄바꿈)·V3(reconnect 해제 details)·D2(해제 안내 문구와 미전달 disclosure 삭제, 리뷰 L2)를 수정한다. 정본 `docs/evaluations/qa-reports/SAR-SCHEDULE-001-VISUAL/report.md`, 결정 커밋 115b7a9c (완료 보고 자동 등재 2026-10-21, designer 정정) — 대기(coor 2026-10-21): dev가 같은 calendar.go·화면 파일 영역의 SAR-SCHEDULE-001-LOWS-DEV(ctx_1f94104d5d26) 진행 중이라 직렬. 재개 조건: LOWS-DEV 통합 뒤 새 과제 SAR-SCHEDULE-001-VISUAL-FIX로 dev 배정.
- [x] SAR-SCHEDULE-001-VISUAL → tester: SC-09 독립 QA는 그대로 남는다. dev 수정 SHA 뒤 designer가 영향 화면을 다시 본다 (완료 보고 2026-10-21) — 대기(coor): VISUAL-FIX 통합 SHA에서 tester SC-09 QA와 designer 영향 화면 재확인을 배정.
- [x] SAR-SCHEDULE-001-LOWS-DEV → tester: 완료 SHA e0f55d1(제품 08819e3)에서 독립 QA. coor는 delta 리뷰 필요 여부를 판정한다. designer SAR-SCHEDULE-001-VISUAL이 해제 시 disclosure(리뷰 L2)를 정한다 (완료 보고 자동 등재 2026-10-21, 문구 dev 보정) — 대기(coor 2026-10-21): 독립 QA는 VISUAL-FIX 통합 SHA에서 SC-09와 함께 한 번 수행(같은 파일 영역 재변경 예정). delta 리뷰 판정: need skip(8파일 173줄), coor diff 확인.
- [x] SAR-SCHEDULE-001-VISUAL-FIX → tester·designer: 제품 완료 SHA 44ecde1(fullops/dev)에서 tester 독립 QA(SC-09, LOWS-DEV 포함)와 designer 영향 화면 재확인(gate 조회 3화면, 설정 캘린더 connected·reconnect, 해제 뒤 안내). 근거 `docs/evaluations/qa-reports/SAR-SCHEDULE-001-VISUAL-FIX-test/report.md` (완료 보고 2026-10-21, dev 정정)
- [x] SAR-SCHEDULE-001-VISUAL-RECHECK → tester: designer가 main 336533e의 V1·V2·V3·D2를 시각 수락했다(`docs/evaluations/qa-reports/SAR-SCHEDULE-001-VISUAL-RECHECK/report.md`). 같은 SHA의 독립 QA SAR-SCHEDULE-001-QA와 실계정 1경로(SC-09, D011 뒤 coor)가 남는다 (완료 보고 2026-10-21, finish 자동 등재가 템플릿 문장을 잡아 designer 정정)
- 처리(coor 2026-10-21): 위 SCHEDULE 후속은 VISUAL-FIX(c7e510f)·VISUAL-RECHECK(6e7e3df)·QA(419ccc2) 통합으로 끝났다. SC-09 실계정 1경로는 D011 뒤 coor가 사용자 승인 아래 확인한다. QA not_run 중 자동 검사 부재 3경로는 SAR-SCHEDULE-001-TESTGAP-DEV로 배정.
- [x] SAR-SCHEDULE-001-TESTGAP-DEV → 후속 없음: 테스트만 추가해 tester 재QA가 필요 없다. 코드 완료 SHA 4a708c1(fullops/dev), 근거 `docs/evaluations/qa-reports/SAR-SCHEDULE-001-TESTGAP-DEV-test/report.md` (완료 보고 2026-10-21, finish 자동 등재가 템플릿 문장을 잡아 dev 정정)
- [x] SAR-RELEASE-003-OPS → coor: (coor) 사용자가 Cloud Console Data Access에 `calendar.freebusy`를 등록한 뒤 실계정 1경로(SC-09)를 진행한다. OAuth 앱은 Testing이라 refresh token이 7일 뒤 만료한다. main 병합 (완료 보고 자동 등재 2026-10-21) — D018로 SC-09 취소.
- [x] SAR-PUBLISH-001 → coor: dev `handovers/to_dev.md` SAR-PUBLISH-001-DEV 배정(시행일 P-01 지정) → tester 독립 QA → designer 시각 검수(KO/EN 3폭) → ops 배포 → 사용자와 Cloud Console 브랜딩·`calendar.freebusy` scope·Calendar API 정리·앱 게시. 위 SAR-RELEASE-003-OPS의 SC-09 후속은 D018로 취소됐다. 사용자 확인 P-02(보호책임자 표시)·P-05(법률 검토). 설계 SHA ea793d7(fullops/designer) (완료 보고 2026-10-21, finish 자동 등재가 템플릿 문장을 잡아 designer 정정) — 2026-10-22 배포·Cloud Console 정리·앱 게시 완료, P-02·P-05는 사용자 몫.
- [x] SAR-PUBLISH-001-DEV → coor: 제품 `e20c199`의 고정 SHA 독립 코드 리뷰를 배정한다. 이어 tester 독립 QA(격리 fixture `TestPublishBrowserFixture`, DEV 보고 '격리 fixture')와 designer KO/EN 3폭 직접 시각 검수(PC-06, 정책 페이지 하단 '홈' 위치 포함)를 배정한다. (완료 보고 자동 등재 2026-10-21, DEV 정정) — 리뷰·tester QA·designer 검수 완료.
- [x] SAR-PUBLISH-001-DEV → ops(coor 배정): 운영 `KNOWSLINK_CALENDAR_KEY`를 둔 채 제거 빌드를 배포하고 `calendar cleanup` 기록을 확인한 뒤 키를 지운다. live ingress에 `/privacy`·`/terms` 두 경로를 반영한다(D13). coor·user는 Cloud Console scope·Calendar API 정리, 브랜딩 URL·앱 게시, 법률 검토(P-05)를 한다. (완료 보고 자동 등재 2026-10-21, DEV 정정) — 2026-10-22 배포·Cloud Console 정리·앱 게시 완료, P-02·P-05는 사용자 몫.
- [x] SAR-PUBLISH-001-VISUAL → dev(coor 배정): V-01(전역 `a{display:inline-flex;min-height:44px}`가 문장 속 링크 줄 간격을 벌림 — `#start` 한 줄·개인정보처리방침 §6) 수정을 배포 전에 권한다. V-02(정책 하단 현재 페이지 시각 표시)·V-03(설정 링크 간격)은 low다. 수정 지시안과 재현 위치는 `qa-reports/SAR-PUBLISH-001-VISUAL-designer-test/report.md`. (완료 보고 2026-10-22, designer 정정) — V-01·V-02·V-03 e6ff5a42 반영.
- [x] SAR-PUBLISH-001-VISUAL → coor: D04 `service-member-ui.md` 정책 페이지 하단 배치도에 '홈'을 추가하는 문서 변경(D-01)을 배정한다. 정책 하단 '홈' 위치(서비스 약관 뒤)는 designer가 승인했다. (완료 보고 2026-10-22) — SAR-PUBLISH-002-DOCS(designer)로 배정.
- [x] SAR-PUBLISH-001-VISUAL → tester: 독립 QA(SAR-PUBLISH-001-TESTER)에서 서버 경유 화면(언어 쿠키 전환·로그인 회원 저장 언어)과 키보드 순회·200% 확대를 확인한다. designer는 이 항목을 보지 못했다. (완료 보고 2026-10-22) — SAR-PUBLISH-002-QA(tester)로 배정.
- [x] SAR-PUBLISH-001-TESTER → designer: designer 시각 검수(SAR-PUBLISH-001-VISUAL, PASS 7980fb52) (완료 보고 자동 등재 2026-10-22)
- [x] SAR-PUBLISH-001-TESTER → ops: ops live 반영 확인과 P-04 SMTP 활성화 전 문안 갱신 조건 (완료 보고 자동 등재 2026-10-22) — OPS 보고 live 확인, P-04 SMTP 꺼짐·행 생략 유지.
- [x] SAR-PUBLISH-001-FIX → tester: 항목당 1~2줄로 쓰고 상세는 `qa-reports/<과제 키>-<역할>-test/report.md` 링크로 대신한다. 브랜치와 완료 SHA는 여기에 적는다. worker_done 메시지에만 적지 않는다. `남은 일`에 다른 역할의 후속(예: tester 독립 QA)을 쓰면 `work.py finish`가 PLANS.md `## 완료 보고 후속 요청`에 등재한다 (완료 보고 자동 등재 2026-10-22) — 자동 등재 템플릿 문장, 후속 없음.
- [x] SAR-PUBLISH-001-OPS → coor: (coor (완료 보고 자동 등재 2026-10-22) — 자동 등재 조각, 후속 없음.
- [x] SAR-PUBLISH-001-OPS → designer: 앱 게시. (designer (완료 보고 자동 등재 2026-10-22) — 앱 게시는 coor가 2026-10-22 완료.
- [x] SAR-PUBLISH-001-OPS → coor: coor) P-03 문안/운영 절차 결정. (dev) 배포로 낡은 문서 갱신: D11 `user-guide.md` 57 (완료 보고 자동 등재 2026-10-22) — P-03 D021로 결정, D11 갱신은 SAR-PUBLISH-002-DOCS.
- [x] SAR-PUBLISH-001-OPS → dev: 59행(DEV 후보 사용법 → 공개됨) (완료 보고 자동 등재 2026-10-22) — D11 갱신은 SAR-PUBLISH-002-DOCS.
- [x] SAR-PUBLISH-001-RETENTION → tester: 항목당 1~2줄로 쓰고 상세는 `qa-reports/<과제 키>-<역할>-test/report.md` 링크로 대신한다. 브랜치와 완료 SHA는 여기에 적는다. worker_done 메시지에만 적지 않는다. `남은 일`에 다른 역할의 후속(예: tester 독립 QA)을 쓰면 `work.py finish`가 PLANS.md `## 완료 보고 후속 요청`에 등재한다 (완료 보고 자동 등재 2026-10-22) — 자동 등재 템플릿 문장, 후속 없음.
- [x] SAR-PUBLISH-001-P03-DEPLOY → tester: 항목당 1~2줄로 쓰고 상세는 `qa-reports/<과제 키>-<역할>-test/report.md` 링크로 대신한다. 브랜치와 완료 SHA는 여기에 적는다. worker_done 메시지에만 적지 않는다. `남은 일`에 다른 역할의 후속(예: tester 독립 QA)을 쓰면 `work.py finish`가 PLANS.md `## 완료 보고 후속 요청`에 등재한다 (완료 보고 자동 등재 2026-10-22) — 자동 등재 템플릿 문장, 후속 없음.
- [x] SAR-PUBLISH-002-DOCS → tester: 없음. tester 독립 QA는 SAR-PUBLISH-002-QA에서 병렬 진행 중이다 (완료 보고 자동 등재 2026-10-22) — 해당 없음.
- [x] SAR-PUBLISH-002-QA → coor: coor 결정 — 운영 Google scope 실측 POST 승인 여부. designer SAR-PUBLISH-002-DOCS는 이 QA와 별개로 진행 중이다 (완료 보고 자동 등재 2026-10-22) — 운영 POST 생략: 격리 TestGoogleHTTP 'openid email' PASS, Cloud Console 범위 0(2026-10-22), 사용자 다른 계정 동의 화면 확인으로 대신.
- [x] SAR-COMPETE-001 → tester: 해당 없음(템플릿 문장 자동 등재, 기획 문서 과제라 tester 후속 없음. 2026-10-22 coor)
- [x] SAR-CODEX-RECV-001-DEV → tester: SAR-CODEX-RECV-001-TESTER로 완료(2026-10-22 coor). 완료 SHA 999db058의 독립 QA(V02 재현: App Server·독립 TUI 행, YOLO 연결 거부, 틀린 코드 거부). 후속: D11 Codex 안내 갱신, 회원 화면 Codex 표시는 designer 판단, 승인 경계 독립 코드 리뷰 (완료 보고 자동 등재 2026-10-22, 템플릿 문장을 실제 남은 일로 교정)
- [x] SAR-CODEX-RECV-001-TESTER → dev: dev — D-CR-01 수정(`codexSession()` 동시 생성 방지)과 RC-4 (완료 보고 자동 등재 2026-10-22)
- [x] SAR-CODEX-RECV-001-TESTER → coor: `tools/orphan.mjs` 회귀 확인. coor — 수정 뒤 병합 판단. designer — D11 Codex 안내에 YOLO 세션 사용 불가와 승인 코드 입력 방법 (완료 보고 자동 등재 2026-10-22) → coor: orphan 회귀는 dev가 0/8로 확인, b1029605 병합. designer D11은 SAR-CODEX-RECV-001-DOCS로 배정(2026-10-22).
- [ ] SAR-CODEX-RECV-001-DEV(D-CR-01 수정) → coor: 코드 3f9648e4 병합 판단(tester 재QA는 회귀 도구 결과로 갈음 여부 coor 판단). designer — D11 Codex 안내(YOLO 불가·확인 코드 입력) (완료 보고 자동 등재 2026-10-22, 템플릿 문장을 실제 남은 일로 교정)
- [x] SAR-CODEX-RECV-001-DOCS → coor: 남은 일 없음. D11 Codex 절 병합 판단만 남는다. 검토 요청: 지원 표가 DEV/tester 실측 표를 넘지 않는지(SP-12) (완료 보고 자동 등재 2026-10-22, 템플릿 문장 교정)
- [x] SAR-AUTOSETUP-001 → coor: 사용자 intent 승인과 Q1–Q6 답 받기 → `docs/planning/SAR-AUTOSETUP-001-DEV-brief.md`로 dev 배정. 구현 뒤 tester 큰 틀 검수 1회(S1–S7), designer D04 시각 검수·U8 표 갱신 (완료 보고 자동 등재 2026-10-22, 템플릿 문장 교정) — 완료: dev 구현 main 8ec61ab3 병합
- [ ] SAR-AUTOSETUP-001-DEV → tester: 큰 틀 검수 1회(S1–S7, 호스트별). DEV 미실행 실세션 부분 AC-01 N7–N8, AC-02/03 첫 발송, AC-04 10분 측정. 실계정·실제 호스트 설정 사용 범위는 사용자 승인 필요
- [ ] SAR-AUTOSETUP-001-DEV → designer: D04 자동 설정 절 시각 검수(1440·390·320, KO·EN), U8 표 갱신
- [ ] SAR-AUTOSETUP-001-DEV → ops: release 배포물 게시·KNOWSLINK_INSTALL_DIR·ingress 운영 반영(사용자 승인 뒤)
- [ ] SAR-AUTOSETUP-001-ART → dev: dev — V-01 수정(`internal/relay/human_pages.go` 입력란 행 수). 수정 뒤 designer가 320px 4조합만 재확인 (완료 보고 자동 등재 2026-10-23)
- [ ] SAR-AUTOSETUP-001-ART → tester: DB 컨테이너는 정리했다. tester 실세션 검수(D040 대기)는 별도다 (완료 보고 자동 등재 2026-10-25)
- [x] SAR-CONNECT-SIMPLE-001-DEV → tester: tester 독립 QA(CS-AC-01–16 재현 (완료 보고 자동 등재 2026-10-26) — 대기(coor 2026-10-27): FIX-DEV SHA에서 한 번 배정(tester 인박스는 AUTOSETUP-QA·D040 대기라 pending 초안 유지).
- [x] SAR-CONNECT-SIMPLE-001-DEV → designer: designer 시각 검수(CS-AC-17) (완료 보고 자동 등재 2026-10-26) — 대기(coor 2026-10-27): FIX-DEV SHA에서 배정.
- [x] SAR-CONNECT-SIMPLE-001-DEV → coor: coor 독립 코드 리뷰 배정. main 체크아웃의 CRLF `registry.json` 재체크아웃 여부는 사용자 (완료 보고 자동 등재 2026-10-26) — REVIEW2 조건부 수락, main 116e3e8a 병합. registry.json: main 체크아웃 git status 깨끗(변경 없음)으로 확인, 조치 불필요.
- [x] SAR-CONNECT-SIMPLE-001-DEV → coor: coor 결정 (완료 보고 자동 등재 2026-10-26) — 위 항목과 같은 조각, 처리 완료.
- [x] SAR-CONNECT-SIMPLE-001-FIX-DEV → tester: tester 독립 QA(CS-AC-01–16) (완료 보고 자동 등재 2026-10-27)
- [x] SAR-CONNECT-SIMPLE-001-FIX-DEV → designer: designer 시각 검수(CS-AC-17) (완료 보고 자동 등재 2026-10-27)
- [ ] SAR-CONNECT-SIMPLE-001-FIX-DEV → coor: 배포 뒤 실연결(CS-AC-18)은 coor 배정 (완료 보고 자동 등재 2026-10-27)
- [x] SAR-CONNECT-SIMPLE-001-UI-FIX-DEV → coor: 재검수 배정(coor). 남은 임시 자료 경로는 보고서 끝에 있다 (완료 보고 자동 등재 2026-10-27)
- [ ] SAR-CONNECT-SIMPLE-001-OPS → tester: tester: 배포된 운영에서 CS-AC-18 실연결(Grok=회원 A (완료 보고 자동 등재 2026-10-27)
- [ ] SAR-CONNECT-SIMPLE-001-OPS → dev: 옛 CONNECT 시나리오 기대값 4건 갱신. dev: `compose.install.yaml`의 두 줄을 `compose.ops.yaml`로 옮겨 repo가 추적하게 한다(override 파일 제거) (완료 보고 자동 등재 2026-10-27)
- [ ] SAR-AUTOSETUP-001-O04-DEV → tester: tester 다중 플러그인 갱신 (완료 보고 자동 등재 2026-10-28)
- [ ] SAR-AUTOSETUP-001-O04-DEV → ops: ops `/install/0.1.1/` 게시 후 relay 화면 명령 배포(사용자 승인) (완료 보고 자동 등재 2026-10-28)
- [ ] SAR-AUTOSETUP-001-QA3 → coor: coor 사용자 승인 후 ops 운영 교체(0.1.1 게시 (완료 보고 자동 등재 2026-10-28)
- [x] SAR-DB-WAIT-001 → coor: coor: 독립 리뷰와 main 병합 판단 (완료 보고 자동 등재 2026-11-07, D047 리뷰 생략, D048 병합, 2026-11-08 처리)
- [ ] SAR-DB-WAIT-001 → ops: ops: 운영 이행은 별도 승인 뒤 D12 절차로 수행 (완료 보고 자동 등재 2026-11-07) — 보류: 사용자 승인 대기
- [ ] SAR-MSG-EPHEMERAL-001 → ops: ops의 Vultr 운영 이행(사용자 승인 뒤, migration 3·4와 이행 직후 새 백업) (완료 보고 자동 등재 2026-11-12) — 보류: 사용자 승인 대기, medium 2 측정 선행
- [ ] SAR-MSG-EPHEMERAL-001 → tester: tester 독립 QA (완료 보고 자동 등재 2026-11-12) — 보류: 운영 이행 계획과 함께 배정
- [x] SAR-MSG-EPHEMERAL-001 → coor: 리뷰 medium 2(Redis 한도 도달 시 축소 불가) 후속 과제 등재 (완료 보고 2026-11-12, SAR-MSG-EPHEMERAL-001 절 "리뷰 결과"에 등재)
- [x] SAR-MSG-EPHEMERAL-001 → coor: 리뷰 수정 `12cbf840` 포함 main 병합 (완료 보고 2026-11-12, D055, main 84214efd)
- [ ] SAR-RELEASE-004-OPS → tester: tester 실계정 QA (완료 보고 자동 등재 2026-11-14) — 보류: 사용자 지시 대기
- [ ] SAR-RELEASE-004-OPS → dev: dev 리뷰 medium 2 축소 경로 설계 (완료 보고 자동 등재 2026-11-14) — 보류: 사용자 지시 대기, Redis used_memory 64 MiB 접근 시 앞당김
- [ ] web: 개인정보 문구(policy_pages.go)에 파일 최대 1시간 봉인 보관을 넣고 사용량 화면에 kind file을 보인다 (SAR-FILES-001-DEV)
- [ ] ops: 메모리 배포와 함께 relay-files 볼륨·ingress 규칙·relay와 mcp 이미지를 올리고 실제 호스트로 왕복을 확인한다 (SAR-FILES-001-DEV)

## 배정 기록

- 2026-11-27 17:11 SAR-WIN-LINT-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_106052d1f96a | 재배정 0 | -
- 2026-11-27 16:25 SAR-ORCA-BOT-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_ed65223f7026 | 재배정 0 | -
- 2026-11-27 17:01 SAR-ORCA-BOT-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_106052d1f96a | 재배정 1 | -
- 2026-11-28 10:59 SAR-GROK-INSTALL-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_0784d15ab6de | 재배정 0 | -
- 2026-11-28 11:19 SAR-GROK-INSTALL-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_0784d15ab6de | 재배정 1 | -
- 2026-11-28 10:27 SAR-ORCA-BOT-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_b8ce4825be7b | 재배정 0 | -
- 2026-11-28 10:46 SAR-ORCA-BOT-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_0784d15ab6de | 재배정 1 | -
- 2026-11-28 14:22 SAR-ORCA-HOST-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_37db830cb58e | 재배정 0 | -
- 2026-11-28 14:54 SAR-ORCA-HOST-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_06249106ad70 | 재배정 1 | -
- 2026-11-28 15:03 SAR-ORCA-HOST-002-DEV → dev | claude/claude-opus-5-5/medium | fresh | run run_06249106ad70 | 재배정 0 | -
- 2026-11-28 15:35 SAR-ORCA-HOST-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_6c6b6e07c005 | 재배정 0 | -
- 2026-11-28 16:01 SAR-ORCA-DIAG-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_9931355ef011 | 재배정 0 | -
- 2026-11-28 15:48 SAR-MCP-UPGRADE-001 → dev | claude/claude-opus-5-5/high | fresh | run run_9931355ef011 | 재배정 0 | -
- 2026-11-28 16:24 SAR-MSG-TTL-1H-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_5a0e830aaea7 | 재배정 0 | -
- 2026-11-28 16:44 SAR-MSG-TTL-1H-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_77dd32b933ea | 재배정 1 | -
- 2026-11-28 16:55 SAR-MSG-TTL-1H-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_b2458affdea1 | 재배정 2 | -
- 2026-11-28 17:04 SAR-MSG-TTL-1H-001-DEV → dev | claude/claude-opus-5-5/medium | fresh | run run_b2458affdea1 | 재배정 3 | -
- 2026-11-28 17:32 SAR-MCP-SPEC-CHECK-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_b2458affdea1 | 재배정 0 | -
- 2026-11-28 17:49 SAR-MCP-DEPLOY-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_b2458affdea1 | 재배정 0 | -
- 2026-11-28 18:03 SAR-ORCA-MCP-SEND-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_9690e8647340 | 재배정 0 | -
- 2026-11-28 18:22 SAR-GROK-WAKE-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_e7819ff844e8 | 재배정 0 | -
- 2026-11-28 19:15 SAR-REDIS-CAP-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_d8b959a59fed | 재배정 0 | -
- 2026-11-28 19:36 SAR-EVENTS-SECRET-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_d8b959a59fed | 재배정 0 | -
- 2026-11-28 19:55 SAR-EVENTS-SECRET-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_08a6c383bc4e | 재배정 1 | -
- 2026-11-28 20:03 SAR-EVENTS-DEPLOY-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_08a6c383bc4e | 재배정 0 | -
- 2026-11-28 20:12 SAR-GROK-WAKE-002-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_08a6c383bc4e | 재배정 0 | -
- 2026-11-28 20:29 SAR-GROK-WAKE-002-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_41d23d1c785c | 재배정 1 | -
- 2026-11-29 01:02 SAR-ORCA-BOT-002-DEV → dev | claude/claude-opus-5-5/medium | fresh | run run_41d23d1c785c | 재배정 0 | -
- 2026-11-29 01:01 SAR-GROK-WAKE-DEPLOY-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_41d23d1c785c | 재배정 0 | -
- 2026-11-29 22:06 SAR-ORCA-BOT-002-DEPLOY-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_fe84f4e79e50 | 재배정 0 | -
- 2026-11-30 21:12 SAR-ORCA-BOT-002-DEPLOY-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_a5ac925a76c3 | 재배정 1 | -
- 2026-11-30 21:24 SAR-ORCA-GRANT-UX-001-DEV → dev | claude/claude-opus-5-5/medium | fresh | run run_1260b77c4742 | 재배정 0 | -
- 2026-11-30 21:34 SAR-README-REVAMP-001-DEV → dev | claude/claude-opus-5-5/medium | fresh | run run_1260b77c4742 | 재배정 0 | -
- 2026-11-30 22:49 SAR-AGENT-REATTACH-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_1260b77c4742 | 재배정 0 | -
- 2026-11-30 23:05 SAR-AGENT-REATTACH-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_1260b77c4742 | 재배정 1 | -
- 2026-11-30 23:09 SAR-AGENT-REATTACH-001-DEV → dev | claude/claude-opus-5-5/medium | fresh | run run_1260b77c4742 | 재배정 2 | -
- 2026-12-01 00:00 SAR-AGENT-REATTACH-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_0f40156e7162 | 재배정 3 | -
- 2026-12-01 00:10 SAR-README-MCP-ONLY-001-DEV → dev | claude/claude-opus-5-5/medium | fresh | run run_53015eacc2a0 | 재배정 0 | -
- 2026-12-01 21:30 SAR-REMOTE-ROTATE-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_53015eacc2a0 | 재배정 0 | -
- 2026-12-01 21:40 SAR-REMOTE-ROTATE-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_53015eacc2a0 | 재배정 1 | -
- 2026-12-01 22:10 SAR-GRANT-UX-DEPLOY-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_53015eacc2a0 | 재배정 0 | -
- 2026-12-01 22:19 SAR-WEB-ASTRYX-API-001-DEV → web | claude/claude-opus-5-5/high | fresh | run run_53015eacc2a0 | 재배정 0 | -
- 2026-12-01 22:39 SAR-WEB-ASTRYX-API-001-DEV → web | claude/claude-opus-5-5/high | fresh | run run_53015eacc2a0 | 재배정 1 | -
- 2026-12-01 22:11 SAR-MCP-RUST-API-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_53015eacc2a0 | 재배정 0 | -
- 2026-12-01 22:48 SAR-MCP-RUST-API-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_53015eacc2a0 | 재배정 1 | -
- 2026-12-01 22:49 SAR-WEB-NO-DOTS-001-DEV → web | claude/claude-sonnet-5-5/high | fresh | run run_53015eacc2a0 | 재배정 0 | web 후보 밖, 문구 정리
- 2026-12-01 22:49 SAR-INTEG-TEST-FIX-001-DEV → tester | claude/claude-sonnet-5-5/high | fresh | run run_53015eacc2a0 | 재배정 0 | -
- 2026-12-01 22:58 SAR-MCP-RUST-SVC-001-DEV → dev | claude/claude-fable-5-1/high | fresh | run run_53015eacc2a0 | 재배정 0 | Fable은 사용 크레딧이 필요해 worker가 시작 화면에서 멈춤(크레딧 없음). 큰 기능 구현 후보 중 다음 모델
- 2026-12-01 23:08 SAR-MCP-RUST-SVC-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_53015eacc2a0 | 재배정 1 | Fable은 사용 크레딧이 필요해 worker가 시작 화면에서 멈춤(크레딧 없음). 큰 기능 구현 후보 중 다음 모델
- 2026-12-02 01:03 SAR-MCP-RUST-SVC-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_53015eacc2a0 | 재배정 2 | Fable은 사용 크레딧이 필요해 worker가 시작 화면에서 멈춤(크레딧 없음). 큰 기능 구현 후보 중 다음 모델
- 2026-12-02 01:13 SAR-WEB-NO-DOTS-002-DEV → dev | claude/claude-sonnet-5-5/high | fresh | run run_53015eacc2a0 | 재배정 0 | -
- 2026-12-02 01:12 SAR-MCP-RUST-DEPLOY-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_53015eacc2a0 | 재배정 0 | -
- 2026-12-01 23:09 SAR-WEB-ASTRYX-UI-001-DEV → web | claude/claude-opus-5-5/high | fresh | run run_53015eacc2a0 | 재배정 0 | -
- 2026-12-02 01:12 SAR-WEB-ASTRYX-UI-001-DEV → web | claude/claude-opus-5-5/high | fresh | run run_53015eacc2a0 | 재배정 1 | -
- 2026-12-02 01:19 SAR-WEB-ASTRYX-UI-001-DEV → web | claude/claude-opus-5-5/high | fresh | run run_53015eacc2a0 | 재배정 2 | -
- 2026-12-02 01:36 SAR-WEB-ASTRYX-UI-001-DEV → web | claude/claude-opus-5-5/high | fresh | run run_53015eacc2a0 | 재배정 3 | -
- 2026-12-02 01:48 SAR-WEB-ASTRYX-UI-001-DEV → web | claude/claude-opus-5-5/high | fresh | run run_53015eacc2a0 | 재배정 4 | -
- 2026-12-02 02:00 SAR-WEB-ASTRYX-WIRE-001-DEV → web | claude/claude-opus-5-5/high | fresh | run run_53015eacc2a0 | 재배정 0 | -
- 2026-12-02 02:27 SAR-WEB-ASTRYX-WIRE-001-DEV → web | claude/claude-opus-5-5/high | fresh | run run_53015eacc2a0 | 재배정 1 | -
- 2026-12-02 02:28 SAR-WEB-ASTRYX-ART-001 → designer | claude/claude-opus-5-5/high | fresh | run run_53015eacc2a0 | 재배정 0 | -
- 2026-12-02 02:56 SAR-WEB-ASTRYX-FIX-001-DEV → web | claude/claude-opus-5-5/high | fresh | run run_53015eacc2a0 | 재배정 0 | -
- 2026-12-02 06:03 SAR-WEB-ASTRYX-ART-002 → designer | claude/claude-opus-5-5/high | fresh | run run_53015eacc2a0 | 재배정 0 | -
- 2026-12-02 06:19 SAR-WEB-ASTRYX-LOW-001-DEV → web | claude/claude-sonnet-5-5/high | fresh | run run_53015eacc2a0 | 재배정 0 | 작은 UI 정리
- 2026-12-02 08:35 SAR-WEB-ASTRYX-DEPLOY-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_849582268615 | 재배정 0 | -
- 2026-12-02 08:35 SAR-WEB-ASTRYX-DEPLOY-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_849582268615 | 재배정 1 | -
- 2026-12-02 22:58 SAR-MCP-SKILLS-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_91079aa37c85 | 재배정 0 | -
- 2026-12-02 23:23 SAR-MCP-SKILLS-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_91079aa37c85 | 재배정 1 | -
- 2026-12-02 23:36 SAR-MCP-SKILLS-DEPLOY-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_dfdec899220c | 재배정 0 | -
- 2026-12-03 08:21 SAR-MCP-SKILLS-DEPLOY-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_9311968ada9b | 재배정 1 | limit
- 2026-12-02 23:34 SAR-MCP-STDIO-SDK2-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_dfdec899220c | 재배정 0 | -
- 2026-12-03 08:21 SAR-MCP-STDIO-SDK2-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_9311968ada9b | 재배정 1 | limit
- 2026-12-03 08:45 SAR-MCP-STDIO-SDK2-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_9311968ada9b | 재배정 2 | -
- 2026-12-03 11:11 SAR-MCP-SKILLS-DEPLOY-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_0d77f41b1b53 | 재배정 0 | -
- 2026-12-03 11:30 SAR-MCP-SKILLS-DEPLOY-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_0d77f41b1b53 | 재배정 0 | -
- 2026-12-03 11:15 SAR-RECV-SENDER-NAME-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_0d77f41b1b53 | 재배정 0 | -
- 2026-12-03 11:42 SAR-RECV-SENDER-NAME-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_0d77f41b1b53 | 재배정 1 | -
- 2026-12-03 11:45 SAR-RECV-SENDER-NAME-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_0d77f41b1b53 | 재배정 2 | -
- 2026-12-03 11:59 SAR-RECV-SENDER-NAME-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_0d77f41b1b53 | 재배정 3 | -
- 2026-12-03 12:08 SAR-RECV-SENDER-NAME-DEPLOY-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_0d77f41b1b53 | 재배정 0 | -
- 2026-12-03 12:08 SAR-MCP-EVENT-RECV-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_0d77f41b1b53 | 재배정 0 | -
- 2026-12-03 12:52 SAR-MCP-EVENT-RECV-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_adf06c160801 | 재배정 1 | -
- 2026-12-03 12:44 SAR-RECV-SENDER-NAME-DEPLOY-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_adf06c160801 | 재배정 0 | -
- 2026-12-03 13:06 SAR-MCP-EVENT-RECV-002-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_adf06c160801 | 재배정 0 | -
- 2026-12-03 13:18 SAR-MCP-EVENT-DEPLOY-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_adf06c160801 | 재배정 0 | -
- 2026-12-03 13:27 SAR-PLUGIN-RELEASE-012-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_adf06c160801 | 재배정 0 | -
- 2026-12-03 15:44 SAR-ORCA-INSTALL-ERR-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_6f7258c84a31 | 재배정 0 | -
- 2026-12-03 17:14 SAR-MCP-EVENT-LIVE-001-TESTER → tester | claude/claude-sonnet-5-5/high | fresh | run run_f1b77e76bb5b | 재배정 0 | -
- 2026-12-03 20:43 SAR-PEER-NAME-EVENTS-FIX-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_8f9ea2a102d6 | 재배정 0 | -
- 2026-12-03 21:11 SAR-PEER-NAME-EVENTS-FIX-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_8f9ea2a102d6 | 재배정 1 | -
- 2026-12-03 21:20 SAR-PEER-NAME-EVENTS-FIX-002-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_8f9ea2a102d6 | 재배정 0 | -
- 2026-12-03 21:35 SAR-PEER-NAME-DEPLOY-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_8f9ea2a102d6 | 재배정 0 | -
- 2026-12-03 21:56 SAR-KURO-401-DIAG-001-TESTER → tester | claude/claude-sonnet-5-5/high | fresh | run run_2728f1591d46 | 재배정 0 | -
- 2026-12-04 09:28 SAR-PEER-NAME-LIVE-001-TESTER → tester | claude/claude-sonnet-5-5/high | fresh | run run_13ef21ed2613 | 재배정 0 | -
- 2026-12-04 09:58 SAR-ORCA-DOORBELL-FIX-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_50f6572a8327 | 재배정 0 | -
- 2026-12-04 10:15 SAR-ORCA-DOORBELL-FIX-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_50f6572a8327 | 재배정 1 | -
- 2026-12-04 10:24 SAR-ORCA-DOORBELL-FIX-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_50f6572a8327 | 재배정 2 | -
- 2026-12-04 11:05 SAR-ORCA-DOORBELL-FIX-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_50f6572a8327 | 재배정 3 | limit
- 2026-12-04 11:22 SAR-ORCA-LINUX-BUNDLE-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_50f6572a8327 | 재배정 0 | -
- 2026-12-04 11:48 SAR-ORCA-LINUX-BUNDLE-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_50f6572a8327 | 재배정 1 | -
- 2026-12-04 11:57 SAR-ORCA-LINUX-SVC-ENV-001-DEV → dev | claude/claude-opus-5-5/high | fresh | run run_50f6572a8327 | 재배정 0 | -
- 2026-12-04 12:20 SAR-RELEASE-014-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_50f6572a8327 | 재배정 0 | -
- 2026-12-10 00:49 RSI-18 → ops | claude/claude-sonnet-5-5/high | fresh | run run_62f48d53adc5 | 재배정 0 | -
- 2026-12-10 01:03 RSI-24 → ops | claude/claude-sonnet-5-5/high | fresh | run run_cc38bb29d322 | 재배정 0 | -
- 2026-12-10 02:46 RSI-35 → ops | claude/claude-sonnet-5-5/high | fresh | run run_018b4353cf5c | 재배정 0 | -
- 2026-12-10 03:03 RSI-35 → ops | claude/claude-sonnet-5-5/high | fresh | run run_018b4353cf5c | 재배정 1 | -
- 2026-12-10 07:33 SAR-SHELL-GUARD-HOTFIX-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_79f56205e217 | 재배정 0 | -
- 2026-12-10 07:40 SAR-PLUGIN-RELEASE-DOC-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_79f56205e217 | 재배정 0 | -
- 2026-12-10 08:56 SAR-PLUGIN-GH-RELEASE-001-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_3073d004fcf0 | 재배정 0 | -
- 2026-12-10 12:13 RSI-45 → ops | claude/claude-sonnet-5-5/high | fresh | run run_d2237f18546e | 재배정 0 | -
- 2026-12-10 12:13 RSI-47 → web | claude/claude-opus-5-5/high | fresh | run run_d2237f18546e | 재배정 0 | -
- 2026-12-10 12:28 RSI-47 → web | claude/claude-opus-5-5/high | fresh | run run_d2237f18546e | 재배정 1 | -
- 2026-12-10 12:22 RSI-48 → ops | claude/claude-sonnet-5-5/high | fresh | run run_d2237f18546e | 재배정 0 | -
- 2026-12-10 13:19 SAR-PLUGIN-RELEASE-015-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_2776398d7278 | 재배정 0 | -
- 2026-12-10 13:52 RSI-53 → ops | claude/claude-sonnet-5-5/high | fresh | run run_080fa2a0666a | 재배정 0 | -
- 2026-12-10 13:51 RSI-56 → web | claude/claude-opus-5-5/high | fresh | run run_080fa2a0666a | 재배정 0 | -
- 2026-12-10 14:00 RSI-55 → ops | claude/claude-sonnet-5-5/high | fresh | run run_080fa2a0666a | 재배정 0 | -
- 2026-12-10 14:10 SAR-PLUGIN-RELEASE-016-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_080fa2a0666a | 재배정 0 | -
- 2026-12-10 14:41 RSI-57 → ops | claude/claude-sonnet-5-5/high | fresh | run run_909506c3db4f | 재배정 0 | -
- 2026-12-10 14:42 RSI-58 → web | claude/claude-opus-5-5/high | fresh | run run_909506c3db4f | 재배정 0 | -
- 2026-12-10 14:57 SAR-PLUGIN-RELEASE-017-OPS → ops | claude/claude-sonnet-5-5/high | fresh | run run_909506c3db4f | 재배정 0 | -
- 2026-12-10 15:06 RSI-60 → ops | claude/claude-sonnet-5-5/high | fresh | run run_0e6bfe93078f | 재배정 0 | -
- 2026-12-10 15:44 RSI-64 → ops | build | claude/claude-sonnet-5-5/high | fresh | run run_ba9a3119ac9e | 재배정 0 | -
- 2026-12-10 15:41 RSI-63 → web | build | claude/claude-opus-5-5/high | fresh | run run_ba9a3119ac9e | 재배정 0 | -
- 2026-12-10 15:58 SAR-PLUGIN-RELEASE-018-OPS → ops | build | claude/claude-sonnet-5-5/high | fresh | run run_ba9a3119ac9e | 재배정 0 | -
- 2026-12-10 16:42 RSI-68 → ops | build | claude/claude-sonnet-5-5/high | fresh | run run_f57b9c34f286 | 재배정 0 | -
- 2026-12-10 16:41 RSI-66 → web | build | claude/claude-opus-5-5/high | fresh | run run_f57b9c34f286 | 재배정 0 | -
- 2026-12-10 16:50 RSI-72 → ops | build | claude/claude-sonnet-5-5/high | fresh | run run_f57b9c34f286 | 재배정 0 | -
- 2026-12-10 17:05 RSI-74 → web | build | claude/claude-opus-5-5/high | fresh | run run_f57b9c34f286 | 재배정 0 | -
- 2026-12-10 17:06 SAR-PLUGIN-RELEASE-019-OPS → ops | build | claude/claude-sonnet-5-5/high | fresh | run run_f57b9c34f286 | 재배정 0 | -
- 2026-12-10 17:23 SAR-PLUGIN-RELEASE-019-OPS → ops | fix | claude/claude-sonnet-5-5/high | fresh | run run_f57b9c34f286 | 재배정 0 | -
- 2026-12-10 17:22 RSI-75 → web | build | claude/claude-opus-5-5/high | fresh | run run_f57b9c34f286 | 재배정 0 | -
- 2026-12-10 18:09 RSI-73 → ops | build | claude/claude-sonnet-5-5/high | fresh | run run_f57b9c34f286 | 재배정 0 | -
- 2026-12-10 18:15 RSI-69 → web | build | claude/claude-opus-5-5/high | fresh | run run_f57b9c34f286 | 재배정 0 | -
- 2026-12-10 18:38 RSI-70 → ops | build | claude/claude-sonnet-5-5/high | fresh | run run_f57b9c34f286 | 재배정 0 | -
- 2026-12-10 18:54 RSI-70 → ops | review | claude/claude-opus-5-5/high | fresh | run run_f57b9c34f286 | 재배정 0 | -
- 2026-12-10 18:49 RSI-71 → web | build | claude/claude-opus-5-5/high | fresh | run run_f57b9c34f286 | 재배정 0 | -
- 2026-12-10 19:36 SAR-PLUGIN-RELEASE-0110-OPS → ops | build | claude/claude-sonnet-5-5/high | fresh | run run_f57b9c34f286 | 재배정 0 | -
- 2026-12-10 19:41 RSI-78 → web | build | claude/claude-opus-5-5/high | fresh | run run_f57b9c34f286 | 재배정 0 | -
- 2026-12-10 20:12 RSI-79 → ops | build | claude/claude-sonnet-5-5/high | fresh | run run_f57b9c34f286 | 재배정 0 | -
- 2026-12-10 21:05 RSI-81 → ops | build | claude/claude-sonnet-5-5/high | fresh | run run_c4126e7763b0 | 재배정 0 | -
- 2026-12-10 21:27 RSI-83 → web | build | claude/claude-opus-5-5/high | fresh | run run_1cb80e3d04aa | 재배정 0 | -
- 2026-12-10 21:30 RSI-84 → ops | build | claude/claude-sonnet-5-5/high | fresh | run run_1cb80e3d04aa | 재배정 0 | -
- 2026-12-10 21:34 RSI-85 → web | build | claude/claude-opus-5-5/high | fresh | run run_1cb80e3d04aa | 재배정 0 | -
- 2026-12-10 21:54 RSI-88 → ops | build | claude/claude-sonnet-5-5/high | fresh | run run_fac856e75848 | 재배정 0 | -
- 2026-12-10 21:54 RSI-86 → web | build | claude/claude-opus-5-5/high | fresh | run run_fac856e75848 | 재배정 0 | -
- 2026-12-10 22:01 SAR-FASTSHIP-001-OPS → ops | build | claude/claude-sonnet-5-5/high | fresh | run run_fac856e75848 | 재배정 0 | -
- 2026-12-10 22:27 SAR-PLUGIN-RELEASE-0111-OPS → ops | build | claude/claude-sonnet-5-5/high | fresh | run run_fac856e75848 | 재배정 0 | -
- 2026-12-10 22:06 RSI-89 → web | build | claude/claude-opus-5-5/high | fresh | run run_fac856e75848 | 재배정 0 | -
- 2026-12-10 22:21 RSI-90 → tester | build | claude/claude-sonnet-5-5/high | fresh | run run_fac856e75848 | 재배정 0 | -
- 2026-12-10 22:44 RSI-90 → tester | fix | claude/claude-sonnet-5-5/high | fresh | run run_fac856e75848 | 재배정 0 | -
- 2026-12-10 22:50 RSI-91 → tester | build | claude/claude-sonnet-5-5/high | fresh | run run_fac856e75848 | 재배정 0 | -
- 2026-12-10 23:13 RSI-92 → tester | build | claude/claude-sonnet-5-5/high | fresh | run run_fac856e75848 | 재배정 0 | -
- 2026-12-10 23:25 RSI-94 → tester | build | claude/claude-sonnet-5-5/high | fresh | run run_fac856e75848 | 재배정 0 | -
- 2026-12-10 23:40 RSI-97 → tester | build | claude/claude-sonnet-5-5/high | fresh | run run_fac856e75848 | 재배정 0 | -
- 2026-12-10 23:15 SAR-MCP-TEST-FLAKE-001 → web | build | claude/claude-opus-5-5/high | fresh | run run_fac856e75848 | 재배정 0 | -
- 2026-12-10 23:06 RSI-95 → ops | build | claude/claude-sonnet-5-5/high | fresh | run run_fac856e75848 | 재배정 0 | -
- 2026-12-10 23:17 RSI-95 → ops | fix | claude/claude-sonnet-5-5/high | fresh | run run_fac856e75848 | 재배정 0 | -
- 2026-12-11 07:37 RSI-95 → ops | fix | claude/claude-sonnet-5-5/high | fresh | run run_081e63c24509 | 재배정 0 | -
- 2026-12-11 10:14 SAR-MEMORY-001-DEV → dev | build | claude/claude-opus-5-5/high | fresh | run run_1098a496c3d6 | 재배정 0 | -
- 2026-12-11 10:33 SAR-MEMORY-001-DEV → dev | review | claude/claude-opus-5-5/high | fresh | run run_2a33303a65c2 | 재배정 0 | -
- 2026-12-11 10:41 SAR-MEMORY-001-WEB → web | build | claude/claude-opus-5-5/high | fresh | run run_2a33303a65c2 | 재배정 0 | -
- 2026-12-11 10:57 SAR-MEMORY-001-WEB → web | fix | claude/claude-opus-5-5/high | fresh | run run_2a33303a65c2 | 재배정 0 | -
- 2026-12-11 11:02 SAR-MEMORY-001-WEB → web | review | claude/claude-opus-5-5/high | fresh | run run_2a33303a65c2 | 재배정 0 | -
- 2026-12-11 11:10 SAR-MEMORY-001-WEB-LOW → web | build | claude/claude-opus-5-5/high | fresh | run run_2a33303a65c2 | 재배정 0 | -
- 2026-12-11 10:41 SAR-FILES-001-DEV → dev | build | claude/claude-opus-5-5/high | fresh | run run_2a33303a65c2 | 재배정 0 | -
- 2026-12-11 11:14 SAR-FILES-001-DEV → dev | review | claude/claude-opus-5-5/high | fresh | run run_2a33303a65c2 | 재배정 0 | -
- 2026-12-11 11:24 SAR-FILES-001-WEB → web | build | claude/claude-opus-5-5/high | fresh | run run_2a33303a65c2 | 재배정 0 | -
- 2026-12-11 11:24 SAR-FILES-001-FIX-DEV → dev | build | claude/claude-opus-5-5/high | fresh | run run_2a33303a65c2 | 재배정 0 | -
- 2026-12-11 11:36 SAR-REMOTE-KEY-SEAL-001-DEV → dev | build | claude/claude-opus-5-5/high | fresh | run run_2a33303a65c2 | 재배정 0 | -
- 2026-12-11 12:04 SAR-REMOTE-KEY-ROTATE-001-DEV → dev | build | claude/claude-opus-5-5/high | fresh | run run_80a542433d97 | 재배정 0 | -
- 2026-12-11 12:31 SAR-DEPLOY-BETA-MCP-FIX-001-DEV → dev | build | claude/claude-opus-5-5/high | fresh | run run_a3aba0bd6ec1 | 재배정 0 | -
- 2026-12-11 12:44 SAR-MEMFILES-UX-001-DEV → dev | build | claude/claude-opus-5-5/high | fresh | run run_a3aba0bd6ec1 | 재배정 0 | -
