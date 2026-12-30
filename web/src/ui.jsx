// Shared pieces every screen uses: the app context (language, navigation, form submit), template text, alerts,
// state badges, agent labels, forms and the two page frames (public and signed-in) of the Go templates.
import {createContext, lazy, Suspense, useContext} from 'react';
import {Badge} from '@astryxdesign/core/Badge';
import {Banner} from '@astryxdesign/core/Banner';
import {Button} from '@astryxdesign/core/Button';
import {Code} from '@astryxdesign/core/Code';
import {Divider} from '@astryxdesign/core/Divider';
import {Heading} from '@astryxdesign/core/Heading';
import {HStack} from '@astryxdesign/core/HStack';
import {Text} from '@astryxdesign/core/Text';
import {TopNav, TopNavItem} from '@astryxdesign/core/TopNav';
import {VStack} from '@astryxdesign/core/VStack';
import {agentName, badge, split, tr} from './i18n.js';
import {noticeSpot} from './view.js';
import {appText} from './app-text.js';

// AppContext: {lang, page, data, status, busy, navigate(href), submit(action, fields), mode, setMode}.
export const AppContext = createContext(null);
export const useApp = () => useContext(AppContext);

// fill puts view values into template actions: vars are keyed by the action text, e.g. {'.Masked': 'a***@x.com'}.
function fill(text, vars) {
  return split(text)
    .map(p => (typeof p === 'string' ? p : String(vars?.[p.action] ?? '')))
    .join('');
}

// useT returns t(key, vars): the template text in the page language as a string (labels, attributes, options).
export function useT() {
  const {lang} = useApp();
  return (key, vars) => fill(tr(lang, key), vars);
}

// T renders template text whose actions may be elements: {{code "x"}} becomes <Code>, others come from v.
export function T({k, v}) {
  const {lang} = useApp();
  return split(tr(lang, k)).map((p, i) => {
    if (typeof p === 'string') return p;
    const code = /^code "(.*)"$/.exec(p.action);
    if (code) return <Code key={i}>{code[1].replace(/\\"/g, '"')}</Code>;
    return <span key={i}>{v?.[p.action] ?? ''}</span>;
  });
}

// NoticeHere is the handler's notice beside the section an action leads back to (#at), where the page scrolls to; Alerts
// leaves such a notice out, so it shows once.
export function NoticeHere({data, at}) {
  return data.Notice && noticeSpot() === at ? <Notice text={data.Notice} /> : null;
}

function Notice({text}) {
  const t = useT();
  return (
    <div role="status">
      <Banner status="info" title={t('안내')} description={text} collapsible={false} />
    </div>
  );
}

// Alerts show the handler's problem (role=alert) and notice (role=status); the server already translated both.
export function Alerts({data}) {
  const t = useT();
  return (
    <>
      {data.Problem && (
        <div role="alert" id="problem">
          <Banner status="error" title={t('오류')} description={data.Problem} collapsible={false} />
        </div>
      )}
      {data.Notice && !noticeSpot() && <Notice text={data.Notice} />}
    </>
  );
}

const tones = {ok: 'success', warn: 'warning', off: 'neutral'};
// StateBadge shows a stored state with its text label, so color never carries the meaning alone.
export function StateBadge({state}) {
  const {lang} = useApp();
  const b = badge(lang, state);
  return <Badge variant={tones[b.tone] ?? 'neutral'} label={b.label} />;
}

// AgentLabel is human-agent-label: name / client / short id.
export function AgentLabel({agent}) {
  return agentLabelText(useApp().lang, agent);
}

export function agentLabelText(lang, agent) {
  const parts = [agent?.Name ? agentName(lang, agent.Name) : tr(lang, '이름 없는 에이전트')];
  if (agent?.Client) parts.push(tr(lang, agent.Client));
  if (agent?.Short) parts.push(agent.Short);
  return parts.join(' / ');
}

// ActionForm posts its named fields (Astryx inputs take htmlName) plus hidden values to /web/api as JSON.
// The clicked submit button's name/value is included, as in a browser form post.
export function ActionForm({action, hidden, children, label, id}) {
  const {submit, busy} = useApp();
  const onSubmit = e => {
    e.preventDefault();
    const fields = {};
    for (const [k, v] of new FormData(e.currentTarget, e.nativeEvent.submitter)) if (typeof v === 'string') fields[k] = v;
    submit(action, {...fields, ...hidden});
  };
  return (
    <form id={id} onSubmit={onSubmit} aria-label={label} aria-busy={busy || undefined}>
      {children}
    </form>
  );
}

// NAME_MAX is the Go templates' maxlength for human and agent names: HTML counts UTF-16 units, so 80 admits 40 astral
// characters, and the server enforces 40 Unicode characters.
export const NAME_MAX = 80;

// PageTitle is the page's one h1.
export function PageTitle({children}) {
  return <Heading level={1}>{children}</Heading>;
}

// LinkMark is mockup B's brand mark: two linked rings, drawn in the accent color (decorative).
const LinkMark = () => (
  <svg className="brand-mark" viewBox="0 0 28 16" width="24" height="14" aria-hidden="true" focusable="false" fill="none" stroke="currentColor" strokeWidth="2.5">
    <circle cx="7" cy="8" r="5" />
    <circle cx="21" cy="8" r="5" />
    <path d="M12 8h4" />
  </svg>
);

function Brand({href}) {
  const content = (
    <>
      <LinkMark />
      <Text weight="bold" size="lg">
        KnowsLink
      </Text>
    </>
  );
  return href ? <a className="brand" href={href} aria-label="KnowsLink">{content}</a> : <span className="brand">{content}</span>;
}

// ModeSelect comes after the screen (mode-select.jsx): the selector box is the heaviest part of the public header, and
// nothing on the screen waits for it. Its place is kept, and a chunk that will not load leaves the place empty.
const ModeBox = lazy(() => import('./mode-select.jsx').catch(() => ({default: () => null})));
export const ModeSelect = ({size}) => (
  <span className="mode-box">
    <Suspense fallback={null}>
      <ModeBox size={size} />
    </Suspense>
  </span>
);

// LangNav is lang-nav: browser language links, or the saved setting with a link to change it.
export function LangNav({data}) {
  const {lang} = useApp();
  const t = useT();
  if (data.LangSaved) {
    return (
      <HStack gap={2} vAlign="center">
        <Text>{lang === 'en' ? 'English' : '한국어'}</Text>
        <a href="/home/account#language">{t('설정에서 변경')}</a>
      </HStack>
    );
  }
  const back = encodeURIComponent(data.Here || '/');
  return (
    <nav aria-label={t('언어')} className="lang">
      <a href={`/lang/ko?back=${back}`} lang="ko" aria-current={lang === 'ko' ? 'true' : undefined}>한국어</a>
      <span aria-hidden="true">/</span>
      <a href={`/lang/en?back=${back}`} lang="en" aria-current={lang === 'en' ? 'true' : undefined}>English</a>
    </nav>
  );
}

function Skip() {
  const t = useT();
  return <a className="skip" href="#main">{t('본문으로 건너뛰기')}</a>;
}

// Footer is landing-footer: policy links and the install document.
export function Footer({current}) {
  const {lang} = useApp();
  const t = useT();
  return (
    <footer className="footer">
      <Divider />
      <HStack gap={4} wrap="wrap">
        <a href="/privacy" aria-current={current === 'privacy' ? 'page' : undefined}>{t('개인정보처리방침')}</a>
        <a href="/terms" aria-current={current === 'terms' ? 'page' : undefined}>{t('서비스 약관')}</a>
        {current && <a href="/">{t('홈')}</a>}
        <a hrefLang={lang} href={`https://github.com/tourbut/KnowsLink/blob/main/${lang === 'en' ? 'README.en.md' : 'README.md'}`}>{t('사용 문서')}</a>
        <a href="#main">{t('맨 위로')}</a>
      </HStack>
    </footer>
  );
}

// PublicShell is the "head" frame: brand and an optional page menu (nav), then settings and sign-out for a member or
// the language links.
export function PublicShell({data, children, footer, nav}) {
  const t = useT();
  const end = (
    <HStack gap={3} vAlign="center" wrap="wrap" className="shell-end">
      {data.Member ? (
        <>
          <a href="/home/account">{t('설정')}</a>
          <ActionForm action="/auth/logout">
            <Button type="submit" variant="ghost" size="sm" label={t('로그아웃')} />
          </ActionForm>
        </>
      ) : (
        data.Here && <LangNav data={data} />
      )}
      <ModeSelect />
    </HStack>
  );
  return (
    <>
      <Skip />
      <TopNav label="KnowsLink" heading={<Brand />} startContent={nav} endContent={end} />
      <main id="main" tabIndex={-1} className="page">
        <VStack gap={5}>{children}</VStack>
      </main>
      {footer}
    </>
  );
}

// The server's "conversations" section is the home overview (connection state, waiting items, recent messages).
const sections = [
  ['conversations', '/home', '홈'],
  ['friends', '/home/friends', '친구'],
  ['agents', '/home/agents', '에이전트'],
  ['memory', '/home/memory', '메모리'],
];

// MemberShell is human-head + human-nav: brand to home, the four sections and settings (display mode lives there).
export function MemberShell({data, children}) {
  const t = useT();
  return (
    <>
      <Skip />
      <TopNav
        label={t('주요 메뉴')}
        heading={<Brand href="/home" />}
        startContent={[...sections, ['account', '/home/account', '설정']].map(([key, href, label]) => (
          <TopNavItem key={key} label={t(label)} href={href} isSelected={data.Section === key} />
        ))}
      />
      <main id="main" tabIndex={-1} className="page">
        <VStack gap={5}>{children}</VStack>
      </main>
    </>
  );
}
