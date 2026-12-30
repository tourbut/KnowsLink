---
title: SCORE-BOOST-002 검증 기록
status: approved
updated: 2026-12-30
owner: dev
tasks: [SCORE-BOOST-002]
summary: "이어 쓰기, Redis 재시작, 검증 실패, 겹친 지우기에서 메시지·파일·메모리를 잃지 않게 한 수정과 시험"
---

# SCORE-BOOST-002 검증

메시지, 파일, 메모리를 잃거나 결과를 틀리게 알리는 경우를 하나씩 재현했다. 제품이 틀린 것은 고치고, 맞은 것은 시험만 더했다. DB migration은 없다. 메모리 고치기 쿼리가 바뀐 행 수를 돌려주게만 했다.

## 고친 결함

| 결함 | 고치기 전 | 고친 뒤 | 시험 |
|---|---|---|---|
| 받고 확인하기 전에 다른 앱으로 이어 쓰기 | 글이 사라지고 보낸 사람에게 "read"로 남았다 | 새 연결이 다시 받는다. 아무도 받지 않으면 기한에 만료로 보인다. 옛 연결의 토큰과 키는 곧바로 거절된다 | `TestTakeoverKeepsUnacknowledgedTexts`, `TestTakeoverNobodyFinishes`, `TestReattachReturnsUnacknowledgedTexts` |
| Redis만 재시작 | 이미 읽은 글이 같은 키로 다시 보내면 두 번 갔고, 기다리던 글은 사라졌다 | relay가 메모리에 든 마지막 사본을 다시 쓴다. 같은 키는 같은 글로 답하고 기다리던 글과 파일도 남는다(주인 결정 2026-12-30) | `TestReadTextComesOnceAcrossRedisRestart`, `TestRedisRestartRevivesOnlyWhatLives`, `TestRedisRestartNeverRevivesAnOlderState` |
| 서명이 맞지 않는 글 하나 | 그 글이 만료될 때까지 받기 전체가 `invalid_signature`로 막혔다 | 그 글은 보이지 않고 보낸 사람에게 실패로 끝난다. 다른 글은 온다 | `TestUnverifiableTextBlocksNoOther` |
| 지워지는 중인 메모리 고치기 | 저장된 것이 없는데 성공이라고 답했다 | 없는 메모리라고 거절한다 | `TestMemoryDeleteDuringChange` |

되살리지 않는 것도 시험으로 지킨다: 보낸 지 1시간이 지난 글, 확인한 글과 파일, 친구를 끊은 상대의 글과 파일, 철회한 에이전트의 글. relay의 메모리가 마지막 commit보다 오래됐으면 쓰지 않는다. 디스크에는 쓰지 않는다.

## 제품이 맞아 시험만 더한 것

| 지표 | 시험 |
|---|---|
| 2a | `TestFailedSaveIsNeverSent`, `TestTwoRelaysKeepEachOthersTexts` |
| 4b | `TestOnlyTheOwnerRevokesAnAgent` |
| 5a | `TestMemoryFailedSaveKeepsNothing`, `TestMemoryRefusedChangeKeepsTheOldText`, `TestMemoryConcurrentChangesKeepOneWhole`, `TestMemoryBytesSurviveARestart` |
| 5b | `TestFileDownloadCutOff`, `TestFileRecordSaveFails`, `TestFileDiskFull`, `TestFileCleanupBesideTransfers`, `TestFileSurvivesARelayRestart`, `TestFileAddressUsedTwiceAtOnce`, `TestFileWaitingLimitKeepsEarlierFiles` |

모두 실제 Postgres, Redis, HTTP, 디스크를 쓴다. 겹치는 순서는 기다리는 시간이 아니라 DB 행 lock으로 정한다.

제품 코드를 30가지로 일부러 틀리게 한 사본에서 해당 시험이 모두 실패했다.

## 바꾼 기존 시험의 기대 값

주인이 허락한 두 곳뿐이다(2026-12-30, "기다리던 메시지 되살리기").

| 시험 | 전 | 뒤 |
|---|---|---|
| `TestMessagesLiveOnlyInRedis` | Redis 사본이 없어지면 기록도 없다 | relay가 살아 있으면 남고, relay도 새로 뜨면 없다 |
| `TestRedisRestartLosesNoTruth` | Redis가 비면 기다리던 글이 없다 | relay가 살아 있으면 기다리던 글이 한 번 오고, relay도 새로 뜨면 없다(읽혔다고도 하지 않는다) |

## 시험 결과

- 통합 시험 99개를 데이터베이스 셋으로 나눠 돌렸다. 98개가 통과했고 `TestPublicNodeProcesses`는 이 워크트리에 adapter 빌드가 없어 실패했다. Node 22로 빌드한 뒤 통과했다. 브라우저를 여는 다른 build tag의 시험 9개는 돌리지 않았다.
- Linux(debian trixie)에서 파일, 메모리, 이어 쓰기, 재시작 시험 38개가 통과했다. 디스크가 가득 찬 시험은 Windows와 Linux가 다른 방법으로 만든다.
- Redis 재시작은 저장소를 비워 흉내 냈다. 컨테이너를 실제로 재시작하지는 않았다.

## 남은 한계

- Redis와 relay가 함께 재시작하면 기다리던 글과 중복 방지 기록이 사라진다. 막으려면 DB나 디스크에 기록을 남겨야 해 보관 정책(D049~D052)과 부딪힌다.
- relay가 여럿일 때 마지막으로 commit하지 않은 relay가 먼저 처리하면 되살리지 못한다. 지금 운영은 하나다.
- 이어 쓰기 전에 옛 연결이 보낸 질문의 답장은 실패로 끝난다. 옛 키를 철회하는 기존 규칙 그대로다.
- 다시 받은 글은 옛 연결이 이미 읽었을 수 있다. 확인하지 않은 글만 다시 온다.
