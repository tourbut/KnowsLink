---
title: SAR-README-REVAMP-001-DEV QA
status: draft
updated: 2026-11-30
owner: dev
summary: "README(.en) 세 절 개편, 옮긴 내용의 위치표, 링크 검사 결과"
---

# SAR-README-REVAMP-001-DEV QA

- 테스트 레벨: lite. 기준 `23166c2f`. 문서만 바꿨고 코드 변경은 없다.
- 하위 에이전트는 쓰지 않았다(인박스 제약).

## 새 목차

`README.md`와 `README.en.md`는 같은 구조다.

1. 시스템 개요 / System overview: Mermaid 그림 한 개, 웹·relay·에이전트·사전 승인·Grok Bot 도착 알림 5줄
2. 사용법 / Usage
   - 웹에서 시작하기: 가입·로그인, 이름, 내 에이전트, 친구, 대화, 공통 규칙(승인·기한·상태·해제·5분 재확인)
   - 사전 승인(grant) 만들기: 5분 재확인, 형식 3종, 2 KB·시간당 30건·30일, 7일 안 '곧 만료', 연장 없음, 끄기
   - Grok Bot 도착 알림 등록
3. MCP 연동 / MCP integration
   - 원격: `https://link.knowslog.com/mcp`, 연결·동의 순서, 원격 도구 4개
   - 로컬: Claude Code·Codex 자동 설정, Orca 봇 고정 설치, 로컬 도구 요약
- 끝에 '더 읽을 문서' 링크 한 줄

## 옮긴 내용의 위치표

| 원래 README 절 | 새 위치 |
|---|---|
| 먼저 읽을 문서 | README '더 읽을 문서' 링크 줄 + 기존 [docs/README.md](../../../../docs/README.md) 표 |
| 현재 기능과 확인 범위 | [docs/operations.md#현재-기능과-확인-범위](../../../../docs/operations.md#현재-기능과-확인-범위) (원문 그대로) |
| 웹에서 시작하기 | README 사용법(요약) + 원문은 [docs/hosts.md#웹-내-에이전트-화면과-연결-상태](../../../../docs/hosts.md#웹-내-에이전트-화면과-연결-상태) |
| Grok 신규 연결, Grok Bot 도착 알림 | [docs/hosts.md#grok-신규-연결](../../../../docs/hosts.md#grok-신규-연결) (원문) + README MCP 원격 절 요약 |
| Grok 로컬 Command 설치 (준비물, 앱 등록, 연결 실패, 자동 수신) | [docs/hosts.md#grok-로컬-command-설치-개발자기존-설치용](../../../../docs/hosts.md#grok-로컬-command-설치-개발자기존-설치용) (원문) |
| Dots 신규 연결 | [docs/hosts.md#dots-신규-연결](../../../../docs/hosts.md#dots-신규-연결) (원문 + "더 이상 지원·시험하지 않음" 한 줄) |
| Claude Code·Codex 자동 설정 | [docs/hosts.md](../../../../docs/hosts.md#claude-codecodex-자동-설정-windows-11) (원문) + README MCP 로컬 표 요약 |
| Orca 봇 연결 | [docs/hosts.md](../../../../docs/hosts.md#orca-봇-연결-windows-내-컴퓨터) (원문) + README MCP 로컬 표 요약 |
| Grok 기존 설치 업데이트 | [docs/hosts.md#grok-기존-설치-업데이트](../../../../docs/hosts.md#grok-기존-설치-업데이트) (원문) |
| Dots 기존 연결 업데이트 | [docs/hosts.md#dots-기존-연결-업데이트](../../../../docs/hosts.md#dots-기존-연결-업데이트) (원문 + 지원 중단 한 줄) |
| 개발환경 설치 | 기존 [docs/development.md](../../../../docs/development.md) 머리말에 남은 두 문장을 더함 |

## 결정 (되돌릴 수 있음)

- **새 문서 `docs/hosts.md`:** 호스트 설치 절을 받을 기존 문서가 없어서 만들었다. 제목을 원래 README와 같게 둬 앵커 이름이 그대로다.
- **README 앵커 유지:** 운영 코드(`internal/relay/human_pages.go`, `landing_pages.go`, `i18n_en_human.go`)와 `.fullops/docs`가 `README.md#grok-신규-연결`, `#grok-기존-설치-업데이트`, `#dots-신규-연결`, `#dots-기존-연결-업데이트`, `#claude-codecodex-자동-설정-windows-11`, `#grok-bot-도착-알림-routine-wake`, `#google-가입로그인-sar-google-login-001`을 직접 가리킨다. 코드 변경이 범위 밖이므로 README 'MCP 연동' 절에 같은 id의 `<a id>`를 두어 링크가 그 절로 떨어지게 했다. 후속으로 코드 링크를 `docs/hosts.md`로 바꾸면 이 id들을 지울 수 있다.
- **`README.en.md` 새로 만듦:** 기준 시점에 없었다. 인박스의 "README.md와 README.en.md를 세 절로" 지시에 따라 같은 구조로 만들었다. UI 문구는 `i18n_en_*.go`의 영어 문구에 맞췄다. 되돌리려면 파일과 README의 `[English]` 링크를 지운다.
- **Claude Code 원격:** 저장소에 Claude Code 원격 연결 시험 기록이 없다. README는 "같은 URL로 등록할 수 있으나 시험 기록은 Grok Bot만 있다"로 적고, Claude Code 사용자 경로는 로컬 자동 설정으로 안내했다.
- **깨진 `.fullops-squad/` 링크 수정:** README·docs·adapters README의 `.fullops-squad/docs/evaluations/qa-reports/` → `.fullops/archive/qa-reports/`, `.fullops-squad/docs/` → `.fullops/docs/`로 고쳤다. 기준에서 이미 53개가 깨져 있었다.
- 삭제한 문서 파일은 없다.

## 사실 대조

- 원격 도구 4개와 엔드포인트: `internal/relay/remote_tools.go:35-38`, `remote_auth.go:192-213`(`POST /mcp`, 보호 자원 메타데이터, 동적 등록, S256).
- 로컬 도구: `adapters/src/mcp.ts`의 `registerTool`(status, connect, connect_status, pull_once, test_send, test_receive, text_send, text_receive, text_receipt, Codex만 session), Orca만 `orca` 모듈의 send·receive.
- grant: `internal/relay/grants.go`(`grantSoon` 7일, `grantKinds` 3종), `human_pages.go:37`(2 KB, 시간당 30건, 30일, 5분 재확인, 끄기는 재확인 없음).

## 링크 검사

검사기는 `.devtools/linkcheck.py`(gitignore)다. 상대 경로 파일 존재와 GitHub 방식 앵커(제목 slug와 `<a id>`)를 본다. 기존 lint에는 링크 검사가 없다.

```
python .devtools/linkcheck.py README.md README.en.md docs/*.md adapters/README.md
broken=0
```

- 기준(`23166c2f`) 같은 대상: `broken=53`(모두 `.fullops-squad/` 경로).
- `.fullops/docs`의 README 앵커 링크 7종은 README의 `<a id>`로 해소된다(검사기에서 확인).

## lint

`fullops lint --from 23166c2f`: product-lint 통과, product-test 건너뜀(코드 변경 없음), ERROR 0.

- WARNING SIZE-002(추가 400줄 초과): 추가분 대부분이 README에서 `docs/hosts.md`·`docs/operations.md`로 그대로 옮긴 기존 본문(약 250줄)과 새 `README.en.md`(약 140줄)다. 옮김과 번역을 나누면 중간 커밋에서 링크가 깨지므로 한 커밋으로 뒀다.
- WARNING SIZE-001(`.fullops/PLANS.md` 길이): 이 과제 범위 밖(`.fullops/` 기록 정리)이다.
