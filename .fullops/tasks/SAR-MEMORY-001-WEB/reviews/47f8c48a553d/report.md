# SAR-MEMORY-001-WEB 리뷰 보고

- base: 8d441dbfe0809bb25a50c0d25a02766c566e114b
- head: 47f8c48a553d3f2d643a7c66ae217e6d855c717f
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-fe0316be

## 리뷰 초점(lead, D134 쿠어 지시)

- 권한: `/web/api/home/memory`·`/delete`·`/clear`가 세션 owner만 쓰는지, 남의 agent·ID, 철회된 에이전트, 5분 재확인, 출처 검사.
- ingress: `public-ingress.yml` 정규식이 세 경로만 더 열고 다른 경로를 열지 않는지, 검사 스크립트의 허용·거부 시험.
- 출력 이스케이프: 메모리 본문·에이전트 이름이 React와 서버 렌더 화면에서 글자로만 보이는지.
- 정책 문구(1회차): 백업 문장이 `prune-backups.sh`(가장 최근 1개 남김)와 맞는지.

## 요약

**accept. high 0, medium 0, low 3.** 권한·ingress·출력 이스케이프·백업 문구에서 병합을 막을 결함은 없다.

| 초점 | 확인한 것 | 판정 |
|---|---|---|
| 권한 | owner는 세션 회원에서만 나온다(`memorySession`). 요청은 agent와 메모리 ID만 받고 모든 SQL에 owner 조건이 걸린다. 남의 agent와 모르는 agent는 같은 답이다. 남의 ID 삭제는 거절되고, 남의 agent 전체 삭제는 아무것도 지우지 않는다. 두 지우기 모두 DB 작업 전에 5분 재확인을 본다. 출처 검사는 기존 공통 경로를 그대로 탄다. 철회됐거나 relay 상태에서 사라진 에이전트의 메모리도 보이고 지워진다 | 통과, low 1 |
| ingress | 정규식에 더한 것은 `/web/api/home/` 묶음의 `memory(/delete\|/clear)?` 하나다. 새로 열리는 경로는 정확히 세 개다. 검사 스크립트가 세 경로 허용과 `/web/api/home/memory/x` 거부를 단언한다. HTML `/home/memory*`는 기존 `/home(/.*)?`로 이미 열려 있다 | 통과 |
| 이스케이프 | 서버 화면은 `html/template`이다. 본문·에이전트 이름·검색어에 `<img onerror>`를 넣어 그려 보니 모두 글자와 URL 인코딩으로 나왔다. React는 텍스트 노드로만 넣고 `dangerouslySetInnerHTML`이 없다 | 통과 |
| 백업 문구 | 정책 한·영 문장이 `prune-backups.sh`(14일 넘은 dump 삭제, 가장 최근 1개는 유지)와 맞다. 약관은 기간을 개인정보처리방침으로 넘긴다. 열쇠 폐기·계정 삭제 안내도 같은 뜻이다 | 통과, low 1 |

## 발견 사항

1. **low** `.fullops/docs/design-docs/interface-design.md:43` — 남의 메모리 삭제의 코드를 `memory_not_found`로 적었지만 `/web/api`는 `invalid_input`을 준다. 동작과 화면 문구는 맞다.
2. **low** `internal/relay/i18n_test.go:247` — 영어 화면 시험의 자료에 메모리 행이 없어 지우기·철회·못 여는 행의 문구를 확인하지 못한다. 지금 빠진 번역은 없다.
3. **low** `.fullops/docs/design-docs/database-design.md:26` — 옛 "14일까지" 문장이 남아 새 문구와 어긋난다. 이 변경이 만든 줄이 아니며 작성자가 범위 밖으로 남겼다.

## 검증

- 직접 돌린 것(head 47f8c48a):
  - 격리 Postgres 17·Redis 8에서 `go test -tags integration ./internal/relay -run 'TestMemory|TestWebAPI'`: 8건 통과. 컨테이너는 지웠다.
  - 정책·영어 화면·웹 사전·웹 API 단위 시험, `go vet -tags integration`, `scripts/check_public_ingress.py`: 통과.
  - web 워크트리(같은 SHA)에서 `node --test test/*.test.js`: 19건 통과.
  - 이스케이프와 영어 화면은 사본을 고치지 않고 `go test -overlay`로 확인했다.
- `lint.json`: ERROR 0, WARNING 7(SIZE). SIZE-002(829줄)는 새 화면 하나에 서버·React·롤백용 템플릿·시험·정책 네 문서가 묶인 크기라 나눌 필요가 없다.
- 돌리지 않은 것: 전체 통합 시험, 브라우저 실행(작성자 캡처도 열지 않음), 운영 서버의 백업 정리 cron 확인.

## 배포 전에 남은 일

작성자 QA 보고의 '배포 승인 때 정할 것'이 그대로 남아 있다.

- 정책 시행일(`policyEffective`)과 사전 고지
- 운영 tunnel에 새 ingress 적용
- 백업 정리 cron 확인

## 결론

accept
