// The one call layer for /web/api. Every answer becomes {page, data}, {next}, or a thrown ApiError that carries the
// server's {error:{code,message,data}} object, so screens never read a response themselves.
// code is the server's reason string (the internal API's data.reason value); see D05 '/web/api'.
export const PREFIX = '/web/api';

export class ApiError extends Error {
  constructor(status, code, message, data = null, lang = 'ko') {
    super(message || code);
    Object.assign(this, {status, code, data, lang});
  }
}

// inApp mirrors webAPIPath in internal/relay/web_api.go: only these paths open inside the app; any other URL
// (policy pages, the Google callback, another site) is a full browser navigation.
export function inApp(path) {
  if (path === '/' || path.startsWith('/lang/')) return true;
  if (path === '/auth/google/callback') return false;
  return ['/auth/', '/home', '/connect/', '/remote/consent/'].some(p => path.startsWith(p));
}

let early = null;
// prefetch asks for the opening screen's data while the app is still downloading; the first call for it takes the answer.
export function prefetch(path, fetchImpl) {
  early = {path, answer: call(path, undefined, fetchImpl)};
  early.answer.catch(() => {}); // the call that takes it handles the failure
}

// call GETs path, or POSTs fields as a flat JSON object of strings (the only body /web/api accepts).
export async function call(path, fields, fetchImpl = globalThis.fetch) {
  const {path: asked, answer} = early ?? {};
  early = null;
  if (!fields && asked === path) return answer;
  const init = {credentials: 'same-origin', headers: {Accept: 'application/json'}};
  if (fields) {
    init.method = 'POST';
    init.headers['Content-Type'] = 'application/json';
    init.body = JSON.stringify(Object.fromEntries(Object.entries(fields).map(([k, v]) => [k, String(v ?? '')])));
  }
  let res;
  try {
    res = await fetchImpl(PREFIX + path, init);
  } catch {
    throw new ApiError(0, 'network');
  }
  const lang = res.headers.get('Content-Language') === 'en' ? 'en' : 'ko';
  let body;
  try {
    body = await res.json();
  } catch {
    throw new ApiError(res.status, 'bad_response', '', null, lang);
  }
  if (body && typeof body.error === 'object' && body.error) {
    const e = body.error;
    const code = typeof e.code === 'string' && e.code ? e.code : 'error';
    throw new ApiError(res.status, code, typeof e.message === 'string' ? e.message : '', e.data ?? null, lang);
  }
  if (res.ok && typeof body?.next === 'string') return {next: body.next, lang};
  if (res.ok && typeof body?.page === 'string') return {page: body.page, data: body.data ?? {}, status: res.status, lang};
  throw new ApiError(res.status, 'bad_response', '', null, lang);
}
