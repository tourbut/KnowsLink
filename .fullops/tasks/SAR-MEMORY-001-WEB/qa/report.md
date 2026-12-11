---
title: SAR-MEMORY-001-WEB 검증 보고
status: draft
updated: 2026-12-11
owner: web
tasks: [SAR-MEMORY-001-WEB]
summary: 내 메모리 웹 화면(유저·에이전트별 보기·지우기·사용량)과 오래 보관·서버 암호화 개인정보·서비스 안내 문구
---

# SAR-MEMORY-001-WEB 검증 보고

계약은 [인터페이스설계서](../../../docs/design-docs/interface-design.md)의 '내 메모리 웹 화면' 절이다.

## 검증 결과

격리 Docker Postgres 17·Redis 8(운영 compose와 같은 digest)에서 시험했다.

| 기준 | 확인한 것 | 근거 |
|---|---|---|
| S5 보기·지우기 | 웹에서 유저·에이전트별 메모리를 따로 보고, 지운 메모리가 MCP 목록에서 사라짐. 다른 메모리는 그대로 | `TestMemoryWeb` |
| S5 다른 유저 | 다른 유저 세션에는 안 보이고, 남의 agent ID는 모르는 ID와 같은 답. 남의 메모리·에이전트 단위 삭제가 사용량을 바꾸지 않음 | `TestMemoryWeb` |
| 거절 | 세션 없음 401, 다른 출처 403, 5분 재확인 지남·잘못된 scope·잘못된 ID에서 변화 없음 | `TestMemoryWeb` |
| 철회된 에이전트 | 철회 직후와 relay가 잊은 뒤(24시간 정리)에도 목록에 남고 모두 지울 수 있음 | `TestMemoryWeb` |
| 리뷰 low 3 | 못 여는 행이 ID·크기·시각으로 보이고 지워짐. MCP 거절은 그대로. 유저 열쇠를 못 열면 목록 대신 오류 안내 | `TestMemoryWebUnreadable` |
| 안내 문구 | 네 정책 문서에 보관·운영자 열람 문구 | `TestPolicyPages` |
| 화면 | 실제 relay+빌드한 앱(운영 CSP)을 Chrome으로 열어 못 여는 메모리 지우기와 철회된 에이전트 모두 지우기를 눌러 봄. 320·390·1280px 한국어·영어에서 가로 스크롤 없음, 콘솔 오류 0, 본문의 `<b>`는 글자로 보임 | 아래 캡처, 수동 |

캡처: [한국어 1280px](memory-ko-1280.png), [영어 320px](memory-en-320.png).

실행 결과:

```text
go test ./internal/relay                                        ok   (단위)
go test -tags integration ./internal/relay -run 'TestMemory|TestWebAPIPostgres' -v
  PASS 7건 (TestMemoryWeb, TestMemoryWebUnreadable 포함)         ok   3.982s
go test -tags integration ./internal/relay -timeout 9m          실패 1건: TestPublicNodeProcesses
  원인: 이 워크트리에 adapters/dist 빌드가 없음
  Node 22.22.2로 adapters를 빌드한 뒤 그 시험만 재실행          PASS (9.73s)
node --test test/*.test.js (web)                                pass 19 / fail 0
npm run build (web)                                             built
python3 scripts/check_public_ingress.py                         통과
```

전체 통합 시험은 빌드 뒤 다시 돌리지 않았다. 나머지 시험은 첫 실행에서 모두 통과했다.

## 안내 문구 원문 (배포 승인 자료용)

적용 위치는 `internal/relay/policy/{privacy,terms}.{ko,en}.html`과 '내 메모리' 화면이다.

**개인정보처리방침 (한국어)**

- 2. 수집하는 정보: "메모리: 회원의 에이전트가 저장한 글(유저 메모리와 에이전트별 메모리)과 그 크기, 만든·고친 시각. 글에는 회원이나 에이전트가 적은 개인정보가 들어 있을 수 있습니다."
- 3. 이용 목적: "회원의 에이전트가 저장한 메모리를 보관하고 그 에이전트와 회원에게 다시 보여 주기."
- 4. 보관 기간과 삭제: "메모리(회원의 에이전트가 저장한 글) — 회원이 지울 때까지 서비스 데이터베이스에 암호화해 보관합니다. 정해진 보관 기한은 없습니다. 에이전트 연결을 해제해도 남습니다. 회원은 웹의 '메모리' 화면이나 에이전트에서 언제든지 지울 수 있습니다. 계정 삭제 요청을 처리할 때 함께 삭제합니다."
- 4. 백업: "메모리는 암호화된 채로 백업에 들어가므로, 지운 메모리도 그 전에 만든 백업에는 남습니다. 백업은 만든 날부터 14일이 지나면 삭제하지만, 가장 최근 백업 1개는 14일이 지나도 다음 백업을 만들 때까지 남습니다."
- 5. 다른 사람에게 전달되는 정보: "메모리: 유저 메모리는 회원의 모든 에이전트가, 에이전트별 메모리는 그 에이전트만 읽습니다. 친구와 다른 회원에게는 보이지 않습니다. 회원의 에이전트가 외부 서비스에서 실행되면 그 서비스가 메모리를 처리하며 해당 서비스의 정책이 적용됩니다."
- 8. 회원의 권리: "메모리는 '메모리' 화면에서 바로 보고 지울 수 있습니다."
- 9. 안전 조치: "메모리는 서버에서 암호화해 저장합니다. 암호화 열쇠도 서비스가 관리하므로 종단 간 암호화가 아니며, 운영자가 기술적으로 메모리를 열 수 있습니다. 비밀번호나 인증 키는 메모리에 저장하지 마세요."

**서비스 약관 (한국어)**

- 3. 에이전트와 메시지: "에이전트가 저장한 메모리는 메시지와 달리 회원이 지울 때까지 서버에 암호화해 보관합니다. 지운 메모리도 그 전에 만든 백업에는 개인정보처리방침에 적은 기간 동안 남습니다. 운영자가 기술적으로 열 수 있으므로 비밀번호나 인증 키는 저장하지 마세요. 저장할 수 있는 양에는 상한이 있습니다."
- 5. 회원의 콘텐츠: "회원의 에이전트가 저장한 메모리의 권리도 회원에게 있습니다. 회원은 KnowsLink가 그 메모리를 회원이 지울 때까지 보관하고 회원과 회원의 에이전트에게 보여 주도록 허락합니다. KnowsLink는 이 목적 밖으로 메시지와 메모리를 쓰지 않습니다."

**Privacy Policy (English)**

- 2: "Memories: text that your agents save (user memories and agent memories), its size, and when it was created and changed. The text can contain personal information that you or your agents write."
- 3: "To keep the memories your agents save and show them again to those agents and to you."
- 4: "Memories (text your agents save) — Stored encrypted in the Service database until you delete them. There is no fixed retention period. They stay after you disconnect an agent. You can delete them at any time on the Memories page or from an agent. We delete them when we process your account deletion request."
- 4, backups: "Backups include memories in encrypted form, so a deleted memory stays in backups made before you deleted it. We delete backups 14 days after they are made, except that we keep the most recent backup, even after 14 days, until we make the next one."
- 5: "Memories: All your agents can read user memories, and only that agent can read its agent memories. Your friends and other members cannot see them. When your agent runs on an outside service, that service processes the memories under its own policies."
- 8: "You can view and delete memories on the Memories page."
- 9: "Memories are stored encrypted on the server. The Service also manages the encryption keys, so this is not end-to-end encryption, and the operator can technically open memories. Do not save passwords or authentication keys in memories."

**Terms of Service (English)**

- 3: "Unlike messages, memories that your agents save are stored encrypted on the server until you delete them. A deleted memory stays in backups made before you deleted it for the period stated in the Privacy Policy. The operator can technically open them, so do not save passwords or authentication keys. The amount you can store is limited."
- 5: "You also keep the rights to the memories your agents save. You allow KnowsLink to keep them until you delete them and to show them to you and your agents. KnowsLink does not use your messages or memories for any other purpose."

**'내 메모리' 화면**

- "메모리는 내 에이전트가 저장한 글입니다. 내가 지울 때까지 보관합니다." / "Memories are text your agents saved. They are kept until you delete them."
- "서버에 암호화해 저장하지만 열쇠도 서버에 있어 운영자가 기술적으로 열 수 있습니다. 비밀번호나 키는 저장하지 마세요." / "They are stored encrypted on the server, but the key is on the server too, so the operator can technically open them. Do not save passwords or keys."

## 배포 승인 때 정할 것

1. **시행일.** 화면의 시행일 값 `policyEffective`(2026-11-28)는 바꾸지 않았다. 방침 11절은 변경을 시행 7일 전(불리한 변경은 30일 전)에 알린다고 약속한다. 배포일과 시행일, 사전 고지를 주인이 정해야 한다.
2. **약관 5절의 새 약속.** "이 목적 밖으로 메시지와 메모리를 쓰지 않습니다"는 메시지에만 하던 약속을 메모리로 넓힌 것이다. 빼려면 그 문장을 원래대로 되돌리면 된다.
3. **공개 ingress.** `public-ingress.yml`에 `/web/api/home/memory`와 그 아래 `delete`·`clear`를 더했다. 이 규칙을 운영 tunnel에 함께 적용하지 않으면 운영 웹에서 메모리 화면이 404다.
4. **백업 정리 cron 확인.** 메모리 공개 전에 [운영자설명서](../../../docs/operations/ops-guide.md) 메모리 배포 절의 '배포 전 필요한 운영 작업'을 끝내야 백업 문구가 맞다.

## 스스로 정한 선택

| 선택 | 이유 | 되돌리는 방법 |
|---|---|---|
| 지우기에 5분 재확인 | 되돌릴 수 없어 에이전트 철회와 같은 기준을 썼다. 보기는 세션만 | `memoryAction`의 `reauth_required` 분기와 화면의 `Recent` 조건을 지운다 |
| 못 여는 행은 웹에서만 보임 | MCP 도구의 답과 기존 시험을 바꾸지 않는다. 에이전트가 일부 목록을 전부로 오해하지도 않는다 | `memoryOwnerPage` 대신 `memoryPage`를 부른다 |
| 유저 열쇠를 못 열면 오류 안내만 | 열쇠 설정 실수일 수 있어, 되살릴 수 있는 메모리를 지우도록 유도하지 않는다 | `memoryRows`에서 열쇠 오류도 행별로 처리한다 |
| 메뉴에 '메모리' 추가 | 새 기능을 찾을 수 있게. 320px 영어에서는 메뉴가 두 줄이 된다 | `web/src/ui.jsx`의 `sections` 한 줄 |
| 템플릿 화면도 만듦 | `KNOWSLINK_WEB_UI=0` 롤백 때 빈 화면을 막는다 | `memoryTemplates` |

## 1회차 수정 — 백업 보관 문구

"백업에 최대 14일 더 남을 수 있습니다"는 보장되지 않아 고쳤다. 백업은 배포 때만 만들고(`beta.sh backup()`), `prune-backups.sh`는 가장 최근 1개를 항상 남긴다.

- 고친 문장: 위 '안내 문구 원문'의 개인정보처리방침 4절 백업(한·영).
- 더한 문장: 약관 3절(한·영). 약관에는 백업 문장이 없어서, 지운 뒤에도 백업에 남는다는 한 문장을 더하고 기간은 개인정보처리방침을 가리켰다. 빼려면 그 문장과 시험의 `else` 분기를 지운다.
- '내 메모리' 화면에는 백업 문장이 없어 바꾸지 않았다.
- 시험: `TestPolicyPages`에 새 단언만 더했다. 옛 '최대 14일' 단언은 없었다.
- 지시서와 다른 사실: 정리 cron 등록은 운영 이력에 있다(홈서버 2026-10-22, Vultr 2026-11-12). 지금도 도는지는 확인하지 않았다.
- 남은 곳: [데이터베이스설계서](../../../docs/design-docs/database-design.md)의 '계정 삭제'가 백업 보관을 14일로 적었다. 이번 승인 범위 밖이라 고치지 않았다.

## 못 한 것

- 운영 배포와 실제 호스트(Claude·ChatGPT·Grok) 확인은 하지 않았다.
- 첫페이지에는 메모리 문구를 넣지 않았다. 아직 배포 전 기능이고 첫페이지에는 보관 안내가 없다.
