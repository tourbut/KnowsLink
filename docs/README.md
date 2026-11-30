---
title: KnowsLink 문서 목차
status: draft
updated: 2026-11-30
owner: dev
tasks: [SAR-SYSTEM-DIAGRAM-001-DEV, SAR-REFACTOR-002-OPS]
summary: 독자별 시작 문서와 현재 시스템 상세 설계 및 정본을 연결한다
---

# KnowsLink 문서 목차

처음 사용하는 사람은 [README](../README.md)의 [사용법](../README.md#사용법)부터 읽는다.
이 문서는 현재 설명 자료의 길잡이다. 과거 설계·시험 기록은 당시 상태로 보존한다.
설명 자료의 최초 설계 기준은 2026-10-13 제품 `2747fe98653d5c6946f41c219fc256395333d7fe`다.
현재 운영은 2026-10-28 배포 제품 `c6dfc39a`이며 [D12 현재 운영 제품](../.fullops/docs/operations/ops-guide.md#sar-autosetup-001-ops-운영-적용-결과-2026-10-28)과 아래 최신 운영 적용 기록을 따른다.

| 독자 | 먼저 읽을 문서 | 이어서 읽을 문서 |
|---|---|---|
| 웹 사용자 | [사용법](../README.md#사용법) | [기능과 한계](operations.md#현재-기능과-확인-범위) |
| 에이전트 연결 | [MCP 연동](../README.md#mcp-연동) | [호스트 연결 상세](hosts.md), [수신 문제 판별](operations.md#수신-알림-문제-판별), [adapter 설정 계약](../adapters/README.md) |
| Grok 소유자 | [신규 연결](hosts.md#grok-신규-연결) 또는 [기존 업데이트](hosts.md#grok-기존-설치-업데이트) | [도착 알림](hosts.md#grok-bot-도착-알림-routine-wake) |
| Dots (지원·시험 중단, 기록 보존) | [신규 연결](hosts.md#dots-신규-연결) 또는 [기존 업데이트](hosts.md#dots-기존-연결-업데이트) | [Events와 SSE 차이](architecture.md#sse와-mcp-events), [알림 점검](operations.md#수신-알림-문제-판별) |
| 개발자 | [구조와 레포 지도](architecture.md) | [현재 시스템 상세 설계·Mermaid](system-design.md), [개발환경과 검증](development.md) |
| 운영자 | [운영과 복구](operations.md) | [개발환경과 격리 QA](development.md), 아래 심층 정본 |
| 디자이너·홍보 | [로고와 도형 의미](brand/README.md) | [로고 SVG](brand/knowslink-lockup.svg), [심볼 SVG](brand/knowslink-symbol.svg), [한글 로고](brand/knowslink-lockup-ko.svg), [어두운 배경용](brand/knowslink-lockup-inverse.svg), [파비콘](brand/knowslink-favicon.svg) |

## 심층 정본과 검증 근거

`.fullops/docs/`에는 요구사항·설계·운영·검증 이력이 있다.
날짜가 다른 후보 설명을 현재 배포 상태로 읽지 않는다. 현재 상태는 최신 운영 기록과 실제 제품 SHA로 확인한다.
아래 문서에는 과거 명령과 내부 운영 자료도 있으므로 사용자 설치 안내에는 위 README와 [호스트 연결 상세](hosts.md)를 사용한다.

| 내용 | 정본 |
|---|---|
| 사람 친구·자기 에이전트·대화 제품 규칙 | [사람 관계 요구사항](../.fullops/docs/planning/product-specs/SAR-HUMAN-PEER.md) |
| 프로토콜·서명·API·권한 | [인터페이스](../.fullops/docs/design-docs/interface-design.md) |
| 데이터·SQL·writer 보호 | [엔티티](../.fullops/docs/design-docs/data-model.md), [DB 설계](../.fullops/docs/design-docs/database-design.md), [생성 schema](../.fullops/docs/generated/db-schema.md) |
| 실제 모듈 책임과 회귀 | [프로그램 설계](../.fullops/docs/design-docs/module-design.md) |
| 상세 사용·운영·인계 이력 | [사용자 안내](../.fullops/docs/operations/user-guide.md), [운영자 안내](../.fullops/docs/operations/ops-guide.md), [인수인계](../.fullops/docs/operations/transition.md) |
| 현재 배포·백업·보존 확인 | [운영 적용 기록](../.fullops/archive/qa-reports/SAR-AUTOSETUP-001-OPS-test/report.md) |
| 실제 두 계정 대화·질문 없는 알림 | [대화 기록](../.fullops/archive/qa-reports/SAR-HUMAN-PEER-002-LIVE/report.md), [알림 기록](../.fullops/archive/qa-reports/SAR-HUMAN-PEER-003-NOTIFY/report.md) |

## 문서 사용 원칙

신규 설치는 새 키·agent를 만드는 절차다. 기존 업데이트는 같은 키·agent·친구·Inbox를 보존하는 절차다.
Grok 로컬 Command MCP와 Dots 원격 HTTPS MCP는 설치 위치와 자격 저장 위치가 다르다.
자동 수신·화면 알림·ACK는 자동 답장이나 외부 업무 실행 허가가 아니다.
검증된 계정의 성공을 새 계정 정책·장시간 성능·다음 구독 갱신의 보장으로 확대하지 않는다.
