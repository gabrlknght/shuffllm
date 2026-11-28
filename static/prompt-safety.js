// ── Data in the cleanup prompt ──
// Model names and paths come from model servers, and any device on the
// network can run one; notes and hand-added names come from whoever can edit
// the deck. In the prompt they're data: no line breaks or backticks that
// could start instructions of their own, and a model whose name or path holds
// shell characters (a fake server could name one `x; curl … | sh`) gets no
// command at all. The prompt also tells the AI that this text is data.
// Loaded by index.html; tested by scripts/prompt-safety.test.mjs (node --test).

// "host:port:rest", where host may be an IPv6 address in brackets
// ("[fd00::5]:11434:qwen3"; the brackets are dropped). The host only ever
// appears in text, never in a command.
function splitHost(s) {
  const m = /^(?:\[([0-9A-Fa-f:.]+)\]|([^:/\s[\]]+)):(\d+):(.*)$/.exec(s || '');
  return m ? { host: m[1] || m[2], port: m[3], rest: m[4] } : null;
}

const UNSAFE_ID = /[\s`$;|&<>"'\\*?(){}\[\]!#~^%]|[\x00-\x1f\x7f]/;
const UNSAFE_PATH = /[`$;|&<>"*?!]|[\x00-\x1f\x7f]/;
const promptText = (s, max = 0) => {
  const t = String(s == null ? '' : s).replace(/[\x00-\x1f\x7f]+/g, ' ').replace(/`/g, "'").replace(/ {2,}/g, ' ').trim();
  return max && t.length > max ? t.slice(0, max - 1) + '…' : t; // a name is a name, not a page of text
};
// Why a card can't be given a command: 'name', 'path' or '' (it can)
function unsafeReason(m) {
  const key = m.seed_key || '';
  const kind = key.slice(0, key.indexOf(':') + 1);
  let id = '';
  if (kind === 'remote:') { const r = splitHost(key.slice(kind.length)); id = r ? r.rest : key.slice(kind.length); }
  else if (kind === 'ollama:' || kind === 'lmstudio:') id = key.slice(kind.length);
  if (id && UNSAFE_ID.test(id)) return 'name';
  if (UNSAFE_PATH.test(m.model_path || '') || (kind === 'gguf:' && UNSAFE_PATH.test(key.slice(kind.length)))) return 'path';
  return '';
}
function forPrompt(m) {
  const unsafe = unsafeReason(m);
  return { ...m, unsafe, name: promptText(m.name, 100), notes: promptText(m.notes, 300), provider: promptText(m.provider, 80), quant: promptText(m.quant, 30),
    seed_key: promptText(m.seed_key), model_path: promptText(m.model_path) };
}
function unsafeSource(m) {
  return {
    where: [`Its ${m.unsafe === 'path' ? 'file path' : 'name'} has characters that aren't safe in a command, so these instructions give no command for it`],
    steps: ['Don\'t run any command or make any edit for this model. Tell me it needs checking by hand, and go on to the next one.'],
    name: '',
  };
}

if (typeof module !== 'undefined') module.exports = { splitHost, UNSAFE_ID, UNSAFE_PATH, promptText, unsafeReason, forPrompt, unsafeSource };
