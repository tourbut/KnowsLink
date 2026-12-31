// Screen components by the server's template name (the page field of a /web/api answer). Each page group is its own
// chunk: loadPage fetches the group a template belongs to, and pages then holds its components for a synchronous render.
// The name lists repeat each group's `export const pages` keys; test/pages.test.js checks they match.
export const groups = {
  start: ['start', 'verify', 'google-complete', 'refusal'],
  connect: ['remote', 'remote-return', 'device', 'connection'],
  agents: ['human-agents', 'human-account', 'human-name'],
  memory: ['human-memory'],
  home: ['human-home'],
  talk: ['human-friends', 'human-friend', 'human-new', 'human-conversation', 'human-gate', 'receipt', 'legacy-home'],
};

const loaders = {
  start: () => import('./start.jsx'),
  connect: () => import('./connect.jsx'),
  agents: () => import('./agents.jsx'),
  memory: () => import('./memory.jsx'),
  home: () => import('./home.jsx'),
  talk: () => import('./talk.jsx'),
};

export const groupOf = name => Object.keys(groups).find(g => groups[g].includes(name));

// groupAt guesses the group from the address, so its code can load beside the data. A redirect or refusal may still name
// another group, which loadPage then fetches.
export function groupAt(path) {
  if (path === '/' || path.startsWith('/lang/') || path.startsWith('/auth/')) return 'start';
  if (/^\/(connect|remote\/consent|home\/connections)\//.test(path)) return 'connect';
  if (/^\/home\/(agents|account|name)$/.test(path)) return 'agents';
  if (path === '/home') return 'home';
  return path === '/home/memory' ? 'memory' : 'talk';
}

export const pages = {};
// prepare[name](data) loads what that screen shows only for some data, before it is drawn.
const prepare = {};

export async function loadGroup(g) {
  const m = await loaders[g]();
  Object.assign(pages, m.pages);
  Object.assign(prepare, m.prepare);
}

// loadPage resolves once name's component, and what it needs for data, is loaded; a name no group holds (the app's
// error page) resolves at once.
export async function loadPage(name, data) {
  const g = groupOf(name);
  if (g && !(name in pages)) await loadGroup(g);
  await prepare[name]?.(data);
}
