---
title: FullOps 2.7.1 업데이트 기록
status: approved
updated: 2026-12-09
owner: coor
tasks: [FULLOPS-UPDATE-2.7.1]
summary: "레포 적용 2.7.0에서 2.7.1로 올리고 [rsi] lead 주소와 지시서 양식 사본을 맞춘 기록"
---

# FullOps 2.7.1 업데이트 (2026-12-09)

- 지시: 쿠어 경유 RSI 세션(eb5565d9) handoff `msg_b123591bd766`. lead 워크트리(`fullops/coor`)에서 적용 뒤 main 병합.
- 갱신 전: 고정 위치 실행본 2.7.1(설치 완료), 이 세션 플러그인 실행본 2.7.0, 레포 `applied_version` 2.7.0. 대상 2.7.1.

## 릴리스별 판정

| 릴리스 | 내용 | 판정 | 근거·변경 |
|---|---|---|---|
| 2.7.1 | `[rsi] lead` 넘길 주소 | 적용 | `fullops.toml` `[rsi] lead = "term_954533e4-…"`(lead 세션 터미널) |
| 2.7.1 | 주소 없을 때 `no_lead`·gate 종료 2 | 해당 없음 | 실행본 동작. 위 주소로 해소 |
| 2.7.1 | `upstream` 제안 종류 | 해당 없음 | 레저 동작. RSI-1(양식 사본)이 이 경우였고 dropped로 닫힘 |
| 2.7.1 | 관찰값 신호 수 표시 | 해당 없음 | 실행본 동작 |
| 2.7.1 | 지시서 양식 `fullops doc stamp` 줄 | 적용 | `.fullops/templates/handover.md` 본문을 2.7.1 자산으로 교체, 레포 front matter 유지(`tasks`에 이 키 추가) |

## 검증

- `fullops upgrade --verify` 필수 적용 0, `applied_version` 2.7.1.
- `fullops lint` 통과, `fullops rsi gate` 결과는 병합 뒤 확인.

## 남은 것

- 이 lead 세션은 2.7.0 플러그인으로 떠 있다. 새 세션이나 `/reload-plugins` 전까지 PATH의 `fullops`는 2.7.0이라 고정 위치 실행본을 전체 경로로 쓴다.
