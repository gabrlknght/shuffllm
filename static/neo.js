// ── Neo Skyline effects ──
// Runs only while the page's theme is "neo". One level decides what moves:
//   full  weather rain, code rain in the card art, random bloom
//   calm  bloom and glow only; code rain shows one still frame
//   off   no motion, a steady glow
// Reduced motion starts on Off, Firefox-based browsers on Calm, others on
// Full; a choice made with the effects button is kept. Nothing runs while the
// tab is hidden.
// Code rain animates only the top card in the deck, or the MAX_CODE most
// visible cards in Flow and Grid.
(function () {
  const root = document.documentElement;
  const LEVELS = ['full', 'calm', 'off'];
  const reduce = matchMedia('(prefers-reduced-motion: reduce)');
  // Firefox-based browsers (Firefox, Zen, LibreWolf…) draw the moving rain much
  // less cheaply than Chromium, so they start on Calm. A saved choice always wins.
  const gecko = /\bGecko\/\d/.test(navigator.userAgent) && !/like Gecko/.test(navigator.userAgent);
  let level = 'full', chosen = false;
  try { level = localStorage.getItem('neo-effects') || ''; } catch (e) { level = ''; }
  chosen = LEVELS.includes(level);
  if (!chosen) level = reduce.matches ? 'off' : gecko ? 'calm' : 'full';

  const isNeo = () => root.getAttribute('data-theme') === 'neo';
  const awake = () => isNeo() && !document.hidden;
  const rainOn = () => level === 'full' && awake();
  const bloomOn = () => level !== 'off' && awake();
  const codeOn = () => level === 'full' && awake();

  // ── The city: sky, skyline, rain canvas, scanlines (hidden by CSS outside Neo Skyline)
  let built = false, rainCv, rainCx;
  function build() {
    if (built) return;
    built = true;
    const sky = document.createElement('div');
    sky.className = 'neo-sky';
    const wrap = document.createElement('div');
    wrap.innerHTML = `<svg class="neo-skyline" viewBox="0 0 1200 400" preserveAspectRatio="xMidYMax slice" aria-hidden="true">
 <defs><linearGradient id="neoBld" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#0b1020"/><stop offset="1" stop-color="#05070d"/></linearGradient>
 <pattern id="neoWin" width="14" height="18" patternUnits="userSpaceOnUse"><rect x="3" y="4" width="5" height="7" fill="#ffb24d" opacity=".22"/></pattern>
 <pattern id="neoWin2" width="12" height="16" patternUnits="userSpaceOnUse"><rect x="2" y="3" width="4" height="6" fill="#3ef0ff" opacity=".18"/></pattern></defs>
 <g fill="url(#neoBld)"><rect x="0" y="210" width="90" height="190"/><rect x="95" y="140" width="70" height="260"/><rect x="170" y="230" width="110" height="170"/><rect x="290" y="90" width="60" height="310"/><rect x="355" y="180" width="120" height="220"/><rect x="480" y="60" width="80" height="340"/><rect x="565" y="160" width="100" height="240"/><rect x="670" y="110" width="70" height="290"/><rect x="745" y="220" width="130" height="180"/><rect x="880" y="70" width="90" height="330"/><rect x="975" y="170" width="110" height="230"/><rect x="1090" y="120" width="110" height="280"/></g>
 <g><rect x="95" y="150" width="70" height="250" fill="url(#neoWin)"/><rect x="290" y="100" width="60" height="300" fill="url(#neoWin2)"/><rect x="480" y="70" width="80" height="330" fill="url(#neoWin)"/><rect x="670" y="120" width="70" height="280" fill="url(#neoWin2)"/><rect x="880" y="80" width="90" height="320" fill="url(#neoWin)"/><rect x="1090" y="130" width="110" height="270" fill="url(#neoWin2)"/></g>
 <rect x="300" y="150" width="6" height="70" fill="#ff3ea5" class="neo-sign"/><rect x="890" y="120" width="70" height="8" fill="#3ef0ff" class="neo-sign"/><rect x="590" y="200" width="6" height="60" fill="#ffb238" class="neo-sign"/>
</svg>`;
    rainCv = document.createElement('canvas');
    rainCv.className = 'neo-rain';
    rainCv.setAttribute('aria-hidden', 'true');
    rainCx = rainCv.getContext('2d');
    const scan = document.createElement('div');
    scan.className = 'neo-scan';
    document.body.prepend(sky, wrap.firstElementChild, rainCv, scan);
    rainSize();
    addEventListener('resize', () => { rainSize(); codes.forEach(c => { c.fit(); c.draw(false); }); });
  }

  // ── Weather rain: half-resolution canvas, 24 frames a second (drops move by
  // elapsed time, so the speed is the same at any frame rate)
  let drops = [], rainLast = 0, rainLoop = false;
  function rainSize() {
    if (!rainCv) return;
    rainCv.width = Math.ceil(innerWidth / 2);
    rainCv.height = Math.ceil(innerHeight / 2);
    drops = Array.from({ length: Math.round(innerWidth / 6) }, () => ({
      x: Math.random() * rainCv.width, y: Math.random() * rainCv.height,
      l: 4 + Math.random() * 9, v: 3.5 + Math.random() * 4.5, a: 0.1 + Math.random() * 0.24,
    }));
  }
  function rainFrame(t) {
    if (!rainOn()) { rainLoop = false; rainCx.clearRect(0, 0, rainCv.width, rainCv.height); return; }
    requestAnimationFrame(rainFrame);
    if (t - rainLast < 41) return;
    const k = Math.min(3, (t - rainLast) / 16.7);
    rainLast = t;
    rainCx.clearRect(0, 0, rainCv.width, rainCv.height);
    rainCx.lineWidth = 0.6;
    for (const d of drops) {
      rainCx.strokeStyle = `rgba(170,210,255,${d.a})`;
      rainCx.beginPath(); rainCx.moveTo(d.x, d.y); rainCx.lineTo(d.x - d.l * 0.18, d.y + d.l); rainCx.stroke();
      d.y += d.v * k; d.x -= d.v * 0.18 * k;
      if (d.y > rainCv.height) { d.y = -10; d.x = Math.random() * rainCv.width * 1.1; }
    }
  }
  function startRain() { if (rainOn() && !rainLoop && rainCv) { rainLoop = true; requestAnimationFrame(rainFrame); } }

  // ── Random bloom: pick a light on screen, swell it, sometimes stutter like old neon
  const onScreen = el => { const r = el.getBoundingClientRect(); return r.width > 0 && r.bottom > 0 && r.top < innerHeight; };
  const lights = () => [...document.querySelectorAll('.brand-llm, .brand-mark, .sb-cell, .card-inner, .neo-sign')].filter(onScreen);
  let bloomTimer = 0;
  function bloomOnce() {
    bloomTimer = 0;
    if (!bloomOn()) return;
    const all = lights();
    if (all.length) {
      const el = all[Math.floor(Math.random() * all.length)];
      const on = () => el.style.setProperty('--b', 1), off = () => el.style.setProperty('--b', 0);
      if (el.classList.contains('neo-sign')) {
        el.style.transition = 'opacity .1s'; el.style.opacity = 0.25;
        setTimeout(() => { el.style.opacity = 1; }, 120);
      } else {
        on(); setTimeout(off, 260 + Math.random() * 700);
        if (Math.random() < 0.35) { setTimeout(on, 1000); setTimeout(off, 1080); setTimeout(on, 1160); setTimeout(off, 1500); }
      }
      if (el.classList.contains('is-dropped') && level === 'full' && !reduce.matches) {
        el.classList.remove('neo-static'); void el.offsetWidth; el.classList.add('neo-static');
      }
    }
    bloomTimer = setTimeout(bloomOnce, 600 + Math.random() * 2200);
  }
  function startBloom() { if (bloomOn() && !bloomTimer) bloomTimer = setTimeout(bloomOnce, 500); }
  function stillBloom() { document.querySelectorAll('[style*="--b"]').forEach(el => el.style.setProperty('--b', 0)); }

  // ── Code rain in each card's art: ~12 fps, in the card's own colour
  const GLYPHS = '♠♥♦♣0123456789ABCDEF'.split('').concat(['Q4', 'Q8', 'K_M', 'F16', '◆', '∷']);
  const MAX_CODE = 8;
  let codes = [];
  function makeCode(art) {
    const cv = document.createElement('canvas');
    cv.className = 'neo-code';
    cv.setAttribute('aria-hidden', 'true');
    art.prepend(cv);
    const card = art.closest('.card-inner');
    const ctx = cv.getContext('2d'), step = 15;
    const c = { cv, card, seen: 0, live: false, last: 0, W: 0, H: 0, cols: [], rgb: '62,240,255', dropped: false };
    c.fit = () => {
      // layout size, not the on-screen box: cards are often tilted or still animating in
      const d = Math.min(2, devicePixelRatio || 1);
      c.W = cv.offsetWidth; c.H = cv.offsetHeight;
      if (!c.W || !c.H) return;
      cv.width = c.W * d; cv.height = c.H * d; ctx.setTransform(d, 0, 0, d, 0, 0);
      c.rgb = (getComputedStyle(card).getPropertyValue('--glow') || '62, 240, 255').trim();
      c.dropped = card.classList.contains('is-dropped');
      c.cols = Array.from({ length: Math.floor(c.W / step) }, (_, i) => ({
        x: i * step + 6, y: Math.random() * c.H * 1.5 - c.H * 0.5, len: 4 + Math.floor(Math.random() * 7),
        on: Math.random() < (c.dropped ? 0.35 : 0.6),
        g: Array.from({ length: 12 }, () => GLYPHS[Math.floor(Math.random() * GLYPHS.length)]),
      }));
    };
    c.draw = move => {
      if (!c.W) return;
      const speed = c.dropped ? 0.35 : 0.7;
      ctx.clearRect(0, 0, c.W, c.H);
      ctx.font = "600 11px 'Saira', monospace";
      ctx.textAlign = 'center';
      for (const col of c.cols) {
        if (!col.on) { if (move && Math.random() < 0.004) col.on = true; continue; }
        if (move) col.y += step * speed * 0.5;
        for (let k = 0; k < col.len; k++) {
          const y = col.y - k * step;
          if (y < -step || y > c.H + step) continue;
          const a = k === 0 ? (c.dropped ? 0.45 : 0.9) : (1 - k / col.len) * (c.dropped ? 0.22 : 0.42);
          ctx.fillStyle = k === 0 ? `rgba(255,255,255,${a})` : `rgba(${c.rgb},${a})`;
          if (move && Math.random() < 0.05) col.g[k] = GLYPHS[Math.floor(Math.random() * GLYPHS.length)];
          ctx.fillText(col.g[k % col.g.length], col.x, y);
        }
        if (col.y - col.len * step > c.H) {
          col.y = -Math.random() * c.H * 0.6; col.len = 4 + Math.floor(Math.random() * 7);
          col.on = Math.random() < (c.dropped ? 0.3 : 0.55);
        }
      }
    };
    c.frame = t => {
      if (!c.live) return;
      requestAnimationFrame(c.frame);
      if (t - c.last < 80) return;
      c.last = t; c.draw(true);
    };
    c.fit(); c.draw(false);
    codes.push(c);
    io.observe(cv);
    return c;
  }
  const io = new IntersectionObserver(es => {
    for (const e of es) {
      const c = codes.find(x => x.cv === e.target);
      if (!c) continue;
      c.seen = e.isIntersecting ? e.intersectionRatio : 0;
      if (c.seen && c.cv.offsetWidth !== c.W) { c.fit(); c.draw(false); } // sized while hidden
    }
    pickCodes();
  }, { threshold: [0, 0.25, 0.5, 0.75, 1] });
  // The most visible cards animate, up to MAX_CODE; in a fanned deck the front ones
  function pickCodes() {
    codes = codes.filter(c => { if (c.cv.isConnected) return true; io.unobserve(c.cv); c.live = false; return false; });
    // In the fanned deck only the top card's art is in view; the cards behind it are covered
    const top = codes.filter(c => c.seen > 0 && c.cv.closest('.model-card.top-card'));
    const pool = top.length ? top : codes.filter(c => c.seen > 0);
    const want = codeOn() ? pool.sort((a, b) => b.seen - a.seen).slice(0, MAX_CODE) : [];
    for (const c of codes) {
      const go = want.includes(c);
      if (go && !c.live) { c.live = true; requestAnimationFrame(c.frame); }
      else if (!go && c.live) { c.live = false; c.draw(false); }
    }
  }
  // Cards are redrawn often: add a canvas to any art panel that lacks one
  let scanQueued = false;
  function scanCards() {
    scanQueued = false;
    if (!isNeo()) return;
    document.querySelectorAll('.card-art').forEach(art => { if (!art.querySelector(':scope > .neo-code')) makeCode(art); });
    pickCodes();
  }
  const queueScan = () => { if (!scanQueued) { scanQueued = true; requestAnimationFrame(scanCards); } };
  new MutationObserver(muts => {
    if (isNeo() && muts.some(m => [...m.addedNodes].some(n => n.nodeType === 1 && (n.matches('.card-art, .model-card, .card-inner') || n.querySelector('.card-art'))))) queueScan();
  }).observe(document.body, { childList: true, subtree: true });

  // ── Apply the level and the theme: start or stop each effect
  function label() {
    const t = (k, v) => (window.i18n ? i18n.t(k, v) : k);
    return t('neo.effects', { level: t('neo.fx.' + level) });
  }
  // Once, the first time Neo Skyline runs on Calm by default: say how to turn it all on
  function noteCalm() {
    if (chosen || level !== 'calm' || !gecko || !isNeo()) return;
    try { if (localStorage.getItem('neo-calm-noted')) return; localStorage.setItem('neo-calm-noted', '1'); } catch (e) { return; }
    const say = () => typeof window.showToast === 'function' && window.showToast(window.i18n ? i18n.t('neo.calmNote') : 'Effects start on Calm in this browser, to keep it light. The effects button turns on rain and code rain.', 7000);
    window.i18n ? i18n.ready.then(() => setTimeout(say, 900)) : setTimeout(say, 900);
  }
  function apply() {
    noteCalm();
    root.dataset.effects = level;
    if (isNeo()) {
      build();
      if (document.fonts) document.fonts.load("600 11px 'Saira'").then(() => codes.forEach(c => c.draw(false)), () => {});
      queueScan();
    }
    if (level === 'off' || !isNeo()) stillBloom();
    startRain(); startBloom(); pickCodes();
    labelButton();
  }
  function labelButton() {
    const btn = document.getElementById('effectsBtn');
    if (btn) {
      const l = label();
      btn.setAttribute('aria-label', l);
      if (typeof window.setTip === 'function') window.setTip(btn, l); else btn.title = l;
    }
  }
  window.neoEffects = {
    cycle() {
      level = LEVELS[(LEVELS.indexOf(level) + 1) % LEVELS.length];
      chosen = true;
      try { localStorage.setItem('neo-effects', level); } catch (e) {}
      apply();
    },
    level: () => level,
    apply,
  };
  new MutationObserver(apply).observe(root, { attributes: true, attributeFilter: ['data-theme'] });
  if (window.i18n) { i18n.ready.then(labelButton); i18n.onChange(apply); } // the label again once translations are in
  document.addEventListener('visibilitychange', apply);
  reduce.addEventListener('change', () => { if (reduce.matches) { level = 'off'; apply(); } });
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', apply); else apply();
})();
