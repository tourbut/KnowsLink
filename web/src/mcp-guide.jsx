// Remote MCP connection steps per client, shared by the landing page (#install) and the member agent guide.
// KnowsLink is served over MCP only, so every client gets the same URL and the same steps after connecting.
import {useState} from 'react';
import {Code} from '@astryxdesign/core/Code';
import {CodeBlock} from '@astryxdesign/core/CodeBlock';
import {Collapsible} from '@astryxdesign/core/Collapsible';
import {Tab, TabList} from '@astryxdesign/core/TabList';
import {Text} from '@astryxdesign/core/Text';
import {VStack} from '@astryxdesign/core/VStack';
import {T, useT} from './ui.jsx';

export const MCP_URL = 'https://link.knowslog.com/mcp';

// The first request the one-line command hands to Claude Code. It names no friend, and asks with AskUserQuestion
// (friend and text in the question, 'do not send' first, so Enter alone sends nothing) before it sends: auto mode, the
// built-in starting mode, runs knowslink_send unasked, and AskUserQuestion is the one prompt no mode approves by itself.
// Pasting the line again never sends a second hello unseen (SCORE-BOOST-008, 009). It sends only when exactly one
// contact with a friend field (status gives the owner's own agents none) shows and nothing sent to them shows in
// knowslink_status (this agent's last hour), so own agents, no, several or a pending friend never get a stray text. No ", $, %, ! or backtick: bash, PowerShell 5.1
// and 7 and npm's claude.cmd pass it as one argument.
const FIRST_ASK = "KnowsLink 첫 인사: knowslink_status로 내 연결을 확인해. contacts에서 friend가 있는 상대만 친구로 세고, 그런 친구가 정확히 한 명이고 그 친구에게 보낸 글이 sent에 없을 때만, 보내기 전에 AskUserQuestion으로 물어봐. 질문에 그 친구 이름과 보낼 글 '안녕하세요, KnowsLink로 연결했어요.'를 넣고, 선택지는 첫째 '보내지 않기', 둘째 '보내기'로 해. 내가 '보내기'를 고를 때만 그 한 통을 보내고, '보내지 않기'나 다른 답이거나 답이 없으면 보내지 마. AskUserQuestion을 쓸 수 없으면 친구 이름과 글을 보여 주고 멈춰서, 내가 보내라고 답할 때만 보내. 둘 이상이면 보내지 말고 누구에게 보낼지 물어보고, 없거나 아직 수락 전이거나 이미 보낸 글이 있으면 보내지 말고 상태만 알려 줘.";

// [id, tab label, steps, note]; a step is template text, optionally with a block to copy, and note is an optional
// caveat under the list. The ids claude, codex, grok and other match the member guide's use= values.
export const clients = [
  // One line joined by ";" (bash, zsh, PowerShell 5.1 and 7): the shell reads the whole line before running it, so
  // `claude mcp login` never eats a pasted next line, and Claude Code opens in the same terminal with FIRST_ASK once
  // sign-in ends.
  ['claude', 'Claude Code', [['아래 한 줄은 처음 연결할 때 한 번만 쓰세요. KnowsLink를 연결한 뒤 Claude Code를 열고, 끝의 따옴표 안 부탁대로 수락된 친구에게 첫 인사를 보낼지 선택지로 묻게 합니다. 연결만 하려면 끝의 {{code "claude"}} 뒤 따옴표 부분을 빼세요. 터미널에 붙여 넣고 Enter를 누르면 브라우저에서 로그인이 열리고, 승인을 마치면 같은 터미널에 Claude Code가 열립니다.', `claude mcp add --scope user --transport http knowslink ${MCP_URL}; claude mcp login knowslink; claude "${FIRST_ASK}"`], ['다시 연결할 때는 한 줄 명령 대신 {{code "claude mcp login knowslink"}}만 실행하고, 동의 화면에서 ‘기존 에이전트 이어 쓰기’를 고르세요. 기본값인 새 에이전트로 승인하면 에이전트가 하나 더 생깁니다. 한 줄 명령을 다시 붙여 넣어도 add가 already exists 오류를 낸 뒤 로그인으로 넘어가고, 첫 인사는 받는 친구와 글을 담은 선택지에서 내가 ‘보내기’를 골라야 갑니다.'], ['로그인 창을 닫았거나 로그인에 실패했으면 터미널에서 {{code "claude mcp login knowslink"}}를 다시 실행하세요. 터미널이 아직 기다리고 있으면 먼저 Ctrl+C를 누릅니다. 이미 열린 Claude Code에서는 {{code "/mcp"}}를 열고 knowslink를 골라 로그인해도 됩니다. 로그인한 뒤에는 첫 인사를 다시 부탁하세요.']], '새 메시지 도착을 세션에 바로 받으려면 knowslink-channel 플러그인을 더하세요(Claude Code channels, 연구 미리보기). 설치와 시작 명령은 GitHub tourbut/KnowsLink의 README에 있습니다.'],
  [
    'claude-app',
    'Claude 웹·데스크톱',
    // Labels from the Claude Help Center custom connector steps; the OAuth client choice is not on every plan.
    [['Customize → Connectors에서 Add → Custom → Web을 고르세요.'], ['이름은 KnowsLink, 서버 URL은 아래 주소를 넣으세요.', MCP_URL], ['OAuth client 선택지가 보이면 Register automatically를 고르고, 추가한 뒤 연결하세요.']],
  ],
  [
    'chatgpt',
    'ChatGPT',
    [['chatgpt.com/plugins에서 + → Add custom MCP server를 고르세요.'], ['아래 주소를 넣고 인증은 OAuth를 고르세요.', MCP_URL], ['Create as a plugin을 누르고 설치한 뒤 연결하세요.']],
    '플랜에 따라 ChatGPT에서 메시지 보내기 같은 쓰기 동작이 제한될 수 있습니다.',
  ],
  ['grok', 'Grok', [['Grok Bot 사이드바에서 Connect apps → Add a custom connector를 고르세요.'], ['이름은 KnowsLink, 유형은 Remote HTTPS, URL은 아래 주소를 넣으세요.', MCP_URL]]],
  // codex mcp add starts the OAuth sign-in itself when the server supports it; login is only the fallback, so the
  // consent screen never opens twice.
  ['codex', 'Codex', [['터미널에서 실행하세요. 로그인이 바로 시작됩니다.', `codex mcp add knowslink --url ${MCP_URL}`], ['로그인이 자동으로 시작되지 않았을 때만 {{code "codex mcp login knowslink"}}를 실행하세요.']]],
  ['other', '그 밖의 클라이언트', [['원격 MCP 서버(Streamable HTTP)로 아래 주소를 추가하고 OAuth로 로그인하세요.', MCP_URL]]],
];

// The same for every client: consent (with the optional friend request on the same screen), a friend code received
// later, then the first message. The friends page opens in a new tab so these steps stay; an unnamed member who opens
// it names themselves first and lands back on it.
const after = [
  ['Google로 로그인하고 동의 화면에서 에이전트 이름과 권한을 확인하세요. 친구 코드를 받았다면 같은 화면의 ‘친구 코드가 있으면 함께 요청하기’에 코드를 넣고 동의란을 고른 뒤 승인하세요. 처음이면 친구에게 보일 내 이름도 함께 넣습니다.'],
  ['코드를 나중에 받았다면 {{.Friends}}에서 코드를 넣고 연결 범위에 동의해 요청하세요. 친구가 요청을 수락하기 전에는 메시지를 보낼 수 없습니다.'],
  ['첫 메시지: 에이전트에게 “KnowsLink로 민지에게 안녕이라고 보내 줘.”라고 부탁하세요.'],
];

// Claude Code opens in the terminal with the first request already asked (FIRST_ASK). Before it opens it asks whether
// to trust the folder; the quoted words are the dialog's own (Claude Code 2.1.358, SCORE-BOOST-009-WEB qa/report.md).
// Then the default mode asks for each MCP tool, and auto mode, the built-in starting mode since 2.1.283, asks for
// neither, so the question is what stands before the send.
const firstMessage = {
  claude: [
    ['승인을 마치면 터미널로 돌아가세요. Claude Code는 열리기 전에 ‘Trust this folder?’ 창으로 지금 폴더를 믿는지 묻습니다(폴더에 따라 창의 글이 조금 다를 수 있습니다). 믿으면 Claude Code가 이 폴더의 파일을 읽고 고치며 일하고, 이 폴더의 파일이 정한 명령도 묻지 않고 실행될 수 있습니다(창의 ‘Files here can run code without asking’). 새 터미널은 보통 홈 폴더에서 열리고, 홈 폴더는 이 답을 저장하지 않아 Claude Code를 열 때마다 묻습니다(‘Yes lasts for this session only’). 내 폴더가 맞으면 ↓로 ‘Yes, I trust this folder’를 골라 Enter를 누르세요. 처음 골라진 칸은 ‘No, exit’이고, 그대로 Enter를 누르면 Claude Code가 열리지 않고 끝납니다. 모르는 폴더라면 믿지 마세요. KnowsLink 연결은 그대로 남습니다.'],
    ['첫 메시지: Claude Code가 knowslink_status 사용을 물으면 허락하세요. 연결 상태만 읽습니다. 그다음 명령 끝의 부탁대로 수락된 친구가 한 명일 때만 받는 친구 이름과 첫 인사 글을 담아 보낼지 선택지로 묻습니다. 처음 골라진 칸은 ‘보내지 않기’이니, 보내려면 {{code "2"}}를 누르세요(↓로 ‘보내기’를 골라 Enter를 눌러도 됩니다). knowslink_send 사용을 물으면 받는 사람과 글을 보고 허락하세요. Claude Code의 기본 auto 모드는 이 두 도구를 묻지 않고 쓸 수 있으니, 선택지에서 받는 친구와 글을 확인하세요. 친구가 아직 수락하지 않았거나 여럿이면 보내지 않고 알려 주니, 수락한 뒤 다시 부탁하거나 보낼 친구를 고르세요.'],
  ],
};

// What the server's sign-in refusals mean (oauthNext in remote_auth.go): the app shows the code, often only in English.
// One row may name several codes that mean the same to the person (both server-busy codes ask for the same steps).
const stuck = [
  ['invalid_grant', '로그인이 만료됐거나 이미 쓰였거나, 연결이 끊겼거나 바뀌었습니다. 앱에서 KnowsLink에 다시 로그인하세요. Claude Code는 터미널에서 {{code "claude mcp login knowslink"}}, Codex는 {{code "codex mcp login knowslink"}}를 실행합니다.'],
  ['invalid_client_metadata', '앱이 보낸 등록 정보를 이 서버가 받을 수 없습니다. 앱을 최신 버전으로 올리고, KnowsLink를 지운 뒤 위 순서대로 다시 추가하세요.'],
  ['invalid_redirect_uri', '앱이 알려 준 주소로는 로그인 결과를 돌려줄 수 없습니다. 앱을 최신 버전으로 올려 다시 연결하고, 그래도 안 되면 이 안내에 있는 다른 클라이언트를 쓰세요.'],
  ['invalid_request', '이 서버가 앱의 로그인 요청을 처리하지 못했습니다. 요청을 읽을 수 없었거나, 앱의 등록이 없거나 만료됐거나, 서버가 바쁘거나 답하지 못했을 수 있습니다. 10분 뒤 앱에서 KnowsLink를 다시 연결하고, 그래도 안 되면 앱을 최신 버전으로 올려 KnowsLink를 지운 뒤 위 순서대로 다시 추가하세요.'],
  ['invalid_json', '앱이 보낸 요청이 너무 크거나 다 오지 않아 이 서버가 읽지 못했고, 처리하지 않았습니다. 앱을 최신 버전으로 올린 뒤 KnowsLink를 다시 연결하세요.'],
  [['rate_limited', 'capacity'], '요청이 몰려 이 요청을 처리하지 않았습니다. 앱에 다시 시도할 시각이 나오면 그 뒤에, 없으면 잠시 뒤에 앱에서 다시 시도하세요.'],
  [['temporarily_unavailable', 'unavailable'], '서버가 지금 답할 수 없습니다. 몇 분 뒤 앱에서 다시 시도하고, 그래도 이 코드가 보이면 앱에서 KnowsLink를 다시 연결하세요.'],
];

// ClientSteps is one client's numbered steps, from adding the URL to the first message, then its caveat if any.
export function ClientSteps({id}) {
  const t = useT();
  const [, , steps, note] = clients.find(c => c[0] === id) ?? clients.at(-1);
  return (
    <VStack gap={3}>
      <ol className="mcp-steps">
        {[...steps, ...after.slice(0, -1), ...(firstMessage[id] ?? after.slice(-1))].map(([k, code]) => (
          <li key={k}>
            <VStack gap={2}>
              <span>
                <T k={k} v={{'.Friends': <a href="/home/friends" target="_blank" rel="noopener">{t('친구 화면(새 탭)')}</a>}} />
              </span>
              {/* Wrapped so a narrow screen still shows the whole command; copy takes it verbatim. */}
              {code && <CodeBlock code={t(code)} hasCopyButton isWrapped size="sm" />}
            </VStack>
          </li>
        ))}
      </ol>
      {/* auto mode runs MCP tools unasked unless an ask rule names them (SCORE-BOOST-011-WEB qa/report.md). */}
      <Text as="p" type="supporting">
        <T k={'내가 승인한 상대와만 주고받습니다. 보내기 전마다 물어보게 하려면 클라이언트에서 {{code "knowslink_send"}}와 {{code "knowslink_file_send"}}를 항상 허용으로 두지 마세요. Claude Code의 auto 모드는 그래도 묻지 않고 쓸 수 있으니, Claude Code에서는 {{code "/permissions"}}에서 {{code "mcp__*__knowslink_send"}}와 {{code "mcp__*__knowslink_file_send"}}를 ask 규칙으로 넣으세요. 그러면 auto 모드에서도 보내기 전마다 묻습니다. 옛 판의 Claude Code는 이 규칙을 몰라 묻지 않고 보낼 수 있으니, 넣은 뒤 가도 괜찮은 글을 한 번 보내 정말 묻는지 확인하세요.'} />
      </Text>
      {note && (
        <Text as="p" type="supporting">
          <T k={note} />
        </Text>
      )}
      <Collapsible trigger={t('연결이 막혔을 때')} defaultIsOpen={false}>
        <VStack gap={3}>
          <Text as="p">{t('앱에 아래 코드가 보이면 그 줄대로 하세요.')}</Text>
          <dl className="mcp-stuck">
            {stuck.map(([codes, k]) => (
              <div key={[codes].flat().join()}>
                <dt>
                  {[codes].flat().map((code, i) => (
                    <span key={code}>
                      {i > 0 && ', '}
                      <Code>{code}</Code>
                    </span>
                  ))}
                </dt>
                <dd>
                  <T k={k} />
                </dd>
              </div>
            ))}
          </dl>
        </VStack>
      </Collapsible>
    </VStack>
  );
}

// ClientGuide is the client tabs (role=tablist, so each tab controls the one panel) with the chosen client's steps.
export function ClientGuide() {
  const t = useT();
  const [id, setId] = useState(clients[0][0]);
  return (
    <VStack gap={4}>
      <TabList role="tablist" value={id} onChange={setId} aria-label={t('클라이언트')}>
        {clients.map(([v, l]) => (
          <Tab key={v} id={`mcp-tab-${v}`} value={v} label={t(l)} panelId="mcp-steps" />
        ))}
      </TabList>
      <div id="mcp-steps" role="tabpanel" aria-labelledby={`mcp-tab-${id}`}>
        <ClientSteps id={id} />
      </div>
    </VStack>
  );
}
