// Screen state from one /web/api answer. Each answer carries its own number n, which the app uses as the page key:
// a new answer redraws the page from the server's values even when it names the same page, so typed text and
// consent checks never carry over to the next action (a sent message, a granted approval).
import {tr} from './i18n.js';

export function answerView(r, n) {
  return {page: r.page, data: r.data, status: r.status, lang: r.lang, n};
}

// errorView keeps a refused page the server named; any other failure draws the app's error page.
export function errorView(e, n) {
  const lang = e.lang ?? 'ko';
  return e.data?.page
    ? {page: e.data.page, data: e.data.view ?? {}, status: e.status, lang, n}
    : {page: 'error', data: {code: e.code, message: e.message, lang}, status: e.status, lang, n};
}

// hashID decodes a URL fragment into an element id; a malformed escape (#%E0) gives no target instead of throwing.
export function hashID(hash) {
  try {
    return decodeURIComponent(hash.slice(1));
  } catch {
    return '';
  }
}

// keepLang redraws an admission refusal (429) in the language the app already showed: admission answers before the
// session is read, so it speaks the browser default even to a member who chose English. Server text is Korean keyed.
export function keepLang(v, lang) {
  if (v.status !== 429 || !lang || v.lang === lang) return v;
  const d = v.data ?? {};
  return {...v, lang, data: {...d, Title: tr(lang, d.Title), Problem: tr(lang, d.Problem), message: tr(lang, d.message), lang}};
}

const RELOAD_KEY = 'kl-chunk-reload';
// reloadOnce reloads the page when a screen chunk will not load: a tab opened before a redeploy asks for a file the
// new build no longer has. A flag in sessionStorage allows one reload, so a chunk that still fails shows the error page.
export function reloadOnce(storage = globalThis.sessionStorage, reload = () => location.reload()) {
  try {
    if (storage.getItem(RELOAD_KEY)) return false;
    storage.setItem(RELOAD_KEY, '1');
  } catch {
    return false; // without storage a reload could repeat forever
  }
  reload();
  return true;
}

// reloadDone clears the flag once a screen loads, so a later redeploy may reload again.
export function reloadDone(storage = globalThis.sessionStorage) {
  try {
    storage.removeItem(RELOAD_KEY);
  } catch {
    // nothing to clear
  }
}

// browserLang names the page language before any answer does: ko for a Korean browser, otherwise en.
export const browserLang = tag => (/^ko/i.test(tag ?? '') ? 'ko' : 'en');

// asSelector: four or more choices are a selector box, fewer stay a radio list (mockup B).
export const asSelector = count => count >= 4;

// Sections an action's redirect points at (#routines): the page scrolls there, so its notice is drawn there too.
const spots = ['grants', 'routines', 'claude-routines', 'my-code', 'language', 'agents'];
export function noticeSpot(hash = globalThis.location?.hash ?? '') {
  const id = hashID(hash);
  return spots.includes(id) ? id : '';
}
