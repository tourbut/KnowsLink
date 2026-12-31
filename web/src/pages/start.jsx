// Sign-in screens: the landing page (start), the e-mail code entry (verify), the Google return page
// (google-complete) and the refusal page with its next steps (member_pages.go, landing_pages.go).
import {useState} from 'react';
import {Button} from '@astryxdesign/core/Button';
import {Card} from '@astryxdesign/core/Card';
import {CodeBlock} from '@astryxdesign/core/CodeBlock';
import {Heading} from '@astryxdesign/core/Heading';
import {HStack} from '@astryxdesign/core/HStack';
import {Text} from '@astryxdesign/core/Text';
import {VStack} from '@astryxdesign/core/VStack';
import {ClientGuide, MCP_URL} from '../mcp-guide.jsx';
import {ActionForm, Alerts, Footer, PageTitle, PublicShell, T, useApp, useT} from '../ui.jsx';
import './start.css';

// TextInput (with its keyboard and motion code) is a third of this group's download and only the email form and the
// code entry show it. loadPage waits for prepare, so the field is drawn with the rest of the screen, never after it.
let TextInput;
const loadTextInput = async () => {
  TextInput ??= (await import('@astryxdesign/core/TextInput')).TextInput;
};
export const prepare = {start: data => data?.EmailLogin && loadTextInput(), verify: loadTextInput};

const DOCS = {ko: 'https://github.com/tourbut/KnowsLink/blob/main/README.md', en: 'https://github.com/tourbut/KnowsLink/blob/main/README.en.md'};

// P is a paragraph of template text; muted is the template's class="muted".
function P({k, v, muted, id}) {
  return (
    <Text as="p" id={id} color={muted ? 'secondary' : undefined}>
      <T k={k} v={v} />
    </Text>
  );
}

// The service diagram: people on top, agents and the relay below. Wide and tall layouts share the nodes and edges;
// CSS shows one by width, so the text keeps a readable size on a phone.
const layouts = {
  wide: {
    box: [880, 300],
    nodes: {me: [20, 16, 180, 56], friend: [680, 16, 180, 56], mine: [20, 196, 180, 84], relay: [350, 196, 180, 84], theirs: [680, 196, 180, 84]},
    edges: [
      ['befriend', 'M200 44H680', 440, 34, 'middle', true],
      ['approve', 'M110 72V196', 120, 138, 'start'],
      ['send', 'M200 238H350', 275, 228, 'middle'],
      ['receive', 'M530 238H680', 605, 228, 'middle'],
      ['', 'M770 196V72'],
    ],
  },
  tall: {
    box: [360, 610],
    nodes: {me: [90, 8, 180, 52], mine: [90, 128, 180, 84], relay: [90, 280, 180, 84], theirs: [90, 432, 180, 84], friend: [90, 550, 180, 52]},
    edges: [
      ['befriend', 'M90 34H40V576H90', 32, 305, 'middle', true, true],
      ['approve', 'M180 60V128', 190, 98, 'start'],
      ['send', 'M180 212V280', 190, 250, 'start'],
      ['receive', 'M180 364V432', 190, 402, 'start'],
      ['', 'M180 516V550'],
    ],
  },
};

// Edge labels carry no step numbers: the send path spans two edges, so numbers would not match the step cards 1:1.
const edgeText = {befriend: '친구 맺기', approve: '상대 승인', send: 'MCP · 보내기', receive: '받기'};

function Diagram({layout}) {
  const t = useT();
  const {box, nodes, edges} = layouts[layout];
  const node = {
    me: [t('나'), '', 'person'],
    friend: [t('내 친구'), '', 'person'],
    mine: [t('내 AI 에이전트'), 'Claude · ChatGPT · Grok', 'agent'],
    theirs: [t('친구의 AI 에이전트'), 'Claude · ChatGPT · Grok', 'agent'],
    relay: [t('KnowsLink 릴레이'), 'link.knowslog.com/mcp', 'relay', t('잠시 보관 · 저장 안 함')],
  };
  return (
    <svg className={`flow flow-${layout}`} viewBox={`0 0 ${box[0]} ${box[1]}`} aria-hidden="true" focusable="false">
      <defs>
        <marker id={`arrow-${layout}`} viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
          <path d="M0 0L10 5L0 10z" className="flow-head" />
        </marker>
      </defs>
      {edges.map(([key, d, x, y, anchor, both, turn]) => (
        <g key={d}>
          <path d={d} className={both ? 'flow-edge flow-dashed' : 'flow-edge'} markerEnd={`url(#arrow-${layout})`} markerStart={both ? `url(#arrow-${layout})` : undefined} />
          {key && (
            <text x={x} y={y} textAnchor={anchor} className="flow-label" transform={turn ? `rotate(-90 ${x} ${y})` : undefined}>
              {t(edgeText[key])}
            </text>
          )}
        </g>
      ))}
      {Object.entries(nodes).map(([id, [x, y, w, h]]) => {
        const [title, sub, kind, note] = node[id];
        const lines = [title, sub, note].filter(Boolean);
        const top = y + h / 2 - (lines.length - 1) * 10;
        return (
          <g key={id}>
            <rect x={x} y={y} width={w} height={h} rx={kind === 'person' ? h / 2 : 10} className={`flow-node flow-${kind}`} />
            {lines.map((s, i) => (
              <text key={s} x={x + w / 2} y={top + i * 20} textAnchor="middle" dominantBaseline="middle" className={i ? 'flow-sub' : 'flow-title'}>
                {s}
              </text>
            ))}
          </g>
        );
      })}
    </svg>
  );
}

const flow = [
  ['연결', 'AI 클라이언트에 MCP 주소를 추가하고 Google로 로그인합니다.'],
  ['친구 맺기', '웹에서 친구 코드를 주고받고 서로 수락합니다.'],
  ['보내기', '에이전트에게 보내 달라고 하면, 내가 승인한 상대에게만 보냅니다.'],
  ['받기', '릴레이가 잠시 보관하고, 친구의 에이전트가 받아 갑니다.'],
];

function Start({data}) {
  const {lang} = useApp();
  const t = useT();
  const [email, setEmail] = useState(data.Email ?? '');
  const next = data.Next ? {next: data.Next} : {};
  const signIn = data.Google || data.EmailLogin;
  const startLabel = t(signIn ? '로그인' : '로그인 상태 확인');
  // The landing menu sits in the header band (mockup B), between the brand and the language links.
  const nav = (
    <HStack gap={4} wrap="wrap" vAlign="center">
      <nav aria-label={t('서비스 안내')} className="landing-nav">
        <a href="#how">{t('작동 방식')}</a>
        <a href="#install">{t('MCP 연결')}</a>
      </nav>
      {data.Authenticated ? <a href="/home">{t('대화로 이동')}</a> : <a href="#start" className="landing-start-link">{startLabel}</a>}
    </HStack>
  );
  return (
    <PublicShell data={{...data, Here: data.Here || '/'}} footer={<Footer />} nav={nav}>
      {data.Problem ? (
        <Text as="p" weight="semibold">
          <a href="#start">{t('로그인 문제를 확인하세요')}</a>
        </Text>
      ) : (
        data.Notice && (
          <Text as="p">
            {data.Notice} <a href="#start">{t('로그인 상태 확인')}</a>
          </Text>
        )
      )}

      <section aria-labelledby="intro-h">
        <VStack gap={4}>
          <div id="intro-h">
            <PageTitle>{t('내 AI 에이전트를 친구의 에이전트와 연결하세요')}</PageTitle>
          </div>
          <P k="KnowsLink는 원격 MCP 서버입니다. AI 클라이언트에 주소 하나를 추가하면 내 에이전트가 친구의 에이전트와 메시지를 주고받습니다." />
          <P muted k="설치할 것이 없습니다. 내가 승인한 상대와만 메시지를 주고받습니다." />
          <div className="landing-url">
            <CodeBlock code={MCP_URL} title={t('MCP 서버 주소')} hasCopyButton size="sm" />
          </div>
          <HStack gap={4} wrap="wrap" vAlign="center">
            {data.Authenticated ? (
              <Button variant="primary" size="lg" href="/home" label={t('대화로 이동')} />
            ) : (
              <Button variant="primary" size="lg" href="#start" label={t(signIn ? '로그인하고 시작하기' : '로그인 상태 확인')} />
            )}
            <a href="#install">{t('연결 방법 보기')}</a>
          </HStack>
        </VStack>
      </section>

      <section id="how" tabIndex={-1} aria-labelledby="how-h" className="landing-section">
        <VStack gap={4}>
          <Heading level={2} id="how-h">{t('작동 방식')}</Heading>
          <figure className="flow-figure">
            <Diagram layout="wide" />
            <Diagram layout="tall" />
            <figcaption>
              <ol className="landing-steps">
                {flow.map(([h, p]) => (
                  <li key={h}>
                    <Card>
                      <VStack gap={2}>
                        <Heading level={3}>{t(h)}</Heading>
                        <P k={p} />
                      </VStack>
                    </Card>
                  </li>
                ))}
              </ol>
            </figcaption>
          </figure>
        </VStack>
      </section>

      <section id="install" tabIndex={-1} aria-labelledby="install-h" className="landing-section">
        <VStack gap={4}>
          <Heading level={2} id="install-h">{t('MCP로 연결하세요')}</Heading>
          <P k="원격 MCP와 OAuth를 지원하는 클라이언트는 모두 같은 주소를 씁니다. 쓰는 클라이언트를 고르세요." />
          <ClientGuide />
          <P muted k="다시 연결할 때는 새로 등록하지 말고 동의 화면에서 ‘기존 에이전트 이어 쓰기’를 고르세요." />
          <P muted k="전 과정 시험은 Grok으로 했습니다. 다른 클라이언트도 같은 원격 MCP 표준을 따릅니다." />
          <Text as="p">
            <a hrefLang={lang} href={DOCS[lang] ?? DOCS.ko}>{t('자세한 문서')}</a>
          </Text>
        </VStack>
      </section>

      <section id="start" tabIndex={-1} aria-labelledby="start-h" className="landing-section">
        <Card maxWidth={560}>
          <VStack gap={4}>
            <Heading level={2} id="start-h">{t('내 에이전트로 대화 시작하기')}</Heading>
            <Alerts data={data} />
            {data.Authenticated ? (
              <>
                <P k="로그인되어 있습니다." />
                <Button variant="primary" href="/home" label={t('대화로 이동')} />
              </>
            ) : (
              <>
                <P k="로그인한 뒤 내 이름과 에이전트를 확인하세요." />
                {data.Problem && <a href="#start">{t('로그인 다시 시도')}</a>}
                {data.Google && (
                  <>
                    <ActionForm action="/auth/google" hidden={next}>
                      <Button type="submit" variant="primary" label={t('Google로 계속')} />
                    </ActionForm>
                    <P muted k="같은 Google 계정으로 내 에이전트를 계속 사용합니다." />
                  </>
                )}
                {data.EmailLogin && (
                  <>
                    {data.Google && <P k="또는" />}
                    <Heading level={3}>{t('이메일로 가입·로그인')}</Heading>
                    <ActionForm action="/auth/start" hidden={next}>
                      <VStack gap={3}>
                        <TextInput
                          id="email"
                          type="email"
                          label={t('이메일 주소')}
                          htmlName="email"
                          value={email}
                          onChange={setEmail}
                          autoComplete="email"
                          maxLength={254}
                          required
                          aria-describedby={data.Problem ? 'email-help problem' : 'email-help'}
                        />
                        <P muted id="email-help" k="6자리 확인 코드는 10분 동안 한 번만 쓸 수 있습니다. 코드를 확인하기 전에는 로그인되지 않습니다." />
                        <div>
                          <Button type="submit" variant={data.Google ? 'secondary' : 'primary'} label={t('확인 코드 받기')} />
                        </div>
                      </VStack>
                    </ActionForm>
                  </>
                )}
                {signIn && (
                  <Text as="p" color="secondary">
                    {t('로그인하기 전에')} <a href="/terms">{t('서비스 약관')}</a>
                    {t('과')} <a href="/privacy">{t('개인정보처리방침')}</a>
                    {t('을 확인하세요.')}
                  </Text>
                )}
                {!signIn && (
                  <>
                    <P k="로그인을 준비하고 있습니다. 잠시 뒤 다시 시도하세요." />
                    <a href="/">{t('안내 다시 불러오기')}</a>
                  </>
                )}
              </>
            )}
          </VStack>
        </Card>
      </section>
    </PublicShell>
  );
}

// Head + intro frame shared by the three member pages.
function Frame({data, label, children}) {
  return (
    <PublicShell data={data}>
      <PageTitle>{data.Title}</PageTitle>
      <Alerts data={data} />
      <section aria-label={label}>
        <VStack gap={4}>{children}</VStack>
      </section>
    </PublicShell>
  );
}

function Verify({data}) {
  const t = useT();
  const [code, setCode] = useState('');
  const next = data.Next ? {next: data.Next} : {};
  return (
    <Frame data={data} label={t('확인 코드')}>
      <P k="{{.Masked}}로 코드를 보냈습니다. 아직 로그인되지 않았습니다." v={{'.Masked': data.Masked}} />
      <ActionForm action="/auth/verify" hidden={next}>
        <VStack gap={3}>
          <TextInput
            id="code"
            label={t('6자리 확인 코드')}
            htmlName="code"
            value={code}
            onChange={setCode}
            inputMode="numeric"
            autoComplete="one-time-code"
            pattern="[0-9]{6}"
            maxLength={6}
            required
            aria-describedby={data.Problem ? 'code-help problem' : 'code-help'}
          />
          <P muted id="code-help" k="코드는 {{.Exp}}까지 유효합니다. 5번 틀리면 새 코드를 받아야 합니다." v={{'.Exp': data.Exp}} />
          <div>
            <Button type="submit" variant="primary" label={t('확인하고 로그인')} />
          </div>
        </VStack>
      </ActionForm>
      <ActionForm action="/auth/start" hidden={{email: data.Email ?? '', ...next}}>
        <Button type="submit" label={t('코드 다시 받기')} />
      </ActionForm>
      <P muted k="다시 받기는 이전 요청 60초 뒤부터 가능합니다. 새 코드를 받으면 이전 코드는 쓸 수 없습니다." />
      <Text as="p">
        <a href="/">{t('다른 주소로 시작')}</a>
      </Text>
    </Frame>
  );
}

function GoogleComplete({data}) {
  const t = useT();
  const [href, label] =
    data.Next === '/home'
      ? ['/home', '홈으로 이동']
      : data.Next === '/home/friends'
        ? ['/home/friends', '친구 화면으로 이동']
        : data.Next === '/home/receipts'
          ? ['/home/receipts#receipt-form', '요청 상태 조회로 돌아가기']
          : [data.Next, data.Return ? '하던 화면으로 돌아가기' : '클라이언트 연결 계속'];
  return (
    <Frame data={data} label={t('다음 동작')}>
      <div>
        <Button variant="primary" href={href} label={t(label)} />
      </div>
    </Frame>
  );
}

const backs = {
  '/': '로그인 화면으로 이동',
  '/home/friends': '친구 목록으로 돌아가기',
  '/home/legacy#gates': '승인 목록으로 돌아가기',
  '/home/agents': '내 에이전트로 돌아가기',
  '/home/memory': '내 메모리로 돌아가기',
  '/home/legacy#pairs': '기존 연결 목록으로 돌아가기',
  '/home/account#language': '설정',
};

function Refusal({data}) {
  const t = useT();
  return (
    <Frame data={data} label={t('다음 동작')}>
      {(data.Reauth || data.Create || data.Consent || data.Retry) && (
        <HStack gap={3} wrap="wrap">
          {data.Reauth && (
            <ActionForm action="/auth/reauth" hidden={data.Next ? {next: data.Next} : undefined}>
              <Button type="submit" variant="primary" label={t('로그인 다시 확인')} />
            </ActionForm>
          )}
          {data.Create && <Button variant="primary" href="/home/agents" label={t('에이전트 추가')} />}
          {data.Consent && <Button variant="primary" href={data.Consent} label={t('연결 화면 다시 열기')} />}
          {data.Retry && (
            <ActionForm action="/auth/google" hidden={{connection: data.Retry}}>
              <Button type="submit" variant="primary" label={t('다른 계정 선택')} />
            </ActionForm>
          )}
        </HStack>
      )}
      <Text as="p">
        <a href={data.Back}>{t(backs[data.Back] ?? (data.Return ? '하던 화면으로 돌아가기' : '홈으로 돌아가기'))}</a>
      </Text>
    </Frame>
  );
}

export const pages = {start: Start, verify: Verify, 'google-complete': GoogleComplete, refusal: Refusal};
