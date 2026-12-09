---
title: SAR-PLUGIN-RELEASE-DOC-001-OPS 검증 보고
status: draft
updated: 2026-12-10
owner: ops
tasks: [SAR-PLUGIN-RELEASE-DOC-001-OPS]
summary: 플러그인(로컬 adapter 설치 묶음) 릴리스 절차를 문서 하나로 정본화(운영 배포 제외)
---

# SAR-PLUGIN-RELEASE-DOC-001-OPS 검증 보고

브랜치 `fullops/ops`, 기준 `fe183523`. 정본: [plugin-release.md](../../../docs/operations/plugin-release.md), [운영자설명서](../../../docs/operations/ops-guide.md)에 링크 한 줄. 게시·서버 접속·운영 배포는 하지 않았다.

## 로컬 따라 하기 (2026-12-10, 판 0.1.4 그대로, Node v22.22.2)

```text
all 14 test files passed / OK (Core 7.7.0)
--verify: extracted standalone MCP test exit=0 5줄, preparation/private-folder boundaries PASS 3줄
--release 두 번: REPRODUCIBLE, 설치기 CR 0, $Version·VERSION = 0.1.4, claude plugin validate 2건 통과(경고)
sha256 5개가 게시된 0.1.4(SAR-RELEASE-014-OPS 표)와 모두 같음: 82ce1e7b ps1, 83992f0b claude, ef84ade5 codex, 43388109 sh, fe07a22d tar.gz
```

- 버전 치환 정규식은 파일을 바꾸지 않고 확인했다(`0.1.4` 잔여 0). `\b`를 쓰면 `0.1.4가`처럼 조사 붙은 곳이 남아 뺐다.
- 못 한 것: 문서 2절 `git tag`·공개 `curl`, 5절(게시 스크립트 복사·`ssh`/`scp`·게시), 5.4 공개 확인(같은 비교 형식만 로컬 파일로 확인), 6절 태그·`fullops rsi release`. 실제 첫 릴리스에서 검증된다.
- 정리: 이 작업이 만든 `.fullops/local/plugin-release/`만 지웠다. `build/`·`adapters/dist`는 전부터 있던 빌드 산출물이며 다시 만들어졌다.

## 스스로 정한 선택 (되돌리려면 문서의 해당 절 수정)

- 게시 대상은 relay 서버 `install/<판>/` 하나. 마켓플레이스·GitHub release는 이전에 쓴 적이 없어 넣지 않았다.
- 태그 `plugin-v<판>`을 새로 정했다(기존 태그 없음). `fullops rsi release --tag`에 쓴다.
- 외부 게시는 `autonomy = "agent"`여도 사람 승인(5.2). 자동 게시를 원하면 0절·5.2를 바꾼다.
- 게시 스크립트는 판마다 이전 것을 복사해 고치는 기존 방식을 유지했다. 판 번호·해시를 인자로 받는 공용 스크립트는 스크립트 변경이라 범위 밖이며, 자동 진행의 가장 큰 오류 지점이므로 후속 후보다.
