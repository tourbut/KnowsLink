// The app mirrors the server's pages: it GETs /web/api + the current URL and draws the screen the answer names
// (page), follows a redirect (next), or draws the refused page with its problem. Forms POST the same paths.
import {useCallback, useEffect, useRef, useState} from 'react';
import {Theme} from '@astryxdesign/core/theme';
import {Button} from '@astryxdesign/core/Button';
import {HStack} from '@astryxdesign/core/HStack';
import {Text} from '@astryxdesign/core/Text';
import {InternationalizationProvider} from '@astryxdesign/core/i18n';
import koKR from '@astryxdesign/core/locales/ko-KR.generated.js';
import {knowslinkTheme} from './themes/built/knowslink.js';
import {call, inApp} from './api.js';
import {appText} from './app-text.js';
import {loadLang, tr} from './i18n.js';
import {AppContext, PageTitle, PublicShell} from './ui.jsx';
import {loadPage, pages} from './pages/index.js';
import {answerView, browserLang, errorView, hashID, keepLang, reloadDone, reloadOnce} from './view.js';

const here = () => location.pathname + location.search;
const MODE_KEY = 'kl-mode';
// Astryx's own words (required marker, copy, close) in Korean; English is built in.
const astryxMessages = {ko: koKR};
// Before the first answer names the language, the loading line follows the browser.
const firstLang = browserLang(globalThis.navigator?.language);

function readMode() {
  try {
    const m = localStorage.getItem(MODE_KEY);
    return m === 'light' || m === 'dark' ? m : 'system';
  } catch {
    return 'system';
  }
}

// ErrorPage answers a failure that names no page (network, unknown route, a bare status).
function ErrorPage({data}) {
  const {lang} = data;
  const message = data.code === 'network' ? appText(lang, '서버에 연결하지 못했습니다. 잠시 뒤 다시 시도하세요.') : tr(lang, data.message);
  return (
    <PublicShell data={{}}>
      <PageTitle>{appText(lang, '화면을 열지 못했습니다.')}</PageTitle>
      <div role="alert">{message && <Text>{message}</Text>}</div>
      <HStack gap={4} wrap="wrap" vAlign="center">
        <Button variant="primary" label={appText(lang, '다시 시도')} onClick={() => location.reload()} />
        <a href="/">{tr(lang, '홈으로 이동')}</a>
      </HStack>
    </PublicShell>
  );
}

export function App() {
  const [view, setView] = useState(null); // {page, data, status, lang, n}
  const [busy, setBusy] = useState(false);
  const [mode, setModeState] = useState(readMode);
  const seq = useRef(0); // answers of a superseded request are dropped
  const shown = useRef(false);
  const shownLang = useRef(null); // the language of the last screen the server drew for this person

  const setMode = useCallback(m => {
    setModeState(m);
    try {
      localStorage.setItem(MODE_KEY, m);
    } catch {
      // the choice then lasts for this page only
    }
  }, []);

  const run = useCallback(async (path, fields) => {
    const n = ++seq.current;
    setBusy(true);
    try {
      let v;
      try {
        const r = await call(path, fields);
        if (n !== seq.current) return;
        if (r.next !== undefined) {
          follow(r.next, !fields);
          return;
        }
        v = answerView(r, n);
      } catch (e) {
        if (n !== seq.current) return;
        // An ended session opens the landing with its notice, like the server-rendered pages (expired in member.go).
        const from = new URL(path, location.href).pathname;
        if (e.code === 'invalid_auth' && !e.data && from !== '/') {
          follow(from === '/home/friends' ? '/?n=expired&next=friends' : '/?n=expired', true);
          return;
        }
        if (e.status === 0) e.lang = shownLang.current ?? firstLang; // no answer, so no language came with it
        v = keepLang(errorView(e, n), shownLang.current);
      }
      // The previous screen stays up (busy) until the new screen's chunk is in, so the view renders in one step.
      try {
        await Promise.all([loadPage(v.page, v.data), loadLang(v.lang)]);
      } catch {
        // A screen opened by a link reloads once to pick up a new build; a form answer is not re-requested.
        if (!fields && navigator.onLine !== false && reloadOnce()) return;
        v = errorView({code: 'network', lang: v.lang}, n);
      }
      if (n !== seq.current) return;
      reloadDone();
      if (v.status !== 429) shownLang.current = v.lang;
      setView(v);
    } finally {
      if (n === seq.current) setBusy(false);
    }
  }, []); // follow (below) only calls this same run again

  // follow opens a redirect target: inside the app when webAPIPath serves it, otherwise as a browser navigation
  // (Google sign-in, an OAuth client's redirect, policy pages).
  function follow(next, replace) {
    const u = new URL(next, location.href);
    if (u.origin !== location.origin || !inApp(u.pathname)) {
      location.assign(u.href);
      return;
    }
    history[replace ? 'replaceState' : 'pushState'](null, '', u.pathname + u.search + u.hash);
    run(u.pathname + u.search);
  }

  const navigate = useCallback(href => follow(href, false), []);
  const submit = useCallback((action, fields) => run(action, fields), [run]);

  useEffect(() => {
    // In-app links open without a page load; modified clicks, new tabs and other sites keep browser behaviour.
    const onClick = e => {
      if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
      const a = e.target.closest?.('a[href]');
      if (!a || (a.target && a.target !== '_self') || a.hasAttribute('download')) return;
      const u = new URL(a.href, location.href);
      if (u.origin !== location.origin || !inApp(u.pathname)) return;
      if (u.pathname === location.pathname && u.search === location.search && u.hash) return; // in-page anchor
      e.preventDefault();
      follow(u.pathname + u.search + u.hash, false);
    };
    const onPop = () => run(here());
    document.addEventListener('click', onClick);
    addEventListener('popstate', onPop);
    run(here());
    return () => {
      document.removeEventListener('click', onClick);
      removeEventListener('popstate', onPop);
    };
  }, [run]);

  // Each new screen sets the document language and title, then moves focus to its main region (or the hash target)
  // so keyboard and screen-reader users start at the new content.
  useEffect(() => {
    if (!view) return;
    document.documentElement.lang = view.lang;
    const title = view.data?.Title || '';
    document.title = title ? `${title} · KnowsLink` : 'KnowsLink';
    const target = (location.hash && document.getElementById(hashID(location.hash))) || document.getElementById('main');
    if (location.hash && target) target.scrollIntoView();
    // A hash also moves focus on the first screen: a re-check comes back as a fresh load to the place it left.
    if (shown.current || location.hash) target?.focus({preventScroll: !!location.hash});
    shown.current = true;
  }, [view]);

  const Page = view && (pages[view.page] ?? ErrorPage);
  const data = view?.page in pages ? view.data : {...view?.data, lang: view?.lang};
  return (
    <InternationalizationProvider locale={view?.lang ?? firstLang} messages={astryxMessages}>
      <Theme theme={knowslinkTheme} mode={mode}>
        <AppContext.Provider value={{lang: view?.lang ?? 'ko', page: view?.page, data, status: view?.status, busy, navigate, submit, mode, setMode}}>
          {Page ? <Page key={view.n} data={data} status={view.status} /> : <p role="status" className="loading">{appText(firstLang, '불러오는 중')}</p>}
        </AppContext.Provider>
      </Theme>
    </InternationalizationProvider>
  );
}
