// Hears the relay's arrival doorbell (GET /v1/text/events) and turns knowslink.text.arrived into an Orca notification,
// a status bar count, and one fixed line typed into the chosen agent terminal once it is done. Bodies never pass here.
import type { OrcaWorkerApi } from 'orca/worker'
import { readFile } from 'node:fs/promises'
import { homedir } from 'node:os'
import { join } from 'node:path'

export const NUDGE = '새 KnowsLink 메시지가 있습니다. knowslink_text_receive로 확인하세요.'
// Must match adapters/src/text.ts memberTransport.
const CREDENTIAL = /^[A-Za-z0-9_-]{43}$/
// The relay sends a heartbeat every 15 s; silence past this means a dead connection.
const IDLE_MS = 65000

// https only; plain http only on loopback, for tests.
export function relayBase(value: string): string {
  const u = new URL(value)
  if (u.protocol === 'https:' || (u.protocol === 'http:' && ['127.0.0.1', 'localhost', '[::1]'].includes(u.hostname)))
    return u.origin
  throw new Error('invalid relay')
}

// One SSE connection; calls onEvent with each frame's event name ('' for a comment such as the heartbeat) and its
// queue digest. The header asks the relay to name the queued set, so a repeat on a new stream is recognisable.
export async function listen(
  base: string,
  credential: string,
  onEvent: (name: string, queue?: string) => void,
  signal: AbortSignal
): Promise<void> {
  const r = await fetch(`${base}/v1/text/events`, {
    redirect: 'error',
    signal,
    headers: { Authorization: `Bearer ${credential}`, Accept: 'text/event-stream', 'X-Knowslink-Arrival': 'queue' }
  })
  if (!r.ok || !r.body || !r.headers.get('content-type')?.startsWith('text/event-stream')) {
    await r.body?.cancel()
    throw Object.assign(new Error(`relay HTTP ${r.status}`), { status: r.status })
  }
  const decoder = new TextDecoder()
  let buffer = ''
  for await (const chunk of r.body as unknown as AsyncIterable<Uint8Array>) {
    buffer = (buffer + decoder.decode(chunk, { stream: true })).replace(/\r\n/g, '\n')
    for (let i = buffer.indexOf('\n\n'); i >= 0; i = buffer.indexOf('\n\n')) {
      const frame = buffer.slice(0, i)
      buffer = buffer.slice(i + 2)
      onEvent(/^event: ?(.*)$/m.exec(frame)?.[1]?.trim() ?? '', /^data: ?\{"queue":"([0-9a-f]{16})"\}$/m.exec(frame)?.[1])
    }
    if (buffer.length > 4096) throw new Error('arrival stream too large')
  }
}

// The folder the installed Orca watch uses (defaults.json), unless the setting names one.
async function agentFolder(setting: unknown): Promise<string> {
  if (typeof setting === 'string' && setting.trim()) return setting.trim()
  const root =
    process.platform === 'win32'
      ? join(process.env.LOCALAPPDATA ?? '', 'KnowsLink')
      : join(process.env.XDG_DATA_HOME || join(homedir(), '.local', 'share'), 'knowslink')
  const d = JSON.parse(await readFile(join(root, 'orca', 'defaults.json'), 'utf8')) as { KNOWSLINK_AGENT_FOLDER?: string }
  if (!d.KNOWSLINK_AGENT_FOLDER) throw new Error('no agent folder: set agentFolder')
  return d.KNOWSLINK_AGENT_FOLDER
}

let shutdown: (() => void) | undefined

export default function activate(orca: OrcaWorkerApi): void {
  const states = new Map<string, string>()
  let controller: AbortController | undefined
  let retry: ReturnType<typeof setTimeout> | undefined
  let failures = 0
  let generation = 0
  let stopped = false
  // Arrivals, nudges and clears run one at a time, so two arrivals never both read pending or the same count.
  let chain: Promise<unknown> = Promise.resolve()
  const serial = (f: () => Promise<unknown>) => {
    chain = chain.then(f).catch((e: Error) => orca.log(`failed: ${e.message}`))
    return chain
  }

  const count = async () => Number(await orca.storage.get('unread')) || 0
  const showCount = (n: number) =>
    orca.host
      .call('statusBar.update', {
        id: 'unread',
        text: n ? `KnowsLink ${n}` : 'KnowsLink',
        tone: n ? 'accent' : 'neutral',
        tooltip: `KnowsLink: 미확인 ${n}`
      })
      .catch(() => undefined)

  // Types the line only into a done agent; working, blocked or unknown waits for agent.status.changed.
  async function nudge(): Promise<void> {
    if (!(await orca.storage.get('pending'))) return
    const target = await orca.settings.get('targetTerminal')
    if (typeof target !== 'string' || !target) return
    // Re-read before typing: a cached done may belong to an agent that has since exited.
    // shortcut: agents.list sees only the focused workspace, so a target elsewhere relies on status events.
    // After a line, only the agent's next status event (not a list that may still say done) clears 'sent'.
    if (states.get(target) !== 'sent') {
      const { agents } = await orca.host.call('agents.list', {}).catch(() => ({ agents: [] }))
      const a = agents.find((x) => x.terminalId === target)
      if (a) states.set(target, a.state)
    }
    if (states.get(target) !== 'done') return
    await orca.storage.set('pending', false)
    states.set(target, 'sent')
    const r = await orca.host.call('terminal.sendText', { terminalId: target, text: NUDGE, enter: true }).catch((e: Error) => {
      orca.log(`nudge failed: ${e.message}`)
      return { accepted: false }
    })
    if (r?.accepted === false) {
      // Not typed: keep the line for the next status change and forget the 'sent' that would block it.
      await orca.storage.set('pending', true)
      states.delete(target)
    }
  }

  async function arrived(): Promise<void> {
    const n = (await count()) + 1
    await orca.storage.set('unread', n)
    await orca.storage.set('pending', true)
    void showCount(n)
    void orca.host.call('notifications.show', { title: 'KnowsLink', body: '새 메시지가 도착했습니다.' }).catch(() => undefined)
    await nudge()
  }

  async function connect(): Promise<void> {
    const g = ++generation
    clearTimeout(retry)
    controller?.abort()
    if (stopped) return
    const credential = await orca.secrets.get('credential')
    const relay = await orca.storage.get('relay')
    // A later connect() started while this one awaited: it owns the stream.
    if (g !== generation || stopped) return
    if (!credential || typeof relay !== 'string') return // Waits for importCredential.
    const c = new AbortController()
    controller = c
    let idled = false
    const arm = () =>
      setTimeout(() => {
        idled = true
        c.abort()
      }, IDLE_MS)
    let idle = arm()
    try {
      await listen(
        relayBase(relay),
        credential,
        (name, queue) => {
          clearTimeout(idle)
          idle = arm()
          failures = 0
          if (name !== 'arrival') return
          // Each new stream (relay lifetime 55 s) repeats the queued set: the same digest is not a new message.
          // shortcut: a relay without the digest gets every arrival counted, repeats included, until it is deployed.
          void serial(async () => {
            if (queue && queue === (await orca.storage.get('queue'))) return
            if (queue) await orca.storage.set('queue', queue)
            await arrived()
          })
        },
        c.signal
      )
    } catch (e) {
      const status = (e as { status?: number }).status
      if (status === 401 || status === 403) {
        // A revoked credential never heals by retrying: stop until importCredential.
        orca.log(`stream: ${status}, stopped`)
        void orca.host
          .call('statusBar.update', { id: 'unread', text: 'KnowsLink 연결 끊김', tone: 'danger', tooltip: 'KnowsLink: 연결 자격을 다시 가져오세요' })
          .catch(() => undefined)
        void orca.host
          .call('notifications.show', { title: 'KnowsLink', body: '연결 자격이 거절되었습니다. 연결 자격을 다시 가져오세요.' })
          .catch(() => undefined)
        return
      }
      if (!idled) failures++
      // Never log the credential: only the status code or the error class.
      if (!c.signal.aborted) orca.log(`stream: ${status ?? (e as Error).name}`)
    } finally {
      clearTimeout(idle)
    }
    if (stopped || g !== generation) return
    // The relay ends each stream after its lifetime; reconnect at once after a clean end, back off after failures.
    retry = setTimeout(() => void connect(), failures ? Math.min(60000, 1000 * 2 ** Math.min(failures, 6)) : 0)
  }

  orca.events.on('agent.status.changed', async (e) => {
    if (!e.terminalId) return
    states.set(e.terminalId, e.state)
    await serial(nudge)
  })

  orca.commands.register('importCredential', async () => {
    const folder = await agentFolder(await orca.settings.get('agentFolder'))
    const a = JSON.parse(await readFile(join(folder, 'agent.json'), 'utf8')) as { relay?: string; credential?: string; agent?: string }
    if (!a.credential || !CREDENTIAL.test(a.credential) || !a.relay) throw new Error('invalid agent.json')
    await orca.secrets.set('credential', a.credential)
    await orca.storage.set('relay', relayBase(a.relay))
    void count().then(showCount)
    void connect()
    return `KnowsLink: ${a.agent ?? 'agent'} 연결 자격을 가져왔습니다.`
  })

  orca.commands.register('pickTarget', async () => {
    const { agents } = await orca.host.call('agents.list', {})
    const ids = agents.filter((a) => a.terminalId)
    if (ids.length !== 1)
      return ids.length
        ? `에이전트가 ${ids.length}개입니다. 설정 targetTerminal에 하나를 적으세요: ${ids.map((a) => `${a.terminalId} (${a.title ?? a.agent ?? ''})`).join(', ')}`
        : '이 워크스페이스에 에이전트가 없습니다.'
    await orca.settings.set('targetTerminal', ids[0]!.terminalId!)
    states.set(ids[0]!.terminalId!, ids[0]!.state)
    void serial(nudge)
    return `KnowsLink 알림 대상: ${ids[0]!.title ?? ids[0]!.terminalId}`
  })

  orca.commands.register('clearUnread', async () => {
    await serial(() => orca.storage.set('unread', 0))
    void showCount(0)
    return 'KnowsLink: 미확인 0'
  })

  shutdown = () => {
    stopped = true
    clearTimeout(retry)
    controller?.abort()
  }
  void count().then(showCount)
  void serial(nudge) // A line left pending before a restart goes out once the target is done.
  void connect()
}

export function deactivate(): void {
  shutdown?.()
}
