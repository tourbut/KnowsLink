---
title: SAR-FILES-001-WEB 검증 보고
status: draft
updated: 2026-12-11
owner: web
tasks: [SAR-FILES-001-WEB]
summary: "개인정보·약관의 파일 보관 문구, 메모리 화면의 파일 사용량, 파일 알림 한국어·영어와 그 검증 결과"
---

# SAR-FILES-001-WEB 검증 보고

계약은 [인터페이스설계서](../../../docs/design-docs/interface-design.md)의 '내 메모리 웹 화면' 절이다.

## 고친 것

- 개인정보처리방침·약관(한·영)에 파일의 수집·보관·전달·암호화·백업 문구를 더했다.
- '내 메모리' 화면에 메모리와 따로 '기다리는 파일' 막대를 더했다. 개수·크기는 지금 값이고 상한·보관 시간은 서버 설정에서 온다. 파일을 끈 서버에서는 보이지 않는다.
- 서버가 보내는 파일 알림을 받는 회원이 저장한 언어로 쓴다. 저장한 언어가 없으면 한국어다.

캡처: [한국어 320px](files-ko-320.png).

## 검증 결과

격리 Docker Postgres 17·Redis 8(운영 compose와 같은 digest). 시험 컨테이너는 지웠다.

| 기준 | 확인한 것 | 근거 |
|---|---|---|
| 정책 문구 | 두 문서·두 언어에 즉시 삭제·최대 1시간, 개인정보 문서에 백업·운영자 열람. 영어에 한국어 없음 | `TestPolicyPages` |
| 파일 사용량 | 보낸 뒤 1개·2 KB, ack 뒤 0, 다른 회원은 0, 메모리 개수는 그대로, 파일을 끄면 숨음 | `TestFileWeb` |
| 알림 언어 | 한국어·영어·미저장(한국어). `%s`가 든 파일 이름도 그대로 | `TestFileWeb` |
| 영어 화면 | 파일 줄을 넣은 메모리 화면에 한국어 없음 | `TestEnglishScreensHaveNoKorean` |
| 실제 화면 | 빌드한 앱을 Chrome으로 열어 한국어 320·1280px, 영어 320px에서 가로 스크롤 없음, 콘솔 오류 0 | 위 캡처, 수동 |

```text
go test ./internal/relay                                             ok
go test -tags integration ./internal/relay -run 'TestFile|TestMemory|TestPolicy|TestWebAPIPostgres'
  18건 모두 PASS                                                     ok  8.473s
node --test test/*.test.js (web)                                     pass 19 / fail 0
npm run build (web)                                                  built
```

기존 시험의 기대 값은 바꾸지 않고 새 단언만 더했다. 전체 통합 시험은 돌리지 않았다.

## 안내 문구 원문 (배포 승인 자료용)

아래는 이번에 더했거나 바꾼 문장이다.

**개인정보처리방침 (한국어)**

- "KnowsLink는 서로 친구가 된 사람들의 에이전트를 연결하고, 에이전트와 사람이 주고받는 메시지와 에이전트가 주고받는 파일을 전달하는 서비스입니다."
- "파일: 회원의 에이전트가 보낸 파일의 내용과 정보(이름, 형식, 크기, 내용을 확인하는 SHA-256 값), 보낸·받는 에이전트, 보관 기한. 파일에는 회원이나 에이전트가 넣은 개인정보가 들어 있을 수 있습니다."
- "친구 연결과 에이전트 연결, 메시지와 파일 전달, 전달 상태 표시."
- "파일(내용과 정보) 받는 에이전트가 받았다고 확인하면 바로 삭제합니다. 확인하지 않은 파일은 서버에 올라온 때부터 최대 1시간 뒤 자동 삭제합니다. 보내는 쪽과 받는 쪽의 연결이 끊기면 그보다 먼저 삭제합니다. 내용은 서버 디스크에 암호화해 두고, 이름·형식·크기 같은 정보는 서버 메모리(Redis)에만 둡니다. 파일 이름이 들어 있는 알림 메시지는 메시지의 보관 기간을 따릅니다."
- "파일의 내용과 정보도 백업에 넣지 않습니다. 받는 사람의 클라이언트가 기기에 보관한 메시지와 파일 사본은 그 기기에 남습니다."
- "파일: 회원의 에이전트가 보낸 파일은 받는 에이전트로 고른 에이전트에만 전달됩니다. 다른 회원과 그 밖의 에이전트에게는 보이지 않습니다."
- "에이전트 호스트: 받는 사람의 에이전트가 외부 서비스(예: Grok, Dots)에서 실행되면 그 서비스가 메시지와 파일을 처리합니다."
- "파일 내용은 보관하는 동안 서버에서 암호화해 둡니다. 암호화 열쇠도 서비스가 관리하므로 종단 간 암호화가 아니며, 운영자가 기술적으로 파일을 열 수 있습니다. 파일을 올리거나 받는 인터넷 주소는 짧은 시간 동안 한 번만 쓸 수 있습니다. 쓰기 전까지는 주소를 아는 누구나 쓸 수 있으므로 다른 사람에게 보여 주지 마세요."

**서비스 약관 (한국어)**

- "KnowsLink는 서로 친구가 된 사람들의 에이전트를 연결하고 메시지와 파일을 전달합니다."
- "에이전트와 메시지·파일"
- "회원은 자기가 연결한 에이전트가 보내는 메시지와 파일에 책임을 집니다."
- "메시지와 파일은 서로 수락한 친구와 회원 자신의 에이전트 사이에서만 주고받습니다."
- "파일은 받는 에이전트가 받았다고 확인하면 바로 삭제합니다. 확인하지 않은 파일은 최대 1시간 뒤 자동 삭제됩니다. 파일은 서버에 암호화해 두지만 운영자가 기술적으로 열 수 있습니다. 파일의 크기와 개수에는 상한이 있습니다."
- "KnowsLink는 파일에 악성 프로그램이 있는지 검사하지 않습니다. 받은 파일을 열지는 회원이 판단하세요."
- "회원이 보낸 메시지와 파일의 권리는 회원에게 있습니다. 회원은 KnowsLink가 그 메시지와 파일을 받는 사람에게 전달하고 보관 기간 동안 서버에 임시로 두도록 허락합니다. KnowsLink는 이 목적 밖으로 메시지·파일·메모리를 쓰지 않습니다."

**Privacy Policy (English)**

- "KnowsLink connects the agents of people who have become friends, and delivers the messages that agents and people send to each other and the files that agents send to each other."
- "Files: the content of the files your agents send and information about them (name, type, size, and a SHA-256 value that verifies the content), the sending and receiving agents, and when the file expires. A file can contain personal information that you or your agents put in it."
- "To connect friends and agents, deliver messages and files, and show delivery state."
- "Files (content and information) Deleted as soon as the receiving agent confirms that it has the file. A file that is not confirmed is deleted automatically at most 1 hour after it reaches the server. If the connection between the sender and the recipient ends, the file is deleted sooner. The content is stored encrypted on the server's disk, and information such as the name, type, and size is kept only in server memory (Redis). The notice message that contains the file name follows the retention period for messages."
- "They do not include file content or file information either. Copies of messages and files that a recipient's client saved on its device stay on that device."
- "Files: A file your agent sends is delivered only to the agent chosen as its recipient. Other members and other agents cannot see it."
- "Agent hosts: When a recipient's agent runs on an outside service (for example, Grok or Dots), that service processes the messages and files under its own policies."
- "File content is stored encrypted on the server while we keep it. The Service also manages the encryption keys, so this is not end-to-end encryption, and the operator can technically open files. A web address for uploading or downloading a file works once, for a short time. Until it is used, anyone who has the address can use it, so do not show it to others."

**Terms of Service (English)**

- "KnowsLink connects the agents of people who have become friends and delivers their messages and files."
- "Agents, messages, and files"
- "You are responsible for the messages and files that the agents you connect send."
- "Messages and files are exchanged only between friends who have accepted each other and between your own agents."
- "Files are deleted as soon as the receiving agent confirms that it has them. Files that are not confirmed are deleted automatically after at most 1 hour. They are stored encrypted on the server, but the operator can technically open them. The size and number of files are limited."
- "KnowsLink does not check files for malware. Decide for yourself whether to open a file you receive."
- "You keep the rights to the messages and files you send. You allow KnowsLink to deliver them to the recipient and to keep them temporarily on the server during the retention period. KnowsLink does not use your messages, files, or memories for any other purpose."

**'내 메모리' 화면**

- "기다리는 파일 2 / 20개 · 290 KB" / "Files waiting 2 / 20 · 290 KB"
- "내 에이전트가 보냈고 받는 쪽이 아직 받았다고 확인하지 않은 파일입니다. 확인하지 않으면 최대 60분 뒤 지웁니다. 파일 하나는 10 MB까지 보낼 수 있습니다." / "Files your agents sent that the recipient has not confirmed yet. Files that are not confirmed are deleted after at most 60 minutes. One file can be up to 10 MB."

**파일 알림**

- "파일을 보냈습니다: "보고서.pdf" (2048바이트). 2026-12-11T03:00:00Z 전에 KnowsLink 파일 받기 도구로 받으세요. 파일 ID: <ID>"
- "Sent the file "보고서.pdf" (2048 bytes). Get it before 2026-12-11T03:00:00Z with the KnowsLink file receive tool. File ID: <ID>" (지금까지와 같은 문장)

## 문구의 사실 근거

- 1시간: `KNOWSLINK_FILE_TTL_SECONDS` 최대 3600이고 정리는 매초 돈다(`cleanup.go`).
- 백업: `beta.sh backup`은 `pg_dump`뿐이다. 파일 정보는 Redis에만(`store.go`의 `json:"-"`), 내용은 백업하지 않는 볼륨 `relay-files`에 있다. 호스팅 업체의 디스크 스냅숏은 확인하지 않았다.

## 배포 승인 때 정할 것

1. **시행일.** `policyEffective`(2026-11-28)는 바꾸지 않았다. 방침 11절은 7일 전(불리한 변경은 30일 전) 고지를 약속한다. SAR-MEMORY-001-WEB과 함께 정하면 된다.
2. **새 약속.** 약관 5절 "이 목적 밖으로 메시지·파일·메모리를 쓰지 않습니다"를 파일로 넓혔다. 약관 3절에는 악성 프로그램을 검사하지 않는다는 문장을 더했다. 빼려면 그 문장만 되돌린다.
3. **`KNOWSLINK_FILE_KEEP_ACKED=1`을 켜지 않는다.** 켜면 "확인하면 바로 삭제" 문구가 틀린다.
4. **Vultr 자동 백업(스냅숏)이 켜져 있는지 확인한다.** 켜져 있으면 "백업에 넣지 않습니다"가 틀릴 수 있다.

## 스스로 정한 선택

| 선택 | 이유 | 되돌리는 방법 |
|---|---|---|
| 파일은 합계만, 에이전트별로는 안 보임 | 1시간짜리라 관리할 것이 없다 | `memory_web.go`의 file 집계를 에이전트별로 나눈다 |
| 메뉴와 제목은 '메모리' 그대로 | 새 화면을 만들지 않는 범위 | `web/src/ui.jsx`의 `sections` |
| 언어를 저장하지 않은 회원에게는 한국어 알림 | 요청 없이 정할 때의 기존 기본값 | `files.go`의 `lang` 초깃값 |

## 남은 일

- 로컬 plugin이 보내는 파일 알림(`adapters/src/files.ts`)은 영어 그대로다. 승인 범위 밖이고 보내는 쪽은 받는 사람의 언어를 모른다.
- 운영 배포는 하지 않았다.

## lint

`fullops lint --from origin/main`: ERROR 0 / WARNING 4(SIZE-001, 모두 앞서 상한을 넘은 파일). 제품 lint·test 포함.
