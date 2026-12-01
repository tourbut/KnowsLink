// The one call layer for /web/api. Every answer becomes {page, data}, {next}, or a thrown ApiError that carries the
// server's {error:{code,message,data}} object, so screens never read a response themselves.
// shortcut: error code values are provisional; SAR-WEB-ASTRYX-WIRE-001-DEV fixes them against the Rust internal API.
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

// call GETs path, or POSTs fields as a flat JSON object of strings (the only body /web/api accepts).
export async function call(path, fields, fetchImpl = globalThis.fetch) {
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
