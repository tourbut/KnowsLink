---
title: RSI-85 검증 보고
status: review
updated: 2026-12-10
owner: web
tasks: [RSI-85]
summary: mcp 크레이트의 serde_json을 1.0.157로 올려 RUSTSEC 공지 3건 닫기
---

# RSI-85 검증 보고

## 변경

- `mcp/Cargo.toml`: `serde_json` 요구 판 `1.0.154` → `1.0.157`, features(`raw_value`) 그대로.
- `mcp/Cargo.lock`: `cargo update -p serde_json --precise 1.0.157`로 serde_json 항목만(version·checksum 2줄). 끌려온 다른 의존 변경 없음.
- `git diff --stat`: `mcp/Cargo.lock | 4 ++--`, `mcp/Cargo.toml | 2 +-`.

## 취약점 확인

`cargo audit`이 설치돼 있지 않아 OSV querybatch(`https://api.osv.dev/v1/querybatch`, Cargo.lock의 registry 패키지 84개 전체, ecosystem `crates.io`)로 확인했다. 스크립트는 세션 스크래치(레포 밖, 커밋 안 함): Cargo.lock을 `tomllib`로 읽어 이름·판을 한 번에 보낸다.

- 전: `packages=84 affected=1` — `serde_json 1.0.154 ['RUSTSEC-2026-0649', 'RUSTSEC-2026-0650', 'RUSTSEC-2026-0659']`
- 후: `packages=84 affected=0`

## 시험 (toolchain 1.99.1, `mcp/`)

- `cargo test`: `test result: ok. 17 passed; 0 failed`.
- `cargo clippy --all-targets`: Finished, 경고 7건. 레포 lint·CI에는 clippy 단계와 정해진 플래그가 없다.
- 경고 7건은 기존 것: base 잠금(1.0.154)으로 되돌려 같은 명령을 돌려도 같은 7건(`src/shell.rs` 5건, `src/json.rs` 2건 — collapsible if, 큰 Err 변형, 슬라이스 뒤 `as_bytes`). `-D warnings`로는 이 7건 때문에 실패한다. 코드 변경은 승인 범위 밖이라 고치지 않았다.
- 로컬 toolchain에 clippy 구성 요소가 없어 `rustup component add clippy`로 설치했다(레포 무변경).

## 못 한 것

- 운영 MCP 서버 반영(범위 밖, 병합 뒤 lead 결정).
- clippy 경고 7건 정리는 후속 과제 후보.
