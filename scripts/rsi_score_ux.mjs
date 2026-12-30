// 사용자 편의성 지표 8b(휴대폰 화면), 8c(키보드·낭독), 8f(뜨는 시간)를 한 번에 잰다.
// 지어낸 데이터로 답하는 가짜 /web/api 뒤에서 빌드한 웹 앱을 헤드리스 Chrome으로 연다. 릴레이·DB·운영·회원 데이터는 쓰지 않는다.
// 사용: node rsi_score_ux.mjs <빌드 폴더> <axe.min.js> <chrome 실행 파일> <새 결과 폴더>
import {createServer} from 'node:http';
import {readFileSync, writeFileSync, mkdirSync} from 'node:fs';
import {spawn} from 'node:child_process';
import {gzipSync} from 'node:zlib';
import {extname, join, resolve, sep} from 'node:path';

const [dist, axePath, chromePath, out] = process.argv.slice(2);
if (!out) throw new Error('사용: node rsi_score_ux.mjs <빌드 폴더> <axe.min.js> <chrome> <새 결과 폴더>');
mkdirSync(out, {recursive: true});
const root = resolve(dist);
const axe = readFileSync(axePath, 'utf8');
const sleep = ms => new Promise(r => setTimeout(r, ms));

// ---- 지어낸 데이터: internal/relay의 화면 값과 같은 이름. 긴 이름 하나를 일부러 넣는다.
const long = '아주 긴 이름을 쓰는 우리 팀의 자료 정리 에이전트 이름입니다';
const ag = (n, Name, Client, Status = '등록됨') => ({ID: `agent_${String(n).repeat(22)}`, Name, Client, Status, Short: String(n).repeat(6)});
const own = [ag(1, 'Claude Code', 'Claude Code'), ag(2, long, 'Grok Bot'), ag(3, '이름 없는 에이전트', 'Codex', '연결 필요')];
const friends = [{ID: 'f1', Name: '민지', State: 'active', Generation: 1}, {ID: 'f2', Name: 'Alexandria Montgomery-Fitzgerald', State: 'active', Generation: 1}];
const requests = [
  {ID: 'f3', Name: '서준', State: 'pending', Incoming: true, Generation: 1, Exp: '2026-12-31 12:00:00 KST'},
  {ID: 'f4', Name: '요청 대기', State: 'pending', CodeTail: 'a1B2', Generation: 1, Exp: '2026-12-31 12:00:00 KST'},
  {ID: 'f5', Name: '지우', State: 'blocked', Generation: 0},
];
const conv = [
  {ID: 'c1', Name: '민지', FromName: 'Claude Code', ToName: '민지의 비서', State: 'delivered', URL: '/home/conversation?from=a&to=b'},
  {ID: 'c2', Name: 'Alexandria Montgomery-Fitzgerald', FromName: long, ToName: 'Research helper', State: 'pending', URL: '/home/conversation?from=c&to=d'},
];
const resume = Object.fromEntries(own.map((a, i) => [a.ID, i < 2 ? {State: '키 등록됨', Next: '앱에서 연결 상태를 확인하세요. 이 화면은 온라인 여부를 확인하지 않습니다.', Link: '', LinkText: ''} : {State: '활성 키 없음', Next: '이 에이전트로 다시 연결하려면 연결·키 관리에서 새 키 추가로 시작하세요. 쓰지 않는 에이전트라면 직접 철회할 수 있습니다.', Link: '/home/legacy#agents', LinkText: '연결·키 관리'}]));
const usage = Object.fromEntries(own.map((a, i) => [a.ID, {Via: '원격', When: i ? '기록 없음' : 'Dec 30, 3:04 PM'}]));
const base = {Name: '하늘', Masked: 'h***@example.test', Code: 'k7Qm2'.repeat(8) + 'abc', SelfConnected: true, Recent: false, Attempt: 'x'.repeat(43), Own: own, Friends: friends, Requests: requests, PendingGates: 1, Conversations: conv, Resume: resume, Usage: usage};
const mem = (n, Text) => ({ID: `00000000-0000-4000-8000-00000000000${n}`, Text, When: 'Dec 30, 3:04 PM', Size: '1.2 KB'});
const use = (Items, Size) => ({Items, Size});
const memory = {...base, Section: 'memory', Title: '내 메모리', Recent: true, Items: 3, MaxItems: 1000, Bytes: 4096, MaxBytes: 10485760, Size: '4 KB', MaxSize: '10 MB', User: use(3, '4 KB'), Agents: own.slice(0, 2).map(a => ({...a, ...use(0, '0 B')})), Gone: [], Scope: '', Query: '', FilesOn: true, Files: 1, MaxFiles: 100, FilesSize: '12 KB', FileMax: '10 MB', FileMinutes: 60, Memories: [mem(1, '회의는 매주 화요일 오전 10시.'), mem(2, `긴 줄 ${'https://example.test/path/'.repeat(8)}`), mem(3, '여러 줄\n'.repeat(12))], Next: 'cursor'};
const routine = a => ({Agent: a, Registered: false});
const agents = {...base, Section: 'agents', Title: '에이전트', Unnamed: [own[2]], Attempts: [], Grants: [], GrantKinds: ['orca.decision/v1', 'orca.answer/v1'], Routines: own.slice(0, 2).map(routine), ClaudeRoutines: [routine(own[0])], ClaudeGuard: '{\n  "permissions": {"deny": ["mcp__knowslink__knowslink_send"]}\n}'};

// 12화면 고정 목록: [이름, 주소, 화면 이름, 데이터, 열기 전에 펼칠 것]
const screens = [
  ['landing', '/', 'start', {Title: '서비스 안내와 시작하기', Google: true, Here: '/'}],
  ['consent', '/remote/consent/abc', 'remote', {Title: '원격 호스트 연결', ID: 'abc', CSRF: 'x', Name: 'Claude Code', Redirect: 'http://localhost:53124/callback', AgentName: 'Claude Code', Own: own.slice(0, 2), Reattach: '', Here: '/remote/consent/abc'}],
  ['home', '/home', 'human-home', {...base, Section: 'conversations', Title: '홈'}],
  ['friends', '/home/friends', 'human-friends', {...base, Section: 'friends', Title: '친구'}],
  ['friend', '/home/friends/f1', 'human-friend', {...base, Section: 'friends', Title: '민지 — 친구', Peer: friends[1], Agents: [ag(7, 'Research helper', 'Claude Code')]}, true],
  ['agents', '/home/agents', 'human-agents', agents],
  ['agents-advanced', '/home/agents#advanced', 'human-agents', agents, true],
  ['memory', '/home/memory', 'human-memory', memory, true],
  ['settings', '/home/account', 'human-account', {...base, Section: 'account', Title: '설정', Lang: 'ko'}],
  ['new', '/home/new?peer=f1', 'human-new', {...base, Section: 'conversations', Title: '새 대화', Peer: friends[1], Agents: [ag(7, 'Research helper', 'Claude Code'), ag(8, long, 'Codex')]}],
  ['conversation', '/home/conversation?from=a&to=b', 'human-conversation', {...base, Section: 'conversations', Title: '대화', From: own[0], To: ag(7, 'Research helper', 'Claude Code'), Peer: friends[1], CanSend: true, ConversationID: 'c1', Messages: [{ID: 'm1', Author: '하늘', Agent: 'Claude Code', Short: '111111', Text: '안녕! 내일 자료 부탁해.', When: 'Dec 30, 3:04 PM', State: 'delivered', Authorship: 'owner'}, {ID: 'm2', Author: '민지', Agent: 'Research helper', Short: '777777', Text: `여기 있어: ${'https://example.test/very/long/'.repeat(5)}`, When: 'Dec 30, 3:05 PM', State: 'pending', Authorship: 'agent'}]}],
  ['refusal', '/home/receipts', 'refusal', {Title: '내 메모리', Problem: '이 작업은 5분 안의 로그인 신원 재확인이 필요합니다.', Back: '/home/memory', Reauth: true}],
];

// ---- 가짜 서버. 운영은 Cloudflare 터널 뒤라 gzip으로 준다.
const types = {'.js': 'text/javascript', '.css': 'text/css', '.html': 'text/html; charset=utf-8', '.svg': 'image/svg+xml', '.woff2': 'font/woff2'};
const index = readFileSync(join(root, 'index.html'));
const bodies = new Map(screens.map(x => [new URL(x[1], 'http://x').pathname, x]));
const serve = lang => createServer((q, r) => {
  const path = new URL(q.url, 'http://x').pathname;
  const send = (type, body, extra = {}) => {
    r.writeHead(200, {'Content-Type': type, 'Content-Encoding': 'gzip', ...extra});
    r.end(gzipSync(body));
  };
  if (path.startsWith('/web/api')) {
    const x = bodies.get(path.slice(8));
    return x ? send('application/json', JSON.stringify({page: x[2], data: x[2] === 'human-account' ? {...x[3], Lang: lang} : x[3]}), {'Content-Language': lang, 'Cache-Control': 'no-store'}) : r.writeHead(404).end();
  }
  if (path.startsWith('/assets/')) {
    const file = resolve(root, '.' + path);
    if (!file.startsWith(root + sep)) return r.writeHead(404).end();
    try {
      return send(types[extname(file)] ?? 'application/octet-stream', readFileSync(file));
    } catch {
      return r.writeHead(404).end();
    }
  }
  send(types['.html'], index);
});
const servers = {ko: serve('ko'), en: serve('en')};
const origin = {};
for (const [l, x] of Object.entries(servers)) {
  await new Promise(r => x.listen(0, '127.0.0.1', r));
  origin[l] = `http://127.0.0.1:${x.address().port}`;
}

// ---- Chrome
const chrome = spawn(chromePath, ['--headless=new', '--remote-debugging-port=0', `--user-data-dir=${resolve(out, 'profile')}`, '--no-first-run', '--no-default-browser-check', '--disable-extensions', 'about:blank'], {stdio: ['ignore', 'ignore', 'pipe']});
const wsURL = await new Promise((ok, no) => {
  let buf = '';
  chrome.stderr.on('data', d => {
    buf += d;
    const m = /ws:\/\/\S+/.exec(buf);
    if (m) ok(m[0]);
  });
  chrome.on('exit', c => no(new Error(`chrome 종료 ${c}: ${buf}`)));
});
const ws = new WebSocket(wsURL);
await new Promise(r => (ws.onopen = r));
let seq = 0;
const wait = new Map();
ws.onmessage = e => {
  const m = JSON.parse(e.data);
  if (m.id) {
    wait.get(m.id)(m);
    wait.delete(m.id);
  }
};
const raw = (method, params = {}, sessionId) => new Promise((ok, no) => {
  wait.set(++seq, m => (m.error ? no(new Error(`${method}: ${m.error.message}`)) : ok(m.result)));
  ws.send(JSON.stringify({id: seq, method, params, sessionId}));
});

// 탭 하나. 초점은 탭마다 따로 흉내 낸다. 움직임을 꺼 초점 모양을 바로 읽는다.
async function newTab(lang) {
  const {browserContextId} = await raw('Target.createBrowserContext');
  const {targetId} = await raw('Target.createTarget', {url: 'about:blank', browserContextId});
  const {sessionId} = await raw('Target.attachToTarget', {targetId, flatten: true});
  const cdp = (m, p) => raw(m, p, sessionId);
  const js = async expression => {
    const r = await cdp('Runtime.evaluate', {expression, awaitPromise: true, returnByValue: true});
    if (r.exceptionDetails) throw new Error(JSON.stringify(r.exceptionDetails).slice(0, 400));
    return r.result.value;
  };
  for (const d of ['Page', 'Runtime', 'Network']) await cdp(`${d}.enable`);
  await cdp('Emulation.setFocusEmulationEnabled', {enabled: true});
  await cdp('Emulation.setDeviceMetricsOverride', {width: 390, height: 844, deviceScaleFactor: 2, mobile: true});
  const open = async screen => {
    await cdp('Page.navigate', {url: 'about:blank'});
    await cdp('Page.navigate', {url: origin[lang] + screen[1]});
    for (let i = 0; !(await js(`!!document.querySelector('main h1')`)); i++) {
      if (i > 300) throw new Error(`${screen[0]}: 화면이 뜨지 않음`);
      await sleep(100);
    }
  };
  return {cdp, js, open, close: () => raw('Target.closeTarget', {targetId})};
}

// 8b: 옆으로 밀림, 화면 밖으로 잘림, 24px보다 작은 누름 자리(WCAG 2.5.8의 간격·문장 속 예외 적용), 44px보다 낮은 주요 단추.
const PHONE = `(() => {
  const W = document.documentElement.clientWidth;
  const shown = e => { const r = e.getBoundingClientRect(), s = getComputedStyle(e); return r.width > 1 && r.height > 1 && s.visibility !== 'hidden' && !e.closest('[aria-hidden=true]') && !e.closest('.skip'); };
  const name = e => (e.getAttribute('aria-label') || e.innerText || e.labels?.[0]?.innerText || e.id || e.tagName).trim().replace(/\\s+/g, ' ').slice(0, 50);
  const scrolls = e => { for (let p = e.parentElement; p; p = p.parentElement) if (/auto|scroll/.test(getComputedStyle(p).overflowX)) return true; return false; };
  const cut = [...document.querySelectorAll('body *')].filter(e => shown(e) && e.getBoundingClientRect().right > W + 1 && !scrolls(e)).map(name);
  // 라디오와 체크박스는 글까지 누를 수 있으므로 label과 합친 자리로 잰다.
  const box = e => { let r = e.getBoundingClientRect(); let a = {l: r.left, t: r.top, r: r.right, b: r.bottom}; if (/radio|checkbox/.test(e.type)) for (const l of e.labels ?? []) { r = l.getBoundingClientRect(); a = {l: Math.min(a.l, r.left), t: Math.min(a.t, r.top), r: Math.max(a.r, r.right), b: Math.max(a.b, r.bottom)}; } return {...a, w: a.r - a.l, h: a.b - a.t, x: (a.l + a.r) / 2, y: (a.t + a.b) / 2}; };
  const all = [...document.querySelectorAll('a[href],button,input:not([type=hidden]),select,textarea,summary,[role=tab],[role=combobox]')].filter(e => shown(e) || (/radio|checkbox/.test(e.type) && [...(e.labels ?? [])].some(shown))).map(e => ({e, b: box(e)}));
  const inline = e => e.tagName === 'A' && getComputedStyle(e).display === 'inline' && [...e.parentElement.childNodes].some(n => n !== e && n.textContent.trim().length > 1);
  const small = b => b.w < 24 || b.h < 24;
  const near = (o, p) => { // 24px 원이 다른 자리나 다른 작은 자리의 원과 겹치는가
    if (small(p.b)) return Math.hypot(o.b.x - p.b.x, o.b.y - p.b.y) < 24;
    const dx = Math.max(p.b.l - o.b.x, 0, o.b.x - p.b.r), dy = Math.max(p.b.t - o.b.y, 0, o.b.y - p.b.b);
    return Math.hypot(dx, dy) < 12;
  };
  const tiny = all.filter(o => small(o.b) && !inline(o.e) && all.some(p => p !== o && !p.e.contains(o.e) && !o.e.contains(p.e) && near(o, p))).map(o => name(o.e) + ' ' + Math.round(o.b.w) + 'x' + Math.round(o.b.h));
  const low = all.filter(o => o.e.matches('main button, main a[class*=button]') && o.b.h < 44).map(o => name(o.e) + ' ' + Math.round(o.b.h));
  return {scroll: document.documentElement.scrollWidth > W, cut: [...new Set(cut)].slice(0, 5), tiny, targets: all.length, low: low.length, lowOf: all.filter(o => o.e.matches('main button, main a[class*=button]')).length};
})()`;

// 초점을 받기 전 모양을 모두 적어 두고, Tab으로 닿을 때마다 견준다.
const LOOKS = `(() => {
  const look = x => { const s = getComputedStyle(x), a = getComputedStyle(x, '::after'); return [s.outlineStyle, s.outlineWidth, s.outlineColor, s.boxShadow, s.borderColor, s.backgroundColor, s.textDecorationLine, a.outlineStyle, a.boxShadow, a.borderColor].join('|'); };
  window.klLook = e => [e, e.parentElement, e.parentElement?.parentElement, ...(e.labels ?? []), e.nextElementSibling].filter(Boolean).map(look).join('#');
  window.klName = e => (e.getAttribute('aria-label') || e.innerText || e.labels?.[0]?.innerText || e.id || e.outerHTML).trim().slice(0, 60);
  window.klSeen = new Set();
  document.activeElement?.blur();
  window.klOff = new Map([...document.querySelectorAll('body *')].map(e => [e, klLook(e)]));
})()`;
const STEP = `(() => { const e = document.activeElement; if (!e || e === document.body) return null; if (klSeen.has(e)) return {again: true}; klSeen.add(e); return {name: klName(e), visible: klLook(e) !== klOff.get(e)}; })()`;
// Tab 차례에서 일부러 뺀 것(라디오 묶음의 나머지, 고르지 않은 탭, tabindex=-1)은 화살표 등 다른 길이 있는 양식이라 빼고 센다.
const MISSED = `(() => { const groups = new Set([...klSeen].filter(e => e.type === 'radio').map(e => e.name)); return [...document.querySelectorAll('a[href],button,input:not([type=hidden]),select,textarea,summary')].filter(e => { const r = e.getBoundingClientRect(); return r.width > 0 && r.height > 0 && getComputedStyle(e).visibility !== 'hidden' && !e.disabled && !klSeen.has(e) && !e.closest('[aria-hidden=true]') && !(e.type === 'radio' && groups.has(e.name)) && !(e.getAttribute('role') === 'tab' && e.getAttribute('aria-selected') !== 'true'); }).map(klName); })()`;

// 8c: axe 위반과, Tab만으로 닿지 않는 자리, 초점이 보이지 않는 자리.
async function keyboard({cdp, js}) {
  await js(axe + ';1');
  const violations = await js(`axe.run(document, {runOnly: {type: 'tag', values: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa']}, rules: {'target-size': {enabled: false}}}).then(r => r.violations.map(v => v.id + ' x' + v.nodes.length + ': ' + v.nodes.map(n => n.target.join(' ')).join(', ').slice(0, 200)))`);
  await js(LOOKS);
  const unseen = [];
  for (let i = 0, end = 0; i < 300 && end < 2; i++) {
    for (const type of ['keyDown', 'keyUp']) await cdp('Input.dispatchKeyEvent', {type, key: 'Tab', code: 'Tab', windowsVirtualKeyCode: 9});
    await sleep(60);
    const f = await js(STEP);
    if (!f || f.again) end++;
    else if (!f.visible) unseen.push(f.name);
  }
  return {violations, unseen, missed: await js(MISSED)};
}

const result = {phone: [], keyboard: [], load: []};
try {
  const jobs = ['ko', 'en'].flatMap(lang => screens.map(s => [lang, s]));
  const done = new Map();
  const worker = async () => {
    for (let job; (job = jobs.shift()); ) {
      const [lang, s] = job;
      const t = await newTab(lang);
      await t.cdp('Emulation.setEmulatedMedia', {features: [{name: 'prefers-reduced-motion', value: 'reduce'}]});
      await t.open(s);
      await sleep(400);
      // 접힌 곳을 모두 편다(안에 든 것까지).
      if (s[4]) for (let i = 0; i < 3; i++) {
        await t.js(`document.querySelectorAll('main button[aria-expanded=false]:not([aria-haspopup])').forEach(b => b.click())`);
        await sleep(400);
      }
      const p = await t.js(PHONE);
      const {data} = await t.cdp('Page.captureScreenshot', {format: 'png', captureBeyondViewport: true});
      writeFileSync(join(out, `${s[0]}-${lang}.png`), Buffer.from(data, 'base64'));
      const k = await keyboard(t);
      done.set(`${s[0]}/${lang}`, [p, k]);
      await t.close();
    }
  };
  await Promise.all(Array.from({length: 4}, worker));
  for (const lang of ['ko', 'en']) for (const s of screens) {
    const screen = `${s[0]}/${lang}`, [p, k] = done.get(screen);
    result.phone.push({screen, pass: !p.scroll && !p.cut.length && !p.tiny.length, ...p});
    result.keyboard.push({screen, pass: !k.violations.length && !k.unseen.length && !k.missed.length, ...k});
  }
  // 8f: Lighthouse 휴대폰 회선(왕복 150ms, 1.6Mbps)에서 빈 캐시로 첫 화면과 홈을 10번씩. CPU는 늦추지 않는다: 늦추면
  // 그 PC에서 도는 다른 일에 따라 값이 1.5배 넘게 흔들려 두 사람이 같은 값을 얻지 못한다.
  await Promise.all([screens[0], screens[2]].map(async s => {
    const t = await newTab('ko');
    await t.cdp('Network.setCacheDisabled', {cacheDisabled: true});
    await t.cdp('Network.emulateNetworkConditions', {offline: false, latency: 150, downloadThroughput: 1638.4 * 1024 / 8, uploadThroughput: 750 * 1024 / 8});
    for (let i = 0; i < 10; i++) {
      await t.open(s);
      await sleep(500);
      result.load.push({screen: s[0], lcp: Math.round(await t.js(`new Promise(ok => { new PerformanceObserver(l => ok(l.getEntries().at(-1).startTime)).observe({type: 'largest-contentful-paint', buffered: true}); setTimeout(() => ok(-1), 2000); })`))});
    }
  }));
} finally {
  await raw('Browser.close').catch(() => {});
  for (const x of Object.values(servers)) x.close();
}
const sorted = result.load.map(l => l.lcp).sort((a, b) => a - b);
if (sorted[0] <= 0) throw new Error('LCP를 재지 못했다');
result.summary = {
  '8b': {pass: result.phone.filter(p => p.pass).length, n: result.phone.length, low44: result.phone.reduce((a, p) => a + p.low, 0), buttons: result.phone.reduce((a, p) => a + p.lowOf, 0)},
  '8c': {pass: result.keyboard.filter(p => p.pass).length, n: result.keyboard.length},
  '8f': {p75ms: sorted[Math.ceil(sorted.length * 0.75) - 1], n: sorted.length},
};
writeFileSync(join(out, 'result.json'), JSON.stringify(result, null, 1));
console.log(JSON.stringify(result.summary));
process.exit(0);
