---
title: INBOX-STORE-RACE-001-DEV 검증 보고
status: draft
updated: 2026-12-31
owner: dev
tasks: [INBOX-STORE-RACE-001-DEV]
summary: "같은 메시지를 한 프로세스에서 동시에 저장하면 첫 쓰기 하나를 함께 기다려, 받기가 실패하지 않고 글이 한 번만 보인다"
---

# INBOX-STORE-RACE-001-DEV 검증 보고

## 고침

`Inbox.store`(adapters/src/inbox.ts)가 진행 중인 저장을 파일 경로로 모듈 전체 `Map`에 둔다. 부르는 곳마다 `Inbox.open`을 따로 하므로(mcp-text, mcp-receive, codex-session, orca, text) 인스턴스가 아니라 모듈에 둔다. 같은 id의 두 번째 저장은 새로 쓰지 않고 첫 쓰기를 기다린다.

- 첫 쓰기가 성공하면 기다린 쪽은 `false`다(알림 한 번, 늦은 rename이 꺼낸 `.json`을 되살리지 않음).
- 첫 쓰기가 실패하면 기다린 쪽도 같은 오류로 던진다(ACK 안 함). 끝나면 `Map`에서 지우므로 다음 저장은 새로 쓴다.
- 다른 id는 서로 기다리지 않는다. 파일 형식, tmp 이름, `.read`·`.wake`·prune은 그대로다.

## 시험(`inbox-retry.test.ts`에 더함)

rename을 붙잡는 장치로 첫 저장을 쓰기 중간에 세우고 순서를 정해 재현한다(시간 기다림 없음).

1. 같은 id 세 번 동시 저장: 던지지 않고 `[true, false, false]`.
2. 그 사이와 뒤의 `take()` 세 번: 글은 한 번만 나오고, 다시 저장하면 `false`.
3. 첫 쓰기 rename `EPERM`: 기다린 쪽도 `EPERM`으로 거절, 그다음 저장은 `true`.
4. 붙잡힌 id가 있어도 다른 id 저장은 바로 `true`.

| 조건 | 결과 |
|---|---|
| 고치기 전 `inbox.ts` | 실패: `EEXIST … <id>.json.45004.tmp` (`before-fix.log`) |
| 고친 뒤, `inbox-retry`·`inbox-files`·`inbox` 20번 되풀이 | 실패 0 (`after-fix-20x.log`) |
| `connect-simple.test`, `python3 scripts/make.py lint` | 통과 |

기록: `D:/workspace/KnowsLink/.devtools/inbox-store-race/`.

## 남긴 것

- 007의 `autoStarted` 줄 세우기는 그대로 둔다. 저장 경합은 이제 `store`가 막지만, 그 줄은 같은 메시지를 relay에서 두 번 lease하는 것을 막으므로 여전히 쓸모 있다.
- 다른 프로세스끼리는 고치지 않았다. tmp 이름에 pid가 달라 던지지는 않지만, relay lease가 만료돼 두 프로세스가 같은 글을 거의 함께 받으면 둘 다 `true`(알림 두 번)일 수 있고, 한쪽이 `take()`한 뒤 다른 쪽의 늦은 rename이 `.json`을 되살릴 수 있다. 막으려면 `.json` 생성을 파일 시스템 수준의 독점(예: hard link + `.read` 재확인)으로 바꿔야 하고 그래도 틈이 남아 작은 변경이 아니다. lease가 겹쳐야만 생기므로 드물다.
