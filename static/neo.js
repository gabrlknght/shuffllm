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

  // ── The skyline, drawn from a fixed seed so it is the same city every time.
  // Two SVGs on the same 2400×520 grid, both full width and cropped from the
  // middle on narrow screens: .neo-skyline holds everything that stays still
  // (with its blur filters, so it is painted once), .neo-traffic the few
  // things that move on Full effects (searchlights, beacons, flying cars).
  function city() {
    let seed = 0x5bd1e995;
    const rnd = () => { seed = (seed + 0x6d2b79f5) | 0; let t = Math.imul(seed ^ (seed >>> 15), 1 | seed); t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t; return ((t ^ (t >>> 14)) >>> 0) / 4294967296; };
    const R = (a, b) => a + rnd() * (b - a), I = (a, b) => Math.floor(R(a, b + 1)), pick = a => a[Math.floor(rnd() * a.length)];
    const f = n => Math.round(n * 10) / 10;
    const W = 2400, H = 520;
    const NEON = ['#3ef0ff', '#ff3ea5', '#ffb238', '#a78bfa', '#ff3ea5', '#3ef0ff', '#38f2b0', '#ff7a1a'];
    let defs = '';
    // Window grids: a few tiles with their own scatter of lit rooms
    const WARM = ['#ffb24d', '#ffd08a', '#ff9a3c'], COOL = ['#3ef0ff', '#9fdcff', '#c9d6ff'], PINK = ['#ff6fbf', '#ffb24d', '#c9d6ff'];
    // [colours, share lit, cell width, cell height, window width, window height]
    const tiles = [[WARM, 0.34, 9, 12, 5, 6], [COOL, 0.3, 7, 10, 3, 5], [WARM, 0.22, 14, 9, 10, 4], [PINK, 0.28, 6, 14, 2, 9],
      [COOL, 0.4, 9, 12, 5, 6], [WARM, 0.45, 5, 7, 3, 3], [COOL, 0.25, 16, 10, 12, 5], [WARM, 0.3, 6, 16, 3, 11]];
    tiles.forEach(([cols, p, cw, ch, ww, wh], k) => {
      const tw = cw * 8, th = ch * 8;
      let cells = '';
      for (let y = 0; y < th; y += ch) {
        const floorLit = rnd() < 0.12; // now and then a whole floor is on
        for (let x = 0; x < tw; x += cw) {
          const on = floorLit ? rnd() < 0.85 : rnd() < p;
          const wx = x + (cw - ww) / 2, wy = y + (ch - wh) / 2;
          cells += on
            ? `<rect x="${wx}" y="${wy}" width="${ww}" height="${wh}" fill="${pick(cols)}" opacity="${f(R(0.3, 0.85))}"/>`
            : rnd() < 0.6 ? `<rect x="${wx}" y="${wy}" width="${ww}" height="${wh}" fill="#1a2546" opacity=".5"/>` : '';
        }
      }
      defs += `<pattern id="neoW${k}" width="${tw}" height="${th}" patternUnits="userSpaceOnUse">${cells}</pattern>`;
    });
    // Far windows: small and faint
    let farCells = '';
    for (let y = 0; y < 60; y += 6) for (let x = 0; x < 60; x += 5) if (rnd() < 0.3) farCells += `<rect x="${x + 1}" y="${y + 2}" width="2" height="2" fill="${pick(['#7fb8ff', '#ffb24d', '#c9a8ff'])}" opacity="${f(R(0.3, 0.8))}"/>`;
    defs += `<pattern id="neoWf" width="60" height="60" patternUnits="userSpaceOnUse">${farCells}</pattern>`;
    defs += `<pattern id="neoScanP" width="4" height="4" patternUnits="userSpaceOnUse"><rect width="4" height="2" fill="#000" opacity=".35"/></pattern>`;
    defs += `<linearGradient id="neoFar" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#1a2350"/><stop offset="1" stop-color="#0d1430"/></linearGradient>`;
    defs += `<linearGradient id="neoMid" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#101834"/><stop offset="1" stop-color="#070a16"/></linearGradient>`;
    defs += `<linearGradient id="neoNear" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#070a16"/><stop offset="1" stop-color="#020308"/></linearGradient>`;
    defs += `<linearGradient id="neoHorizon" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#7b3cff" stop-opacity="0"/><stop offset=".35" stop-color="#ff3ea5" stop-opacity=".22"/><stop offset=".7" stop-color="#ff5a3c" stop-opacity=".32"/><stop offset="1" stop-color="#ffb238" stop-opacity=".22"/></linearGradient>`;
    defs += `<linearGradient id="neoFog" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#8aa6ff" stop-opacity="0"/><stop offset=".5" stop-color="#8aa6ff" stop-opacity=".15"/><stop offset="1" stop-color="#8aa6ff" stop-opacity="0"/></linearGradient>`;
    defs += `<linearGradient id="neoStreet" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#ff7a1a" stop-opacity="0"/><stop offset="1" stop-color="#ff9a3c" stop-opacity=".3"/></linearGradient>`;
    defs += `<linearGradient id="neoAdA" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#ff3ea5"/><stop offset="1" stop-color="#7b3cff"/></linearGradient>`;
    defs += `<linearGradient id="neoAdB" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#3ef0ff"/><stop offset="1" stop-color="#2b5bff"/></linearGradient>`;
    defs += `<linearGradient id="neoAdC" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#ffb238"/><stop offset="1" stop-color="#ff3e6c"/></linearGradient>`;
    // Bloom: the light itself plus a wide soft halo
    defs += `<filter id="neoGlow" x="-400%" y="-60%" width="900%" height="220%"><feGaussianBlur in="SourceGraphic" stdDeviation="2.2" result="a"/><feGaussianBlur in="SourceGraphic" stdDeviation="7" result="b"/><feMerge><feMergeNode in="b"/><feMergeNode in="b"/><feMergeNode in="a"/><feMergeNode in="SourceGraphic"/></feMerge></filter>`;
    defs += `<filter id="neoGlowWide" x="-30%" y="-60%" width="160%" height="220%"><feGaussianBlur in="SourceGraphic" stdDeviation="9" result="b"/><feMerge><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge></filter>`;
    defs += `<filter id="neoHaze"><feGaussianBlur stdDeviation="1.4"/></filter>`;
    const beamG = `<linearGradient id="neoBeam" x1="0" y1="1" x2="0" y2="0"><stop offset="0" stop-color="#cfefff" stop-opacity=".2"/><stop offset=".6" stop-color="#9fd8ff" stop-opacity=".06"/><stop offset="1" stop-color="#9fd8ff" stop-opacity="0"/></linearGradient>`;

    // A neon sign: a dark box with a lit outline and glyph-like bars inside
    const sign = (x, y, w, h, c, vertical) => {
      let g = `<rect x="${f(x)}" y="${f(y)}" width="${f(w)}" height="${f(h)}" fill="#05070f" stroke="${c}" stroke-width="1.4" rx="1"/>`;
      if (vertical) {
        for (let yy = y + 5; yy < y + h - 7; yy += R(9, 13)) {
          const bw = w - 5, bx = x + 2.5;
          const r = (rx, ry, rw, rh) => `<rect x="${f(bx + rx * bw)}" y="${f(yy + ry)}" width="${f(rw * bw || 1.6)}" height="${f(rh || 1.6)}" fill="${c}"/>`;
          g += pick([
            () => r(0, 0, 1) + r(0.42, 0, 0, 6),                       // T
            () => r(0, 0, 0, 6) + r(0, 3, 1) + r(0.84, 0, 0, 6),       // H
            () => r(0, 0, 1) + r(0, 0, 0, 6) + r(0, 5, 1) + r(0.84, 0, 0, 6), // box
            () => r(0, 0, 0.6) + r(0.5, 0, 0, 6) + r(0.2, 5, 0.8),    // hook
            () => r(0, 2, 1) + r(0.3, 0, 0, 7) + r(0.7, 0, 0, 7),      // gate
          ])();
        }
      } else {
        for (let xx = x + 4; xx < x + w - 6; xx += R(6, 9)) g += `<rect x="${f(xx)}" y="${f(y + 3)}" width="${f(R(2, 4.5))}" height="${f(h - 6)}" fill="${c}" opacity="${f(R(0.6, 1))}"/>`;
      }
      return `<g class="neo-sign" filter="url(#neoGlow)">${g}</g>`;
    };

    // ── Far: a dense, hazy wall of towers and two huge distant blocks
    let far = '';
    for (const [cx, w, h] of [[R(300, 500), 260, 430], [R(1500, 1750), 300, 470], [R(2050, 2200), 200, 380]]) {
      const x = cx - w / 2, top = H - h;
      far += `<path d="M${f(x)} ${H}V${f(top + 70)}L${f(x + w * 0.18)} ${f(top + 30)}H${f(x + w * 0.32)}V${top}H${f(x + w * 0.68)}V${f(top + 30)}H${f(x + w * 0.82)}L${f(x + w)} ${f(top + 70)}V${H}Z" fill="#0d1534" opacity=".8"/>`;
      for (let yy = top + 50; yy < H - 20; yy += R(26, 40)) far += `<rect x="${f(x + 12)}" y="${f(yy)}" width="${f(w - 24)}" height="1.5" fill="${pick(['#ff3ea5', '#3ef0ff', '#ffb238'])}" opacity=".25"/>`;
      far += `<rect x="${f(x + 10)}" y="${f(top + 40)}" width="${f(w - 20)}" height="${f(h - 40)}" fill="url(#neoWf)" opacity=".7"/>`;
    }
    for (let x = -30; x < W + 30;) {
      const w = R(22, 64), h = R(90, 300);
      far += `<rect x="${f(x)}" y="${f(H - h)}" width="${f(w)}" height="${f(h)}" fill="url(#neoFar)"/>`;
      if (rnd() < 0.25) far += `<rect x="${f(x + w / 2 - 1)}" y="${f(H - h - R(14, 40))}" width="2" height="40" fill="#121a3c"/>`;
      far += `<rect x="${f(x + 3)}" y="${f(H - h + 6)}" width="${f(w - 6)}" height="${f(h - 6)}" fill="url(#neoWf)" opacity=".55"/>`;
      x += w + R(-6, 4);
    }

    // ── Mid: the main skyline, with setbacks, crowns, antennas, windows, signs
    let mid = '', midLights = '', antennas = [];
    let ads = '';
    let adCount = 0;
    for (let x = -20; x < W + 20;) {
      const w = R(48, 132), h = R(150, 380), top = H - h;
      mid += `<rect x="${f(x)}" y="${f(top)}" width="${f(w)}" height="${f(h)}" fill="url(#neoMid)"/>`;
      mid += `<rect x="${f(x + 4)}" y="${f(top + 10)}" width="${f(w - 8)}" height="${f(h - 10)}" fill="url(#neoW${I(0, 7)})" opacity=".85"/>`;
      let crown = top;
      const kind = rnd();
      if (kind < 0.35) { // setback tower
        const w2 = w * R(0.45, 0.75), h2 = R(30, 90), x2 = x + (w - w2) / 2;
        mid += `<rect x="${f(x2)}" y="${f(top - h2)}" width="${f(w2)}" height="${f(h2)}" fill="#0c1228"/>`;
        mid += `<rect x="${f(x2 + 3)}" y="${f(top - h2 + 8)}" width="${f(w2 - 6)}" height="${f(h2 - 8)}" fill="url(#neoW${I(0, 7)})" opacity=".8"/>`;
        crown = top - h2;
        if (rnd() < 0.5) midLights += `<rect x="${f(x2)}" y="${f(crown)}" width="${f(w2)}" height="2" fill="${pick(NEON)}" filter="url(#neoGlow)" opacity=".9"/>`;
        if (rnd() < 0.6) antennas.push([x2 + w2 / 2, crown, R(24, 70)]);
      } else if (kind < 0.5) { // slanted crown
        const up = R(26, 60), left = rnd() < 0.5;
        mid += `<path d="M${f(x)} ${f(top)}L${f(left ? x : x + w)} ${f(top - up)}L${f(left ? x + w * 0.35 : x + w * 0.65)} ${f(top - up)}L${f(x + w)} ${f(top)}Z" fill="#0c1228"/>`;
        midLights += `<path d="M${f(left ? x : x + w)} ${f(top - up)}L${f(x + (left ? w : 0))} ${f(top)}" stroke="${pick(NEON)}" stroke-width="1.6" filter="url(#neoGlow)" opacity=".8"/>`;
        crown = top - up;
      } else if (kind < 0.7) { // flat roof with a lit band and a mast
        midLights += `<rect x="${f(x + 2)}" y="${f(top + 3)}" width="${f(w - 4)}" height="1.6" fill="${pick(NEON)}" filter="url(#neoGlow)" opacity=".75"/>`;
        if (rnd() < 0.7) antennas.push([x + R(0.2, 0.8) * w, top, R(18, 55)]);
      } else if (rnd() < 0.5) {
        antennas.push([x + w * 0.3, top, R(14, 40)]); antennas.push([x + w * 0.7, top, R(24, 60)]);
      }
      // signs hung on the building
      if (rnd() < 0.55 && h > 190) {
        const sw = R(8, 12), sh = R(48, 120), left = rnd() < 0.5;
        mid += sign(left ? x - sw * 0.4 : x + w - sw * 0.6, top + R(20, 60), sw, sh, pick(NEON), true);
      }
      if (rnd() < 0.3 && w > 70) mid += sign(x + R(6, w - 70), top + R(40, Math.max(50, h - 80)), R(40, 64), R(11, 15), pick(NEON), false);
      // billboards: a few big lit panels
      if (adCount < 6 && w > 80 && h > 210 && rnd() < 0.6) {
        adCount++;
        const aw = R(w * 0.7, w * 0.95), ah = R(46, 86), ax = x + (w - aw) / 2, ay = top + R(30, h - ah - 70);
        const g = pick(['A', 'B', 'C']);
        ads += `<g class="neo-sign" filter="url(#neoGlowWide)"><rect x="${f(ax)}" y="${f(ay)}" width="${f(aw)}" height="${f(ah)}" fill="url(#neoAd${g})" opacity=".5"/>`;
        // something to read from a distance: a big shape and a few text lines
        const sx = ax + aw * 0.22, sy = ay + ah / 2, r = ah * 0.28, ink = 'fill="none" stroke="#fff" stroke-width="2" opacity=".7"';
        ads += pick([
          () => `<circle cx="${f(sx)}" cy="${f(sy)}" r="${f(r)}" ${ink}/><circle cx="${f(sx)}" cy="${f(sy)}" r="${f(r * 0.45)}" ${ink}/>`,
          () => `<path d="M${f(sx)} ${f(sy - r)}L${f(sx + r)} ${f(sy + r)}H${f(sx - r)}Z" ${ink}/>`,
          () => `<path d="M${f(sx - r)} ${f(sy - r)}L${f(sx)} ${f(sy)}L${f(sx - r)} ${f(sy + r)}M${f(sx)} ${f(sy - r)}L${f(sx + r)} ${f(sy)}L${f(sx)} ${f(sy + r)}" ${ink}/>`,
          () => `<rect x="${f(sx - r)}" y="${f(sy - r)}" width="${f(r * 2)}" height="${f(r * 2)}" transform="rotate(45 ${f(sx)} ${f(sy)})" ${ink}/>`,
          () => `<path d="M${f(sx - r)} ${f(sy + r)}V${f(sy)}M${f(sx - r / 3)} ${f(sy + r)}V${f(sy - r / 2)}M${f(sx + r / 3)} ${f(sy + r)}V${f(sy - r)}M${f(sx + r)} ${f(sy + r)}V${f(sy - r / 3)}" ${ink}/>`,
        ])();
        for (let l = 0; l < 3; l++) ads += `<rect x="${f(ax + aw * 0.45)}" y="${f(ay + ah * (0.28 + l * 0.2))}" width="${f(aw * R(0.25, 0.45))}" height="${l ? 2 : 4}" fill="#fff" opacity="${l ? 0.45 : 0.75}"/>`;
        ads += `<rect x="${f(ax)}" y="${f(ay)}" width="${f(aw)}" height="${f(ah)}" fill="url(#neoScanP)"/><rect x="${f(ax)}" y="${f(ay)}" width="${f(aw)}" height="${f(ah)}" fill="none" stroke="#fff" stroke-opacity=".25"/></g>`;
      }
      x += w + R(-4, 10);
    }
    let masts = '';
    for (const [ax, ay, ah] of antennas) masts += `<path d="M${f(ax)} ${f(ay)}V${f(ay - ah)}" stroke="#1a2444" stroke-width="2"/><path d="M${f(ax - 5)} ${f(ay - ah * 0.55)}H${f(ax + 5)}" stroke="#1a2444" stroke-width="1.4"/>`;

    // ── Skyway: an elevated road across the city, its lamps and the traffic on it
    const skyY = 418;
    let skyway = `<rect x="0" y="${skyY}" width="${W}" height="9" fill="#05070f"/><rect x="0" y="${skyY}" width="${W}" height="1.4" fill="#3ef0ff" opacity=".55" filter="url(#neoGlow)"/>`;
    for (let x = 30; x < W; x += 180) skyway += `<rect x="${x}" y="${skyY + 9}" width="10" height="${H - skyY}" fill="#04060c"/>`;
    for (let x = 10; x < W; x += 36) skyway += `<circle cx="${x}" cy="${skyY - 3}" r="1.5" fill="#ffcf7a" filter="url(#neoGlow)"/>`;

    // ── Near: big dark towers framing the view, rim-lit, with large signs
    let near = '';
    const nearSpots = [[-30, 130], [690, 70], [1640, 80], [2300, 130]];
    for (const [x, w] of nearSpots) {
      const h = R(260, 400), top = H - h, rim = pick(['#3ef0ff', '#ff3ea5', '#a78bfa']);
      near += `<rect x="${f(x)}" y="${f(top)}" width="${w}" height="${f(h)}" fill="url(#neoNear)"/>`;
      near += `<rect x="${f(x + 6)}" y="${f(top + 14)}" width="${w - 12}" height="${f(h - 14)}" fill="url(#neoW${I(0, 7)})" opacity=".5"/>`;
      near += `<rect x="${f(rnd() < 0.5 ? x : x + w - 1.5)}" y="${f(top)}" width="1.5" height="${f(h)}" fill="${rim}" opacity=".55" filter="url(#neoGlow)"/>`;
      if (rnd() < 0.8) near += sign(x + (rnd() < 0.5 ? 6 : w - 22), top + R(30, 90), R(13, 17), R(110, 190), pick(NEON), true);
      if (rnd() < 0.5) { const ah = R(30, 70); antennas.push([x + w * 0.5, top, ah]); near += `<path d="M${f(x + w * 0.5)} ${f(top)}V${f(top - ah)}" stroke="#0d1226" stroke-width="3"/>`; }
    }

    // ── Moving parts (second SVG)
    let beams = '';
    for (const bx of [R(260, 420), R(980, 1160), R(1880, 2060)]) {
      const lean = R(-140, 140), dur = R(14, 24).toFixed(1), del = (-R(0, 20)).toFixed(1);
      beams += `<path class="neo-beam" style="--d:${dur}s;--dl:${del}s" d="M${f(bx - 5)} ${H - 40}L${f(bx + 5)} ${H - 40}L${f(bx + lean + 45)} -20L${f(bx + lean - 45)} -20Z" fill="url(#neoBeam)"/>`;
    }
    let beacons = '';
    for (const [ax, ay, ah] of antennas) beacons += `<circle class="neo-beacon" style="--dl:${(-R(0, 3)).toFixed(2)}s" cx="${f(ax)}" cy="${f(ay - ah)}" r="2.2" fill="#ff3b4d"/>`;
    let cars = '';
    for (let i = 0; i < 9; i++) {
      const y = f(pick([150, 175, 205, 240, 270]) + R(-6, 6)), dir = rnd() < 0.5 ? 1 : -1;
      const head = dir > 0 ? '#e9f6ff' : '#ff4a5e';
      const trail = dir > 0 ? `<rect x="-34" y="-0.6" width="34" height="1.2" fill="url(#neoTrailR)"/>` : `<rect x="0" y="-0.6" width="34" height="1.2" fill="url(#neoTrailL)"/>`;
      cars += `<g class="neo-car ${dir > 0 ? 'neo-car-r' : 'neo-car-l'}" style="--d:${R(22, 48).toFixed(1)}s;--dl:${(-R(0, 48)).toFixed(1)}s"><g transform="translate(0 ${y})">${trail}<rect x="-3" y="-1.4" width="6" height="2.8" rx="1.2" fill="${head}"/><circle r="5" fill="${head}" opacity=".18"/></g></g>`;
    }
    const skywayCars = Array.from({ length: 7 }, () => {
      const dir = rnd() < 0.5 ? 1 : -1;
      return `<g class="neo-car ${dir > 0 ? 'neo-car-r' : 'neo-car-l'}" style="--d:${R(16, 30).toFixed(1)}s;--dl:${(-R(0, 30)).toFixed(1)}s"><rect x="-2.5" y="${skyY + (dir > 0 ? 2.5 : 5)}" width="5" height="1.6" fill="${dir > 0 ? '#fff3d6' : '#ff4a5e'}"/></g>`;
    }).join('');
    const trails = `<linearGradient id="neoTrailR"><stop offset="0" stop-color="#bfe6ff" stop-opacity="0"/><stop offset="1" stop-color="#bfe6ff" stop-opacity=".55"/></linearGradient><linearGradient id="neoTrailL"><stop offset="0" stop-color="#ff4a5e" stop-opacity=".55"/><stop offset="1" stop-color="#ff4a5e" stop-opacity="0"/></linearGradient>`;

    // Light pollution: coloured glow hanging over the busiest blocks
    defs += `<radialGradient id="neoSmogP"><stop offset="0" stop-color="#ff3ea5" stop-opacity=".35"/><stop offset="1" stop-color="#ff3ea5" stop-opacity="0"/></radialGradient><radialGradient id="neoSmogC"><stop offset="0" stop-color="#3ef0ff" stop-opacity=".22"/><stop offset="1" stop-color="#3ef0ff" stop-opacity="0"/></radialGradient><radialGradient id="neoSmogA"><stop offset="0" stop-color="#ff9a3c" stop-opacity=".3"/><stop offset="1" stop-color="#ff9a3c" stop-opacity="0"/></radialGradient>`;
    let smog = '';
    for (let x = R(0, 200); x < W; x += R(220, 380)) smog += `<ellipse cx="${f(x)}" cy="${f(R(250, 360))}" rx="${f(R(160, 300))}" ry="${f(R(70, 130))}" fill="url(#neoSmog${pick(['P', 'C', 'A', 'P'])})"/>`;
    // ── The sky above it (third SVG, the whole window): stars, some twinkling,
    // and blips crossing: slow satellites, blinking drones, the odd fast flyer.
    // Drawn after everything else so the city's seed sequence is unchanged.
    const SW = 2400, SH = 1350;
    let stars = '';
    for (let i = 0; i < 170; i++) {
      const y = Math.pow(rnd(), 1.6) * SH * 0.62, big = rnd() < 0.12;
      const tw = rnd() < 0.35 ? ` class="neo-twinkle" style="--d:${R(2.5, 6).toFixed(1)}s;--dl:${(-R(0, 6)).toFixed(1)}s"` : '';
      stars += `<circle${tw} cx="${f(R(0, SW))}" cy="${f(y)}" r="${big ? f(R(1.3, 1.9)) : f(R(0.5, 1.1))}" fill="${pick(['#ffffff', '#cfe6ff', '#ffe2c4', '#e4d4ff'])}" opacity="${f(big ? R(0.6, 0.9) : R(0.25, 0.6))}"/>`;
    }
    let blips = '';
    for (let i = 0; i < 7; i++) {
      const kind = i < 2 ? 'sat' : i < 6 ? 'drone' : 'fast';
      const y0 = R(40, SH * 0.5), dy = kind === 'fast' ? R(-160, 160) : R(-60, 60), dir = rnd() < 0.5 ? 1 : -1;
      const d = kind === 'sat' ? R(70, 110) : kind === 'drone' ? R(40, 75) : R(9, 14);
      const total = kind === 'fast' ? d * 5 : d; // fast ones cross in the first fifth, then the sky stays clear
      const col = kind === 'drone' ? pick(['#ff3b4d', '#38f2b0', '#3ef0ff', '#ffb238']) : kind === 'fast' ? '#e9f6ff' : '#dfe9ff';
      const body = kind === 'fast'
        ? `<rect x="${dir > 0 ? -40 : 0}" y="-0.7" width="40" height="1.4" fill="url(#neoStreak${dir > 0 ? 'R' : 'L'})"/><circle r="1.8" fill="${col}"/>`
        : kind === 'drone' ? `<circle class="neo-blink" style="--dl:${(-R(0, 2)).toFixed(2)}s" r="1.9" fill="${col}"/><circle r="6" fill="${col}" opacity=".15"/>`
        : `<circle r="1.1" fill="${col}" opacity=".8"/>`;
      blips += `<g class="neo-blip${kind === 'fast' ? ' neo-blip-fast' : ''}" style="--d:${total.toFixed(1)}s;--dl:${(-R(0, total)).toFixed(1)}s;--x0:${dir > 0 ? -60 : SW + 60}px;--x1:${dir > 0 ? SW + 60 : -60}px;--y0:${f(y0)}px;--y1:${f(y0 + dy)}px">${body}</g>`;
    }
    const streaks = `<linearGradient id="neoStreakR"><stop offset="0" stop-color="#bfe6ff" stop-opacity="0"/><stop offset="1" stop-color="#bfe6ff" stop-opacity=".7"/></linearGradient><linearGradient id="neoStreakL"><stop offset="0" stop-color="#bfe6ff" stop-opacity=".7"/><stop offset="1" stop-color="#bfe6ff" stop-opacity="0"/></linearGradient>`;
    const skySvg = `<svg class="neo-stars" viewBox="0 0 ${SW} ${SH}" preserveAspectRatio="xMidYMin slice" aria-hidden="true" focusable="false"><defs>${streaks}</defs>${stars}${blips}</svg>`;
    const box = `viewBox="0 0 ${W} ${H}" preserveAspectRatio="xMidYMax slice" aria-hidden="true" focusable="false"`;
    return `<svg class="neo-skyline" ${box}><defs>${defs}</defs>
<rect x="0" y="${H * 0.2}" width="${W}" height="${H * 0.8}" fill="url(#neoHorizon)"/>${smog}
<g filter="url(#neoHaze)" opacity=".85">${far}</g>
<rect x="0" y="${H * 0.45}" width="${W}" height="${H * 0.4}" fill="url(#neoFog)"/>
<g>${mid}${masts}</g>${midLights}${ads}
<rect x="0" y="${H * 0.62}" width="${W}" height="${H * 0.3}" fill="url(#neoFog)"/>
${skyway}<g>${near}</g>
<rect x="0" y="${H - 70}" width="${W}" height="70" fill="url(#neoStreet)"/>
</svg><svg class="neo-traffic" ${box}><defs>${beamG}${trails}</defs>${beams}${cars}${skywayCars}${beacons}</svg>${skySvg}`;
  }

  // ── The city: sky, skyline, rain canvas, scanlines (hidden by CSS outside Neo Skyline)
  let built = false, rainCv, rainCx;
  function build() {
    if (built) return;
    built = true;
    const sky = document.createElement('div');
    sky.className = 'neo-sky';
    const wrap = document.createElement('div');
    wrap.innerHTML = city();
    rainCv = document.createElement('canvas');
    rainCv.className = 'neo-rain';
    rainCv.setAttribute('aria-hidden', 'true');
    rainCx = rainCv.getContext('2d');
    const scan = document.createElement('div');
    scan.className = 'neo-scan';
    document.body.prepend(sky, ...wrap.children, rainCv, scan);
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
