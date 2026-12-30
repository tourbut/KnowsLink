// Remote MCP connection steps per client, shared by the landing page (#install) and the member agent guide.
// KnowsLink is served over MCP only, so every client gets the same URL and the same steps after connecting.
import {useState} from 'react';
import {CodeBlock} from '@astryxdesign/core/CodeBlock';
import {Tab, TabList} from '@astryxdesign/core/TabList';
import {Text} from '@astryxdesign/core/Text';
import {VStack} from '@astryxdesign/core/VStack';
import {T, useT} from './ui.jsx';

export const MCP_URL = 'https://link.knowslog.com/mcp';

// [id, tab label, steps, note]; a step is template text, optionally with a block to copy, and note is an optional
// caveat under the list. The ids claude, codex, grok and other match the member guide's use= values.
export const clients = [
  ['claude', 'Claude Code', [['터미널에서 두 줄을 실행하세요. 브라우저에서 로그인이 열립니다.', `claude mcp add --scope user --transport http knowslink ${MCP_URL}\nclaude mcp login knowslink`], ['로그인이 열리지 않았을 때만 Claude Code에서 {{code "/mcp"}}를 열고 knowslink를 골라 로그인하세요.']], '새 메시지 도착을 세션에 바로 받으려면 knowslink-channel 플러그인을 더하세요(Claude Code channels, 연구 미리보기). 설치와 시작 명령은 GitHub tourbut/KnowsLink의 README에 있습니다.'],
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

// The same for every client: consent, a friend, then the first message. An unnamed member who opens the friends page
// names themselves first and lands back on it.
const after = [
  ['Google로 로그인하고 동의 화면에서 에이전트 이름과 권한을 확인하세요.'],
  ['{{.Friends}}에서 친구가 준 코드를 넣고 연결 범위에 동의해 요청하세요. 처음이면 친구에게 보일 이름부터 정합니다. 친구가 수락하면 대화할 수 있습니다.'],
  ['첫 메시지: “KnowsLink로 민지에게 안녕이라고 보내 줘.” 받는 사람과 내용을 확인하고 승인하세요.'],
];

// ClientSteps is one client's numbered steps, from adding the URL to the first message, then its caveat if any.
export function ClientSteps({id}) {
  const t = useT();
  const [, , steps, note] = clients.find(c => c[0] === id) ?? clients.at(-1);
  return (
    <VStack gap={3}>
      <ol className="mcp-steps">
        {[...steps, ...after].map(([k, code]) => (
          <li key={k}>
            <VStack gap={2}>
              <span>
                <T k={k} v={{'.Friends': <a href="/home/friends">{t('친구 화면')}</a>}} />
              </span>
              {/* Wrapped so a narrow screen still shows the whole command; copy takes it verbatim. */}
              {code && <CodeBlock code={code} hasCopyButton isWrapped size="sm" />}
            </VStack>
          </li>
        ))}
      </ol>
      {note && (
        <Text as="p" type="supporting">
          <T k={note} />
        </Text>
      )}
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
