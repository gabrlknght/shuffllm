// ── Share ──
// Turns the leaderboard, a hand-picked deck, a single card or your Stats into an image
// (phone, square or desktop size) or preformatted text. You can save it,
// copy it, or open a social site's post box. Everything is drawn here, in
// the page, from the deck already loaded. Nothing is uploaded, and the app
// itself contacts no social site. A site's post link can't carry an image,
// so its button copies the image first, ready to paste into the post.
//
// The drawing itself is in share-draw.js (shared with the Home Assistant
// card). Uses the main page's globals: models, t, esc, scoreOf, makers,
// i18n, showToast.
(function () {
  let shareHistory = null; // the scoreboard's battle-record summary, for Stats
  async function loadHistory() {
    try { const sb = await (await fetch('/api/scoreboard')).json(); shareHistory = sb.history && sb.history.days ? sb.history : null; } catch (e) {}
    if ((opts.mode === 'stats' || opts.mode === 'trends') && $('shareModal').classList.contains('open')) refresh();
  }
  const pageTheme = () => document.documentElement.getAttribute('data-theme') || 'dark';
  const theme = () => opts.theme || pageTheme(); // the image's theme: chosen here, else the page's
  const R = ShareDraw.renderer({
    models: () => models, history: () => shareHistory, t, lang: () => i18n.lang(), makers, theme: pageTheme,
    frontier: m => (typeof window.isFrontier === 'function' ? window.isFrontier(m) : m.reach === 'frontier'),
    asset: p => p, fontsReady: () => Promise.resolve(), neoCity: window.neoCity, grading: () => grading,
  });
  const { SIZES, MAX_PICKS, REPO_URL } = ShareDraw;

  const SOCIAL = [
    { id: 'x', name: 'X', limit: 280, url: s => `https://x.com/intent/post?text=${s}`,
      icon: 'M14.234 10.162 22.977 0h-2.072l-7.591 8.824L7.251 0H.258l9.168 13.343L.258 24H2.33l8.016-9.318L16.749 24h6.993zm-2.837 3.299-.929-1.329L3.076 1.56h3.182l5.965 8.532.929 1.329 7.754 11.09h-3.182z' },
    { id: 'bluesky', name: 'Bluesky', limit: 300, url: s => `https://bsky.app/intent/compose?text=${s}`,
      icon: 'M5.202 2.857C7.954 4.922 10.913 9.11 12 11.358c1.087-2.247 4.046-6.436 6.798-8.501C20.783 1.366 24 .213 24 3.883c0 .732-.42 6.156-.667 7.037-.856 3.061-3.978 3.842-6.755 3.37 4.854.826 6.089 3.562 3.422 6.299-5.065 5.196-7.28-1.304-7.847-2.97-.104-.305-.152-.448-.153-.327 0-.121-.05.022-.153.327-.568 1.666-2.782 8.166-7.847 2.97-2.667-2.737-1.432-5.473 3.422-6.3-2.777.473-5.899-.308-6.755-3.369C.42 10.04 0 4.615 0 3.883c0-3.67 3.217-2.517 5.202-1.026' },
    { id: 'mastodon', name: 'Mastodon', limit: 500, url: (s, inst) => `https://${inst}/share?text=${s}`,
      icon: 'M23.268 5.313c-.35-2.578-2.617-4.61-5.304-5.004C17.51.242 15.792 0 11.813 0h-.03c-3.98 0-4.835.242-5.288.309C3.882.692 1.496 2.518.917 5.127.64 6.412.61 7.837.661 9.143c.074 1.874.088 3.745.26 5.611.118 1.24.325 2.47.62 3.68.55 2.237 2.777 4.098 4.96 4.857 2.336.792 4.849.923 7.256.38.265-.061.527-.132.786-.213.585-.184 1.27-.39 1.774-.753a.057.057 0 0 0 .023-.043v-1.809a.052.052 0 0 0-.02-.041.053.053 0 0 0-.046-.01 20.282 20.282 0 0 1-4.709.545c-2.73 0-3.463-1.284-3.674-1.818a5.593 5.593 0 0 1-.319-1.433.053.053 0 0 1 .066-.054c1.517.363 3.072.546 4.632.546.376 0 .75 0 1.125-.01 1.57-.044 3.224-.124 4.768-.422.038-.008.077-.015.11-.024 2.435-.464 4.753-1.92 4.989-5.604.008-.145.03-1.52.03-1.67.002-.512.167-3.63-.024-5.545zm-3.748 9.195h-2.561V8.29c0-1.309-.55-1.976-1.67-1.976-1.23 0-1.846.79-1.846 2.35v3.403h-2.546V8.663c0-1.56-.617-2.35-1.848-2.35-1.112 0-1.668.668-1.67 1.977v6.218H4.822V8.102c0-1.31.337-2.35 1.011-3.12.696-.77 1.608-1.164 2.74-1.164 1.311 0 2.302.5 2.962 1.498l.638 1.06.638-1.06c.66-.999 1.65-1.498 2.96-1.498 1.13 0 2.043.395 2.74 1.164.675.77 1.012 1.81 1.012 3.12z' },
    { id: 'reddit', name: 'Reddit', limit: 40000, url: (s, inst, title) => `https://www.reddit.com/submit?selftext=true&title=${title}&text=${s}`,
      icon: 'M12 0C5.373 0 0 5.373 0 12c0 3.314 1.343 6.314 3.515 8.485l-2.286 2.286C.775 23.225 1.097 24 1.738 24H12c6.627 0 12-5.373 12-12S18.627 0 12 0Zm4.388 3.199c1.104 0 1.999.895 1.999 1.999 0 1.105-.895 2-1.999 2-.946 0-1.739-.657-1.947-1.539v.002c-1.147.162-2.032 1.15-2.032 2.341v.007c1.776.067 3.4.567 4.686 1.363.473-.363 1.064-.58 1.707-.58 1.547 0 2.802 1.254 2.802 2.802 0 1.117-.655 2.081-1.601 2.531-.088 3.256-3.637 5.876-7.997 5.876-4.361 0-7.905-2.617-7.998-5.87-.954-.447-1.614-1.415-1.614-2.538 0-1.548 1.255-2.802 2.803-2.802.645 0 1.239.218 1.712.585 1.275-.79 2.881-1.291 4.64-1.365v-.01c0-1.663 1.263-3.034 2.88-3.207.188-.911.993-1.595 1.959-1.595Zm-8.085 8.376c-.784 0-1.459.78-1.506 1.797-.047 1.016.64 1.429 1.426 1.429.786 0 1.371-.369 1.418-1.385.047-1.017-.553-1.841-1.338-1.841Zm7.406 0c-.786 0-1.385.824-1.338 1.841.047 1.017.634 1.385 1.418 1.385.785 0 1.473-.413 1.426-1.429-.046-1.017-.721-1.797-1.506-1.797Zm-3.703 4.013c-.974 0-1.907.048-2.77.135-.147.015-.241.168-.183.305.483 1.154 1.622 1.964 2.953 1.964 1.33 0 2.47-.81 2.953-1.964.057-.137-.037-.29-.184-.305-.863-.087-1.795-.135-2.769-.135Z' },
    { id: 'threads', name: 'Threads', limit: 500, url: s => `https://www.threads.com/intent/post?text=${s}`,
      icon: 'M18.263 11.097c-.03-3.486-1.92-5.586-5.111-5.586-2.13 0-3.922.963-4.863 2.499l2.062 1.438c.535-.843 1.272-1.543 2.628-1.543 1.528 0 2.318.85 2.544 2.431a15 15 0 0 0-2.236-.173c-4.125 0-6.068 1.867-6.068 4.336s1.943 3.99 4.804 3.99c3.139 0 5.013-2.115 5.781-4.735.798.361 1.348 1.204 1.348 2.47 0 3.387-3.907 5.232-7.22 5.232-4.885 0-8.077-3.207-8.077-8.424 0-6.392 4.223-10.487 9.9-10.487 3.808 0 5.69 1.671 6.97 3.914l2.108-1.475C21.44 2.078 18.331 0 13.663 0 6.227 0 1.168 5.277 1.168 12.934c0 7 4.953 11.066 10.856 11.066 4.878 0 9.809-2.846 9.809-7.716 0-2.545-1.46-4.231-3.569-5.187m-6.33 4.855c-1.077 0-2.026-.512-2.026-1.453 0-1.483 1.822-1.934 3.606-1.934.678 0 1.34.045 1.927.173-.422 1.927-1.671 3.215-3.508 3.214Z' },
    { id: 'linkedin', name: 'LinkedIn', limit: 3000, url: s => `https://www.linkedin.com/feed/?shareActive=true&text=${s}`, mono: 'in' },
  ];

  // ── Options (remembered in this browser) ──
  const DEFAULTS = { mode: 'board', size: 'phone', theme: '', brand: 'small', top: 5, insights: 3, losers: false, meta: true, notes: false, stats: true, title: '', subtitle: '', picks: [], card: null, text: 'plain' };
  let opts = { ...DEFAULTS };
  try { Object.assign(opts, JSON.parse(localStorage.getItem('shareOpts') || '{}')); } catch (e) {}
  const save = () => { try { localStorage.setItem('shareOpts', JSON.stringify(opts)); } catch (e) {} };

  const $ = id => document.getElementById(id);
  const title = () => R.title(opts), defaultTitle = () => R.defaultTitle(opts);
  const picks = () => R.picks(opts), cardModel = () => R.cardModel(opts), emojiOf = R.emojiOf;
  const ranked = kept => R.ranked(opts, kept);
  const drawImage = canvas => R.drawImage(canvas, opts);
  const buildText = format => R.buildText(opts, format);
  const postText = limit => R.postText(opts, limit);

  // ── Dialog ──
  let drawing = null, again = false, lastRes = null;
  async function refresh() {
    if (drawing) { again = true; return; }
    drawing = (async () => {
      do {
        again = false;
        lastRes = await drawImage($('shareCanvas'));
      } while (again);
    })();
    await drawing; drawing = null;
    const hint = $('shareHint');
    if (lastRes && lastRes.shown < lastRes.wanted) {
      hint.textContent = t('share.trimmed', { shown: lastRes.shown, n: lastRes.wanted });
      hint.hidden = false;
    } else hint.hidden = true;
    const [W, H] = SIZES[opts.size];
    $('shareDims').textContent = `${W} × ${H}`;
    $('shareText').value = buildText(opts.text);
    if ($('shareHAYaml')) $('shareHAYaml').value = haYaml();
  }

  function syncControls() {
    document.querySelectorAll('#shareModal [data-opt]').forEach(group => {
      const key = group.dataset.opt;
      group.querySelectorAll('button[data-v]').forEach(b => {
        const on = String(opts[key] || (key === 'theme' ? theme() : '')) === b.dataset.v;
        b.classList.toggle('active', on); b.setAttribute('aria-pressed', String(on));
      });
    });
    ['losers', 'meta', 'notes', 'stats'].forEach(k => { $('shareOpt-' + k).checked = !!opts[k]; });
    $('shareTop').value = String(opts.top);
    $('shareInsights').value = String(opts.insights === 5 ? 5 : 3);
    $('shareTitle').value = opts.title || '';
    $('shareTitle').placeholder = defaultTitle();
    $('shareSubtitle').value = opts.subtitle || '';
    $('shareSubtitle').placeholder = new Date().toLocaleDateString(i18n.lang(), { year: 'numeric', month: 'long' }); // what an empty one shows
    $('shareBoardOpts').hidden = opts.mode !== 'board';
    $('shareDeckOpts').hidden = opts.mode !== 'deck';
    $('shareTrendOpts').hidden = opts.mode !== 'trends';
    $('shareCardOpts').hidden = opts.mode !== 'card';
    $('shareChecks').hidden = opts.mode === 'stats' || opts.mode === 'trends' || opts.mode === 'tiers'; // these have their own numbers, and no details or notes
    // card picker
    const sel = $('shareCard'), cm = cardModel();
    sel.innerHTML = sortedForPicking().map(m => `<option value="${m.id}">${esc(emojiOf(m) + ' ' + m.name)}</option>`).join('');
    if (cm) sel.value = String(cm.id);
    // deck picker
    const chosen = new Set(picks().map(m => m.id));
    $('sharePicks').innerHTML = sortedForPicking().map(m => `<label class="share-pick">
        <input type="checkbox" value="${m.id}" ${chosen.has(m.id) ? 'checked' : ''}>
        <span class="share-pick-emoji" aria-hidden="true">${esc(emojiOf(m))}</span>
        <span class="share-pick-name">${esc(m.name)}</span>
        <span class="share-pick-score">${m.approved == null ? '—' : scoreOf(m)}</span>
      </label>`).join('');
    $('sharePickCount').textContent = t('share.pickCount', { n: chosen.size, max: MAX_PICKS });
  }
  const sortedForPicking = () => [...ranked(true), ...models.filter(m => m.approved == null), ...ranked(false).reverse()];

  function set(key, value) {
    opts[key] = value;
    if (key === 'mode') opts.title = '';
    save(); syncControls(); refresh();
  }

  window.openShare = function () {
    if (!models.length) { showToast(t('share.empty')); return; }
    syncControls();
    $('shareModal').classList.add('open');
    postNote();
    refresh();
    loadHistory(); // fresh each time: the record changes as you swipe
    if ($('shareHA').open) haLoad(); // fresh "last used" time
  };
  window.closeShare = function () { $('shareModal').classList.remove('open'); haNew = ''; haRender(); }; // a new token is shown once

  function blob(type) {
    return new Promise(res => $('shareCanvas').toBlob(res, type, 0.92));
  }
  function fileName(ext) {
    const slug = title().toLowerCase().normalize('NFKD').replace(/[^\w]+/g, '-').replace(/^-|-$/g, '').slice(0, 40) || 'deck';
    const [W, H] = SIZES[opts.size];
    return `shuffllm-${slug}-${W}x${H}.${ext}`;
  }
  function download(b, name) {
    const a = document.createElement('a');
    a.href = URL.createObjectURL(b); a.download = name;
    document.body.appendChild(a); a.click(); a.remove();
    setTimeout(() => URL.revokeObjectURL(a.href), 10000);
  }
  // Browsers copy images only on https or on this computer (localhost); over
  // the network on plain http, Post saves the image instead
  const canCopyImage = () => !!(navigator.clipboard && window.ClipboardItem && window.isSecureContext);
  const pasteKeys = () => (/Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent) ? '⌘V' : 'Ctrl+V');
  function postNote() {
    $('sharePostNote').textContent = canCopyImage() ? t('share.postNoteCopy', { keys: pasteKeys() }) : t('share.postNoteSave');
  }
  async function copyImage() {
    if (!canCopyImage()) return false;
    try { await navigator.clipboard.write([new ClipboardItem({ 'image/png': blob('image/png') })]); return true; } catch (e) { return false; }
  }

  async function act(what) {
    await drawing;
    if (what === 'jpg' || what === 'png') {
      download(await blob(what === 'jpg' ? 'image/jpeg' : 'image/png'), fileName(what));
      showToast(t('share.saved'));
    } else if (what === 'copyImage') {
      showToast(t(await copyImage() ? 'share.copiedImage' : 'share.copyFailed'));
    } else if (what === 'copyText') {
      try { await navigator.clipboard.writeText($('shareText').value); showToast(t('share.copiedText')); }
      catch (e) { $('shareText').select(); showToast(t('share.copyFailed')); }
    } else if (what === 'saveText') {
      const md = opts.text === 'markdown';
      download(new Blob([$('shareText').value + '\n'], { type: md ? 'text/markdown' : 'text/plain' }), fileName(md ? 'md' : 'txt'));
      showToast(t('share.saved'));
    } else if (what === 'native') {
      const file = new File([await blob('image/png')], fileName('png'), { type: 'image/png' });
      try { await navigator.share({ files: [file], title: title(), text: postText(500) }); } catch (e) {}
    }
  }

  async function post(id) {
    const s = SOCIAL.find(x => x.id === id);
    let instance = '';
    if (id === 'mastodon') {
      try { instance = localStorage.getItem('mastodonInstance') || ''; } catch (e) {}
      instance = (prompt(t('share.mastodonAsk'), instance || 'mastodon.social') || '').trim().replace(/^https?:\/\//, '').replace(/\/.*$/, '');
      if (!/^[a-z0-9.-]+\.[a-z]{2,}$/i.test(instance)) return;
      try { localStorage.setItem('mastodonInstance', instance); } catch (e) {}
    }
    await drawing;
    // A post link can't carry an image: copy it to paste, or save it to attach
    const copied = await copyImage();
    if (!copied) download(await blob('image/jpeg'), fileName('jpg'));
    const url = s.url(encodeURIComponent(postText(s.limit)), instance, encodeURIComponent(title()));
    showToast(t(copied ? 'share.postCopied' : 'share.postSave', { site: s.name }), 6000);
    window.openExternal ? window.openExternal(url) : window.open(url, '_blank', 'noopener');
  }

  // ── Home Assistant ──
  // How to show these rankings on a Home Assistant dashboard: the
  // integration to install, this app's address, a read-only token, and the
  // card's settings taken from the options above. The token is shown once;
  // only its hash is kept.
  const HA_REPO = 'github.com/gabrlknght/ha-shuffllm';
  const HA_ENTITY = 'sensor.shuffllm_top_model';
  let haNet = null, haTok = null, haNew = '';
  const haRow = (text, cls = '') => `<div class="ha-row ${cls}"><code>${esc(text)}</code><button type="button" class="ha-copy" data-copy="${esc(text)}">${esc(t('server.copy'))}</button></div>`;
  function haAddress() {
    const urls = (haNet && haNet.urls) || [];
    const ip = urls.find(u => /^http:\/\/\d+\.\d+\.\d+\.\d+:/.test(u));
    if (ip || urls[0]) return ip || urls[0];
    return /^(localhost|127\.|\[::1\])/.test(location.hostname) ? '' : location.origin;
  }
  function haYaml() {
    const q = v => JSON.stringify(String(v)); // valid YAML double-quoted strings
    // A dashboard card fits its column and takes the dashboard's colours; the
    // comments name the shape and theme picked here, for a fixed picture.
    const lines = ['type: custom:shuffllm-card', `entity: ${HA_ENTITY}`, `mode: ${opts.mode}`,
      `size: auto  # or ${opts.size}, as drawn here`, `theme: clear  # or auto (like a built-in card), dark, light, neo`, `branding: ${opts.brand !== 'off'}  # a small mark at the bottom`, 'tabs: true'];
    if (opts.mode === 'board') lines.push(`top: ${opts.top}`, `losers: ${!!opts.losers}`);
    if (opts.mode === 'deck') { lines.push('picks:'); picks().forEach(m => lines.push(`  - ${q(m.name)}`)); }
    if (opts.mode === 'card' && cardModel()) lines.push(`card: ${q(cardModel().name)}`);
    if (opts.mode === 'trends') lines.push(`insights: ${opts.insights === 5 ? 5 : 3}`);
    if (opts.mode !== 'stats') lines.push(`stats: ${!!opts.stats}`, `meta: ${!!opts.meta}`, `notes: ${!!opts.notes}`);
    lines.push(`title: ${q((opts.title || '').trim())}`, `subtitle: ${q((opts.subtitle || '').trim())}  # empty is the month and year, - hides it`);
    return lines.join('\n');
  }
  function haAgo(iso) {
    const s = Math.max(0, (Date.now() - new Date(iso)) / 1000);
    const rtf = new Intl.RelativeTimeFormat(i18n.lang(), { numeric: 'auto' });
    if (s < 60) return rtf.format(-Math.round(s), 'second');
    if (s < 3600) return rtf.format(-Math.round(s / 60), 'minute');
    if (s < 86400) return rtf.format(-Math.round(s / 3600), 'hour');
    return rtf.format(-Math.round(s / 86400), 'day');
  }
  function haRender() {
    const body = $('shareHABody');
    if (!body || !$('shareHA').open) return;
    if (!haNet || !haTok) { body.innerHTML = `<p>${esc(t('ha.loading'))}</p>`; return; }
    const addr = haAddress();
    let h = `<p>${esc(t('ha.intro'))}</p><img class="ha-shot" src="ha-card.webp" width="1248" height="806" loading="lazy" alt="${esc(t('ha.shotAlt'))}">`;
    if (!haNet.network) h += `<p class="ha-warn">${esc(t('ha.notNetwork'))}</p>`;
    h += '<ol>';
    h += `<li><strong>${esc(t('ha.step1'))}</strong>${esc(t('ha.step1How'))}${haRow('https://' + HA_REPO)}</li>`;
    h += `<li><strong>${esc(t('ha.step2'))}</strong>${addr ? haRow(addr) : `<p>${esc(t('ha.noAddress'))}</p>`}`;
    if (!haTok.signin) h += `<p>${esc(t('ha.noTokenNeeded'))}</p>`;
    else {
      if (haNew) h += `<span>${esc(t('ha.tokenLabel'))}</span>${haRow(haNew, 'ha-token')}<p class="ha-warn">${esc(t('ha.tokenOnce'))}</p>`;
      else if (haTok.token) {
        h += `<p>${esc(t('ha.tokenMade', { date: new Date(haTok.created).toLocaleDateString(i18n.lang()) }))} `;
        h += haTok.last_used ? esc(t('ha.tokenUsed', { ago: haAgo(haTok.last_used), from: haTok.last_from || '?' })) : esc(t('ha.tokenUnused'));
        h += '</p>';
      } else h += `<p>${esc(t('ha.tokenNone'))}</p>`;
      h += `<div class="share-actions"><button type="button" class="btn${haTok.token ? '' : ' primary'}" data-ha="make">${esc(t(haTok.token ? 'ha.tokenRemake' : 'ha.tokenMake'))}</button>`;
      if (haTok.token) h += `<button type="button" class="btn danger" data-ha="revoke">${esc(t('ha.tokenRevoke'))}</button>`;
      h += '</div>';
    }
    h += '</li>';
    h += `<li><strong>${esc(t('ha.step3'))}</strong>${esc(t('ha.step3How'))}`
      + `<textarea class="instr-text share-text ha-yaml" id="shareHAYaml" readonly spellcheck="false" aria-label="${esc(t('ha.step3'))}"></textarea>`
      + `<div class="share-actions"><button type="button" class="btn" data-ha="yaml">${esc(t('ha.copyYaml'))}</button></div></li>`;
    h += '</ol>';
    body.innerHTML = h;
    $('shareHAYaml').value = haYaml();
  }
  async function haLoad() {
    try {
      const [n, tk] = await Promise.all([fetch('/api/network', { cache: 'no-store' }), fetch('/api/integration', { cache: 'no-store' })]);
      haNet = await n.json(); haTok = await tk.json();
    } catch (e) { haNet = haNet || { urls: [] }; haTok = haTok || { signin: true, token: false }; }
    haRender();
  }
  async function haCopy(text) {
    try { await navigator.clipboard.writeText(text); return true; } catch (e) {}
    const ta = document.createElement('textarea'); // http on the LAN: no clipboard API
    ta.value = text; ta.style.cssText = 'position:fixed;top:0;left:0;opacity:0';
    $('shareHA').appendChild(ta); ta.select();
    let ok = false; try { ok = document.execCommand('copy'); } catch (e) {}
    ta.remove(); return ok;
  }
  async function haAction(what, el) {
    if (what === 'yaml') { showToast(t(await haCopy(haYaml()) ? 'ha.yamlCopied' : 'share.copyFailed')); return; }
    if (what === 'revoke' && !el.classList.contains('armed')) { // a second click confirms
      el.classList.add('armed'); el.textContent = t('ha.tokenRevokeConfirm');
      setTimeout(() => { if (el.isConnected) { el.classList.remove('armed'); el.textContent = t('ha.tokenRevoke'); } }, 3000);
      return;
    }
    const r = await fetch('/api/integration', { method: what === 'make' ? 'POST' : 'DELETE' }).catch(() => null);
    if (!r || !r.ok) { showToast(t('ha.tokenFailed')); return; }
    haNew = what === 'make' ? (await r.json()).token : '';
    if (what === 'revoke') showToast(t('ha.tokenRevoked'));
    await haLoad();
  }

  // ── Wiring ──
  function wire() {
    const modal = $('shareModal');
    modal.addEventListener('click', e => {
      if (e.target === modal) return closeShare();
      const b = e.target.closest('button');
      if (!b) return;
      const group = b.closest('[data-opt]');
      if (group && b.dataset.v) return set(group.dataset.opt, b.dataset.v);
      if (b.dataset.act) return act(b.dataset.act);
      if (b.dataset.post) return post(b.dataset.post);
      if (b.dataset.ha) return haAction(b.dataset.ha, b);
      if (b.classList.contains('ha-copy')) {
        haCopy(b.dataset.copy).then(ok => {
          if (!ok) return showToast(t('share.copyFailed'));
          b.textContent = t('server.copied') + ' ✓';
          setTimeout(() => { if (b.isConnected) b.textContent = t('server.copy'); }, 1400);
        });
      }
    });
    $('shareHA').addEventListener('toggle', () => { if ($('shareHA').open) { haRender(); haLoad(); } else haNew = ''; });
    ['losers', 'meta', 'notes', 'stats'].forEach(k => $('shareOpt-' + k).addEventListener('change', e => set(k, e.target.checked)));
    $('shareTop').addEventListener('change', e => set('top', +e.target.value));
    $('shareInsights').addEventListener('change', e => set('insights', +e.target.value));
    $('shareCard').addEventListener('change', e => { opts.title = ''; set('card', +e.target.value); });
    let typing;
    $('shareTitle').addEventListener('input', e => { opts.title = e.target.value; save(); clearTimeout(typing); typing = setTimeout(refresh, 150); });
    $('shareSubtitle').addEventListener('input', e => { opts.subtitle = e.target.value; save(); clearTimeout(typing); typing = setTimeout(refresh, 150); });
    $('sharePicks').addEventListener('change', e => {
      const boxes = [...$('sharePicks').querySelectorAll('input:checked')];
      if (boxes.length > MAX_PICKS) { e.target.checked = false; showToast(t('share.pickMax', { max: MAX_PICKS })); return; }
      opts.picks = boxes.map(b => +b.value);
      save();
      $('sharePickCount').textContent = t('share.pickCount', { n: boxes.length, max: MAX_PICKS });
      refresh();
    });
    // Labelled once translations are in, and again in each new language
    const postButtons = () => { $('sharePosts').innerHTML = SOCIAL.map(s => `<button type="button" class="share-post" data-post="${s.id}" title="${esc(t('share.postTo', { site: s.name }))}" aria-label="${esc(t('share.postTo', { site: s.name }))}">
        ${s.icon ? `<svg viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path d="${s.icon}"/></svg>` : `<span class="share-mono" aria-hidden="true">${s.mono}</span>`}
      </button>`).join(''); };
    postButtons(); postNote();
    if (window.i18n) i18n.ready.then(() => { postButtons(); postNote(); });
    if (navigator.canShare && navigator.canShare({ files: [new File([''], 'x.png', { type: 'image/png' })] })) $('shareNative').hidden = false;
    document.addEventListener('keydown', e => {
      if (e.key === 'Escape' && modal.classList.contains('open')) { e.stopImmediatePropagation(); closeShare(); }
    }, true);
    if (window.i18n) i18n.onChange(() => { postButtons(); postNote(); if (modal.classList.contains('open')) { syncControls(); refresh(); haRender(); } });
  }
  document.readyState === 'loading' ? document.addEventListener('DOMContentLoaded', wire) : wire();

  // For tests and the README screenshots
  window.shareDebug = { drawImage, buildText, postText, opts: () => opts, set };
})();
