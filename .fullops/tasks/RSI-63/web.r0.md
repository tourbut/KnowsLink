---
id: handover-web
title: RSI-63 — adapters README 송신 실패 안내를 NEXT_BY_CODE와 맞추고 대조 시험 더하기
status: draft
updated: 2026-12-10
owner: web
summary: adapters README 송신 실패 안내를 NEXT_BY_CODE와 맞추고 대조 시험 더하기
key: RSI-63
role: web
goal: adapters README 송신 실패 안내를 NEXT_BY_CODE와 맞추고 대조 시험 더하기
base: 70599844a660aadfb34bd98a6a291f0e60ef2bb7
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# RSI-63 — adapters README 송신 실패 안내를 NEXT_BY_CODE와 맞추고 대조 시험 더하기

현재 과제는 이 역할 인박스에서 관리한다. 같은 과제의 후속은 본문에 반영하고 다른 과제는 PLANS.md에 대기시킨다. 완료하면 완료 보고 전문을 채워 커밋한 뒤 `fullops done`으로 지시서·결과를 로그에 보존한다.

- 작성일: 2026-12-10
- From / To: coor(lead) / web
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on
- 승인된 범위: `adapters/README.md`의 송신 실패 안내 문단(base 기준 455행 "불확실한 송신은 …"), 새 시험 파일 하나와 `adapters/run-tests.mjs` 목록 한 줄. 코드별 행동 목록을 시험이 읽기 위한 최소 export(값·동작 무변경)는 허용. 추가 승인이 필요한 행위: 기존 시험 수정, `NEXT_BY_CODE` 문구·판정 변경, 릴리스·운영 배포(모두 하지 않는다).
- 원천: RSI 레저 RSI-63. 담당 워크트리 / 브랜치: `C:/Users/shin/orca/workspaces/KnowsLink/web` / `fullops/web`. 병합 책임자: coor / main.
- 배정 사유: RSI-56에서 `mcp-shared.ts` `NEXT_BY_CODE`를 만든 web이 문서 짝을 맞춘다. dev 인박스는 보류 과제 점유.

## 현재 상황과 확인 근거

- README 문단: invalid_auth/invalid_signature → "현재 연결·키·지문을 확인", expired·오프라인 → "클라이언트/관계 확인 뒤 새 요청", capacity/rate_limited → "retry_at 뒤 수동 재시도". 도구 결과 `next`(정본 `adapters/src/mcp-shared.ts` `NEXT_BY_CODE`): 인증·서명 → `knowslink_connect`로 다시 연결, expired/ttl_too_long → TTL을 줄여 새 메시지로, sender_not_allowed/human_invite_required → 웹에서 친구·초대 관계 확인, approval_required → 주인 승인 전 재시도 금지, 한도 코드 4개 → retry_at 뒤.
- 이 문단의 나머지 문장(같은 key·같은 내용 재시도, 중복은 receipt만, 철회된 옛 요청/세대 복구 불가)은 그대로 둔다.

## 해야 할 일과 파일 소유권

- [ ] 문단의 코드별 문장을 `NEXT_BY_CODE`와 같은 뜻으로 고친다. `NEXT_BY_CODE`의 코드 전부가 문단에 백틱 없이든 있든 이름으로 나오게 한다. 문단 길이는 지금과 비슷하게 유지한다(문서 줄 순증 최소).
- [ ] 새 시험: `NEXT_BY_CODE`의 키 전부가 README의 그 문단에 나오는지 확인한다. 코드 목록은 하드코딩하지 않고 코드에서 읽는다. 문단은 "불확실한 송신은"으로 시작하는 줄 같은 안정된 표지로 찾고, 못 찾으면 실패한다.

## 완료 기준과 검증

- 새 시험 통과, 문단에서 코드 하나를 뺀 메모리 사본으로 실패함을 같은 시험 안에서 확인.
- `cd adapters; npm test` 전부, `npm run check` 통과(Node 22.22.2).
- `fullops lint --from 70599844a660aadfb34bd98a6a291f0e60ef2bb7` ERROR 0, `fullops rsi check RSI-63` 위반 0.
- 증거: `fullops doc stamp --path tasks/RSI-63/qa/report.md --task RSI-63`로 시작해 시험 발췌를 적는다.

### UI 작업의 디자인 기준과 검증

해당 없음.

### 운영 배포 작업

해당 없음. 플러그인 릴리스는 병합 뒤 lead가 판단한다.

## 갱신할 산출물

`adapters/README.md`.

## 기대 산출물

`adapters/README.md`, 새 시험, `.fullops/tasks/RSI-63/qa/report.md`.

## 제약·협업·후속

- 범위 없는 파괴적 정리는 하지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/RSI-63/qa/report.md` 링크로 대신한다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/web` / beba0321 (구현 daff1120)
- 변경 이유: README 송신 실패 문단이 `NEXT_BY_CODE` 안내와 어긋남(재연결·TTL·관계·승인·한도 4종).
- 검토 필요: `adapters/README.md` 455행 문단 문구, `NEXT_BY_CODE` export 한 단어.
- 검증한 것: 새 시험 `readme-next`(12코드 양성 + 코드별 누락 음성 12건), `npm test` 22/22, `npm run check`, lint ERROR 0, `rsi check` 위반 0. 못 한 것: 없음.
- 스스로 정한 선택: relay 미도달(outage) 안내 한 문장 추가(옛 "오프라인" 대체). 되돌리기: 그 문장만 지운다(시험 영향 없음).
- 산출물: [tasks/RSI-63/qa/report.md](../tasks/RSI-63/qa/report.md)
- 남은 일: 없음. 플러그인 릴리스는 lead 판단.
