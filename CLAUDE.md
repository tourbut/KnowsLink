

## Windows 셸 안전

삭제·이동 정리는 [AGENTS.md](AGENTS.md)의 `Windows 파일 작업 안전` 절을 따른다. `.claude/settings.json`의 `scripts/shell_guard.py` hook이 교차 셸 삭제와 검증되지 않은 재귀 삭제를 실행 전에 거부한다.
도구·임시 산출물·검증 로그 위치는 [AGENTS.md](AGENTS.md)의 `작업 파일 위치` 절을 따른다(레포 밖 생성 금지).

<!-- fullops:start -->
## FullOps

문서 지도: `.fullops/guide/FULLOPS.md`

- 세션을 시작하면 `fullops status`부터 실행한다. Claude Code가 아니면 `~/.fullops/bin/fullops`를 부른다.
- 기본 브랜치(dev 모드는 주 담당 브랜치)는 lead, `fullops/<역할>` 브랜치나 Orca 배정(preamble)을 받은 세션은 worker다.
- 현재 과제는 인박스 `.fullops/inbox/to_<역할>.md` 하나다. `fullops task new`로만 만들고, 다음 과제는 `.fullops/PLANS.md`에 대기로 둔다.
- 코드를 바꾸면 커밋하고 `fullops lint --from <기준>`을 통과시킨다(없으면 종료가 막힌다).
- 과제가 끝나면 `fullops done --lint`가 출력한 본문으로 preamble의 `worker_done`을 한 번 보낸다.
- 배정은 `fullops dispatch`, 완료 보고의 병합은 `fullops merge`로만 한다.
- lead는 사용자에게 질문 카드로만 묻고 추천안을 1번에 `(추천)`으로 둔다. 답은 `fullops decision answer <ID>`로 적는다. 카드 도구가 없으면 묻기 전에 `fullops decision add`로 적는다.
- 막히면 `fullops why`.
<!-- fullops:end -->
