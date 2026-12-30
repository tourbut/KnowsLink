// Text comes from the server's dictionary (i18n/dict.json and badges.json, kept equal to the Go tables by TestWebDictionary):
// the Korean template text is the key and English falls back to Korean, as in internal/relay/i18n.go.
import badges from './i18n/badges.json' with {type: 'json'};

const hangul = /[가-힣ㄱ-ㆎ]/;
const quote = s => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');

let en = {};
let patterns = [];

// loadLang brings in the English table before an English screen is drawn. It is its own chunk, so a Korean page never
// downloads it.
export async function loadLang(lang) {
  if (lang !== 'en' || patterns.length) return;
  en = (await import('./i18n/dict.json', {with: {type: 'json'}})).default.en;
  patterns = patternsOf(en);
}

// Pattern keys (%s translates the capture again, %v keeps it verbatim), built like enPatterns in i18n.go.
const patternsOf = table => Object.entries(table)
  .filter(([k]) => /%[sv]/.test(k))
  .map(([key, value]) => {
    const verbs = [];
    const expr = key
      .split(/(%[sv])/)
      .map(p => {
        if (p !== '%s' && p !== '%v') return quote(p);
        verbs.push(p[1]);
        return '(.*?)';
      })
      .join('');
    return {re: new RegExp(`^${expr}$`, 's'), value, verbs};
  });

export function tr(lang, s) {
  if (typeof s !== 'string') return '';
  if (lang !== 'en' || !hangul.test(s)) return s;
  if (Object.hasOwn(en, s)) return en[s];
  for (const p of patterns) {
    const m = p.re.exec(s);
    if (!m) continue;
    let out = p.value;
    p.verbs.forEach((verb, i) => {
      out = out.replace(`%${verb}`, verb === 's' ? tr(lang, m[i + 1]) : m[i + 1]);
    });
    return out;
  }
  return s;
}

// split cuts translated template text into plain runs and {{action}} runs: 'A {{.Masked}}.' -> ['A ', {action: '.Masked'}, '.'].
export function split(text) {
  return text
    .split(/(\{\{.*?\}\})/)
    .filter(Boolean)
    .map(p => (p.startsWith('{{') ? {action: p.slice(2, -2).trim()} : p));
}

// agentName translates only the two server-made agent labels; a person's own name is never translated.
export function agentName(lang, name) {
  return name === '이름 없는 에이전트' || name === '확인할 수 없는 에이전트' ? tr(lang, name) : (name ?? '');
}

// badge gives a stored state's tone, mark and label in the page language (badges in i18n.go).
export function badge(lang, state) {
  const b = badges[state] ?? ['off', '—', state, state];
  return {tone: b[0], mark: b[1], label: lang === 'en' ? b[3] : b[2]};
}
