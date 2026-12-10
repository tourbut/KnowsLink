---
title: SAR-FASTSHIP-001-OPS 검증 보고
status: review
updated: 2026-12-10
owner: ops
tasks: [SAR-FASTSHIP-001-OPS]
summary: 완료 보고에서 병합·플러그인 릴리스까지 걸리는 시간을 재고 중복·직렬 단계를 줄이기
---

# SAR-FASTSHIP-001-OPS 검증 보고

## 결과

- 가장 긴 단계는 **릴리스 준비 worker**(정상 9분, 0.1.10은 31.5분)와 **공개 대기**(약 7분)다. 병합은 fast-forward면 0.3~0.9분이고, main이 앞서 있어 재검사하면 최대 4.4분이었다(21시 뒤에는 0.5~1.6분).
- 바꾼 파일: `.fullops/docs/operations/plugin-release.md`(릴리스 한 번에 시험 1회). `Makefile`·`package_plugin.py`·lint 설정·workflow는 바꾸지 않았다.
- 결정 필요 1건(plugin-puller 확인 주기), fullops 확인 요청 1건.

## 전 측정 (2026-12-10 KST)

출처: `.git/fullops/archive.jsonl`(배정 시작·완료 수신·병합 시각), `.git/**/fullops/lint/result.json`, git 커밋·태그, Orca 메시지.

| 과제 | worker (배정→완료, 분) | 병합 (완료→병합, 분) | 병합 형태 |
|---|---|---|---|
| RSI-81 | 2.3 | 0.8 | fast-forward |
| RSI-83 | 5.8 | 0.8 | 잠금 파일만(형태 미확인) |
| RSI-84 | 6.9 | 0.5 | 병합 커밋 |
| RSI-86 | 4.9 | 1.6 | 병합 커밋(병합 lint 22.9초, 시험 skipped) |
| RSI-88 | 4.6 | 0.6 | fast-forward |
| RSI-56·57·58·60·63 (13~16시) | 6.9~12.5 | 2.8~4.0 | 병합 커밋(재검사) |
| RSI-71 | 36.3 | 9.8 | 병합 lint 284초 시험 flake 실패 뒤 재시도 |

- worker lint는 worker 시간 안에 있다. 마지막 기록: ops 85.9초(lint 21.9 + test 63.7), rsi 145초, dev(12-04) 281초.
- `fullops done`과 push는 따로 남는 시각이 없어 각각 worker·병합 시간에 포함했다.

릴리스 0.1.10:

| 단계 | 시각 | 분 |
|---|---|---|
| 마지막 기능 병합(RSI-71) → 준비 과제 배정 | 19:35:26 → 19:36:29 | 1.1 |
| 준비 worker(배정→완료). 그 안의 `fullops lint`·done 약 4.6분 | 19:36:29 → 20:07:57 | 31.5 |
| 준비 과제 병합 | → 20:11:23 | 3.4 |
| 5.2 확인·태그·GitHub 릴리스 | → 20:11:59 | 0.6 |
| 공개 대기·5.3 확인·게시 기록 커밋 | → 20:18:55 | 6.9 |
| 합계 | 19:35 → 20:19 | 43.5 |

31.5분은 보통이 아니다. 같은 날 준비 worker는 0.1.6 7.9분, 0.1.7 7.2분, 0.1.8 9.1분이었다. 0.1.10은 fullops 실행본 시작 멈춤(19:17 보고, 19:57 적용 알림) 구간과 겹친다(원인은 추정). 배정→공개는 0.1.6 18.6분, 0.1.7 11.3분, 0.1.8 20.2분, 0.1.10 42분이다.

## 고른 안 (효과 큰 순)

1. **릴리스 준비의 중복 시험 제거(적용).** 전: 3절 `npm ci`·`check`·`test` → lint 게이트(같은 시험) → 병합. 후: 2절에서 바로 커밋 → 3절은 `npm ci`·`build`만 → 5.1 뒤 `fullops lint` 1회. 지킨 것: `make lint`의 `npm run check`, `make test`의 `npm test`·`test_get_registered.py`가 3절 검사를 모두 포함하고, `--verify`·재현 빌드·`RECORD-OK`·`PUBLIC-OK`는 그대로다. 커밋 뒤에 만들므로 커밋 전 산출물을 다시 만들어 대조하던 일도 없다.
2. **plugin-puller 확인 주기 600초 → 120초(결정 필요, 미적용).** 공개 대기 평균 약 5분·최대 10분이 평균 1분·최대 2분이 된다. 할 일 없는 주기는 GitHub API 1회라 시간당 30회로 무인증 한도 60회 안이다. 지킨 것: 해시·태그·설치기 고정값 검사는 그대로다. `deploy/knowslink/compose.ops.yaml`의 `--loop "600"`을 바꾸고 운영 배포해야 하므로 이번 승인 범위 밖이다(주인 승인). 되돌리기: 600으로 재배포.
3. **병합 때 lint 재실행 생략(이미 있음, 레포 변경 없음).** 실행본 2.9.17은 병합 트리가 worker 통과 기록과 같으면 재사용하고, 다르면 한 번 돌린다. worker가 최신 main에서 시작해 fast-forward면 0.3~0.9분이다.

고르지 않은 것: 바뀐 경로만 시험(`Makefile`). 그룹이 이미 `-j`로 함께 돌아 시간은 가장 긴 `test-adapters`(63초)가 정한다. adapters를 안 바꾼 과제에서 1분 안팎을 아끼지만 검사 축소라 권하지 않는다. `package_plugin.py`는 `--release` 두 번이 4초, `--verify`가 52초(대부분 묶음 5개의 MCP 시험)라 바꾸지 않았다.

## fullops 요청

- 병합 트리가 worker 통과 트리와 `.fullops/` 기록에서만 다를 때도 재사용하는지 확인해 달라. 하지 않으면 그렇게 해 달라. 근거: 오후의 RSI-57·60은 worker와 병합 결과가 `.fullops/` 파일만 달랐는데 병합에 4.0·2.9분이 걸렸다(당시 실행본은 2.9.17 이전이라 지금 동작은 미확인). 예상 효과: 병합당 lint+test 1.5분(부하 때 4~5분). 조건: `.fullops/config/lint.json`이 바뀌면 재사용하지 않는다.

## 후 측정

새 절차 2~5.1을 임시 브랜치에서 판 `0.1.99`로 한 번 돌렸다(push·게시 없음, 브랜치 삭제). 다른 worker의 시험이 함께 도는 부하 상태였다.

| 단계 | 초 |
|---|---|
| 판 올림 커밋 | 2 |
| `npm ci`·`build` | 41 |
| `package_plugin.py --verify` | 52 |
| `--release` 두 번·재현 대조 | 4 |
| `claude plugin validate` | 13 |
| 해시 커밋 + `fullops lint`(lint 141.6 + test 104) | 256 |
| 합계 | 369 (6.2분) |

| 릴리스 준비의 기계 시간 | 전 | 후 |
|---|---|---|
| 같은 부하 | 약 10.2분(계산값: 후 369초 + 없앤 3절 244초) | 6.2분(실측) |
| 부하 없음 추정 | 없앤 분량 약 1.3분(`test-adapters` 63초 + check + autosetup) | — |

- 없앤 3절을 같은 트리에서 따로 재니 244초였고 `dist/orca.test.js`가 `PrivateFolderError`로 실패했다. 직전 lint 게이트의 같은 시험은 통과했다. 부하 flake로 보지만 원인은 확인하지 않았다.
- 부하 없는 그룹별 실측: lint 23초, test-go 2초(캐시), test-adapters 63초, test-shell-guard 37초, test-autosetup 4초, test-plugin-puller 11초.
- 병합과 공개 대기는 바꾸지 않아 전후가 같다.
- 실제 릴리스 전체(배정→공개)의 후 시간은 다음 릴리스에서 재야 한다.

## 선택과 되돌리기

- 릴리스 준비를 별도 과제에서 lead 직접 실행으로 옮기지 않았다. 역할 규칙 변경이고, 얻는 것은 배정 약 1분과 병합 1회다.
- 문서 변경 되돌리기: `git revert 48c11ded`.
