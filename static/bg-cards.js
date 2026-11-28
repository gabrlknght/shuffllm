// Background: a faint grid of upright cards, some showing a light face and
// some a dark one. Drawn once (again on resize or a theme change) and then
// left still: it used to turn cards over all the time, which kept the
// browser drawing at 60 frames a second even with nothing else moving.
(function () {
  const canvas = document.getElementById('bgCards');
  if (!canvas || !canvas.getContext) return;
  const ctx = canvas.getContext('2d');

  const CW = 30, CH = 42, GAP = 14, R = 4;   // card size and spacing (CSS px)

  let W = 0, H = 0, cols = 0, rows = 0, ox = 0, oy = 0;
  let faces = new Uint8Array(0);             // 0 = light face up, 1 = dark face up
  let colors = {};
  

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

  function drawCard(i, face) {
    const [x, y] = pos(i);
    roundRect(x, y, CW, CH, R);
    ctx.fillStyle = face ? colors.dark : colors.light;
    ctx.fill();
    ctx.lineWidth = 1;
    ctx.strokeStyle = colors.stroke;
    ctx.stroke();
  }

  function drawAll() {
    ctx.clearRect(0, 0, W, H);
    for (let i = 0; i < faces.length; i++) drawCard(i, faces[i]);
  }





  let resizeTimer;
  window.addEventListener('resize', () => { clearTimeout(resizeTimer); resizeTimer = setTimeout(layout, 150); });

  window.cardBackdrop = {
    // 0–1; 0 hides the canvas
    setOpacity(v) {
      const o = Math.max(0, Math.min(1, v));
      canvas.style.opacity = o;
      canvas.hidden = o === 0;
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
