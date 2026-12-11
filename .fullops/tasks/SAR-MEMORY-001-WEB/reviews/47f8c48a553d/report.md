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

## 발견 사항

## 결론
