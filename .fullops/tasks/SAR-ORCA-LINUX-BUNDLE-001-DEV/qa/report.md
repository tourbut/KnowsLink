---
title: SAR-ORCA-LINUX-BUNDLE-001-DEV QA (lite)
status: draft
updated: 2026-12-04
owner: dev
summary: Linux Orca 봇 설치 묶음·systemd 사용자 서비스 watch의 lite QA와 코디 적용 절차
---

# SAR-ORCA-LINUX-BUNDLE-001-DEV QA (lite)

## 코디에게 전할 적용 절차 (0.1.4 게시 뒤)
1. 봇 사용자 셸(root 아님): `curl -fsSL https://link.knowslog.com/install/0.1.4/knowslink-setup.sh | bash -s -- --bot 코디`
2. 처음이면 출력된 링크를 브라우저에서 열어 Google 로그인·지문 비교·동의(헤드리스는 링크만 출력). `~/.local/share/knowslink/orca-agent`에 `agent.json`이 있으면 연결을 건너뛰고 갱신만 한다.
3. 마지막 줄 `orca bot tools add "~/.local/share/knowslink/orca/node …/dist/plugin.js" --name knowslink`를 봇 채팅에서 실행한다.
4. 출력 `systemd:"unavailable"`이면 로그인 세션에서 `systemctl --user enable --now knowslink-orca.service`. 로그아웃 중 수신은 주인이 `loginctl enable-linger <사용자>`(설치기는 안 함).

## 선행 조건
- **relay 재배포가 필요하다(0.1.4 게시 전에).** `/install/` 허용 목록에 `knowslink-setup.sh`·`knowslink-orca-linux.tar.gz` 두 이름을 더했다(쿠어 승인 msg_63d0fe2b809a). 운영 배포·게시는 ops 별도 과제이며 주인 승인을 받는다.

## node 근거
- 시스템 node가 engines `>=22.22.2 <23`이면 그것, 아니면 Node 22.22.2 공식 tar.gz(x64·arm64)를 nodejs.org SHASUMS256.txt의 값으로 고정해 받는다. `orca install`이 설치 폴더에 `node`로 복사하므로 서비스는 설치본만 쓴다(Windows와 같은 구조, 나중 nvm 변경에 영향 없음).

## 검증
- adapters `npm test` 14개 PASS(새 항목: systemd unit 내용·quoting·서비스 경로·ps 줄 watch 판별). `go test ./internal/relay -run TestInstallFiles` PASS(두 파일 200·타입, `.bash`·`.tar` 404).
- `package_plugin.py --verify`: 5개 묶음 MCP 시험 exit 0. `--release`를 두 번 만들어 5개 파일 sha256 동일.
- Docker `node:22`(시험 컨테이너 `kl-sar-orca-linux-bundle-t1`, 끝나고 삭제): root 거부, 인자 없음 usage, 묶음 sha 불일치 거부; 시스템 node 없는 PATH에서 node 다운로드→설치→서비스 파일 생성→systemd 없음이라 detached watch 1개; 같은 agent를 다른 폴더에서 돌리던 watch는 재설치 때 `oldWatches.stopped`로 멈추고 watch 1개; 설치본 node 재사용; `orca stop`→0개, `orca start`→1개.
- 연결 링크 추출(sed)은 `setup-connect` JSON 줄 표본으로 확인했다.

## 한계
- systemd 실행 자체, 실제 relay와 `setup-connect` 왕복, systemd 아래 `orca-ide` 도어벨은 확인하지 않았다. 서비스 PATH는 설치한 셸의 PATH다.
- `ps`가 인자를 공백으로 이어 보여 공백 있는 폴더의 옛 watch는 찾지 못한다. macOS는 지원하지 않는다.

## 만든 파일과 해시 (release, relay `http://127.0.0.1:8765` 시험값)
- `knowslink-orca-linux.tar.gz` `5e6345196547ca8e92bc50670c5389d82cb89e4ca8394c421f5312e601f7cc7e`(relay와 무관)
- `knowslink-setup.sh`는 relay URL과 묶음 해시가 박히므로 운영 게시 때 다시 만든다. 코드: `scripts/autosetup/knowslink-setup.sh`, `scripts/package_plugin.py`, `adapters/src/orca-host.ts`, `internal/relay/install_files.go`.
