---
title: FullOps 2.4.1 적용
status: draft
updated: 2026-12-02
owner: coor
summary: fullops 2.4.1 적용 기록
---

# FullOps 2.4.1 적용

- 갱신 전: 레포 적용 2.4.0, 실행본 2.4.1(고정 위치 `~/.fullops/bin/fullops.exe`, 쿠어가 설치). lead 세션 PATH의 플러그인 실행본은 아직 2.4.0이다.
- 대상: 2.4.1 (PR #79, doc stamp·lint 문서 검사 결함 수정).

## 판정

| 항목 | 판정 | 근거 |
|---|---|---|
| #78 stamp가 못 읽는 front matter 줄 보존 | 적용(실행본만) | 레포 변경 없음 |
| #77 DOC-002·003이 lint.json exclude를 따름 | 적용(실행본만) | 레포 변경 없음 |
| #56 init 안내 문서 front matter 면제 | 적용(실행본만) | 레포 변경 없음 |
| 필수 적용 검사 | 없음 | `fullops upgrade` 출력 |

## 바꾼 파일

`.fullops/fullops.toml`의 `applied_version`(upgrade --verify), 이 기록. `[decision] relay`는 그대로다.

## 검증

`fullops upgrade --verify` 종료 0, `fullops lint` 통과.

## 보류

lead 세션 PATH가 2.4.0 플러그인을 가리킨다. 사람이 `/reload-plugins`나 새 세션으로 바꾼다. 그전까지 lead는 고정 위치 실행본을 쓴다.
