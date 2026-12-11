# SAR-REMOTE-KEY-ROTATE-001-DEV 리뷰 보고

- base: 7c75a388b90d3fdb0f2d5219b523c050a581c4c0
- head: 7c75a388b90d3fdb0f2d5219b523c050a581c4c0
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-7cc04b81

## 리뷰 초점(lead, 쿠어 지시 2026-12-11)

병합 뒤 운영 배포 전 독립 리뷰다. 첫 저장부터 되돌릴 수 없고 로그인 토큰과 서명을 바꾸는 변경이다.

- 옛 개인키로 만든 refresh token·access token·메시지 서명이 교체 뒤 정말 거절되는가(모든 검증 경로: `remoteRefreshToken`, 토큰 검증, `/v1/keys`, 원격 도구 서명).
- 기존 사용자가 끊기지 않는가: 교체 전 발급 토큰, 전송 중 메시지 재서명, 사전 승인·routine·파일, 로컬 상대의 공개키 조회.
- 설치마다 한 번만: 중간 실패(트랜잭션 롤백), relay 재시작, **relay가 둘 이상 동시에 떠 있을 때**(행 잠금·경쟁), 옛 판으로 되돌렸다가 다시 올릴 때.
- 열리지 않는 개인키·키 기록 상한(20) 근처 에이전트에서의 동작.

## 요약

## 발견 사항

## 결론
