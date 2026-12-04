# SAR-ORCA-DOORBELL-FIX-001-DEV 리뷰 보고

- base: d602cf4efadf719c796c0c7ca41b58d8d52e9c54
- head: 6cf9813fa537f7a3bb85fa7914c745eab151f842
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-a2dacfb2

## 요약

- 도어벨(`orca.ts`): `--from`이 없으면 고정 이름 `knowslink-watch`를 넘긴다. 본문 없는 도어벨·wake marker 중복 억제·실패 시 marker 해제(retry)와 inbox 무변경은 그대로다. 실패 로그는 stderr에서 `error: <code>:` 형식의 Orca 오류 코드만 뽑아 남기므로 본문(ID·발신자 이름)이 watch.log에 새지 않는다. `orcaBin`·`orcaEnv`를 한곳으로 모은 것은 동작 변화 없는 이동이다. OrcaWake 생성처는 `watch()` 하나라 `--from` 기본값 변경의 영향 범위도 그 하나다.
- 옛 watch 정리(`orca-host.ts`): Windows에서 CIM으로 `node.exe` 명령줄을 읽어 `orca watch <폴더>`의 폴더를 뽑고, 그 폴더의 `agent.json` agent가 같을 때만 `stop()`한다. `stop()`은 기존 `liveWatch` 검증(이번 부팅·살아 있는 pid·node watch 프로세스)을 통과한 잠금의 pid만 끄므로 다른 agent나 관계없는 프로세스를 끄지 않는다. 목록 실패·비 Windows는 빈 목록으로 install을 막지 않는다. 같은 폴더는 resolve+소문자로 제외한다.
- 버전 0.1.4: 바뀐 파일 목록이 0.1.3 상향 커밋(bf1da980)의 제품 파일 목록과 같다.
- 시험: `orca.test.ts`가 `--from` 기본값, 거절 코드만 기록, retry, `watchFolder` 인용/비인용/비해당, `sameAgentWatches`(같은 폴더 대소문자·중복·다른 agent·없는 폴더 제외)를 덮는다. lint.json 기준 product-lint·product-test 통과(fcb7b9d4, 이후 커밋은 문서·QA만).
- Orca CLI 근거: QA가 1.4.287의 `no_active_sender_terminal` 재현과 `--from` 통과, 런타임에서 봇 아닌 보내는 쪽 status가 메일로 배달되는 경로를 남겼다.

## 발견 사항

- low `adapters/README.md:468` 도어벨 문단 중간에 과제 키가 끼어 '…본문에는'의 주어처럼 읽힌다. 키를 옮기거나 지운다.
- low `adapters/README.md:493` `oldWatches.running` 설명이 '그 pid를 직접 멈춘다'고 하지만 출력에는 폴더만 있고 pid가 없다. pid 찾는 방법을 적거나 pid를 함께 낸다.

high·medium 없음.

## 결론

accept. 남은 위험(결함 아님): 실제 수신 때 watch.log의 `knowslink_orca_doorbell` 성공 기록과 쿠어 채팅 도착은 아직 확인되지 않았다(QA의 시험 도어벨은 `accepted_unverified`). 병합 뒤 lead가 쿠어로 확인하기로 한 결정에 따른다. 잠금이 없는 옛 버전 watch는 멈추지 못하고 `oldWatches.running`으로만 알린다(지시서의 '최소한 경고' 범위). 이 리뷰는 테스트를 다시 돌리지 않았고 lint.json 결과를 썼다.
