---
title: INGRESS-CLAUDE-ROUTINE-001 검증 보고
status: draft
updated: 2026-12-27
owner: dev
tasks: [INGRESS-CLAUDE-ROUTINE-001]
summary: claude.ai 예약 작업 등록 주소 셋을 공개 경로에 더하고 누락을 잡는 검사를 붙인다
---

# INGRESS-CLAUDE-ROUTINE-001 검증 기록 (dev)

## 바꾼 것

- `deploy/knowslink/tunnel/public-ingress.yml`: relay 규칙의 `routine-(set|remove)` 바로 뒤에 `|claude-routine-(set|switch|remove)` 한 조각만 더했다. HEAD 규칙에 이 조각을 넣은 문자열과 새 파일이 같음을 파이썬으로 대조했다(`True`).
- `scripts/check_public_ingress.py`: `internal/relay/*.go`(시험 파일 제외)의 `"POST /home…"` 등록을 모두 읽는다. 리터럴은 그대로, `"POST /home/"+path`는 바로 위 `for _, path := range []string{…} {`의 이름으로 펼친다. `{id}`는 `g_1`로 바꾼다. 다른 꼴은 `파일:줄`을 대며 실패한다. 펼친 경로마다 `/web/api`를 붙여 relay 규칙에 맞는지 본다. 차단 표본 셋(`claude-routine-x`, `claude-routine-set/x`, `routine-setx`)을 더했다. 기존 허용·차단 목록은 그대로다.
- `docs/operations.md`: 새 검사가 웹 경로 누락을 잡는다는 한 문장을 더했다.
- 적용 스크립트: `qa/ingress-claude-routine.sh` (sha256은 완료 보고에 적는다).

## 고치기 전 실패 (규칙 수정 전, 새 검사만 넣은 상태)

```
AssertionError: web paths the relay registers but the ingress blocks: ['/home/claude-routine-set', '/home/claude-routine-switch', '/home/claude-routine-remove']
```

빠진 경로는 이 셋뿐이다. 다른 `POST /home…` 등록은 모두 규칙에 맞았다.
읽지 못하는 등록 꼴(변수 슬라이스를 도는 `range paths`)을 넣으면 실패로 잡히는지도 따로 확인했다.

## 고친 뒤

- `python3 scripts/check_public_ingress.py` 통과.
- `bash deploy/knowslink/test_public_config.sh` 종료 코드 0. 중간의 `ERROR:` 줄은 이 시험이 일부러 만드는 실패 경우다.

## 적용 스크립트 시험 (운영 밖, 시험 도구는 커밋하지 않음)

`bash -n` 통과. 가짜 `docker`(ingress rule은 후보 파일의 path 정규식으로 계산), `curl`, `git`, `sleep`, `mkdir`과 임시 폴더로 돌렸다. 경로는 `KL_DIR`, `KL_STATE`, `KL_URL`로 바꿨고, 기본값은 운영 경로다.

| 경우 | 결과 |
|---|---|
| 정상 적용 | 후보 차이 2줄(path 한 줄), 경로 표 통과, 백업이 원본과 같음, 새 주소 셋 `401 application/json`, 없는 경로 404, 도착 알림 `2/2`, `INGRESS APPLIED`, rc=0, cloudflared 재시작 1회 |
| 그 뒤 revert 두 번 | 첫 번째는 원본으로 되돌리고 재시작, 두 번째는 `live already equals the backup`. live와 백업 모두 원본 |
| 공개 확인 실패(새 주소가 404) | 짧은 재시도 3회 뒤 자동 되돌리기, 되돌린 뒤 home 200·`/mcp` 401 확인, rc=1, live·백업 모두 원본 |
| 터널 미연결(등록 0) | 자동 되돌리기, rc=1, live·백업 모두 원본 |
| `check`만 | live·백업 변화 없음, 재시작 없음, rc=0 |
| SHA가 40자가 아님 | usage, rc=2 |

시험 중 고친 것: 윈도에서 파이썬이 개행을 CRLF로 바꿔 후보 차이가 32줄로 나왔다. `newline=""`로 원래 개행을 지킨다. 운영(리눅스)에는 영향이 없던 문제지만 차이 2줄 검사가 잘 막았다.

## 스스로 정한 선택

- 공개 홈 측정 간격을 지시의 0.5초가 아니라 1초로 했다. `docs/operations.md`에 초당 약 2회 호출이 1~2분 동안 429를 만들었다는 기록이 있고, 429가 나면 적용 뒤 공개 확인이 실패해 멀쩡한 적용을 되돌릴 수 있기 때문이다. 0.5초로 바꾸려면 스크립트의 `sleep 1` 한 곳을 바꾼다.
- 백업이 이미 있으면 live와 같을 때만 그대로 쓰고, 다르면 적용을 멈춘다. 백업은 임시 파일에 복사한 뒤 `mv`로 놓는다. revert는 백업을 쓰지 않는다.

## 못 한 것

- 실제 cloudflared의 `ingress validate`·`ingress rule`과 운영 공개 주소 호출은 운영에서만 된다(lead가 주인 승인 뒤 실행).
- 로그인 없는 `POST /web/api/home/claude-routine-*`가 401 JSON이라는 기대는 쿠어가 확인한 `routine-set`의 동작에 기댄다.

## 2차 수정: 도착 알림 조회 실패 (round 1)

- 적용 전: `BEFORE=$(streams) || die`로 바꾸고 백업·live 쓰기보다 앞에 두었다. 조회가 실패하면 아무것도 바꾸지 않고 멈춘다.
- 적용 뒤: `back_again`이 조회 결과를 먼저 받아 실패하면 1을 돌려준다(전에는 파이프 때문에 실패해도 `0/N` 같은 값이 나올 수 있었다). 반복문은 실패를 `unread`로 두고 5초 간격으로 90초까지 다시 읽는다. 끝까지 못 읽으면 WARNING을 찍고 되돌리지 않는다.
- 다른 동작은 그대로다. 스크립트 sha256 `a640cef31a67f7494c4674e94ced36aa8b23d441cf137aa3e7265cf946e0ebdb`.

1차 가짜 도구에 조회 실패 모드를 더해 돌렸다(시험 live는 이제 base `1c00a694` 규칙으로 만든다. HEAD 규칙에는 조각이 이미 들어 있기 때문이다).

| 경우 | 결과 |
|---|---|
| 정상 적용 + revert 두 번 | `arrival streams back: 2/2`, `INGRESS APPLIED`, rc=0, 재시작 1회. revert 뒤 live·백업 모두 원본 |
| 적용 전 조회 실패 | `ERROR: cannot read the arrival streams; nothing changed`, rc=1, live 원본, 백업 폴더 생성 안 됨, 재시작 0 |
| 적용 뒤 조회 실패 | `arrival streams back: unread`, `WARNING: could not read the arrival streams in 90 s; the ingress stays applied`, rc=0, live 적용 유지, 백업 원본 |

## 병합 뒤 lead 수정: 운영 `check`에서 나온 들여쓰기 차이

- 리뷰 수락 SHA `8493593a`의 스크립트로 운영에서 `check`를 돌리니 `the changed line is not the path line`으로 멈췄다. 운영은 바뀌지 않았다.
- 원인: `beta.sh`의 `render-public-config`가 규칙을 두 칸 더 들여쓰므로 live의 `path:` 앞은 네 칸이다. 점검은 두 칸만 받았다. 가짜 live를 레포 조각 그대로 만들어 시험에서 드러나지 않았다.
- 고침: 그 정규식 한 곳만 들여쓰기 수를 묻지 않게 바꿨다(`^[<>] +path: '`). 독립 리뷰 뒤의 변경이다.
- 두 번째 고침: 적용 뒤 확인(`new_once`)이 JSON 본문 없이 POST했다. 이미 열린 `routine-set`에 그렇게 부르면 401이 아니라 422라서, 맞게 적용해도 스스로 되돌렸을 것이다. `Content-Type: application/json`과 `{}`를 보내게 바꿨다. 가짜 `curl`이 401을 돌려줘 시험에서 드러나지 않았다. 이것도 독립 리뷰 뒤의 변경이다.
