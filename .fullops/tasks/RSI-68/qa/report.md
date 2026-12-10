---
title: RSI-68 검증 보고
status: draft
updated: 2026-12-10
owner: ops
tasks: [RSI-68]
summary: plugin-release.md 5.2에 릴리스 노트 작성 규칙과 명령 더하기
---

# RSI-68 검증 보고

## 변경

- `.fullops/docs/operations/plugin-release.md` 5.2: `--notes` 고정 문구를 `--notes-file "$OUT/notes.md"`로 바꾸고, 담긴 항목 명령·노트 형식·넣지 않을 것·"항목이 없으면 릴리스하지 않는다"를 더했다. 코드 블록을 항목 확인·노트 작성·태그와 게시 셋으로 나눴다(한 번에 붙여 넣어 틀 문구가 게시되지 않게). 순증 18줄(대부분 명령).

## 0.1.8 노트 실제 작성 (게시 안 함)

항목 명령 출력(`OLD=0.1.7`, `SHA`=`plugin-v0.1.8` 커밋 `f2da7aa2`):

```
RSI-60 summary: 플러그인 버전 표기 8곳이 어긋나면 실패하는 대조 시험 더하기
RSI-63 summary: adapters README 송신 실패 안내를 NEXT_BY_CODE와 맞추고 대조 시험 더하기
RSI-64 summary: watch 잠금 pid가 다른 폴더의 watch면 살아 있다고 보지 않기
```

RSI-60은 시험만 바뀌어 뺐다. 만든 `notes.md`(`.fullops/local/`, 커밋 안 함):

```
KnowsLink plugin 0.1.8

- README의 송신 실패 안내가 실제 도구가 알려 주는 다음 행동과 같아지고, relay에 닿지 못할 때의 안내가 더해졌습니다. (RSI-63)
- 다른 폴더의 watch가 잠금 pid를 쓰고 있어도 이 폴더의 watch가 켜집니다. (RSI-64)

설치 안내: docs/hosts.md
```

## 검증

- 5.2의 항목 명령과 노트 작성 명령을 위 값으로 실행했다. 5.2의 bash 블록은 `bash -n` 통과, `gh release create --help`에 `--notes-file`이 있다.
- 확인 못 한 것: `git tag`·`gh release create`는 실행하지 않았다(외부 게시, 범위 밖).

## 스스로 정한 선택

- 항목 명령에 5.2의 기존 `git diff`와 같은 묶음 경로 필터를 걸었다(필터가 없으면 web·배정 커밋의 과제까지 나온다). 되돌리기: `--` 뒤 경로를 지운다.
- "보고 제목"은 `title`이 `<KEY> 검증 보고`뿐이라 `summary` 줄을 출력한다. 되돌리기: `grep` 패턴을 `^title:`로.
