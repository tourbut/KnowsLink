# SAR-ORCA-LINUX-BUNDLE-001-DEV 리뷰 보고

- base: 38eec892720b3ed809b03e372b28756b4c990af8
- head: 6d492f3d3e15612b9f9bcc71ff44bdf05c1962de
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-ff600bc7

## 요약

Linux Orca 설치 묶음(`knowslink-setup.sh`, `knowslink-orca-linux.tar.gz`), systemd 사용자 서비스 watch, relay `/install/` 허용 목록 두 이름을 보안 관점 중심으로 읽었다. 코드·문서 10개 파일을 열람했고 하네스 기록 2개는 건너뛰었다.

확인한 것:
- 설치기: root 거부, `set -euo pipefail`, 묶음 SHA-256 고정값 확인 뒤에만 압축 해제, 출력에 키·credential 없음(setup-connect JSON 줄과 install 결과만). 기존 `agent.json`이 있으면 setup-connect를 건너뛰어 새 agent를 만들지 않는다.
- Node 22.22.2 고정 해시 두 개(x64·arm64)는 nodejs.org `SHASUMS256.txt`와 일치한다.
- 유닛 파일: `unitWord`가 제어 문자를 거부하고 `\`·`"`·`%`·`$`를 escape해 폴더·봇 이름이 지시문을 주입하거나 argv를 쪼갤 수 없다. 유닛에 비밀값 없음. `SuccessExitStatus=130`은 claimWatch의 SIGTERM→exit 130과 맞다.
- `ps -eo args=`는 다른 사용자 프로세스도 보지만 agent.json이 같은 agent일 때만 멈추고, 잠금 pid로만 kill하므로 남의 watch를 건드릴 경로가 없다.
- Windows 경로(`NODE_BIN`, `orcaRoot`, reg.exe, watchFolders)는 동작이 바뀌지 않았다. relay 허용 목록은 정확한 이름 두 개만 더했고 `.bash`·`.tar` 404 시험이 있다.
- `package_plugin.py`: tar.gz는 mtime·mode 고정, `--verify`는 허용 목록 이름과 `filter="data"` 압축 해제를 확인한다. 공통부 추출로 claude·codex 묶음 내용은 같다.
- lint 기록(7d1d21c2) product-lint·product-test 통과. 6d492f3d는 완료 기록 커밋뿐이다.

## 발견 사항

1. medium `adapters/src/orca-host.ts:259` — systemd 유닛이 PATH만 옮기고 `KNOWSLINK_ORCA_BIN`·`ORCA_HELM_BIN`은 옮기지 않는다. 서비스로 뜬 watch에서는 이 변수로 찾던 Orca CLI를 못 찾아 도어벨이 실패한다. README의 "`KNOWSLINK_ORCA_BIN`으로 바꿈"도 서비스에는 맞지 않는다. systemd 아래 도어벨은 QA에서도 미확인이다.
2. low `adapters/src/orca-host.ts:404-409` — systemctl 실패 뒤 detached watch가 도는 동안 안내대로 `enable --now`하면 서비스가 'orca watch already running'(exit 1)으로 30초마다 재시작 실패한다. 수신 손실은 없다.
3. low `scripts/autosetup/knowslink-setup.sh` — 본문이 함수로 감싸지지 않아 `curl | bash` 중 끊기면 일부가 실행된다. 현재 구조에서 실제 피해 경로는 찾지 못했다.
4. low `scripts/autosetup/knowslink-setup.sh:87-89` — `xdg-open`이 setup-connect JSON 파이프를 stdin으로 물려받는다. `</dev/null` 권장.

## 결론

accept. high 0. medium 1건은 코디 적용 뒤 첫 수신에서 도어벨을 확인하거나 후속 과제로 두 변수를 유닛에 옮기면 된다. 0.1.4 게시 전 relay 재배포가 선행 조건이다(QA 보고와 같음).
