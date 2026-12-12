// Drives server.mjs over stdio against a fake relay on 127.0.0.1: protocol, connect flow, arrival rule, refresh.
import assert from 'node:assert/strict'
import { spawn } from 'node:child_process'
import { createHash } from 'node:crypto'
import { existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { createServer } from 'node:http'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { createInterface } from 'node:readline'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'

const SERVER = fileURLToPath(new URL('./server.mjs', import.meta.url))
const until = async (f, ms = 5000) => {
  for (const end = Date.now() + ms; Date.now() < end; await new Promise((r) => setTimeout(r, 10))) {
    const v = f()
    if (v) return v
  }
  assert.fail('timed out')
}
const settle = () => new Promise((r) => setTimeout(r, 200))
const queued = (q) => `event: arrival\ndata: {"queue":"${q}"}\n\n`
const marked = (q, marks) => `event: arrival\ndata: {"queue":"${q}"}\nqueued: ${marks}\n\n`

// Fake relay: token values carry "tok-" so a leak is easy to find. events(req) may return a status to refuse a stream.
async function relay() {
  const r = { calls: [], streams: [], tokens: 0, events: () => 0, token: () => null }
  r.server = createServer(async (req, res) => {
    let body = ''
    for await (const c of req) body += c
    const path = new URL(req.url, 'http://x').pathname
    r.calls.push({ path, headers: req.headers, body })
    const json = (s, o) => res.writeHead(s, { 'content-type': 'application/json' }).end(JSON.stringify(o))
    if (path === '/remote/oauth/register') return json(201, { client_id: 'client-1' })
    if (path === '/remote/oauth/revoke') return json(200, {})
    if (path === '/remote/oauth/token') {
      const f = new URLSearchParams(body)
      const x = r.token(f)
      if (x) return json(...x)
      const n = ++r.tokens
      return json(200, { access_token: `tok-access-${n}`, token_type: 'Bearer', expires_in: 3600, refresh_token: `tok-refresh-${n}`, scope: 'knowslink.events', resource: f.get('resource') })
    }
    if (path === '/v1/text/events') {
      const s = r.events(req)
      if (s) return json(s, { error: 'invalid_auth' })
      res.writeHead(200, { 'content-type': 'text/event-stream' })
      res.write('event: ready\ndata: {}\n\n')
      return void r.streams.push(res)
    }
    json(404, {})
  })
  await new Promise((ok) => r.server.listen(0, '127.0.0.1', ok))
  r.origin = `http://127.0.0.1:${r.server.address().port}`
  r.dir = mkdtempSync(join(tmpdir(), 'kl-channel-'))
  r.grant = join(r.dir, 'grant.json')
  r.of = (path) => r.calls.filter((c) => c.path === path)
  return r
}

async function boot(t, r, env = { KNOWSLINK_CHANNEL_FORCE: '1' }) {
  const child = spawn(process.execPath, [SERVER], {
    env: { ...process.env, KNOWSLINK_URL: r.origin, CLAUDE_PLUGIN_DATA: r.dir, KNOWSLINK_CHANNEL_NO_BROWSER: '1', ...env },
  })
  const c = { msgs: [], out: '', err: '', id: 0 }
  createInterface({ input: child.stdout }).on('line', (line) => {
    c.out += line
    c.msgs.push(JSON.parse(line)) // stdout must be JSON-RPC only.
  })
  child.stderr.setEncoding('utf8').on('data', (d) => (c.err += d))
  const write = (m) => child.stdin.write(JSON.stringify({ jsonrpc: '2.0', ...m }) + '\n')
  c.request = (method, params) => {
    const id = ++c.id
    write({ id, method, params })
    return until(() => c.msgs.find((m) => m.id === id))
  }
  c.call = async (name) => (await c.request('tools/call', { name, arguments: {} })).result.content[0].text
  c.notices = () => c.msgs.filter((m) => m.method === 'notifications/claude/channel')
  t.after(async () => {
    child.kill()
    r.server.closeAllConnections()
    await new Promise((ok) => r.server.close(ok))
    rmSync(r.dir, { recursive: true, force: true })
    assert.doesNotMatch(c.out, /tok-/)
    assert.doesNotMatch(c.err, /tok-|code-1|verifier/)
  })
  assert.equal((await c.request('server/discover', {})).error.code, -32601)
  const init = await c.request('initialize', { protocolVersion: '2025-06-18', capabilities: {}, clientInfo: { name: 't', version: '0' } })
  write({ method: 'notifications/initialized' })
  c.init = init.result
  return c
}

const seed = (r, refresh) => writeFileSync(r.grant, JSON.stringify({ origin: r.origin, client_id: 'client-1', refresh_token: refresh }))

test('protocol: discover is unknown, 2025 initialize declares the channel, tools listed', async (t) => {
  const c = await boot(t, await relay())
  assert.equal(c.init.protocolVersion, '2025-06-18')
  assert.deepEqual(c.init.capabilities, { experimental: { 'claude/channel': {} }, tools: {} })
  assert.match(c.init.instructions, /knowslink_receive/)
  assert.equal((await c.request('initialize', { protocolVersion: '2026-07-28' })).result.protocolVersion, '2025-11-25')
  assert.deepEqual((await c.request('ping')).result, {})
  assert.equal((await c.request('resources/list')).error.code, -32601)
  assert.deepEqual(
    (await c.request('tools/list')).result.tools.map((x) => x.name),
    ['knowslink_channel_connect', 'knowslink_channel_status', 'knowslink_channel_disconnect']
  )
  assert.equal((await c.request('tools/call', { name: 'constructor' })).error.code, -32602)
  assert.match(await c.call('knowslink_channel_status'), /^KnowsLink channel: disconnected;/)
})

test('connect, stream, arrival rule, disconnect', async (t) => {
  const r = await relay()
  const c = await boot(t, r)
  const url = new URL((await c.call('knowslink_channel_connect')).match(/http:\/\/\S+/)[0])
  const q = url.searchParams
  assert.equal(url.origin + url.pathname, `${r.origin}/remote/oauth/authorize`)
  assert.equal(q.get('response_type'), 'code')
  assert.equal(q.get('client_id'), 'client-1')
  assert.equal(q.get('code_challenge_method'), 'S256')
  assert.equal(q.get('scope'), 'knowslink.events')
  assert.equal(q.get('resource'), `${r.origin}/mcp`)
  const redirect = q.get('redirect_uri')
  assert.match(redirect, /^http:\/\/127\.0\.0\.1:\d+\/callback$/)
  const reg = JSON.parse(r.of('/remote/oauth/register')[0].body)
  assert.deepEqual(reg.redirect_uris, [redirect])
  assert.equal(reg.token_endpoint_auth_method, 'none')
  assert.match(await c.call('knowslink_channel_status'), /^KnowsLink channel: connecting;/)

  assert.equal((await fetch(`${redirect}?code=code-1&state=wrong&iss=${r.origin}`)).status, 400)
  const back = await fetch(`${redirect}?code=code-1&state=${q.get('state')}&iss=${encodeURIComponent(r.origin)}`)
  assert.equal(back.status, 200)
  assert.match(await back.text(), /연결이 끝났습니다/)
  const form = new URLSearchParams(r.of('/remote/oauth/token')[0].body)
  assert.equal(form.get('grant_type'), 'authorization_code')
  assert.equal(form.get('code'), 'code-1')
  assert.equal(form.get('redirect_uri'), redirect)
  assert.equal(form.get('resource'), `${r.origin}/mcp`)
  assert.equal(form.get('scope'), 'knowslink.events')
  assert.equal(createHash('sha256').update(form.get('code_verifier')).digest('base64url'), q.get('code_challenge'))

  await until(() => r.streams.length === 1)
  const h = r.of('/v1/text/events')[0].headers
  assert.equal(h.authorization, 'Bearer tok-access-1')
  assert.equal(h.accept, 'text/event-stream')
  assert.equal(h['x-knowslink-arrival'], 'queue')
  assert.equal(h['x-knowslink-arrival-marks'], '1')
  const stored = readFileSync(r.grant, 'utf8')
  assert.deepEqual(JSON.parse(stored), { origin: r.origin, client_id: 'client-1', refresh_token: 'tok-refresh-1' })
  assert.doesNotMatch(stored, /access/)

  const meta = () => c.notices().map((n) => n.params.meta)
  const s = r.streams[0]
  s.write(marked('1111111111111111', 'aaaaaaaa,bbbbbbbb')) // First arrival: the whole waiting set, one notice.
  await until(() => c.notices().length === 1)
  assert.equal(c.notices()[0].params.content, 'KnowsLink: 2 new text(s) arrived, 2 waiting. Read with knowslink_receive (KnowsLink remote MCP).')
  s.write(marked('2222222222222222', 'bbbbbbbb')) // Shrink.
  s.write(marked('2222222222222222', 'bbbbbbbb')) // Repeat.
  s.write(': heartbeat\n\n')
  await settle()
  s.write(marked('3333333333333333', 'bbbbbbbb,cccccccc'))
  await until(() => c.notices().length === 2)
  s.write(marked('4444444444444444', 'bbbbbbbb,cccccccc,dddddddd,eeeeeeee')) // Two new in one frame.
  await until(() => c.notices().length === 3)
  s.end() // The relay's stream lifetime: reconnect, and the repeated set is no news.
  await until(() => r.streams.length === 2)
  r.streams[1].write(marked('4444444444444444', 'bbbbbbbb,cccccccc,dddddddd,eeeeeeee'))
  r.streams[1].write(queued('4444444444444444')) // No marks, same digest.
  await settle()
  r.streams[1].write(queued('5555555555555555')) // No marks, new digest: a change without a count.
  await until(() => c.notices().length === 4)
  await settle()
  assert.deepEqual(meta(), [{ new: '2', pending: '2' }, { new: '1', pending: '2' }, { new: '2', pending: '4' }, {}])
  assert.match(await c.call('knowslink_channel_status'), /^KnowsLink channel: connected; stream open; last notice \d{4}-/)
  assert.match(await c.call('knowslink_channel_connect'), /already connected/)

  await c.call('knowslink_channel_disconnect')
  assert.deepEqual(Object.fromEntries(new URLSearchParams(r.of('/remote/oauth/revoke')[0].body)), { token: 'tok-refresh-1', client_id: 'client-1' })
  assert.equal(existsSync(r.grant), false)
  assert.match(await c.call('knowslink_channel_status'), /^KnowsLink channel: disconnected; stream stopped/)
})

test('401 refreshes once with the token another session stored; 401 again disconnects', async (t) => {
  const r = await relay()
  seed(r, 'tok-refresh-0')
  let refuse = 1
  r.events = () => {
    if (!refuse) return 0
    refuse--
    seed(r, 'tok-refresh-other') // Another session rotated the shared grant meanwhile.
    return 401
  }
  const c = await boot(t, r)
  await until(() => r.streams.length === 1)
  const refreshes = () => r.of('/remote/oauth/token').map((x) => new URLSearchParams(x.body).get('refresh_token'))
  assert.deepEqual(refreshes(), ['tok-refresh-0', 'tok-refresh-other'])
  assert.deepEqual(r.of('/v1/text/events').map((x) => x.headers.authorization), ['Bearer tok-access-1', 'Bearer tok-access-2'])
  assert.equal(JSON.parse(readFileSync(r.grant, 'utf8')).refresh_token, 'tok-refresh-2')

  r.events = () => 401
  r.streams[0].end()
  await until(() => r.of('/v1/text/events').length === 4)
  await settle()
  assert.equal(refreshes().length, 3)
  assert.match(await c.call('knowslink_channel_status'), /^KnowsLink channel: disconnected;/)
})

test('invalid_grant disconnects and forgets the grant', async (t) => {
  const r = await relay()
  seed(r, 'tok-refresh-0')
  r.token = () => [400, { error: 'invalid_grant' }]
  const c = await boot(t, r)
  await until(() => !existsSync(r.grant))
  assert.match(await c.call('knowslink_channel_status'), /^KnowsLink channel: disconnected;/)
  assert.equal(r.of('/v1/text/events').length, 0)
})

// The parent here is the test runner, not `claude --channels plugin:knowslink-channel@knowslink`: no relay stream.
test('a session not started as this channel opens no arrival stream', async (t) => {
  const r = await relay()
  seed(r, 'tok-refresh-0')
  const c = await boot(t, r, {})
  await until(() => c.err.includes('not started with --channels'), 20000)
  assert.equal(r.of('/v1/text/events').length + r.of('/remote/oauth/token').length, 0)
})
