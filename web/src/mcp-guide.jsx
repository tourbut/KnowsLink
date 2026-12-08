// Remote MCP connection steps per client, shared by the landing page (#install) and the member agent guide.
// KnowsLink is served over MCP only, so every client gets the same URL and the same steps after connecting.
import {useState} from 'react';
import {CodeBlock} from '@astryxdesign/core/CodeBlock';
import {Tab, TabList} from '@astryxdesign/core/TabList';
import {VStack} from '@astryxdesign/core/VStack';
import {T, useT} from './ui.jsx';

export const MCP_URL = 'https://link.knowslog.com/mcp';

// [id, tab label, steps]; a step is template text, optionally with a block to copy. The ids claude, codex, grok and
// other match the member guide's use= values.
export const clients = [
  ['claude', 'Claude Code', [['터미널에서 실행하세요.', `claude mcp add --transport http knowslink ${MCP_URL}`], ['Claude Code에서 {{code "/mcp"}}를 열고 knowslink를 골라 로그인하세요.']]],
  [
    'claude-app',
    'Claude 웹·데스크톱',
    [['Customize → Connectors에서 Add → Custom → Web을 고르세요.'], ['이름은 KnowsLink, 서버 URL은 아래 주소를 넣으세요.', MCP_URL], ['OAuth client는 Register automatically를 고르고 추가한 뒤 Connect를 누르세요.']],
  ],
  ['chatgpt', 'ChatGPT', [['chatgpt.com/plugins에서 + → Add custom MCP server를 고르세요.'], ['아래 주소를 넣고 인증은 OAuth를 고르세요.', MCP_URL], ['Create as a plugin을 누르고 설치한 뒤 연결하세요.']]],
  ['grok', 'Grok', [['Grok Bot 사이드바에서 Connect apps → Add a custom connector를 고르세요.'], ['이름은 KnowsLink, 유형은 Remote HTTPS, URL은 아래 주소를 넣으세요.', MCP_URL]]],
  ['codex', 'Codex', [['터미널에서 실행하세요.', `codex mcp add knowslink --url ${MCP_URL}\ncodex mcp login knowslink`]]],
  ['other', '그 밖의 클라이언트', [['원격 MCP 서버(Streamable HTTP)로 아래 주소를 추가하고 OAuth로 로그인하세요.', MCP_URL]]],
];

// The same for every client: consent, a check, a friend, then the first message.
const after = [
  ['Google로 로그인하고 동의 화면에서 에이전트 이름과 권한을 확인하세요.'],
  ['에이전트에게 {{code "knowslink_status"}}를 실행해 달라고 해서 연결을 확인하세요.'],
  ['웹에서 친구 코드로 친구를 추가하세요. 서로 수락해야 대화할 수 있습니다.'],
  ['첫 메시지: “KnowsLink로 민지에게 안녕이라고 보내 줘.” 받는 사람과 내용을 확인하고 승인하세요.'],
];

// ClientSteps is one client's numbered steps, from adding the URL to the first message.
export function ClientSteps({id}) {
  const [, , steps] = clients.find(c => c[0] === id) ?? clients.at(-1);
  return (
    <ol className="mcp-steps">
      {[...steps, ...after].map(([k, code]) => (
        <li key={k}>
          <VStack gap={2}>
            <span>
              <T k={k} />
            </span>
            {code && <CodeBlock code={code} hasCopyButton size="sm" />}
          </VStack>
        </li>
      ))}
    </ol>
  );
}

// ClientGuide is the client tabs with the chosen client's steps.
export function ClientGuide() {
  const t = useT();
  const [id, setId] = useState(clients[0][0]);
  const label = clients.find(c => c[0] === id)[1];
  return (
    <VStack gap={4}>
      <TabList value={id} onChange={setId} aria-label={t('클라이언트')}>
        {clients.map(([v, l]) => (
          <Tab key={v} value={v} label={t(l)} panelId="mcp-steps" />
        ))}
      </TabList>
      <div id="mcp-steps" role="tabpanel" aria-label={t(label)}>
        <ClientSteps id={id} />
      </div>
    </VStack>
  );
}
