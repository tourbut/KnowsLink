---
id: handover-web
title: "SAR-FILES-001-WEB — 개인정보·약관에 파일 보관 문구, 웹 사용량에 파일 표시, 파일 알림 문구 한국어"
status: draft
updated: 2026-12-11
owner: web
summary: "개인정보·약관에 파일 보관 문구, 웹 사용량에 파일 표시, 파일 알림 문구 한국어"
key: SAR-FILES-001-WEB
role: web
goal: "개인정보·약관에 파일 보관 문구, 웹 사용량에 파일 표시, 파일 알림 문구 한국어"
base: 668ca873427fedba12d7029ea8ef61f33797996d
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# SAR-FILES-001-WEB — 파일 기능 웹 후속

- 작성일: 2026-12-11
- From / To: coor → web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `internal/relay/policy/{privacy,terms}.{ko,en}.html`, 사용량 화면(`internal/relay/memory_web.go`·서버 렌더 화면·`web/src`), 번역 사전(`web/src/i18n/dict.json`, `internal/relay/i18n_*`), 파일 알림 text의 한국어(relay `files.go`의 알림 문구를 번역 사전 경유로 바꾸는 최소 변경). 관련 시험.
- 추가 승인이 필요한 행위: 운영 배포, 기존 시험 기대 값 변경, 파일 저장·권한·MCP 도구 동작 변경(dev 영역).
- 상위 의도: `.fullops/docs/planning/intents/SAR-FILES-001.md`(approved)
- 담당 / 워크트리 / 브랜치: KnowsLink / C:/Users/shin/orca/workspaces/KnowsLink/web / fullops/web
- 복귀: coor 터미널 term_954533e4-87fb-4300-9ed4-37874fa37860
- 동시 진행: dev가 SAR-FILES-001-FIX-DEV(`files.go` 전송 잠금·주소, `mcp/src/shell.rs`, `owner_storage.go` 사용량 잠금)를 같은 때 한다. `files.go`는 알림 문구 줄만 고치고, `owner_storage.go`는 고치지 않는다.

## 현재 상황과 확인 근거

- SAR-FILES-001-DEV가 main 668ca873에 병합됐다. 보고 `.fullops/tasks/SAR-FILES-001-DEV/qa/report.md`의 '남은 일과 위험':
  - 개인정보 문구에 파일 보관(받지 않은 파일 최대 1시간)이 없다.
  - 웹 사용량 화면이 kind `file`을 보이지 않는다(지금 `memory`만 센다).
  - 파일 알림 text가 영어 한 문장이다(번역 사전·`web/src`를 바꿔야 해서 dev가 하지 않았다).
- 결정: 받지 않은 파일은 owner와 상관없이 모두 1시간, 받았다고 확인(ack)하면 즉시 삭제, 서버 디스크에 유저별 열쇠로 봉인, 파일 하나 10 MB. 백업에는 파일 내용이 없다(디스크 볼륨 `relay-files`, DB 백업 대상 아님 — dev 보고·ops-guide로 확인하고 문구에 맞게).
- 메모리 문구 패턴(SAR-MEMORY-001-WEB)을 따른다.

## 해야 할 일과 파일 소유권

- [ ] 개인정보처리방침·약관(한·영): 파일을 보내고 받을 때 수집하는 정보(이름·형식·크기·sha256, 내용), 보관(받지 않은 파일 최대 1시간, ack 즉시 삭제, 서버 암호화·운영자가 기술적으로 열 수 있음), 누가 보는지(보낸 사람·받는 사람만), 백업 포함 여부(확인한 사실대로).
- [ ] 사용량 화면: 메모리와 파일을 나눠 보이게(파일은 지금 기다리는 개수·크기). 상한 표시는 설정값에서.
- [ ] 파일 알림 text를 한국어·영어로(받는 쪽 언어 기준은 기존 메시지 알림 규칙을 따른다).
- [ ] 시험: 정책 문구 단언, 영어 화면에 한국어 없음, 사용량 표시.

## 완료 기준과 검증

- 증명: 관련 `go test`(통합 포함 필요한 것만), `cd web && node --test test/*.test.js`, `fullops lint --from origin/main` ERROR 0.
- 화면이 바뀌면 캡처 1장(좁은 폭).
- 증거 문서: `fullops doc stamp --path tasks/SAR-FILES-001-WEB/qa/report.md --task SAR-FILES-001-WEB`. 배포 승인 자료용 문구 원문(한·영)을 보고서에 옮긴다.

### UI 작업의 디자인 기준과 검증

기존 "메모리" 화면 패턴. 새 공용 컴포넌트 없음.

### 운영 배포 작업

해당 없음.

## 완료 보고

브랜치 / SHA / 고친 것 / 문구 원문 / 검증 / 남은 일. 상세는 `tasks/SAR-FILES-001-WEB/qa/report.md`.
