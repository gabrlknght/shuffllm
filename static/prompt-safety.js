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

// ── The config clean-up command ──
// rc31: coding-tool configs are cleaned by one exact command the deck
// writes, not by the model's own edits. On the 32 GB laptop (11-29/30) every
// `ollama rm` and `cp` worked first time, while hand edits stalled (Ollama
// drops Gemma 4's calls to Pi's edit tool, which takes a list of edits: 0 of
// 7 came through) or rewrote a Keep model's entry (OpenCode). CLEAN_JS runs
// in node, which Pi, OpenCode and Cline need anyway. Its text has no double
// quotes, $, backticks, backslashes or !, so the same command works in
// bash, zsh, Git Bash and PowerShell. It prints counts, not entry paths: the
// smoke run's Gemma 12B miscopied q+'['+i+']' twice. "check" changes nothing; "clean" removes the
// entries that name a model (a list item, an object with that id, name or
// model, a key, or a value like "ollama/<name>", with or without OpenCode's
// "#<variant>" ending). A model setting that's an object goes whole: one
// whose key ends in "model" (Zed's default_model: {provider, model}, Continue's
// tabAutocompleteModel) or an OpenCode alias ({modelID: <name>}), so no
// half-entry is left behind. Any other object, like an OpenCode agent with
// its prompt and tools, loses only the field naming the model. It backs the file up to
// <file>.shuffllm.bak, writes it back and parses it again. A leading ~ is
// expanded by the script, since PowerShell doesn't. "models:" separates
// files from names (PowerShell drops a bare --). JSON files only: YAML,
// TOML and JSONC (comments) stay hand edits.
const CLEAN_JS = "const fs=require('fs'),os=require('os'),a=process.argv.slice(1),k=a.indexOf('models:'),files=a.slice(1,k),names=a.slice(k+1);let n=0;const hit=v=>typeof v=='string'&&names.some(m=>{const b=v.split('#')[0];return b==m||b.endsWith('/'+m)});const pick=y=>y&&typeof y=='object'&&(hit(y.id)||hit(y.name)||hit(y.model)||hit(y.modelID));const walk=x=>{if(Array.isArray(x)){for(let i=x.length-1;i>=0;i--){const y=x[i];if(hit(y)||pick(y)){x.splice(i,1);n++}else walk(y)}}else if(x&&typeof x=='object'){for(const j of Object.keys(x)){const v=x[j];if(hit(j)||hit(v)||(Array.isArray(v)==false&&pick(v)&&(hit(v.modelID)||j.toLowerCase().endsWith('model')))){delete x[j];n++}else walk(v)}}};for(const p of files){const f=p.replace(/^~/,os.homedir());let t,d;try{t=fs.readFileSync(f,'utf8')}catch(e){console.log(p+': not found, skipped');continue}try{d=JSON.parse(t)}catch(e){console.log(p+': not plain JSON, left alone');continue}n=0;walk(d);if(n==0){console.log(p+': nothing names '+names.join(' or '));continue}if(a[0]=='check'){console.log(p+': '+n+' entries to remove');continue}fs.writeFileSync(f+'.shuffllm.bak',t);fs.writeFileSync(f,JSON.stringify(d,null,2));JSON.parse(fs.readFileSync(f,'utf8'));console.log(p+': removed '+n+' entries, backup in '+p+'.shuffllm.bak')}";
const shArg = s => /^[\w.:\/@+~-]+$/.test(s) ? s : `'${s}'`;
function cleanCmd(mode, files, names) {
  return `node -e "${CLEAN_JS}" ${mode} ${files.map(shArg).join(' ')} models: ${names.map(shArg).join(' ')}`;
}
// A kept model's name the script would match too: "x" when "x" is dropped, or
// "hf.co/me/x" (the script also matches "<anything>/x"). Such a name stays out
// of the command, so a kept model's entry is never removed.
const nameHits = (v, name) => v === name || v.endsWith('/' + name);
function clashing(dropNames, keepNames) { return dropNames.filter(d => keepNames.some(k => nameHits(k, d))); }

if (typeof module !== 'undefined') module.exports = { splitHost, UNSAFE_ID, UNSAFE_PATH, promptText, unsafeReason, forPrompt, unsafeSource, CLEAN_JS, shArg, cleanCmd, clashing };
