---
title: SAR-ORCA-LINUX-SVC-ENV-001-DEV QA (lite)
status: draft
updated: 2026-12-04
owner: dev
summary: "systemd 서비스 watch에 Orca CLI 절대 경로 고정, 리뷰 low 3건 수정의 lite 검증"
---

# SAR-ORCA-LINUX-SVC-ENV-001-DEV QA (lite)

- 고친 것: Linux `orca install`이 `KNOWSLINK_ORCA_BIN`·`ORCA_HELM_BIN`(없으면 PATH의 `orca-ide`)을 실행 파일 절대 경로로 찾아 unit `Environment="KNOWSLINK_ORCA_BIN=…"`에 고정한다. 못 찾으면 아무것도 멈추기 전에 `orca_not_found`(exit 1)로 실패한다. 다른 watch가 폴더를 잡으면 watch는 exit 4이고 unit `RestartPreventExitStatus=4`로 재시작 루프가 없다. 설치기는 `main()`으로 감쌌고 `xdg-open`은 `</dev/null`이다.
- adapters `npm run check`·`npm test` 통과(unit 내용·경로 인용, `findExec` PATH·절대 경로·디렉터리·없음).
- `package_plugin.py --host orca-linux --verify` exit 0. `--release`(relay `http://127.0.0.1:8765` 시험값) 두 번 5개 파일 해시 같음.
- 새 묶음 `knowslink-orca-linux.tar.gz` sha256 `fe07a22d9b8b5bc0cde40cb09c0c06f852a41929fc7c4f4c9271fa88ed5b6860`. `knowslink-setup.sh`는 relay URL과 묶음 해시가 박히므로 운영 게시 때 다시 만든다.
- Docker `node:22`, 사용자 node(`kl-sar-orca-svc-env-t1`, `--rm`) 8개 PASS: orca-ide 없음 → exit 1·unit/defaults 없음, 공백 경로 가짜 orca-ide가 unit에 인용 고정, `RestartPreventExitStatus=4`, systemd 없음 → detached watch, 두 번째 watch exit 4, `KNOWSLINK_ORCA_BIN` 우선 고정, 실행 권한 없는 값 거부, 2000바이트로 자른 설치기는 아무것도 실행 안 함(rc=2).
- 한계: systemd 실행 자체와 systemd 아래 실제 도어벨은 여전히 미확인. systemctl enable은 됐지만 restart만 실패한 경우도 `unavailable`로 보고한다(리뷰 low 2의 부수 지적, 동작 영향 없음). Windows 경로는 `install`에 인자만 늘었고 동작 변화 없음.
