---
id: handover-dev
title: INGRESS-CLAUDE-ROUTINE-001 — claude.ai 예약 작업 등록 주소 셋을 공개 경로에 더하고 누락을 잡는 검사를 붙인다
status: approved
updated: 2026-12-27
owner: dev
summary: claude.ai 예약 작업 등록 주소 셋을 공개 경로에 더하고 누락을 잡는 검사를 붙인다
key: INGRESS-CLAUDE-ROUTINE-001
role: dev
goal: claude.ai 예약 작업 등록 주소 셋을 공개 경로에 더하고 누락을 잡는 검사를 붙인다
base: 1c00a69474a6d2cd624483b0f469edf0e9520b0f
route: direct
from: lead
round: 0
budget: 2
test_level: lite
parallel: on
---
# INGRESS-CLAUDE-ROUTINE-001 — claude.ai 예약 작업 등록 주소 셋을 공개 경로에 더하고 누락을 잡는 검사를 붙인다

같은 과제의 후속은 이 본문에 반영한다.

- 작성일: 2026-12-27
- From / To: lead(main 창) / dev
- 상태: ready
- 테스트 레벨 / 병렬 방침: lite / on(작은 수정이라 나누지 않는다)
- 승인된 범위: 쿠어 handoff msg_b863ce610907(주인 항목 120, e3092). 규칙 수정, 검사, 적용 스크립트 작성과 main 병합까지다.
- 추가 승인이 필요한 행위: 운영 서버 접속과 운영 적용, 기존 시험의 기대 값 변경, 다른 공개 경로 넓히기, KnowsLink 메시지 전송
- 상위 의도: 없음. 앞 과제: `.fullops/tasks/CLAUDE-ROUTINE-WAKE-001/`
- 병합 책임자 / 기본 브랜치: lead / main

## 현재 상황과 확인 근거

- 주인이 운영에서 claude.ai 예약 작업을 등록하면 `화면을 열지 못했습니다. bad_response`가 나온다.
- 밖에서 로그인 없이 `POST /web/api/home/<이름>`을 부르면 `routine-set`, `routine-remove`, `profile`은 401 JSON이고 `claude-routine-set`, `claude-routine-switch`, `claude-routine-remove`는 본문 없는 404다(쿠어 확인).
- 서버는 셋을 모두 등록한다(`internal/relay/human_http.go:93`). 빠진 곳은 `deploy/knowslink/tunnel/public-ingress.yml` relay 규칙의 `/web/api(…/home(/(…)))` 목록이다. `routine-(set|remove)`만 있다.
- `scripts/check_public_ingress.py`는 손으로 적은 경로만 보므로 서버에 새 경로가 생겨도 알지 못한다. `make lint`의 `lint-config`가 이 스크립트를 돌린다.
- 운영 `config.yml`의 그 줄은 레포와 같다(쿠어가 sha256으로 확인).

## 적용 기준과 예외

공통 기준은 `.fullops/guide/rules/common/README.md`. 예외 없음.

## 먼저 읽을 문서

- `docs/operations.md:80-81`, `.fullops/docs/operations/ops-guide.md`의 "ingress 적용(2026-12-02 확인)"
- `.fullops/tasks/SAR-DEPLOY-MEMFILES-20261211-OPS/qa/ingress-memfiles.sh` (지난 ingress 적용 스크립트, 이번 것의 본)
- `.fullops/tasks/CLAUDE-ROUTINE-WAKE-001/qa/claude-routine-deploy.sh` (도착 알림이 다시 붙는지 세는 `streams`·`back_again`, 공개 smoke)

## 해야 할 일과 파일 소유권

소유: `deploy/knowslink/tunnel/public-ingress.yml`, `scripts/check_public_ingress.py`, `docs/operations.md`의 해당 줄, `.fullops/tasks/INGRESS-CLAUDE-ROUTINE-001/qa/`.

- [ ] relay 규칙의 `routine-(set|remove)` 바로 뒤에 `|claude-routine-(set|switch|remove)`만 더한다. 다른 글자는 바꾸지 않는다.
- [ ] `check_public_ingress.py`에 검사를 하나 더한다. `internal/relay/*.go`(시험 파일 제외)가 등록하는 `POST /home…` 경로를 모두 뽑아 `/web/api`를 붙인 주소가 relay 규칙에 맞는지 본다. 리터럴 등록과 `for _, path := range []string{…}` 안의 `"POST /home/"+path` 등록을 모두 다룬다. `{id}`는 표본 값으로 바꾼다. 읽지 못하는 등록 꼴이 있으면 조용히 넘기지 말고 실패한다. 기존 기대 값(허용·차단 목록)은 그대로 둔다. 차단 표본(`/web/api/home/claude-routine-x` 같은 것)을 새로 더하는 것은 된다.
- [ ] 새 검사가 규칙을 고치기 전에는 실패하는 것을 확인하고 출력 발췌를 남긴다. 빠진 경로가 이 셋뿐인지도 적는다. 셋 말고 더 빠졌으면 넓히지 말고 묻는다.
- [ ] 적용 스크립트 `.fullops/tasks/INGRESS-CLAUDE-ROUTINE-001/qa/ingress-claude-routine.sh`를 쓴다. 운영 서버에서 `bash <경로> check <40자 SHA>`, `apply <40자 SHA>`, `revert`로 부른다.
  - `check`: 운영 파일과 컨테이너를 바꾸지 않는다. SHA가 origin/main의 조상인지 확인하고, 그 SHA의 relay 규칙이 "live 규칙 + 이 한 조각"과 같은지 본다. 후보를 임시 폴더에 만들고 live와의 차이가 path 한 줄뿐인지 확인한다. 실행 중인 cloudflared와 같은 이미지로 `ingress validate`와 `ingress rule`(새 주소 셋, 기존 주소 몇 개, 404여야 할 주소)을 확인한다. 공개 서비스가 이미 정상인지도 본다.
  - `apply`: `check`를 다시 하고, live를 백업하고, 내용만 바꿔 쓰고(`cat >`, bind mount의 inode 유지), `knowslink-cloudflared-1`만 다시 시작한다. relay, mcp, DB, 체크아웃 HEAD는 건드리지 않는다.
  - 적용 뒤 밖에서 확인: 새 주소 셋에 로그인 없이 POST하면 401이고 JSON, 홈 200, 토큰 없는 `/mcp` 401, 없는 경로 404. 이 가운데 하나라도 실패하거나 터널이 안 붙으면 스스로 백업으로 되돌리고 cloudflared를 다시 시작하고, 되돌린 뒤의 상태를 확인하고 0이 아닌 코드로 멈춘다. 잠깐의 재시작 지연은 짧은 재시도로 넘긴다.
  - 도착 알림이 다시 붙은 수를 `<붙음>/<전>`으로 찍는다(최대 90초). 이것이 모자라면 되돌리지 않고 알리기만 한다.
  - 공개 홈을 0.5초 간격으로 재어 끊긴 시간을 찍는다.
  - 되돌리기를 두 번 불러도, 적용 도중 실패해도 백업이 새 내용으로 덮이지 않는다.
  - 비밀값, 터널 자격 파일, `.env`, 에이전트 이름을 찍지 않는다. `config.yml`의 내용도 통째로 찍지 않는다.

## 완료 기준과 검증

- `python3 scripts/check_public_ingress.py`와 `bash deploy/knowslink/test_public_config.sh` 통과. 새 검사가 고치기 전에 실패한 출력이 `qa/report.md`에 있다.
- 스크립트는 운영 밖에서 `bash -n`과, 가짜 `docker`·`curl`·임시 폴더로 정상 적용, 공개 확인 실패 때 자동 되돌리기, 터널 미연결 때 되돌리기를 한 번씩 돌려 본다. 이 시험 도구는 커밋하지 않고 결과만 적는다. 시험용으로 경로를 바꾸는 환경 변수를 넣더라도 기본값은 운영 경로다.
- `git diff`에서 규칙 변경이 더한 조각 하나뿐이다.
- `fullops lint --from 1c00a69474a6d2cd624483b0f469edf0e9520b0f` 통과.

### UI 작업의 디자인 기준과 검증

해당 없음. 화면 코드를 바꾸지 않는다.

### 운영 배포 작업

worker는 운영 서버에 닿지 않는다. 스크립트 경로와 `sha256`을 완료 보고에 적는다. lead가 병합 뒤 대조하고 결정을 연 다음 주인 승인을 받아 실행한다.

## 갱신할 산출물

`docs/operations.md:80`에 새 검사가 웹 경로 누락을 잡는다는 한 문장. ops-guide의 배포 기록은 적용 뒤 lead가 쓴다.

## 기대 산출물

규칙 한 줄, 검사, 적용 스크립트, `qa/report.md`.

## 제약·협업·후속

주인이 기다리고 있다. 범위를 이 고침으로 좁힌다. `bad_response` 문구나 웹 코드는 바꾸지 않는다.

## 완료 보고

브랜치 / SHA / 변경 이유 / 검토 필요 / 검증한 것과 못 한 것 / 스스로 정한 선택과 되돌리는 방법 / 산출물·로그 링크 / 남은 일.
항목당 1~2줄로 쓰고 상세는 `tasks/<과제 키>/qa/report.md`(역할별로 나눈 키는 `<키>-DEV` 그대로) 링크로 대신한다. 브랜치와 완료 SHA는 여기에 적는다. worker_done 메시지에만 적지 않는다. worker_done 본문은 `fullops done`이 출력한 한 줄을 그대로 쓴다. 다른 역할의 후속(예: tester 독립 QA)은 `fullops done --followup "<역할>: <글>"`로 넘기면 병합할 때 PLANS.md `## 완료 보고 후속 요청`에 등재된다.
UI 파일을 바꿨으면 `디자인 스킬: <스킬>(<단계>), …`나 `디자인 스킬: 없음(<사유>)` 한 줄을 적는다(R-12).
결함을 고쳤으면 `같은 꼴: <찾은 명령> → <결과>` 한 줄로 같은 결함이 다른 자리에도 있는지 찾은 것을 적는다. 찾지 않았으면 `같은 꼴: 없음(<사유>)`이다.
lint DEP-001이 있으면 파일별 의존성 변경 여부·필요성·표준 라이브러리 대안을 적는다. 의존성 변경이 없으면 그 근거를 적는다.
처리는 `fullops-work`, 회신은 `fullops-orca` 스킬을 따른다.

- 브랜치 / SHA: `fullops/dev` / 270c7ba8 (기능 9488c156 + report 머리글 복원)
- 변경 이유: relay는 `claude-routine-(set|switch|remove)`를 등록하는데 공개 relay 규칙에 빠져 웹에서 404 → `bad_response`. 규칙에 한 조각만 더했다.
- 검사: `check_public_ingress.py`가 `internal/relay`의 `POST /home…` 등록(리터럴, `range []string{…}` 펼침, `{id}` 표본)을 모두 읽어 `/web/api` 주소를 규칙과 대조한다. 못 읽는 꼴은 실패. 고치기 전 실패 출력은 정확히 이 셋이었다(다른 누락 없음).
- 적용 스크립트: `.fullops/tasks/INGRESS-CLAUDE-ROUTINE-001/qa/ingress-claude-routine.sh` sha256 `b8fbb70c838957c03e0ac5c30f966dea8aed150d43a66f5524fc86279ce89acf`. `check|apply <sha>`, `revert`.
- 검토 필요: 스크립트의 운영 실행(lead가 대조 뒤 주인 승인).
- 검증한 것: `check_public_ingress.py`, `test_public_config.sh`, `fullops lint` 통과. 가짜 docker·curl로 정상 적용, revert 두 번, 공개 확인 실패 자동 되돌리기, 터널 미연결 자동 되돌리기, check만 실행. 못 한 것: 실제 cloudflared validate/rule과 운영 공개 호출.
- 스스로 정한 선택: 공개 홈 측정 간격을 0.5초가 아니라 1초로 했다(docs/operations.md의 초당 약 2회 → 429 기록, 429가 멀쩡한 적용을 되돌릴 수 있음). 되돌리려면 스크립트의 `sleep 1`을 `sleep 0.5`로.
- 산출물: [qa/report.md](../tasks/INGRESS-CLAUDE-ROUTINE-001/qa/report.md)
- 같은 꼴: 새 검사가 모든 `POST /home…` 등록을 대조 → 셋 외 누락 없음.
- 의존성 변경 없음. UI 파일 변경 없음.
- 남은 일: lead 병합, 운영 적용과 ops-guide 기록.
