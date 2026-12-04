---
title: SAR-ORCA-LINUX-WATCH-RECV-001-DEV QA (lite, 중단)
status: draft
updated: 2026-12-04
owner: dev
summary: "주인 판단(회사 네트워크 문제)으로 중단. 0.1.5 watch 로그 보강 2cc4e62e까지"
---

# SAR-ORCA-LINUX-WATCH-RECV-001-DEV QA (lite, 중단)

- 끝난 것: 커밋 2cc4e62e(0.1.5). orca watch가 기동 줄(agent·pid·receiveMode·대기 수)과 relay 상태 변화(`knowslink_relay` ok·unreachable·error)를 서비스 로그에 남긴다. adapters 시험·`fullops lint` 통과, 묶음 두 번 해시 같음(tar.gz `2032a244…`), `--verify` exit 0.
- Docker systemd 사용자 서비스(가짜 relay·orca-ide)에서 0.1.4·0.1.5 모두 받기·도어벨 성공, 0.1.5는 401→error, 회복→ok 기록 확인. 코드 경로 결함은 재현되지 않음.
- 남은 것: 코디 진단 출력(`.devtools/watch-recv/codi-diag.sh`, 질문 msg_7118eb994723) 미수신이라 원인 미확정. 원인별 수정(credential 재읽기·unit 프록시/CA 환경·폴더 불일치 안내)과 병합 전 보안 리뷰는 하지 않았다.
- 주인 판단: 회사 네트워크 문제로 보고 중단. 0.1.5 게시는 하지 않는다.
