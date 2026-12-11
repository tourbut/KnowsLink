# SAR-MEMORY-001-DEV 리뷰 보고

- base: fe1548268549037e879c4283ffa8679f1e3687d1
- head: 226a485ec81c0fb6a42049f8676ee1cd351ccdd6
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-821b8436

## 리뷰 초점(lead, D133 쿠어 지시)

- 봉인: 유저 데이터 열쇠 감싸기·AAD(owner·agent·ID·종류)·열쇠 번호와 `sealed:v1:` 호환·재봉인·열쇠 행 삭제.
- 유저 간 권한: scope user/agent, 같은 owner 다른 에이전트, 다른 owner, 철회 에이전트, 웹용 함수의 세션 owner 확인.
- SQL: 모든 쿼리의 owner 조건, 상한 검사의 동시성, migration·인덱스.

## 요약

## 발견 사항

## 결론
