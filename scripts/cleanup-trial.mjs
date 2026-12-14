// Generate the cleanup prompt exactly as the app does, from a running copy.
// Used by the Windows cleanup-trial workflow, and handy anywhere else.
//
//   node scripts/cleanup-trial.mjs <app URL> <out.md> [tool ids, comma-separated]
//   node scripts/cleanup-trial.mjs http://localhost:9876 prompt.md continue,claude-code
//
// Starts headless Chrome or Chromium (CHROME=path to override), opens the
// app, ticks the given coding tools, opens ✦ Instructions with its default
// options (delete files, agent mode, confirm each step; MODE=chat for the chat
// assistant mode) and saves the prompt.
// Needs Node 22+ (built-in WebSocket).
import { spawn, execSync } from 'node:child_process';
import { existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const [base, out, tools = ''] = process.argv.slice(2);
if (!base || !out) { console.error('usage: node scripts/cleanup-trial.mjs <app URL> <out.md> [tools]'); process.exit(2); }
const sleep = ms => new Promise(r => setTimeout(r, ms));

const candidates = [process.env.CHROME,
  'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe', 'C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe',
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  '/usr/bin/google-chrome', '/usr/bin/chromium', '/usr/bin/chromium-browser', '/snap/bin/chromium'].filter(Boolean);
const chromePath = candidates.find(p => existsSync(p));
if (!chromePath) { console.error('no Chrome or Chromium found; set CHROME=/path/to/chrome'); process.exit(2); }

// Snap Chromium may only use profiles under ~/snap/chromium
const profile = chromePath.startsWith('/snap/')
  ? join(process.env.HOME, 'snap/chromium/common', `cdp-trial-${process.pid}`)
  : mkdtempSync(join(tmpdir(), 'cdp-trial-'));
const chrome = spawn(chromePath, ['--headless=new', `--user-data-dir=${profile}`, '--remote-debugging-port=0', '--no-first-run', 'about:blank'], { stdio: 'ignore' });
const stop = async () => {
  try { chrome.kill(); } catch (e) {}
  if (process.platform !== 'win32') { try { execSync(`pkill -9 -f -- "--user-data-di[r]=${profile}"`); } catch (e) {} }
  await sleep(500);
  try { rmSync(profile, { recursive: true, force: true }); } catch (e) {}
};

try {
  let port;
  for (let i = 0; i < 150 && !port; i++) { await sleep(200); const f = join(profile, 'DevToolsActivePort'); if (existsSync(f)) port = readFileSync(f, 'utf8').split('\n')[0]; }
  if (!port) throw new Error('Chrome did not start');
  const page = (await (await fetch(`http://127.0.0.1:${port}/json`)).json()).find(t => t.type === 'page');
  const ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((ok, bad) => { ws.addEventListener('open', ok); ws.addEventListener('error', bad); });
  let id = 0; const pending = new Map(), errors = [];
  ws.addEventListener('message', e => {
    const m = JSON.parse(e.data);
    if (m.id && pending.has(m.id)) { pending.get(m.id)(m); pending.delete(m.id); }
    if (m.method === 'Runtime.exceptionThrown') errors.push(m.params.exceptionDetails.exception?.description || m.params.exceptionDetails.text);
  });
  const send = (method, params = {}) => new Promise(r => { const i = ++id; pending.set(i, r); ws.send(JSON.stringify({ id: i, method, params })); });
  const ev = async x => {
    const r = (await send('Runtime.evaluate', { expression: x, returnByValue: true, awaitPromise: true })).result;
    if (r.exceptionDetails) throw new Error(r.exceptionDetails.exception?.description || 'page error');
    return r.result?.value;
  };
  // Run fn in the page with args passed as values, never spliced into code.
  const call = async (fn, ...args) => {
    const g = (await send('Runtime.evaluate', { expression: 'globalThis' })).result.result.objectId;
    const r = (await send('Runtime.callFunctionOn', { objectId: g, functionDeclaration: fn.toString(), arguments: args.map(value => ({ value })), returnByValue: true, awaitPromise: true })).result;
    if (r.exceptionDetails) throw new Error(r.exceptionDetails.exception?.description || 'page error');
    return r.result?.value;
  };
  await send('Runtime.enable');
  const ids = tools.split(',').map(s => s.trim()).filter(Boolean);
  await send('Page.navigate', { url: base + '/about.html' }); await sleep(800);
  await call(ids => { localStorage.clear(); localStorage.setItem('tourSeen', '1'); localStorage.setItem('instrTools', JSON.stringify(ids)); return 1; }, ids);
  await send('Page.navigate', { url: base + '/' });
  for (let i = 0; i < 60; i++) { await sleep(250); try { if (await ev(`typeof buildInstructions === 'function' && typeof models !== 'undefined' && models.length > 0`)) break; } catch (e) {} }
  await ev(`openInstructions().then(() => 1)`); await sleep(800);
  if (process.env.MODE) await call(mode => { const r = [...document.querySelectorAll('input[name="instrMode"]')].find(i => i.value === mode); if (!r) throw new Error('no mode ' + mode); r.checked = true; return 1; }, process.env.MODE);
  const text = await ev(`buildInstructions().text`);
  writeFileSync(out, text);
  console.log(`saved ${out}: ${text.split('\n').length} lines; ${await ev(`models.filter(m => m.approved === false).length`)} to remove, ${await ev(`models.filter(m => m.approved === true).length`)} to keep`);
  if (errors.length) { console.error('page errors:\n' + errors.join('\n')); process.exitCode = 1; }
  ws.close();
} catch (e) {
  console.error('FAILED:', e.message); process.exitCode = 1;
} finally {
  await stop();
}
