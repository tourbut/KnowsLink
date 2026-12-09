---
title: FullOps 2.7.0 업데이트 기록
status: approved
updated: 2026-12-09
owner: coor
tasks: [FULLOPS-UPDATE-2.7.0]
summary: 레포 적용 2.5.0에서 2.7.0으로 올리고 RSI 모드를 기본값 브레이크로 켠 기록
---

# FullOps 2.7.0 업데이트 (2026-12-09)

- 지시: 쿠어(채팅 eb5565d9) 경유, 기본 체크아웃(main)에서 적용. 고정 위치 실행본 2.7.0, 모든 호스트(claude·codex·agy·grok) 설치. 레포 `applied_version` 2.5.0.

## 릴리스별 판정

| 릴리스 | 내용 | 판정 | 근거·변경 |
|---|---|---|---|
| 2.6.0 | RSI 모드(`fullops rsi`, `[rsi]` 브레이크, 스킬 `fullops-rsi`) | 적용 | 쿠어 지시로 이 레포만 켠다. `[rsi] enabled = true`, 나머지는 기본값 |
| 2.7.0 | RSI 판정·범위 검사 수정(B1~B9), 드리밍, 레저 해시 사슬 | 해당 없음 | 레포 파일 변경 없음. 2.6.0 레저 없음(이번에 처음 켬) |
| 2.7.0 | hook 규칙 T-17·T-18, archive 줄 `failed` 필드 | 해당 없음 | 레포 파일 변경 없음 |

## 남은 것

- rsi 워크트리(분리 HEAD)와 Orca 자동화는 쿠어가 만든다. 사전 검사는 `%USERPROFILE%\.fullops\bin\fullops.exe rsi gate`.
- 레저는 PC 로컬이다. RSI는 이 PC에서만 돌린다.

## 검증

- `fullops upgrade --verify` 필수 적용 0, `applied_version` 2.7.0.
- `[decision] relay`는 바꾸지 않음.
