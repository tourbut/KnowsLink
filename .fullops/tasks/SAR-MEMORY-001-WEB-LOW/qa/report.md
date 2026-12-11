---
title: SAR-MEMORY-001-WEB-LOW 검증 보고
status: draft
updated: 2026-12-11
owner: web
tasks: [SAR-MEMORY-001-WEB-LOW]
summary: "메모리 웹 리뷰 low 3건(문서 오류 코드, 영어 화면 시험 자료, 옛 백업 14일 문장) 정리"
---

# SAR-MEMORY-001-WEB-LOW 검증 보고

제품 동작은 바꾸지 않았다. 기존 시험의 단언도 그대로다.

| low | 고친 것 | 확인 |
|---|---|---|
| 1 | 인터페이스설계서: 남의 메모리 삭제의 `/web/api` 코드를 `invalid_input`으로 | `web_api.go`의 `statusCodes[422]`와 일치 |
| 2 | `TestEnglishScreensHaveNoKorean`에 유저·에이전트·철회된 에이전트 메모리와 못 여는 행, 두 지우기 폼 추가 | 통과. 지우기·못 여는 행·철회 문구의 번역을 하나씩 빼면 실패(뒤에 되돌림) |
| 3 | 데이터베이스설계서: 백업 문장을 개인정보처리방침과 같은 뜻으로 | `policy/privacy.ko.html`의 문장과 대조 |

이 시험은 Go 템플릿 화면만 본다. React 화면의 사전은 웹 시험이 따로 본다.
