// Screen state from one /web/api answer. Each answer carries its own number n, which the app uses as the page key:
// a new answer redraws the page from the server's values even when it names the same page, so typed text and
// consent checks never carry over to the next action (a sent message, a granted approval).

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
