// The config clean-up command (CLEAN_JS in static/prompt-safety.js), run the
// way a person runs it: the exact line cleanCmd() writes, through bash, on
// settings files shaped like real ones (Pi and OpenCode on the 32 GB laptop,
// 2026-11-29).
//   node --test scripts/clean-commands.test.mjs
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { spawnSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';

const require = createRequire(import.meta.url);
const { CLEAN_JS, cleanCmd, clashing } = require('../static/prompt-safety.js');

const KEEP = ['qwen3.5:4b', 'nemotron-3-nano:4b', 'gemma4:e4b', 'gemma4:12b'];
const DROP = ['smollm2:135m', 'lfm2.5:8b'];
const FILES = ['~/.pi/agent/models.json', '~/.pi/agent/settings.json', '~/.config/opencode/opencode.json'];

const piModels = () => ({
  providers: {
    ollama: {
      api: 'openai-completions', apiKey: 'ollama', baseUrl: 'http://127.0.0.1:11434/v1',
      models: [
        { _launch: true, contextWindow: 131072, id: 'gemma4:12b', input: ['text', 'image'], maxTokens: 16384, reasoning: true },
        { contextWindow: 131072, id: 'gemma4:e4b', input: ['text', 'image'], maxTokens: 16384, reasoning: true },
        { contextWindow: 32768, id: 'lfm2.5:8b', input: ['text'], maxTokens: 8192, reasoning: true },
        { _launch: true, contextWindow: 262144, id: 'nemotron-3-nano:4b', input: ['text'], reasoning: true },
        { _launch: true, contextWindow: 262144, id: 'qwen3.5:4b', input: ['text', 'image'], reasoning: true },
        { id: 'smollm2:135m', contextWindow: 8192 },
      ],
    },
  },
});
const piSettings = () => ({
  compaction: { enabled: true, keepRecentTokens: 8192, modelOverrides: { 'smollm2:135m': { reserveTokens: 2048 } }, reserveTokens: 10240 },
  defaultModel: 'gemma4:12b', defaultProvider: 'ollama',
  enabledModels: ['ollama/gemma4:12b', 'ollama/gemma4:e4b', 'ollama/lfm2.5:8b', 'ollama/smollm2:135m'],
  extensionChangelogVersions: { '{"source":"npm:pi-lens","scope":"user"}': '4.5.3' },
  lastChangelogVersion: '1.7.0',
  packages: ['npm:pi-lens', 'npm:@dietrichgebert/ponytail', 'npm:context-mode', 'npm:@ollama/pi-web-search'],
});
const openCode = () => ({
  $schema: 'https://opencode.ai/config.json',
  provider: {
    ollama: {
      npm: '@ai-sdk/openai-compatible', name: 'Ollama', options: { baseURL: 'http://127.0.0.1:11434/v1' },
      models: Object.fromEntries([...KEEP, ...DROP].map(id => [id, { name: id, tools: true, limit: { context: 32768, output: 8192 } }])),
    },
  },
  model: 'ollama/gemma4:12b', small_model: 'ollama/lfm2.5:8b',
});
// What each file should be after the clean-up: only the dropped models' entries gone
const piModelsAfter = () => { const d = piModels(); d.providers.ollama.models = d.providers.ollama.models.filter(m => !DROP.includes(m.id)); return d; };
const piSettingsAfter = () => { const d = piSettings(); d.compaction.modelOverrides = {}; d.enabledModels = ['ollama/gemma4:12b', 'ollama/gemma4:e4b']; return d; };
const openCodeAfter = () => { const d = openCode(); DROP.forEach(id => delete d.provider.ollama.models[id]); delete d.small_model; return d; };

function home(files = { '.pi/agent/models.json': piModels(), '.pi/agent/settings.json': piSettings(), '.config/opencode/opencode.json': openCode() }) {
  const h = fs.mkdtempSync(path.join(os.tmpdir(), 'shuffllm-clean-'));
  for (const [rel, v] of Object.entries(files)) {
    fs.mkdirSync(path.dirname(path.join(h, rel)), { recursive: true });
    fs.writeFileSync(path.join(h, rel), typeof v === 'string' ? v : JSON.stringify(v, null, 2));
  }
  return h;
}
const read = (h, rel) => fs.readFileSync(path.join(h, rel), 'utf8');
function run(h, line, shell = 'bash') {
  const r = spawnSync(shell, shell === 'pwsh' ? ['-NoProfile', '-Command', line] : ['-c', line], { env: { ...process.env, HOME: h, USERPROFILE: h }, encoding: 'utf8' });
  assert.equal(r.status, 0, r.stderr);
  return r.stdout;
}

test('the script has nothing a shell would expand or end early', () => {
  assert.doesNotMatch(CLEAN_JS, /["$`\\!]/);
  assert.match(cleanCmd('check', FILES, DROP), /^node -e "[^"]+" check ~\/\.pi\/agent\/models\.json .* models: smollm2:135m lfm2\.5:8b$/);
});

test('check changes nothing and counts what clean would remove', () => {
  const h = home();
  const before = FILES.map(f => read(h, f.slice(2)));
  const out = run(h, cleanCmd('check', FILES, DROP));
  assert.deepEqual(FILES.map(f => read(h, f.slice(2))), before);
  assert.match(out, /models\.json: 2 entries to remove/);
  assert.match(out, /settings\.json: 3 entries to remove/);
  assert.match(out, /opencode\.json: 3 entries to remove/);
  assert.ok(!fs.existsSync(path.join(h, '.pi/agent/models.json.shuffllm.bak')));
});

test('clean removes only the dropped models, keeps every other byte of meaning, and backs up', () => {
  const h = home();
  const before = Object.fromEntries(FILES.map(f => [f, read(h, f.slice(2))]));
  const out = run(h, cleanCmd('clean', FILES, DROP));
  assert.deepEqual(JSON.parse(read(h, '.pi/agent/models.json')), piModelsAfter());
  assert.deepEqual(JSON.parse(read(h, '.pi/agent/settings.json')), piSettingsAfter());
  assert.deepEqual(JSON.parse(read(h, '.config/opencode/opencode.json')), openCodeAfter());
  for (const f of FILES) assert.equal(read(h, f.slice(2) + '.shuffllm.bak'), before[f], f);
  assert.equal((out.match(/removed \d+ entries, backup in/g) || []).length, 3);
  // Run again: nothing left to remove, and the backups stay the originals
  assert.match(run(h, cleanCmd('clean', FILES, DROP)), /nothing names/);
  for (const f of FILES) assert.equal(read(h, f.slice(2) + '.shuffllm.bak'), before[f], f);
});

test('a name is matched whole: dropping gemma4:12b leaves gemma4:12b-it-qat alone', () => {
  const d = piModels();
  d.providers.ollama.models.push({ id: 'gemma4:12b-it-qat', contextWindow: 131072 });
  const h = home({ '.pi/agent/models.json': d });
  run(h, cleanCmd('clean', ['~/.pi/agent/models.json'], ['gemma4:12b']));
  const ids = JSON.parse(read(h, '.pi/agent/models.json')).providers.ollama.models.map(m => m.id);
  assert.deepEqual(ids, ['gemma4:e4b', 'lfm2.5:8b', 'nemotron-3-nano:4b', 'qwen3.5:4b', 'smollm2:135m', 'gemma4:12b-it-qat']);
});

test('missing files are skipped and files with comments are left alone', () => {
  const jsonc = '{\n  // my models\n  "model": "ollama/smollm2:135m"\n}\n';
  const h = home({ '.config/opencode/opencode.json': jsonc });
  const out = run(h, cleanCmd('clean', FILES, DROP));
  assert.match(out, /models\.json: not found, skipped/);
  assert.match(out, /opencode\.json: not plain JSON, left alone/);
  assert.equal(read(h, '.config/opencode/opencode.json'), jsonc);
});

test('a kept model the script would also match keeps its name out of the command', () => {
  assert.deepEqual(clashing(DROP, KEEP), []);
  assert.deepEqual(clashing(['gemma4:12b'], ['gemma4:12b-it-qat']), []);
  assert.deepEqual(clashing(['qwen3:4b', 'x'], ['hf.co/me/qwen3:4b', 'y']), ['qwen3:4b']);
  assert.deepEqual(clashing(['same'], ['same']), ['same']);
});

// Shapes from the tools' docs (re-checked 2026-11-30): OpenCode's
// "provider/model#variant" references and modelID aliases, Zed's
// {provider, model} settings, an OpenCode agent with more than a model
test('a model setting goes whole, a variant still matches, and nothing kept is touched', () => {
  const openCode2 = {
    provider: { ollama: { models: {
      'smollm2:135m': { name: 'Small' },
      coder: { modelID: 'smollm2:135m' },                  // an alias of a dropped model: goes
      big: { modelID: 'gemma4:12b', name: 'Big' },         // an alias of a kept model: stays
    } } },
    model: 'ollama/gemma4:12b#high',                       // kept, with a variant: stays
    agents: {
      build: { model: 'ollama/smollm2:135m#high', prompt: 'Build things', tools: { bash: true } }, // only its model line goes
      plan: { model: 'ollama/gemma4:e4b#low', prompt: 'Plan' },
    },
  };
  const zed = { agent: {
    default_model: { provider: 'ollama', model: 'lfm2.5:8b' },     // goes whole, not {provider} alone
    subagent_model: { provider: 'ollama', model: 'gemma4:12b' },   // kept: stays
    enabled: true,
  }, theme: 'One Dark' };
  const h = home({ '.config/opencode/opencode.json': openCode2, '.config/zed/settings.json': zed });
  const files = ['~/.config/opencode/opencode.json', '~/.config/zed/settings.json'];
  assert.match(run(h, cleanCmd('check', files, DROP)), /opencode\.json: 3 entries to remove[\s\S]*settings\.json: 1 entries to remove/);
  run(h, cleanCmd('clean', files, DROP));
  assert.deepEqual(JSON.parse(read(h, '.config/opencode/opencode.json')), {
    provider: { ollama: { models: { big: { modelID: 'gemma4:12b', name: 'Big' } } } },
    model: 'ollama/gemma4:12b#high',
    agents: { build: { prompt: 'Build things', tools: { bash: true } }, plan: { model: 'ollama/gemma4:e4b#low', prompt: 'Plan' } },
  });
  assert.deepEqual(JSON.parse(read(h, '.config/zed/settings.json')), { agent: {
    subagent_model: { provider: 'ollama', model: 'gemma4:12b' }, enabled: true,
  }, theme: 'One Dark' });
});

test('names with shell characters are quoted', () => {
  const line = cleanCmd('check', ['~/a b/c.json'], ['hf.co/x/y:Q4_K_M']);
  assert.match(line, / check '~\/a b\/c\.json' models: hf\.co\/x\/y:Q4_K_M$/);
});

const hasPwsh = spawnSync('pwsh', ['-v']).status === 0;
test('the same line works in PowerShell', { skip: !hasPwsh && 'pwsh not installed' }, () => {
  const h = home();
  run(h, cleanCmd('clean', FILES, DROP), 'pwsh');
  assert.deepEqual(JSON.parse(read(h, '.pi/agent/models.json')), piModelsAfter());
});
