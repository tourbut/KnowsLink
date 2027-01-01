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
    : {page: 'error', data: {code: e.code, message: e.code === 'unavailable' ? unavailable : e.message, lang}, status: e.status, lang, n};
}

// A bare 503 (server or storage down) carries no message: say it in the server's own 503 words (serverUnavailable), which
// claim nothing about whether a submit took effect. The error page translates it.
const unavailable = '지금 서버가 데이터를 읽거나 저장하지 못합니다. 잠시 뒤 다시 시도하세요.';

// heldReason is why the remote-return page stays put: the friend request sent with the approval was held by the
// person's own limit (held) or the service's (held-service). Empty for any other answer, which goes to the app at once.
export function heldReason(friend) {
  if (friend === 'held') return '친구 요청은 보내지 않았습니다. 수락을 기다리는 내 요청이 상한에 닿았습니다. 친구 화면에서 보낸 요청을 정리한 뒤 다시 보내세요.';
  if (friend === 'held-service') return '친구 요청은 보내지 않았습니다. 지금은 서비스 전체의 친구 수나 수락을 기다리는 요청이 상한에 닿아 새 요청을 보낼 수 없습니다. 나중에 친구 화면에서 다시 보내세요.';
  return '';
}

const AUTO_KEY = 'kl-google-auto';
// autoGoogle says what the remote consent page does with a person who has no session at all (SignedOut): 'go' sends
// them on to Google by itself, once per request; 'again' is that request coming back (cancel, failure, back, reload)
// and keeps the button with why; '' is everyone else, and a browser that cannot keep the mark, so it never repeats.
export function autoGoogle(data, storage) {
  if (!data.Login || !data.SignedOut || !data.ID) return '';
  try {
    storage ??= globalThis.localStorage; // a browser that blocks storage throws on this read itself
    const done = JSON.parse(storage.getItem(AUTO_KEY) ?? '[]');
    if (done.includes(data.ID)) return 'again';
    const kept = JSON.stringify([data.ID, ...done].slice(0, 20)); // recent requests only; one lives 10 minutes
    storage.setItem(AUTO_KEY, kept);
    return storage.getItem(AUTO_KEY) === kept ? 'go' : '';
  } catch {
    return '';
  }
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
export function reloadOnce(storage, reload = () => location.reload()) {
  try {
    storage ??= globalThis.sessionStorage;
    if (storage.getItem(RELOAD_KEY)) return false;
    storage.setItem(RELOAD_KEY, '1');
  } catch {
    return false; // without storage a reload could repeat forever
  }
  reload();
  return true;
}

// reloadDone clears the flag once a screen loads, so a later redeploy may reload again.
export function reloadDone(storage) {
  try {
    storage ??= globalThis.sessionStorage;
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
