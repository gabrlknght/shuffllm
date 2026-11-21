// Background: a faint grid of upright cards, a few at a time turning over
// between a light and a dark face. One canvas, only flipping cards are
// redrawn; paused when hidden, at zero opacity, or with reduced motion.
(function () {
  const canvas = document.getElementById('bgCards');
  if (!canvas || !canvas.getContext) return;
  const ctx = canvas.getContext('2d');
  const reduce = window.matchMedia('(prefers-reduced-motion: reduce)');

  const CW = 30, CH = 42, GAP = 14, R = 4;   // card size and spacing (CSS px)
  const MAX_FLIPS = 5;                       // cards turning at once

  let W = 0, H = 0, cols = 0, rows = 0, ox = 0, oy = 0;
  let faces = new Uint8Array(0);             // 0 = light face up, 1 = dark face up
  let colors = {};
  let opacity = 0;
  const active = new Map();                  // cell index → { start, dur, from }
  let raf = 0, timer = 0, running = false;

  function readColors() {
    const cs = getComputedStyle(document.documentElement);
    const v = n => cs.getPropertyValue(n).trim();
    colors = { light: v('--bgc-light'), dark: v('--bgc-dark'), stroke: v('--bgc-stroke'), edge: v('--bgc-edge') };
  }

  function layout() {
    const dpr = Math.min(2, window.devicePixelRatio || 1);
    W = window.innerWidth; H = window.innerHeight;
    canvas.width = Math.round(W * dpr); canvas.height = Math.round(H * dpr);
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    const nc = Math.ceil((W + GAP) / (CW + GAP)) + 1;
    const nr = Math.ceil((H + GAP) / (CH + GAP)) + 1;
    const next = new Uint8Array(nc * nr);
    for (let i = 0; i < next.length; i++) next[i] = Math.random() < 0.3 ? 1 : 0;
    // keep faces where the grid overlaps the old one, so resizing doesn't reshuffle
    for (let r = 0; r < Math.min(nr, rows); r++)
      for (let c = 0; c < Math.min(nc, cols); c++) next[r * nc + c] = faces[r * cols + c];
    cols = nc; rows = nr; faces = next;
    ox = Math.round((W - (cols * (CW + GAP) - GAP)) / 2);
    oy = Math.round((H - (rows * (CH + GAP) - GAP)) / 2);
    active.clear();
    drawAll();
  }

  function pos(i) { return [ox + (i % cols) * (CW + GAP), oy + Math.floor(i / cols) * (CH + GAP)]; }

  function roundRect(x, y, w, h, r) {
    r = Math.min(r, w / 2, h / 2);
    ctx.beginPath();
    ctx.moveTo(x + r, y);
    ctx.arcTo(x + w, y, x + w, y + h, r);
    ctx.arcTo(x + w, y + h, x, y + h, r);
    ctx.arcTo(x, y + h, x, y, r);
    ctx.arcTo(x, y, x + w, y, r);
    ctx.closePath();
  }

  // squeeze: 1 = face-on, ~0 = edge-on (mid-flip)
  function drawCard(i, squeeze, face) {
    const [x, y] = pos(i);
    const w = Math.max(1, CW * squeeze);
    roundRect(x + (CW - w) / 2, y, w, CH, R);
    ctx.fillStyle = face ? colors.dark : colors.light;
    ctx.fill();
    ctx.lineWidth = 1;
    ctx.strokeStyle = colors.stroke;
    ctx.stroke();
    if (squeeze < 1) { // a sheen as the card catches the light edge-on
      ctx.globalAlpha = (1 - squeeze) * 0.55;
      ctx.fillStyle = colors.edge;
      ctx.fill();
      ctx.globalAlpha = 1;
    }
  }

  function drawAll() {
    ctx.clearRect(0, 0, W, H);
    for (let i = 0; i < faces.length; i++) drawCard(i, 1, faces[i]);
  }

  const ease = t => (t < 0.5 ? 2 * t * t : 1 - Math.pow(-2 * t + 2, 2) / 2);

  function frame(now) {
    raf = 0;
    for (const [i, f] of active) {
      const p = Math.min(1, (now - f.start) / f.dur);
      const e = ease(p);
      const squeeze = Math.abs(Math.cos(e * Math.PI));
      const [x, y] = pos(i);
      ctx.clearRect(x - 1, y - 1, CW + 2, CH + 2);
      drawCard(i, squeeze, e < 0.5 ? f.from : 1 - f.from);
      if (p >= 1) { faces[i] = 1 - f.from; active.delete(i); }
    }
    if (active.size) raf = requestAnimationFrame(frame);
  }

  function flipOne() {
    if (!running) return;
    if (active.size < MAX_FLIPS && faces.length) {
      let i = 0;
      for (let tries = 0; tries < 8; tries++) {
        i = Math.floor(Math.random() * faces.length);
        if (!active.has(i)) break;
      }
      active.set(i, { start: performance.now(), dur: 900 + Math.random() * 600, from: faces[i] });
      if (!raf) raf = requestAnimationFrame(frame);
    }
    timer = setTimeout(flipOne, 380 + Math.random() * 900);
  }

  function start() {
    if (running || reduce.matches || opacity === 0 || document.hidden) return;
    running = true;
    flipOne();
  }
  function stop() {
    running = false;
    clearTimeout(timer);
  }

  let resizeTimer;
  window.addEventListener('resize', () => { clearTimeout(resizeTimer); resizeTimer = setTimeout(layout, 150); });
  document.addEventListener('visibilitychange', () => (document.hidden ? stop() : start()));
  reduce.addEventListener('change', () => (reduce.matches ? stop() : start()));

  window.cardBackdrop = {
    // 0–1; 0 hides the canvas and stops all work
    setOpacity(v) {
      opacity = Math.max(0, Math.min(1, v));
      canvas.style.opacity = opacity;
      canvas.hidden = opacity === 0;
      opacity === 0 ? stop() : start();
    },
    // re-read theme colours; fades out, redraws, fades back in
    refresh() {
      canvas.classList.add('swap');
      setTimeout(() => { readColors(); drawAll(); canvas.classList.remove('swap'); }, 220);
    },
  };

  readColors();
  layout();
})();
