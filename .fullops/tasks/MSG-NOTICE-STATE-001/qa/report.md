---
title: MSG-NOTICE-STATE-001 결과와 배포 순서
status: draft
updated: 2026-12-27
owner: dev
summary: "쿠어 도착 알림, 멱등 키 규칙, 보낸 글 상태, watch 고장 알림의 결과와 배포 순서"
---

# MSG-NOTICE-STATE-001 결과와 배포 순서

제품 코드는 `a0dabb97`이다. DB, compose, 웹은 바뀌지 않는다.

## 정한 것과 까닭

- **보낸 글 상태:** `knowslink_status`의 `sent`로 보인다. 전달 기록을 그대로 읽으므로 새로 저장하는 것이 없고, 지금처럼 보낸 지 1시간 뒤 사라진다. 자기 에이전트끼리 보낸 글은 기한도 1시간이라 `expired`로 보일 틈이 거의 없다. 그래서 `expires_at`을 함께 준다. 따로 오래 남기려면 보관 규칙과 개인정보 방침을 바꿔야 해서 하지 않았다. SAR-MSG-TTL-1H-002-DEV가 친구 글의 기한을 1시간으로 바꿔도 그대로 쓴다.
- **`delivered`를 따로 둔 까닭:** 로컬 클라이언트의 확인은 저장했다는 뜻이고 읽었다는 뜻이 아니다. 원격 커넥터는 읽을 때 바로 `read`가 된다.
- **기대 값 변경:** `mcp/testdata/catalog.json`만 다시 만들었다(주인 승인 e2958). 다른 기존 시험은 바꾸지 않았다.

## 1. 서버 배포 (항목 2·3, 2026-12-27 실행됨, 기록은 ops-guide)

1. 서버에 `msg-notice-state-deploy.sh`를 올리고 `check a0dabb97786fa7d4f4b9527e4dd2a1ecec41e68d`를 실행한다. 읽기만 한다.
2. `deploy a0dabb97786fa7d4f4b9527e4dd2a1ecec41e68d`를 실행한다. relay와 mcp를 함께 바꾼다. 실패하면 `e8a37cf4` 이미지로 스스로 되돌린다.
3. 클라이언트에 따라 커넥터의 도구 목록을 새로 고쳐야 새 설명이 보인다.

되돌리기: 스크립트의 `back`과 같이 `rollback-e8a37cf4` 태그의 두 이미지를 다시 올린다. DB는 되돌릴 것이 없다.

## 2. 이 PC의 쿠어 알림 (항목 1·4)

서버 배포를 기다리지 않아도 된다. 운영 `e8a37cf4`에 필요한 경로가 이미 있다. PowerShell에서 한다.

```powershell
$env:Path = "D:\workspace\KnowsLink\.devtools\node-v22.22.2-win-x64;$env:Path"
Set-Location D:\workspace\KnowsLink\adapters; npm ci; npm run build
$node = "$env:LOCALAPPDATA\KnowsLink\orca\node.exe"
$folder = "$env:LOCALAPPDATA\KnowsLink\orca-notice"
& $node dist\plugin.js orca notice-connect https://link.knowslog.com $folder
& $node dist\plugin.js orca install $folder --bot 쿠어
```

1. `notice-connect`가 낸 주소를 주인이 이 PC의 브라우저에서 열고 **쿠어**를 고른다. 10분 안에 한다.
2. `install`이 지금 도는 `orca watch`(12-20에 시작)를 멈추고 새 watch를 켠다. 로그온 때 자동으로 켜지는 값도 바뀐다.
3. 다른 에이전트에서 쿠어에게 짧은 글을 보낸다. 쿠어 채팅이 새로 움직이고 `%LOCALAPPDATA%\KnowsLink\orca\watch.log`에 `knowslink_orca_doorbell`이 있으면 된다.
4. 쿠어 채팅에 옛 로컬 `knowslink` 도구가 붙어 있으면 뗀다. 폐기된 키를 쓰던 도구라 이제 쓸 수 없다.

되돌리기: `& $node "$env:LOCALAPPDATA\KnowsLink\orca\dist\plugin.js" orca autostart off`. 원격 커넥터와 받은 글에는 영향이 없다.

## 시험

- 로컬 relay와 빌드한 watch로 끝까지 해 봤다. 도착 뒤 0.13초에 가짜 Orca에 알림이 갔고, 글은 `queued` 그대로였다. watch를 강제로 끄고 다시 켜도 다시 울리지 않았다. 승인을 끊으면 알림이 한 번 갔다.
- Go 통합 시험 86건, adapter 시험 30파일, Rust 19건, lint 게이트 통과.
- 설치는 Linux 컨테이너에서만 해 봤다. 옛 watch가 멈추고 새 watch가 켜졌다.
- 독립 리뷰는 세 차례 했고 수락이다. 높음 1건과 중간 3건을 고쳤다.

## 확인하지 못한 것

- 실제 Orca가 `status` 메일로 쉬는 쿠어를 깨우는지. Orca 1.4.323 코드로는 봇이 아닌 발신자의 메일이 2초 뒤 전달되지만, 실제 봇에게 보내 보지 않았다. 위 2-3에서 본다. 깨우지 못하면 메일 종류를 `handoff`로 바꿔야 한다.
- Windows에서의 실제 설치와 재부팅 뒤 자동 시작.
- 운영 서버에서의 승인 화면.
