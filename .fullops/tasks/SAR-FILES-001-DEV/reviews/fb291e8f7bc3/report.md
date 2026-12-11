# SAR-FILES-001-DEV 리뷰 보고

- base: 96134ae34e5620565e6bd495e0eef03f69f9635e
- head: fb291e8f7bc3d6b5ec756d468b7f8abbd32c95d2
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-94cdbb47

## 리뷰 초점(lead, D135 쿠어 지시)

- 주소 토큰: 올리기·받기 주소의 서명·기한·1회 사용·크기 고정, 위조·재사용·교체·HEAD, 공개 ingress 두 줄이 그 경로만 여는지.
- 권한: 연결·grant·차단·철회, 보낸 사람·받는 사람만, 같은 owner 다른 에이전트·다른 owner, list·receive·ack의 소유 확인.
- 봉인: `sealed:v2`·유저별 데이터 열쇠·AAD, 디스크에 평문 없음, 만료·ack·철회 뒤 삭제.
- 디스크 경로: 저장 파일 이름이 사용자 이름에서 오지 않는지, 경로 탈출, 로컬 adapter가 연결 폴더 `files/` 밖에 쓰지 않는지, 자동 열기 없음.
- 자원 상한: 크기 두 개, 유저당 20·전체 100, 동시 전송, Rust 본문 상한 예외(`knowslink_file_send`만), 디스크 고갈.

## 요약

## 발견 사항

## 결론
