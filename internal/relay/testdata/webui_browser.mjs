// Opens React app pages in a real Chromium and reports what each shows; the Go test decides. Prints no cookie.
// argv: chrome, host rules, profile dir, JSON visits [{url, cookie, wait, cards: [element ids], open: [element id, text]}].
// open clicks once the collapsed trigger showing that text inside that element, after the page is recorded, and records the cards again.
import { spawn } from "node:child_process";

const [chrome, rules, dir, plan] = process.argv.slice(2);
const visits = JSON.parse(plan);
const proc = spawn(
  chrome,
  [
    "--headless=new",
    "--no-sandbox",
    "--no-first-run",
    "--no-proxy-server",
    "--disable-gpu",
    "--disable-dev-shm-usage",
    "--disable-extensions",
    "--password-store=basic",
    "--ignore-certificate-errors",
    `--host-resolver-rules=${rules}`,
    `--user-data-dir=${dir}`,
    "--remote-debugging-port=0",
    "about:blank",
  ],
  { stdio: ["ignore", "ignore", "pipe"] },
);
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const result = { pages: [] };
const exited = new Promise((r) => proc.on("exit", r));
const finish = async (code) => {
  proc.kill();
  await Promise.race([exited, sleep(5000)]);
  console.log(JSON.stringify(result));
  process.exit(code);
};
setTimeout(() => {
  result.error = "timeout";
  finish(1);
}, 45000).unref();
// Runs before the app: records executed payloads (__x) and every CSP refusal, so a blocked payload is seen too.
const probe = `window.__csp = []; document.addEventListener('securitypolicyviolation', (e) => window.__csp.push(e.violatedDirective + ' ' + e.blockedURI));`;
try {
  const endpoint = await new Promise((resolve, reject) => {
    let err = "";
    proc.stderr.on("data", (d) => {
      err += d;
      const m = err.match(/DevTools listening on (ws:\/\/\S+)/);
      if (m) resolve(m[1]);
    });
    exited.then(() => reject(new Error("browser exited")));
  });
  let page;
  for (let i = 0; !page && i < 50; i++) {
    page = (
      await (await fetch(`http://${new URL(endpoint).host}/json/list`)).json()
    ).find((p) => p.type === "page");
    if (!page) await sleep(100);
  }
  const ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((r) => ws.addEventListener("open", r, { once: true }));
  let next = 0;
  const pending = new Map();
  ws.addEventListener("message", (e) => {
    const m = JSON.parse(e.data);
    if (m.id) pending.get(m.id)?.(m);
  });
  const send = (method, params = {}) =>
    new Promise((resolve) => {
      const id = ++next;
      pending.set(id, resolve);
      setTimeout(() => resolve({}), 5000);
      ws.send(JSON.stringify({ id, method, params }));
    });
  const evaluate = async (expression) =>
    (await send("Runtime.evaluate", { expression, returnByValue: true })).result
      ?.result?.value;
  await send("Page.enable");
  await send("Network.enable");
  await send("Page.addScriptToEvaluateOnNewDocument", { source: probe });
  for (const v of visits) {
    const origin = new URL(v.url).origin;
    await send("Network.setCookie", {
      url: origin + "/",
      name: "__Host-kl_session",
      value: v.cookie,
      secure: true,
      httpOnly: true,
      sameSite: "Strict",
    });
    // about:blank first, so a URL that differs only by its hash still loads the app anew.
    await send("Page.navigate", { url: "about:blank" });
    await send("Page.navigate", { url: v.url });
    const wait = JSON.stringify(v.wait);
    for (
      let i = 0;
      i < 100 &&
      !(await evaluate(
        `document.readyState === 'complete' && document.body.innerText.includes(${wait})`,
      ));
      i++
    )
      await sleep(100);
    await sleep(300); // let effects settle after the awaited text appears
    const cards = JSON.stringify(v.cards ?? []);
    const shown = `Object.fromEntries(${cards}.map((id) => [id, document.getElementById(id)?.innerText ?? null]))`;
    // focus is the nearest id at or around the focused element; seen lists the cards whose top is inside the window.
    const page = await evaluate(`({
        path: location.pathname + location.hash,
        text: document.body.innerText,
        injected: document.querySelectorAll('[data-xss]').length,
        ran: window.__x !== undefined,
        csp: window.__csp,
        cards: ${shown},
        focus: document.activeElement?.closest('[id]')?.id ?? '',
        seen: ${cards}.filter((id) => { const r = document.getElementById(id)?.getBoundingClientRect(); return r && r.top >= 0 && r.top < innerHeight; }),
      })`);
    if (v.open) {
      await evaluate(`Array.from(document.getElementById(${JSON.stringify(v.open[0])})?.querySelectorAll('button[aria-expanded="false"]') ?? []).find((b) => b.innerText.includes(${JSON.stringify(v.open[1])}))?.click()`);
      await sleep(300);
      page.opened = await evaluate(shown);
    }
    result.pages.push(page);
  }
  ws.close();
} catch (e) {
  result.error = String(e);
  await finish(1);
}
await finish(0);
