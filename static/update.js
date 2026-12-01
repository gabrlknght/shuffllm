// New versions (update.go): the deck asks the owner once whether to hear
// about them, then shows a note when one is out; About has the switch.
// Talks only to this app: the app itself asks GitHub, once a day, after a yes.
// Loaded by index.html and about.html. View-only visitors get a 403 and
// see nothing.
(function () {
  const tr = (k, v) => (window.i18n ? i18n.t(k, v) : k);
  const esc = s => String(s).replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  const HOW = 'https://github.com/gabrlknght/shuffllm#updating';
  const seen = () => { try { return localStorage.getItem('updateSeen') || ''; } catch (e) { return ''; } };
  const markSeen = tag => { try { localStorage.setItem('updateSeen', tag); } catch (e) {} };
  let status = null, shown = '';

  async function get() {
    try { const r = await fetch('/api/update', { cache: 'no-store' }); return r.ok ? await r.json() : null; }
    catch (e) { return null; }
  }
  async function post(body) {
    try {
      const r = await fetch('/api/update', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
      return r.ok ? await r.json() : null;
    } catch (e) { return null; }
  }

  // ── The deck: footer link and the note ──
  function footer(s) {
    const v = document.getElementById('footerVersion');
    if (!v) return;
    let a = document.getElementById('footerUpdate');
    if (!(s && s.state === 'on' && s.newer)) { if (a) a.remove(); return; }
    if (!a) {
      a = document.createElement('a');
      a.id = 'footerUpdate'; a.className = 'footer-update'; a.target = '_blank'; a.rel = 'noopener';
      v.after(a);
    }
    a.href = s.url;
    a.textContent = tr('update.footer', { latest: s.latest });
  }

  function note(kind, s) {
    let n = document.getElementById('updateNote');
    if (n) n.remove();
    n = document.createElement('aside');
    n.id = 'updateNote'; n.className = 'update-note';
    n.setAttribute('aria-labelledby', 'updateNoteT');
    const close = `<button type="button" class="update-x" data-act="${kind === 'ask' ? 'no' : 'later'}" aria-label="${esc(tr('update.close'))}">×</button>`;
    if (kind === 'ask') {
      n.innerHTML = `${close}<h2 id="updateNoteT">${esc(tr('update.askTitle'))}</h2><p>${esc(tr('update.askBody'))}</p>
        <div class="update-acts"><button type="button" class="btn primary" data-act="yes">${esc(tr('update.yes'))}</button><button type="button" class="btn" data-act="no">${esc(tr('update.no'))}</button></div>`;
    } else {
      const body = tr(s.docker ? 'update.outDocker' : 'update.outBody', { current: s.current });
      n.innerHTML = `${close}<h2 id="updateNoteT">${esc(tr('update.outTitle', { latest: s.latest }))}</h2><p>${esc(body)}</p>
        <div class="update-acts"><a class="btn primary" href="${esc(s.url)}" target="_blank" rel="noopener" data-act="seen">${esc(tr('update.whatsNew'))}</a><a class="btn" href="${HOW}" target="_blank" rel="noopener">${esc(tr('update.how'))}</a><button type="button" class="btn" data-act="later">${esc(tr('update.later'))}</button></div>`;
    }
    n.addEventListener('click', async e => {
      const act = e.target.closest('[data-act]');
      if (!act) return;
      const what = act.dataset.act;
      if (what === 'yes' || what === 'no') {
        n.querySelectorAll('button').forEach(b => { b.disabled = true; });
        const r = await post({ check: what === 'yes' });
        n.remove(); shown = '';
        if (!r) return;
        status = r;
        footer(r);
        if (r.state === 'on' && r.newer) note('out', r);
        else if (what === 'yes' && typeof window.showToast === 'function') window.showToast(tr('update.thanks'), 4000);
        return;
      }
      markSeen(s.latest); // "What's new" or Later: this version's note is done; the footer keeps the link
      n.remove(); shown = '';
    });
    shown = kind;
    n.addEventListener('keydown', e => { if (e.key === 'Escape') { e.stopPropagation(); n.querySelector('.update-x').click(); } });
    document.body.appendChild(n);
  }

  // The question waits for the first-visit tour and any open dialog
  function askWhenFree() {
    const busy = () => document.documentElement.classList.contains('touring') || document.querySelector('.modal-overlay.open');
    let tourSeen = false;
    try { tourSeen = !!localStorage.getItem('tourSeen'); } catch (e) { tourSeen = true; }
    const tryAsk = () => {
      if (!status || status.state !== 'ask' || document.getElementById('updateNote')) return;
      if (busy()) { setTimeout(tryAsk, 5000); return; }
      note('ask', status);
    };
    if (tourSeen) setTimeout(tryAsk, 2500);
    else document.addEventListener('tourend', () => setTimeout(tryAsk, 1500), { once: true });
  }

  async function deck() {
    if (window.i18n) await i18n.ready;
    status = await get();
    if (!status) return;
    footer(status);
    if (window.i18n && i18n.onChange) i18n.onChange(() => {
      footer(status);
      if (shown && document.getElementById('updateNote')) note(shown, status);
    });
    if (status.state === 'ask') askWhenFree();
    else if (status.state === 'on' && status.newer && seen() !== status.latest) setTimeout(() => note('out', status), 2500);
  }

  // ── About: the switch ──
  function fmt(iso) {
    const d = new Date(iso);
    if (isNaN(d)) return '';
    const lang = window.i18n ? i18n.lang() : undefined;
    return d.toLocaleDateString(lang, { month: 'short', day: 'numeric' }) + ' ' + d.toLocaleTimeString(lang, { hour: '2-digit', minute: '2-digit' });
  }
  function renderAbout(box, s) {
    const on = s.state === 'on';
    const sw = box.querySelector('#updateOn');
    sw.checked = on;
    sw.disabled = !!s.fixed;
    box.querySelector('#updateFixed').hidden = !s.fixed;
    box.querySelector('#updateCheck').hidden = !on;
    let html = esc(tr('update.youHave', { current: s.current }));
    if (on && s.newer) html += ` <a href="${esc(s.url)}" target="_blank" rel="noopener">${esc(tr('update.footer', { latest: s.latest }))}</a>`;
    box.querySelector('#updateStatus').innerHTML = html;
    const res = box.querySelector('#updateResult');
    let text = '', tone = '';
    if (on && s.checked_at) {
      const when = fmt(s.checked_at);
      if (s.failed) { text = tr('update.failed', { when }); tone = 'warn'; }
      else if (s.newer) { text = tr('update.checkedNewer', { when, latest: s.latest }); tone = 'ok'; }
      else { text = tr('update.upToDate', { when }); tone = 'ok'; }
      if (s.recent) text += ' ' + tr('update.recent');
    }
    res.textContent = text;
    res.className = 'update-result' + (tone ? ' ' + tone : '');
  }
  async function about(box) {
    if (window.i18n) await i18n.ready;
    const s = await get();
    if (!s) return; // view-only, or the app is gone
    box.hidden = false;
    renderAbout(box, s);
    if (window.i18n && i18n.onChange) i18n.onChange(() => renderAbout(box, status || s));
    status = s;
    const sw = box.querySelector('#updateOn'), now = box.querySelector('#updateNow');
    sw.addEventListener('change', async () => {
      sw.disabled = true;
      const r = await post({ check: sw.checked });
      if (r) status = r;
      renderAbout(box, status);
    });
    now.addEventListener('click', async () => {
      now.disabled = true;
      const res = box.querySelector('#updateResult');
      res.textContent = tr('update.checking'); res.className = 'update-result busy';
      const [r] = await Promise.all([post({ now: true }), new Promise(ok => setTimeout(ok, 600))]); // long enough to see it happen
      status = r || { ...status, failed: true, checked_at: new Date().toISOString() };
      renderAbout(box, status);
      now.disabled = false;
    });
  }

  const start = () => {
    const box = document.getElementById('updateBox');
    if (box) about(box);
    else if (document.getElementById('footerVersion')) deck();
  };
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start);
  else start();
})();
