// ── Quick tour ──
// A few coach marks that walk the toolbar in the order you use it:
// Sources → Import → review → Instructions → Share, then how to reach the
// app from other devices. Runs once on the first visit; the ? button in the
// header replays it. Uses the main page's t() and esc().
(function () {
  const STEPS = [
    { key: 'welcome' },
    { key: 'sources', target: '#sourcesBtn' },
    { key: 'import', target: '#importBtn' },
    { key: 'review', target: '#cardStack, #app' },
    { key: 'instr', target: '#instrBtn' },
    { key: 'share', target: '#shareBtn' },
    { key: 'network' },
  ];
  let step = 0, els = null, revealed = [], network = null, lastFocus = null;

  function build() {
    const wrap = document.createElement('div');
    wrap.className = 'tour';
    wrap.hidden = true;
    wrap.innerHTML = `<div class="tour-shade"></div><div class="tour-spot" aria-hidden="true"></div>
      <div class="tour-card" role="dialog" aria-modal="true" aria-labelledby="tourTitle" aria-describedby="tourBody">
        <button type="button" class="tour-x" data-tour="end"><span aria-hidden="true">✕</span></button>
        <p class="tour-count" id="tourCount"></p>
        <h2 id="tourTitle"></h2>
        <div id="tourBody" class="tour-body"></div>
        <div class="tour-nav">
          <button type="button" class="btn" data-tour="back"></button>
          <span class="tour-dots" aria-hidden="true"></span>
          <button type="button" class="btn primary" data-tour="next"></button>
        </div>
      </div>`;
    document.body.appendChild(wrap);
    wrap.addEventListener('click', e => {
      const b = e.target.closest('[data-tour]');
      if (b) go(b.dataset.tour);
    });
    return { wrap, spot: wrap.querySelector('.tour-spot'), card: wrap.querySelector('.tour-card') };
  }

  function go(what) {
    if (what === 'end') return end();
    if (what === 'next') return step === STEPS.length - 1 ? end() : show(step + 1);
    if (what === 'back' && step > 0) show(step - 1);
  }

  function targetOf(s) {
    if (!s.target) return null;
    for (const sel of s.target.split(',')) {
      const el = document.querySelector(sel.trim());
      if (!el) continue;
      if (el.hidden) { el.hidden = false; revealed.push(el); } // e.g. Instructions before any review
      const r = el.getBoundingClientRect();
      if (r.width && r.height) return el;
    }
    return null;
  }

  function networkHTML() {
    if (!network) return esc(t('tour.networkLoading'));
    if (network.network) {
      const urls = (network.urls || []).map(u => `<code>${esc(u)}</code>`).join(' ');
      let html = `<p>${esc(t('tour.networkOn'))}</p>${urls ? `<p class="tour-urls">${urls}</p>` : ''}`;
      if (network.key) html += `<p>${esc(t('tour.networkKey'))} <code class="tour-key">${esc(network.key)}</code></p>`;
      return html;
    }
    return `<p>${esc(t('tour.networkOff'))}</p>
      <p class="tour-cmd"><code>shuffllm --install-service</code></p>
      <p class="tour-small">${t('tour.networkMore')}</p>`;
  }

  function show(i) {
    revealed.forEach(el => { el.hidden = true; });
    revealed = [];
    step = i;
    const s = STEPS[i];
    const card = els.card;
    card.querySelector('#tourCount').textContent = t('tour.count', { n: i + 1, total: STEPS.length });
    card.querySelector('#tourTitle').textContent = t(`tour.${s.key}Title`);
    card.querySelector('#tourBody').innerHTML = s.key === 'network' ? networkHTML() : `<p>${t(`tour.${s.key === 'sources' && window.shuffllmDocker ? 'sourcesDocker' : s.key}`)}</p>`;
    const back = card.querySelector('[data-tour="back"]'), next = card.querySelector('[data-tour="next"]');
    back.textContent = t('tour.back'); back.disabled = i === 0;
    next.textContent = t(i === STEPS.length - 1 ? 'tour.done' : i === 0 ? 'tour.start' : 'tour.next');
    card.querySelector('.tour-x').setAttribute('aria-label', t('tour.skip'));
    card.querySelector('.tour-x').title = t('tour.skip');
    card.querySelector('.tour-dots').innerHTML = STEPS.map((_, j) => `<span class="${j === i ? 'on' : ''}"></span>`).join('');
    place();
    next.focus();
  }

  function place() {
    const s = STEPS[step], el = targetOf(s), card = els.card, spot = els.spot;
    const vw = innerWidth, vh = innerHeight, m = 12;
    els.wrap.classList.toggle('centered', !el);
    if (!el) {
      spot.hidden = true;
      card.style.left = card.style.top = '';
      return;
    }
    const r = el.getBoundingClientRect(), pad = 6;
    spot.hidden = false;
    Object.assign(spot.style, { left: r.left - pad + 'px', top: r.top - pad + 'px', width: r.width + pad * 2 + 'px', height: r.height + pad * 2 + 'px' });
    const cw = card.offsetWidth, ch = card.offsetHeight;
    let top = r.bottom + pad + 14;
    if (top + ch > vh - m) top = Math.max(m, r.top - pad - 14 - ch);
    if (top + ch > vh - m) top = Math.max(m, vh - ch - m); // big targets (the deck): keep the card on screen
    const left = Math.min(Math.max(m, r.left + r.width / 2 - cw / 2), vw - cw - m);
    card.style.left = left + 'px';
    card.style.top = top + 'px';
  }

  function onKey(e) {
    if (!els || els.wrap.hidden) return;
    const keys = { Escape: 'end', ArrowRight: 'next', ArrowLeft: 'back' };
    if (keys[e.key]) { e.preventDefault(); e.stopImmediatePropagation(); go(keys[e.key]); return; }
    if (e.key === 'Tab') { // keep focus in the card
      const f = [...els.card.querySelectorAll('button:not([disabled])')];
      const first = f[0], last = f[f.length - 1];
      if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus(); }
      else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus(); }
      else if (!els.card.contains(document.activeElement)) { e.preventDefault(); first.focus(); }
      e.stopImmediatePropagation();
      return;
    }
    if (!['Enter', ' '].includes(e.key)) e.stopImmediatePropagation(); // no swipes or shortcuts behind the tour
  }

  window.startTour = function () {
    if (!els) els = build();
    lastFocus = document.activeElement;
    network = null;
    fetch('/api/network', { cache: 'no-store' }).then(r => r.json()).then(d => {
      network = d;
      if (!els.wrap.hidden && STEPS[step].key === 'network') show(step);
    }).catch(() => { network = { network: false }; });
    els.wrap.hidden = false;
    document.documentElement.classList.add('touring');
    show(0);
  };

  function end() {
    revealed.forEach(el => { el.hidden = true; });
    revealed = [];
    els.wrap.hidden = true;
    document.documentElement.classList.remove('touring');
    try { localStorage.setItem('tourSeen', '1'); } catch (e) {}
    document.dispatchEvent(new Event('tourend')); // update.js asks its question after the tour
    if (typeof updateInstrButton === 'function') updateInstrButton(); // put Instructions back as it was
    if (lastFocus && lastFocus.isConnected) lastFocus.focus();
  }

  window.addEventListener('keydown', onKey, true);
  addEventListener('resize', () => { if (els && !els.wrap.hidden) place(); });
  if (window.i18n) i18n.onChange(() => { if (els && !els.wrap.hidden) show(step); });

  // First visit: once the deck has loaded and nothing else is open
  (async () => {
    try { if (localStorage.getItem('tourSeen')) return; } catch (e) { return; }
    if (window.i18n) await i18n.ready;
    setTimeout(() => {
      if (document.querySelector('.modal-overlay.open')) return;
      startTour();
    }, 900);
  })();
})();
