// ── Share drawing ──
// Draws the Ranks board, a deck or one card as an image, and the same as
// text. Used by the Share dialog (share.js) and by the Home Assistant card,
// which bundles this file: keep it free of the app page's globals. All it
// needs comes in through `env`:
//   models()      the cards, as /api/models or /api/scoreboard gives them
//   t(key, vars)  translations (the i18n/*.json keys)
//   lang()        language code for dates
//   theme()       'dark' or 'light' when opts.theme doesn't say
// opts.palette, when given, replaces the theme's colours (the Home Assistant
// card's clear theme builds one from the dashboard's). With `clear: true`
// in it, the background is left transparent.
//   asset(path)   URL of a bundled file (logo.svg, badges/…, makers/…)
//   fontsReady()  resolves once Inter and Orbitron can be drawn with
//   makers        makers.js
//   history()     optional: the scoreboard's "history" (Stats draws its
//                 history panels from it; without it, only the numbers)
//   neoCity()     optional: neo-city.js. Neo Skyline pictures then get the
//                 app's city along the bottom; without it, only the haze
//   frontier(m)   optional: true for a Frontier (cloud) card, which gets the
//                 Frontier look; without it, the app's own rule (reach, then
//                 a hand-added Claude, GPT or Gemini card)
//   grading()     optional: the deck's grading ({grading, blend, row_colors},
//                 as /api/settings and the scoreboard give it); without it, stars
(function (root) {
  const REPO = 'github.com/gabrlknght/shuffllm';
  const REPO_URL = 'https://' + REPO;
  const MAKER = 'harbinger-industries.net';
  const SIZES = { phone: [1080, 1920], square: [1080, 1080], desktop: [1920, 1080] };
  const MAX_PICKS = 12;
  // Neo Skyline's city as two pictures (buildings; searchlights and beacons),
  // made once per page from neo-city.js: the Home Assistant card makes a new
  // renderer on every redraw. SVG from a data: URL keeps the canvas exportable.
  let cityCache;
  function cityPictures(neoCity) {
    if (!cityCache) {
      const c = neoCity({ still: true });
      const load = svg => new Promise(res => {
        const i = new Image(); i.onload = () => res(i); i.onerror = () => res(null);
        i.src = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(svg.replace('<svg ', `<svg width="${c.W}" height="${c.H}" `));
      });
      cityCache = Promise.all([load(c.skyline), load(c.traffic)]).then(([town, lights]) => town ? { town, lights, W: c.W, H: c.H } : null);
    }
    return cityCache;
  }
  const HASHTAGS = '#LocalLLM #homelab';
  const SITE = 'shuffllm.app'; // the short address social posts end with
  const HI_MARK = 'M227.483,59.584L300.175,228.405L351.417,255.416L337.117,197.024L436.424,195.038L436.821,254.224L484.885,227.61L505.541,116.784L537.716,115.593L498.788,255.416L553.605,228.802L625.503,60.776L444.368,59.584L439.602,137.44L319.242,138.235L298.189,59.981L227.483,59.584Z';
  const EMOJI = '"Apple Color Emoji","Segoe UI Emoji","Noto Color Emoji"';
  const INTER = `"Inter",system-ui,sans-serif,${EMOJI}`;
  const SAIRA = `"Saira","Inter",system-ui,sans-serif,${EMOJI}`;
  let SANS = INTER; // Saira while drawing a palette that asks for it (Neo Skyline)
  const DISPLAY = `"Orbitron","Inter",sans-serif,${EMOJI}`;

  const PALETTES = {
    dark: {
      bg: '#10141b', glow: 'rgba(91,156,255,0.16)', surface: '#161c25', surface2: '#1f2733', border: '#2b3442',
      text: '#e6ebf2', dim: '#8a96a8', accent: '#5b9cff', green: '#34d399', red: '#f87171', gold: '#fbbf24',
      starOff: '#4a5363', flap: '#0b0f15', flapText: '#e6ebf2', ghost: 'rgba(255,255,255,0.035)', shadow: 'rgba(0,0,0,0.5)',
      art: { general: ['#1a1a3e', '#2d1b69'], coder: ['#0f2b1a', '#1b4332'], reasoning: ['#2b1a0f', '#694a1b'], chat: ['#1a0f2b', '#4a1b69'], creative: ['#2b0f1a', '#691b4a'], kept: ['#064e3b', '#047857'], dropped: ['#7f1d1d', '#b91c1c'] },
      badge: 'badges/made-by-harbinger-white.svg', mark: '#ffffff',
    },
    light: {
      bg: '#eef1f5', glow: 'rgba(31,111,224,0.12)', surface: '#ffffff', surface2: '#f3f5f8', border: '#d6dce4',
      text: '#18202b', dim: '#5b6678', accent: '#1f6fe0', green: '#0a7f56', red: '#c53030', gold: '#b7791f',
      starOff: '#c4cbd6', flap: '#18202b', flapText: '#f3f5f8', ghost: 'rgba(24,32,43,0.05)', shadow: 'rgba(24,32,43,0.16)',
      art: { general: ['#dde4ff', '#b7c4fb'], coder: ['#d3f5e1', '#93e2b4'], reasoning: ['#fdf0cf', '#f5cf74'], chat: ['#ece0ff', '#c9b3f7'], creative: ['#fde0ef', '#f4a9cf'], kept: ['#c6f3dd', '#6fd6a6'], dropped: ['#fdd5d5', '#f08f8f'] },
      badge: 'badges/made-by-harbinger-black.svg', mark: '#1D4ED8',
    },
    // Neo Skyline: a futuristic neon city at night
    neo: {
      bg: '#04060c', glow: 'rgba(62,240,255,0.14)', surface: '#0b1020', surface2: '#111829', border: 'rgba(120,200,255,0.24)',
      text: '#e8ecf6', dim: '#8f9ab3', accent: '#3ef0ff', green: '#38f2b0', red: '#ff3b4d', gold: '#ffb238',
      starOff: '#39425a', flap: '#0a0e1a', flapText: '#e8ecf6', ghost: 'rgba(62,240,255,0.045)', shadow: 'rgba(0,0,0,0.6)',
      art: { general: ['#0b1222', '#060912'], coder: ['#071a16', '#060912'], reasoning: ['#1a1208', '#060912'], chat: ['#140b22', '#060912'], creative: ['#1f0a16', '#060912'], kept: ['#06261c', '#0b3a2a'], dropped: ['#2a0b10', '#3d0f16'] },
      badge: 'badges/made-by-harbinger-white.svg', mark: '#3ef0ff',
      logo: 'logo-neo.svg', sans: true, neon: true,
    },
  };
  const PODIUM = ['#fbbf24', '#d6dde8', '#e09a5b'];

  // ── Grading: stars, tiers (S–F) or both, on one 0–50 points scale ──
  // The same rules as grading.go: stars give 10 each; a tier gives
  // step × 50 ÷ 7 (F = 1 … S = 7); with both set, `blend`% comes from the
  // tier. Keeping adds 50. No grade at all is 0, so F still beats unrated.
  const TIERS = ['S', 'A', 'B', 'C', 'D', 'E', 'F'];
  // The standard rank colours: the same everywhere a grade shows, whatever
  // colours someone gives their own Tiers rows
  const TIER_COLORS = { S: '#ff6b81', A: '#ff9f43', B: '#ffd43b', C: '#5fd38a', D: '#4dabf7', E: '#9b87f5', F: '#8a94a3' };
  const STAR_ROW_TIER = { 5: 'S', 4: 'A', 3: 'B', 2: 'C', 1: 'F' }; // a 5★–1★ row's default colour
  const DEFAULT_GRADING = { grading: 'stars', blend: 50, row_colors: {} };
  const tierStep = t => { const i = TIERS.indexOf(t); return i < 0 ? 0 : 7 - i; };
  const tierPoints = t => tierStep(t) * 50 / 7;
  const half = x => Math.round(x * 2) / 2;
  const tierFromPoints = p => (p > 0 ? TIERS[7 - Math.max(1, Math.min(7, Math.round(p * 7 / 50)))] : '');
  const gradingOf = g => (g && ['stars', 'tiers', 'both'].includes(g.grading) ? g : DEFAULT_GRADING);
  // What a card shows and scores under a grading: points (0–50), the stars
  // and the tier to show, and whether each of those is the card's own or a
  // translation of the other (a 4★ card shows as ≈A).
  function gradeOf(m, g) {
    g = gradingOf(g);
    const rating = m.rating || 0, tier = tierStep(m.tier) ? m.tier : '';
    const stars = rating * 10;
    let points;
    if (g.grading === 'tiers') points = tierPoints(tier);
    else if (g.grading === 'both' && tier && rating) { const w = (g.blend == null ? 50 : g.blend) / 100; points = w * tierPoints(tier) + (1 - w) * stars; }
    else if (g.grading === 'both' && tier) points = tierPoints(tier);
    else points = stars;
    const showStars = g.grading === 'tiers' ? half(points / 10) : rating || (g.grading === 'both' ? half(points / 10) : 0);
    const ownStars = g.grading !== 'tiers' && rating > 0;
    const showTier = g.grading === 'stars' ? tierFromPoints(points) : tier || tierFromPoints(points);
    const ownTier = g.grading !== 'stars' && !!tier;
    return { points, stars: showStars, ownStars, tier: showTier, ownTier };
  }
  // Ties on Ranks: the order of the card's Tiers row (placed cards first), then the name
  const ladderCmp = (a, b) => { const x = a.ladder_pos || 0, y = b.ladder_pos || 0; return x === y ? 0 : !x ? 1 : !y ? -1 : x - y; };
  const scoreWith = (m, g) => Math.round(gradeOf(m, g).points + (m.approved ? 50 : 0));
  // ── Contrast (WCAG 2.x) ──
  // Text on a coloured row is chosen by measured contrast, not by guessing
  // from brightness: dark ink or light ink, whichever contrasts more with
  // the real background (the row colour mixed into the surface).
  const INK_DARK = '#10141b', INK_LIGHT = '#f8f9fa';
  const rgbOf = hex => { const h = String(hex).replace('#', ''); const n = parseInt(h.length === 3 ? h.replace(/./g, x => x + x) : h, 16); return [n >> 16, (n >> 8) & 255, n & 255]; };
  const hexOf = rgb => '#' + rgb.map(v => Math.round(Math.max(0, Math.min(255, v))).toString(16).padStart(2, '0')).join('');
  // a% of colour a over b (like CSS color-mix(in srgb, a a%, b))
  const mix = (a, b, pct) => { const x = rgbOf(a), y = rgbOf(b), k = pct / 100; return hexOf(x.map((v, i) => v * k + y[i] * (1 - k))); };
  const luminance = hex => { const [r, g, b] = rgbOf(hex).map(v => { v /= 255; return v <= 0.04045 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4); }); return 0.2126 * r + 0.7152 * g + 0.0722 * b; };
  const contrast = (a, b) => { const x = luminance(a), y = luminance(b); return (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05); };
  const bestInk = bg => (contrast(INK_DARK, bg) >= contrast(INK_LIGHT, bg) ? INK_DARK : INK_LIGHT);
  // A tinted Tiers row: the row colour mixed into the surface, a% at the left
  // fading to b% at the right. A light row colour (dark ink ≥ 7:1 on it: yellow,
  // orange, green, lime, sky blue, gold, white) keeps its names in black: on a
  // dark surface its tint is made strong enough that black text clears 4.5:1
  // across the whole row. Other colours keep the soft tint and whichever ink
  // contrasts more. at(fx) is the colour at fx (0 left … 1 right).
  function rowTint(c, surface, a = 32, b = 10) {
    let light = contrast(INK_DARK, c) >= 7, lo = b;
    if (light) {
      lo = 0; while (lo < 100 && contrast(INK_DARK, mix(c, surface, lo)) < 5) lo++;
      if (lo >= 100) light = false;
    }
    const L = light ? Math.max(lo, b) : b, A = light ? Math.min(100, Math.max(a, L + 10)) : a;
    const at = fx => mix(c, surface, A - (A - L) * fx);
    return { a: A, b: L, light, at, ink: light ? INK_DARK : bestInk(at(0)) };
  }
  // A Tiers row's colour: the person's own, or the rank colour
  function rowColor(g, set, row) {
    const own = ((gradingOf(g).row_colors || {})[set] || {})[row];
    return own || TIER_COLORS[set === 'stars' ? STAR_ROW_TIER[row] : row] || TIER_COLORS.F;
  }

  // Post buttons. {text} is URL-encoded; limit is the site's post length.

  const api = {
    SIZES, MAX_PICKS, REPO, REPO_URL, PALETTES,
    TIERS, TIER_COLORS, STAR_ROW_TIER, gradeOf, scoreWith, rowColor, tierStep, tierPoints, ladderCmp,
    mix, contrast, bestInk, rowTint, INK_DARK, INK_LIGHT,
    // Each renderer has its own options; set them before drawing.
    renderer(env) {
      const makers = env.makers, t = env.t;
      let opts = {}, models = [];
      const CATEGORIES = ['general', 'coder', 'reasoning', 'chat', 'creative'];
      const safeCat = c => (CATEGORIES.includes(c) ? c : 'general');
      const categoryIcon = cat => ({ coder: '💻', reasoning: '🧠', chat: '💬', creative: '🎨' })[cat] || '🤖';
      const grading = () => (env.grading ? env.grading() : null);
      const scoreOf = m => scoreWith(m, grading()); // same as the page's and the API's
      const gradeFor = m => gradeOf(m, grading());
      const use = o => { opts = o; models = env.models() || []; };
      const ranked = (kept) => models.filter(m => m.approved === kept)
        .sort((a, b) => kept ? scoreOf(b) - scoreOf(a) || ladderCmp(a, b) || a.name.localeCompare(b.name) : scoreOf(a) - scoreOf(b) || ladderCmp(b, a) || a.name.localeCompare(b.name));
      const byId = id => models.find(m => m.id === id);
      const emojiOf = m => m.emoji || categoryIcon(m.category);
      const starText = n => '★'.repeat(n || 0) + '☆'.repeat(5 - (n || 0));
      const makerName = m => (makers.makerOf(m) || {}).name || '';
      // Frontier (cloud) cards: the page passes its own rule; without one (the
      // Home Assistant card) this is the same rule as isFrontier in index.html.
      // The scoreboard says "imported" where the page has seed_key/model_path.
      const CLOUD = new Set(['anthropic', 'openai', 'gemini']);
      const autoFrontier = m => {
        if (m.imported || m.seed_key || m.model_path || /gpt-?oss/i.test(m.name)) return false;
        if (/^(Ollama|FastFlowLM|LM Studio|llama\.?cpp|vLLM|Jan|local)\b/i.test(m.provider || '')) return false;
        const mk = makers.makerOf(m);
        return !!mk && CLOUD.has(mk.id);
      };
      const frontierOf = m => (env.frontier ? !!env.frontier(m) : m.reach === 'frontier' || (m.reach !== 'local' && autoFrontier(m)));
      const FRONTIER_HUES = ['#7dd3fc', '#a78bfa', '#f0abfc', '#fcd34d', '#5eead4', '#7dd3fc'];
      // The Frontier edge: the same sky-violet-pink-gold-teal sweep as the app's cards
      function frontierStroke(c, cx, cy) {
        const g = c.createConicGradient ? c.createConicGradient(-Math.PI / 2, cx, cy) : null;
        if (!g) return '#a78bfa';
        FRONTIER_HUES.forEach((h, i) => g.addColorStop(i / (FRONTIER_HUES.length - 1), h));
        return g;
      }
      // The runtime without the machine: "Ollama @ finance-server" → "Ollama".
      // Shared pictures and text get posted publicly; a network's machine
      // names and addresses stay out of them.
      const providerOf = m => String(m.provider || '').replace(/\s@\s.*$/, '');
      const metaOf = m => [makerName(m), providerOf(m), m.quant, m.size_gb ? m.size_gb.toFixed(1) + ' GB' : ''].filter(Boolean);
      const statusOf = m => m.approved === true ? t('sb.kept') : m.approved === false ? t('sb.dropped') : t('filter.unseen');
      const theme = () => (PALETTES[opts.theme] ? opts.theme : env.theme());
      const palette = () => opts.palette || PALETTES[theme()];

      function defaultTitle() {
        if (opts.mode === 'board') return t('share.titleBoard');
        if (opts.mode === 'tiers') return t('share.titleTiers');
        if (opts.mode === 'card') return t('share.titleCard'); // the card itself shows the name
        if (opts.mode === 'stats') return t('share.titleStats');
        if (opts.mode === 'trends') return t('share.titleTrends');
        return t('share.titleDeck');
      }
      const title = () => (opts.title || '').trim() || defaultTitle();

      function picks() {
        let list = opts.picks.map(byId).filter(Boolean);
        if (!list.length) list = ranked(true).slice(0, 6);
        if (!list.length) list = models.slice(0, 6);
        return list.slice(0, MAX_PICKS);
      }
      function cardModel() {
        return byId(opts.card) || ranked(true)[0] || models[0];
      }
      function deckStats() {
        const kept = models.filter(m => m.approved === true).length, dropped = models.filter(m => m.approved === false).length;
        return { kept, dropped, left: models.length - kept - dropped };
      }

      // ── Images used in the drawing (same-origin, so the canvas stays exportable) ──
      const imgCache = {};
      function loadImg(src) {
        if (!imgCache[src]) imgCache[src] = new Promise(res => { const i = new Image(); i.onload = () => res(i); i.onerror = () => res(null); i.src = src; });
        return imgCache[src];
      }
      async function ready() {
        const P = palette();
        SANS = P.sans ? SAIRA : INTER; // set before anything is measured
        const body = P.sans ? 'Saira' : 'Inter';
        const fonts = ['700 40px Orbitron', '900 40px Orbitron', `400 40px ${body}`, `600 40px ${body}`, `700 40px ${body}`];
        await env.fontsReady();
        await Promise.all(fonts.map(f => document.fonts.load(f).catch(() => {})));
        const [logo, badge] = await Promise.all([loadImg(env.asset(P.logo || 'logo.svg')), loadImg(env.asset(P.badge))]);
        // Maker logos for the cards that show one; Stats shows every maker's
        const ids = [...new Set((opts.mode === 'stats' || opts.mode === 'trends' ? models.map(m => makers.makerOf(m)).filter(Boolean).map(mk => mk.id)
          : models.filter(makers.showsLogo).map(m => makers.makerOf(m).id)))];
        const imgs = await Promise.all(ids.map(id => loadImg(env.asset(makers.logoURL(makers.byId[id])))));
        makerImgs = Object.fromEntries(ids.map((id, i) => [id, imgs[i]]));
        return { logo, badge, city: P.neon ? await cityImgs() : null };
      }
      const cityImgs = () => env.neoCity ? cityPictures(env.neoCity) : Promise.resolve(null);
      let makerImgs = {};
      const makerImg = m => makers.showsLogo(m) ? makerImgs[makers.makerOf(m).id] || null : null;
      // A maker's logo on a white disc, as on the cards in the app
      function logoDisc(c, cx, cy, r, img, frontier) {
        if (frontier) { // a glow and a pale ring, as on Frontier cards
          c.save();
          c.shadowColor = 'rgba(125,211,252,0.7)'; c.shadowBlur = r * 0.6;
          c.beginPath(); c.arc(cx, cy, r * 1.09, 0, Math.PI * 2); c.fillStyle = 'rgba(224,231,255,0.55)'; c.fill();
          c.restore();
        }
        c.save();
        c.shadowColor = 'rgba(0,0,0,0.35)'; c.shadowBlur = r * 0.35; c.shadowOffsetY = r * 0.12;
        c.beginPath(); c.arc(cx, cy, r, 0, Math.PI * 2); c.fillStyle = '#fff'; c.fill();
        c.restore();
        const s = r * 1.24;
        c.drawImage(img, cx - s / 2, cy - s / 2, s, s);
      }

      // ── Drawing helpers ──
      function rr(c, x, y, w, h, r) {
        r = Math.min(r, w / 2, h / 2);
        c.beginPath();
        c.moveTo(x + r, y); c.arcTo(x + w, y, x + w, y + h, r); c.arcTo(x + w, y + h, x, y + h, r);
        c.arcTo(x, y + h, x, y, r); c.arcTo(x, y, x + w, y, r); c.closePath();
      }
      // One line if it fits; else two, breaking after a sentence if one ends on
      // the first line, otherwise at the last space that fits (the rest is fitted)
      function wrap2(c, text, max) {
        if (c.measureText(text).width <= max) return [text];
        const words = text.split(' ');
        let best = 0, sentence = 0;
        for (let i = 1; i < words.length; i++) {
          if (c.measureText(words.slice(0, i).join(' ')).width > max) break;
          best = i; if (/[.。!?！？]$/.test(words[i - 1])) sentence = i;
        }
        const cut = sentence || best;
        if (!cut) return [fit(c, text, max)];
        return [words.slice(0, cut).join(' '), fit(c, words.slice(cut).join(' '), max)];
      }
      function fit(c, text, max) {
        text = String(text);
        if (c.measureText(text).width <= max) return text;
        let lo = 0, hi = text.length;
        while (lo < hi) { const mid = (lo + hi + 1) >> 1; c.measureText(text.slice(0, mid) + '…').width <= max ? lo = mid : hi = mid - 1; }
        return text.slice(0, lo).trimEnd() + '…';
      }
      // Word-wrap into at most `lines` lines; the last one gets an ellipsis.
      // A word too wide for a line of its own (a long model name) starts that
      // last line, so it's cut with an ellipsis instead of running off.
      function wrap(c, text, max, lines) {
        const words = String(text).split(/\s+/).filter(Boolean), out = [];
        let line = '';
        for (let i = 0; i < words.length; i++) {
          const test = line ? line + ' ' + words[i] : words[i];
          if (c.measureText(test).width <= max) { line = test; continue; }
          if (line) { out.push(line); line = words[i]; }
          if (out.length === lines - 1 || c.measureText(words[i]).width > max) { line = words.slice(i).join(' '); break; }
        }
        if (line) out.push(line);
        return out.slice(0, lines).map((l, i, a) => i === a.length - 1 ? fit(c, l, max) : l);
      }
      // Shrink a font size until the text fits.
      function sized(c, weight, family, size, text, max, min) {
        while (size > min) { c.font = `${weight} ${size}px ${family}`; if (c.measureText(text).width <= max) break; size -= 2; }
        c.font = `${weight} ${size}px ${family}`;
        return size;
      }
      function drawMark(c, x, y, h, color) { // Harbinger Industries mark, 2:1
        c.save(); c.translate(x, y); c.scale(h / 200, h / 200); c.translate(-225.5, -57.5);
        c.fillStyle = color; c.fill(new Path2D(HI_MARK)); c.restore();
      }
      function stars(c, x, y, size, n, P, align) {
        c.font = `400 ${size}px ${SANS}`; c.textBaseline = 'middle';
        const on = '★'.repeat(n || 0), off = '★'.repeat(5 - (n || 0));
        let w = c.measureText(on + off).width;
        if (align === 'right') x -= w;
        c.textAlign = 'left';
        c.fillStyle = P.gold; c.fillText(on, x, y);
        c.fillStyle = P.starOff; c.fillText(off, x + c.measureText(on).width, y);
        return w;
      }
      // Split-flap tiles, like the in-app leaderboard
      function flaps(c, x, y, text, tw, th, color, P) {
        [...text].forEach((ch, i) => {
          const tx = x + i * (tw + tw * 0.12);
          rr(c, tx, y, tw, th, tw * 0.18); c.fillStyle = P.flap; c.fill();
          c.fillStyle = 'rgba(255,255,255,0.06)'; c.fillRect(tx, y + th / 2 - 0.5, tw, 1);
          c.font = `700 ${th * 0.62}px ${DISPLAY}`; c.textAlign = 'center'; c.textBaseline = 'middle';
          c.fillStyle = color; c.fillText(ch, tx + tw / 2, y + th / 2 + th * 0.03);
        });
        return text.length * tw + (text.length - 1) * tw * 0.12;
      }

      function drawBackground(c, W, H, P, u, city) {
        if (P.clear) return opts.bare ? undefined : drawFoil(c, W, u);
        c.fillStyle = P.bg; c.fillRect(0, 0, W, H);
        const g = c.createRadialGradient(W * 0.5, -H * 0.1, 0, W * 0.5, -H * 0.1, Math.max(W, H) * 0.9);
        g.addColorStop(0, P.glow); g.addColorStop(1, 'rgba(0,0,0,0)');
        c.fillStyle = g; c.fillRect(0, 0, W, H);
        if (P.neon) { // magenta and cyan haze up top, sodium light from below
          for (const [x, y, r, col] of [[0.12, 0.06, 0.6, 'rgba(255,62,165,0.16)'], [0.88, 0.16, 0.55, 'rgba(62,240,255,0.12)'], [0.5, 1.05, 0.7, 'rgba(255,150,40,0.16)']]) {
            const h = c.createRadialGradient(W * x, H * y, 0, W * x, H * y, Math.max(W, H) * r);
            h.addColorStop(0, col); h.addColorStop(1, 'rgba(0,0,0,0)');
            c.fillStyle = h; c.fillRect(0, 0, W, H);
          }
          drawNight(c, W, H, u, city);
          if (!opts.bare) drawFoil(c, W, u);
          return;
        }
        // faint tilted card outlines, like the app's background grid
        c.save(); c.strokeStyle = P.ghost; c.lineWidth = 2 * u;
        const cw = 120 * u, ch = 168 * u, gap = 46 * u;
        for (let yy = -ch, row = 0; yy < H + ch; yy += ch + gap, row++) {
          for (let xx = -cw + (row % 2) * (cw + gap) / 2; xx < W + cw; xx += cw + gap) {
            c.save(); c.translate(xx + cw / 2, yy + ch / 2); c.rotate(((row * 7 + Math.round(xx)) % 5 - 2) * 0.04);
            rr(c, -cw / 2, -ch / 2, cw, ch, 10 * u); c.stroke(); c.restore();
          }
        }
        c.restore();
        if (!opts.bare) drawFoil(c, W, u);
      }
      // Neo Skyline: stars, soft floating lights, and the city along the bottom,
      // all faint so the content stays the thing to look at. Seeded, so the
      // same size of picture always gets the same sky.
      function drawNight(c, W, H, u, city) {
        let seed = 1201;
        const rnd = () => { seed = (seed * 16807) % 2147483647; return seed / 2147483647; };
        c.save();
        // stars, thicker toward the top
        const n = Math.round(W * H / 9000);
        for (let i = 0; i < n; i++) {
          const x = rnd() * W, y = Math.pow(rnd(), 1.7) * H * 0.7, big = rnd() < 0.1;
          c.globalAlpha = big ? 0.45 + rnd() * 0.35 : 0.15 + rnd() * 0.3;
          c.fillStyle = ['#ffffff', '#cfe6ff', '#ffe2c4', '#e4d4ff'][Math.floor(rnd() * 4)];
          c.beginPath(); c.arc(x, y, (big ? 1.6 + rnd() * 1.2 : 0.6 + rnd() * 0.9) * u, 0, Math.PI * 2); c.fill();
        }
        // floating lights: out-of-focus neon, like rain-blurred signs far off
        const cols = ['62,240,255', '255,62,165', '255,178,56', '167,139,250'];
        for (let i = 0; i < Math.round(W * H / 90000); i++) {
          const x = rnd() * W, y = H * (0.15 + rnd() * 0.75), r = (14 + rnd() * 46) * u, col = cols[Math.floor(rnd() * cols.length)];
          const g = c.createRadialGradient(x, y, 0, x, y, r);
          g.addColorStop(0, `rgba(${col},${(0.05 + rnd() * 0.08).toFixed(3)})`); g.addColorStop(0.6, `rgba(${col},0.025)`); g.addColorStop(1, `rgba(${col},0)`);
          c.globalAlpha = 1; c.fillStyle = g; c.fillRect(x - r, y - r, r * 2, r * 2);
        }
        c.restore();
        if (!city) return;
        // the city: bottom quarter (a little more on tall pictures), fading in from the top
        const ch = Math.round(Math.min(H * 0.3, Math.max(H * 0.22, W * 0.34)));
        const off = document.createElement('canvas'); off.width = W; off.height = ch;
        const o = off.getContext('2d');
        const k = Math.max(W / city.W, ch / city.H), dw = city.W * k, dh = city.H * k;
        o.drawImage(city.town, (W - dw) / 2, ch - dh, dw, dh);
        if (city.lights) { o.globalAlpha = 0.7; o.drawImage(city.lights, (W - dw) / 2, ch - dh, dw, dh); o.globalAlpha = 1; }
        o.globalCompositeOperation = 'destination-in';
        const fade = o.createLinearGradient(0, 0, 0, ch);
        fade.addColorStop(0, 'rgba(0,0,0,0)'); fade.addColorStop(0.4, 'rgba(0,0,0,1)'); fade.addColorStop(1, 'rgba(0,0,0,1)');
        o.fillStyle = fade; o.fillRect(0, 0, W, ch);
        c.save(); c.globalAlpha = 0.42; c.drawImage(off, 0, H - ch); c.restore();
      }
      function drawFoil(c, W, u) {
        const foil = c.createLinearGradient(0, 0, W, 0);
        foil.addColorStop(0, '#4cc9f0'); foil.addColorStop(0.5, '#7aa2ff'); foil.addColorStop(1, '#f28fd0');
        c.fillStyle = foil; c.fillRect(0, 0, W, 10 * u);
      }

      // Header: logo, title, subtitle. Returns the y below it.
      // opts.bare (the HA card's "Home Assistant default"): no header (the card
      // shows Home Assistant's own), no foil, and opts.padPx of padding, given in
      // displayed pixels against opts.shownWidth, like a Lovelace card's 16px.
      function padFor(W, u) { return opts.bare && opts.padPx && opts.shownWidth ? opts.padPx * W / opts.shownWidth : 64 * u; }
      function headHeight(u) { return opts.bare ? 4 * u : 204 * u; }
      function drawHeader(c, W, P, u, pad, img) {
        if (opts.bare) return headHeight(u);
        const y = pad + 10 * u, logo = 96 * u;
        let x = pad;
        if (img.logo && opts.brand !== 'off') { c.drawImage(img.logo, x, y, logo, logo); x += logo + 26 * u; } // Branding off: no logo by the title either
        const max = W - x - pad;
        c.fillStyle = P.text; c.textAlign = 'left'; c.textBaseline = 'alphabetic';
        const date = new Date().toLocaleDateString(env.lang(), { year: 'numeric', month: 'long' });
        // opts.subtitle: empty for the month and year, "-" for none, else the
        // owner's own words ({date} in them is the month and year)
        const sub = (opts.subtitle || '').trim();
        const line = !sub ? date : sub === '-' ? '' : sub.replace(/\{date\}/g, date);
        sized(c, 700, DISPLAY, Math.round(58 * u), title(), max, Math.round(30 * u));
        c.fillText(fit(c, title(), max), x, y + (line ? 54 : 68) * u); // alone, it centres on the logo
        if (line) {
          c.font = `500 ${Math.round(28 * u)}px ${SANS}`; c.fillStyle = P.dim;
          c.fillText(fit(c, line, max), x, y + 94 * u);
        }
        return y + logo + 34 * u;
      }

      function drawStats(c, x, y, w, P, u) {
        const s = deckStats();
        const items = [[t('sb.kept'), s.kept, P.green], [t('sb.dropped'), s.dropped, P.red], [t('sb.left'), s.left, P.dim]];
        const h = 64 * u, gap = 16 * u, cw = (w - gap * 2) / 3;
        items.forEach(([label, n, color], i) => {
          const cx = x + i * (cw + gap);
          rr(c, cx, y, cw, h, 12 * u); c.fillStyle = P.surface; c.fill();
          c.strokeStyle = P.border; c.lineWidth = 2 * u; c.stroke();
          c.fillStyle = color; c.beginPath(); c.arc(cx + 30 * u, y + h / 2, 9 * u, 0, Math.PI * 2); c.fill();
          c.font = `700 ${Math.round(34 * u)}px ${DISPLAY}`; c.textAlign = 'left'; c.textBaseline = 'middle'; c.fillStyle = P.text;
          const num = String(n); c.fillText(num, cx + 52 * u, y + h / 2 + 2 * u);
          const nw = c.measureText(num).width;
          c.font = `500 ${Math.round(24 * u)}px ${SANS}`; c.fillStyle = P.dim;
          const lab = fit(c, label, cw - nw - 80 * u);
          if (lab === label || lab.length > 4) c.fillText(lab, cx + 66 * u + nw, y + h / 2 + 1 * u); // too narrow for the word: dot and number only
        });
        return y + h + 30 * u;
      }

      // Branding along the bottom. Returns its height (0 when off).
      function brandHeight(u) { return opts.brand === 'large' ? 170 * u : opts.brand === 'small' ? 76 * u : opts.brand === 'mark' ? 64 * u : 0; }
      function drawBrand(c, W, H, P, u, pad, img) {
        if (opts.brand === 'off') return;
        if (opts.brand === 'mark') { // the HA card: only the Harbinger mark, centred, in the theme's dim colour
          const mh = 26 * u, mw = mh * 2, x = (W - mw) / 2, y = H - 40 * u - mh / 2;
          drawMark(c, x, y, mh, P.dim);
          return { x: x / W, y: y / H, w: mw / W, h: mh / H };
        }
        c.textBaseline = 'middle';
        if (opts.brand === 'small') {
          const y = H - 46 * u;
          c.font = `500 ${Math.round(24 * u)}px ${SANS}`;
          const txt = `${t('share.madeWith')} · ${REPO}`;
          const mh = 26 * u, room = W - pad * 2 - mh * 2 - 14 * u;
          if (c.measureText(txt).width > room) sized(c, 500, SANS, Math.round(24 * u), txt, room, Math.round(12 * u)); // narrow: smaller
          const tw = c.measureText(txt).width, total = mh * 2 + 14 * u + tw;
          let x = (W - total) / 2;
          drawMark(c, x, y - mh / 2, mh, P.mark);
          c.fillStyle = P.dim; c.textAlign = 'left'; c.fillText(txt, x + mh * 2 + 14 * u, y);
          return;
        }
        const top = H - 170 * u;
        c.fillStyle = P.border; c.fillRect(pad, top, W - pad * 2, 2 * u);
        const cy = top + 88 * u, logo = 84 * u;
        let x = pad;
        if (img.logo) { c.drawImage(img.logo, x, cy - logo / 2, logo, logo); x += logo + 22 * u; }
        const badgeH = 58 * u, badgeW = img.badge ? badgeH * (img.badge.naturalWidth / img.badge.naturalHeight || 3.6) : 0;
        const right = W - pad - badgeW - 24 * u, max = right - x;
        c.textAlign = 'left';
        // The tagline takes two lines when one is too narrow: name and link move apart to make room
        c.font = `500 ${Math.round(22 * u)}px ${SANS}`;
        const tag = wrap2(c, t('brand.tagline'), max), gap = tag.length > 1 ? 14 * u : 0;
        c.fillStyle = P.text; c.font = `900 ${Math.round(34 * u)}px ${DISPLAY}`;
        c.fillText(fit(c, 'ShuffLLM', max), x, cy - 34 * u - gap);
        c.fillStyle = P.dim; c.font = `500 ${Math.round(22 * u)}px ${SANS}`;
        tag.forEach((line, i) => c.fillText(line, x, cy + 2 * u - gap + i * 28 * u));
        c.fillStyle = P.accent; c.font = `600 ${Math.round(22 * u)}px ${SANS}`;
        c.fillText(fit(c, REPO, max), x, cy + 34 * u + gap);
        if (img.badge) {
          c.drawImage(img.badge, W - pad - badgeW, cy - badgeH / 2 - 10 * u, badgeW, badgeH);
          c.fillStyle = P.dim; c.font = `500 ${Math.round(19 * u)}px ${SANS}`; c.textAlign = 'right';
          c.fillText(MAKER, W - pad, cy + badgeH / 2 + 12 * u);
        }
      }

      // ── Leaderboard ──
      function drawBoard(c, box, P, u) {
        const sections = [{ kind: 'winners', list: ranked(true).slice(0, opts.top) }];
        if (opts.losers) sections.push({ kind: 'losers', list: ranked(false).slice(0, opts.top) });
        const cols = opts.fit ? fitBoardCols(box.w) : sections.length > 1 && box.w > box.h * 1.3 ? 2 : 1;
        const colGap = 36 * u, colW = (box.w - colGap * (cols - 1)) / cols;
        const headH = 64 * u, gap = 14 * u, secGap = 26 * u;
        // rows per column, then the biggest row height that fits
        const perCol = cols === 2 ? sections.map(s => [s]) : [sections];
        let rowH = 150 * u;
        perCol.forEach(secs => {
          const n = secs.reduce((a, s) => a + Math.max(1, s.list.length), 0);
          const avail = box.h - secs.length * headH - (secs.length - 1) * secGap - (n - 1) * gap;
          rowH = Math.min(rowH, avail / n);
        });
        rowH = Math.max(rowH, 30 * u); // rows shrink so every place you asked for fits
        let shown = 0, wanted = 0;
        perCol.forEach((secs, ci) => {
          let y = box.y;
          const x = box.x + ci * (colW + colGap);
          secs.forEach((s, si) => {
            if (si) y += secGap;
            const win = s.kind === 'winners';
            c.textAlign = 'left'; c.textBaseline = 'middle';
            c.fillStyle = win ? P.green : P.red; c.font = `700 ${Math.round(26 * u)}px ${SANS}`;
            c.fillText(win ? '▲' : '▼', x + 4 * u, y + headH / 2 - 6 * u);
            c.fillStyle = P.text; c.font = `700 ${Math.round(32 * u)}px ${DISPLAY}`;
            c.fillText(t(win ? 'lb.winners' : 'lb.losers'), x + 44 * u, y + headH / 2 - 6 * u);
            y += headH;
            wanted += s.list.length;
            if (!s.list.length) {
              c.fillStyle = P.dim; c.font = `500 ${Math.round(26 * u)}px ${SANS}`;
              c.fillText(t(win ? 'lb.emptyWinners' : 'lb.emptyLosers'), x + 8 * u, y + Math.min(rowH, 80 * u) / 2);
              y += Math.min(rowH, 80 * u) + gap;
              return;
            }
            const beside = starsBeside(c, secs.flatMap(z => z.list), colW, rowH);
            s.list.forEach((m, i) => {
              if (y + rowH > box.y + box.h + 1) return;
              shown++;
              if (opts.fit && colW < FIT_NARROW) drawRowNarrow(c, x, y, colW, rowH, m, i + 1, win, P);
              else drawRow(c, x, y, colW, rowH, m, i + 1, win, P, u, beside);
              y += rowH + gap;
            });
          });
        });
        return { shown, wanted };
      }

      // Row geometry, relative to the row's left edge. k scales with row height.
      // The score is small and quiet: the rank's flaps are the number that counts.
      function rowGeom(c, w, h) {
        const k = Math.min(h / 120, w / 620), th = Math.min(68 * k, h * 0.62), tw = th * 0.7; // narrow columns: smaller text, whole names
        c.font = scoreFont(k);
        const badgeH = Math.min(h * 0.8, 96 * k), badgeW = badgeH * 38 / 44;
        const scoreW = tiered() ? badgeW : Math.max(c.measureText('100').width, (c.font = ptsFont(k), c.measureText(t('share.pts')).width));
        const text = 18 * k + 2 * tw + tw * 0.12 + 22 * k + 76 * k;
        const right = w - 18 * k - scoreW - 18 * k;
        c.font = `400 ${Math.round(30 * k)}px ${SANS}`;
        const starW = c.measureText('★★★★★').width + 20 * k;
        return { k, th, tw, scoreW, text, right, starW, badgeH, badgeW };
      }
      // Tiers or both: board rows end in a rank badge, cards get a grade stamp
      const tiered = () => ['tiers', 'both'].includes((grading() || {}).grading);
      const starsShown = m => ((grading() || {}).grading === 'tiers' ? -1 : Math.round(gradeFor(m).stars)); // -1: no stars at all
      const scoreFont = k => `700 ${Math.round(30 * k)}px ${SANS}`;
      const ptsFont = k => `600 ${Math.round(16 * k)}px ${SANS}`;
      // Stars go beside the names only if every name in the column fits.
      function starsBeside(c, list, w, h) {
        const g = rowGeom(c, w, h);
        c.font = `700 ${Math.round(34 * g.k)}px ${SANS}`;
        return list.every(m => c.measureText(m.name).width <= g.right - g.starW - g.text);
      }

      function drawRow(c, x, y, w, h, m, place, win, P, u, besideStars) {
        rr(c, x, y, w, h, 14 * u); c.fillStyle = P.surface; c.fill();
        c.strokeStyle = win && place <= 3 ? PODIUM[place - 1] + '88' : P.border; c.lineWidth = 2 * u; c.stroke();
        const g = rowGeom(c, w, h), k = g.k, th = g.th, tw = g.tw;
        const color = win ? (place <= 3 ? PODIUM[place - 1] : P.green) : P.red;
        flaps(c, x + 18 * k, y + (h - th) / 2, String(place).padStart(2, '0'), tw, th, color, P);
        const cx = x + g.text;
        c.font = `400 ${Math.round(52 * k)}px ${SANS}`; c.textAlign = 'center'; c.textBaseline = 'middle'; c.fillStyle = P.text;
        const rowLogo = makerImg(m);
        if (rowLogo) logoDisc(c, cx - 46 * k, y + h / 2, 27 * k, rowLogo, frontierOf(m));
        else c.fillText(emojiOf(m), cx - 46 * k, y + h / 2 + 2 * k);
        c.textAlign = 'center'; c.fillStyle = P.dim;
        const sx = x + w - 18 * k - g.scoreW / 2;
        if (tiered()) rankBadge(c, sx - g.badgeW / 2, y + (h - g.badgeH) / 2, g.badgeW, g.badgeH, m, P);
        else {
          c.font = scoreFont(k); c.fillText(String(scoreOf(m)), sx, y + h / 2 - 8 * k);
          c.font = ptsFont(k); c.fillText(t('share.pts'), sx, y + h / 2 + 17 * k);
        }
        const sn = starsShown(m);
        const right = x + g.right, starSize = Math.round(30 * k), starW = g.starW;
        const max = besideStars ? right - starW - cx : right - cx;
        if (besideStars && sn >= 0) stars(c, right, y + h / 2, starSize, sn, P, 'right');
        const meta = opts.meta ? metaOf(m).join(' · ') : '';
        const twoLines = meta || !besideStars;
        c.textAlign = 'left'; c.fillStyle = P.text; c.font = `700 ${Math.round(34 * k)}px ${SANS}`;
        c.fillText(fit(c, m.name, max), cx, y + h / 2 - (twoLines ? 16 * k : 0));
        if (twoLines) {
          let mx = cx;
          if (!besideStars && sn >= 0) mx += stars(c, cx, y + h / 2 + 22 * k, Math.round(24 * k), sn, P) + 14 * k;
          if (meta) {
            c.fillStyle = P.dim; c.font = `500 ${Math.round(23 * k)}px ${SANS}`; c.textAlign = 'left';
            c.fillText(fit(c, meta, (besideStars ? right - starW : right) - mx), mx, y + h / 2 + 22 * k); // never under the stars
          }
        }
      }

      // A board row for narrow columns (fit only): rank, mark and the whole
      // width for the name on top; stars, details and score under it.
      function drawRowNarrow(c, x, y, w, h, m, place, win, P) {
        rr(c, x, y, w, h, 14); c.fillStyle = P.surface; c.fill();
        c.strokeStyle = win && place <= 3 ? PODIUM[place - 1] + '88' : P.border; c.lineWidth = 2; c.stroke();
        const color = win ? (place <= 3 ? PODIUM[place - 1] : P.green) : P.red, th = 46, tw = 32, top = y + 16, cy = top + th / 2;
        const fw = flaps(c, x + 16, top, String(place).padStart(2, '0'), tw, th, color, P);
        const mx = x + 16 + fw + 14 + 21, logo = makerImg(m);
        if (logo) logoDisc(c, mx, cy, 21, logo, frontierOf(m));
        else { c.font = `400 36px ${SANS}`; c.textAlign = 'center'; c.textBaseline = 'middle'; c.fillStyle = P.text; c.fillText(emojiOf(m), mx, cy + 2); }
        const nx = mx + 21 + 14, right = x + w - 16;
        c.textAlign = 'left'; c.textBaseline = 'middle'; c.fillStyle = P.text;
        sized(c, 700, SANS, 30, m.name, right - nx, 24);
        c.fillText(fit(c, m.name, right - nx), nx, cy + 1);
        const ly = y + h - 28;
        c.font = `700 22px ${SANS}`; c.textAlign = 'right'; c.fillStyle = P.dim;
        const score = tiered() ? `${gradeFor(m).tier || '–'} · ${scoreOf(m)}` : `${scoreOf(m)} ${t('share.pts')}`; c.fillText(score, right, ly);
        const sw = c.measureText(score).width;
        let lx = x + 16 + (starsShown(m) >= 0 ? stars(c, x + 16, ly, 22, starsShown(m), P) + 14 : 0);
        const meta = opts.meta ? metaOf(m).join(' · ') : '';
        if (meta) { c.fillStyle = P.dim; c.font = `500 20px ${SANS}`; c.textAlign = 'left'; c.fillText(fit(c, meta, right - sw - 14 - lx), lx, ly); }
      }

      // ── Trading cards ──
      function drawCard(c, x, y, w, h, m, P, u, big) {
        const k = w / 300, r = 16 * k;
        c.save();
        c.shadowColor = P.shadow; c.shadowBlur = 30 * k; c.shadowOffsetY = 10 * k;
        rr(c, x, y, w, h, r); c.fillStyle = P.surface; c.fill();
        c.restore();
        c.save(); rr(c, x, y, w, h, r); c.clip();
        // art
        const artH = h * 0.44;
        const [a, b] = P.art[m.approved === true ? 'kept' : m.approved === false ? 'dropped' : safeCat(m.category)];
        const g = c.createLinearGradient(x, y, x + w, y + artH);
        g.addColorStop(0, a); g.addColorStop(1, b);
        c.fillStyle = g; c.fillRect(x, y, w, artH);
        const frontier = frontierOf(m), lcy = y + artH / 2 + 2 * k, lr = artH * 0.3;
        if (frontier) {
          // a darker panel, a glow behind the logo and a circuit grid, instead of the stripes and the emoji
          c.fillStyle = 'rgba(8,12,32,0.35)'; c.fillRect(x, y, w, artH);
          const glow = c.createRadialGradient(x + w / 2, lcy, 0, x + w / 2, lcy, artH * 0.7);
          glow.addColorStop(0, 'rgba(125,211,252,0.30)'); glow.addColorStop(1, 'rgba(125,211,252,0)');
          c.fillStyle = glow; c.fillRect(x, y, w, artH);
          c.strokeStyle = 'rgba(186,230,253,0.10)'; c.lineWidth = 1.2 * k;
          const step = 22 * k;
          for (let gx = x + (w / 2) % step; gx < x + w; gx += step) { c.beginPath(); c.moveTo(gx, y); c.lineTo(gx, y + artH); c.stroke(); }
          for (let gy = y + step; gy < y + artH; gy += step) { c.beginPath(); c.moveTo(x, gy); c.lineTo(x + w, gy); c.stroke(); }
        } else {
          c.strokeStyle = 'rgba(255,255,255,0.07)'; c.lineWidth = 2 * k;
          for (let d = -artH; d < w; d += 18 * k) { c.beginPath(); c.moveTo(x + d, y + artH); c.lineTo(x + d + artH, y); c.stroke(); }
        }
        c.textAlign = 'center'; c.textBaseline = 'middle';
        if (!frontier) {
          c.globalAlpha = 0.22; c.font = `400 ${Math.round(34 * k)}px ${SANS}`; c.fillStyle = '#fff';
          c.fillText(emojiOf(m), x + w - 30 * k, y + artH - 28 * k);
        }
        c.globalAlpha = 1; c.font = `400 ${Math.round(artH * 0.46)}px ${SANS}`;
        const artLogo = makerImg(m);
        if (artLogo) logoDisc(c, x + w / 2, lcy, lr, artLogo, frontier);
        else c.fillText(emojiOf(m), x + w / 2, y + artH / 2 + 4 * k);
        if (frontier) { // the FRONTIER chip, centred between the logo and the bottom of the art
          const label = t('card.frontier').toUpperCase(), cy = (lcy + lr + y + artH) / 2;
          c.font = `700 ${Math.round(11 * k)}px ${DISPLAY}`;
          if ('letterSpacing' in c) c.letterSpacing = `${(1.6 * k).toFixed(1)}px`;
          const cw = c.measureText(label).width + 18 * k, ch = 20 * k;
          rr(c, x + w / 2 - cw / 2, cy - ch / 2, cw, ch, ch / 2);
          c.fillStyle = 'rgba(10,14,34,0.6)'; c.fill();
          c.strokeStyle = 'rgba(165,180,252,0.7)'; c.lineWidth = 1.2 * k; c.stroke();
          c.fillStyle = '#e0e7ff'; c.textAlign = 'center'; c.fillText(label, x + w / 2, cy + 0.5 * k);
          if ('letterSpacing' in c) c.letterSpacing = '0px';
        }
        if (m.approved !== null && m.approved !== undefined) {
          const kept = m.approved === true, label = (kept ? '✓ ' : '✕ ') + statusOf(m).toUpperCase();
          c.font = `700 ${Math.round(15 * k)}px ${SANS}`;
          const lw = c.measureText(label).width + 22 * k;
          rr(c, x + 12 * k, y + 12 * k, lw, 30 * k, 15 * k); c.fillStyle = kept ? '#047857' : '#b91c1c'; c.fill();
          c.fillStyle = '#fff'; c.textAlign = 'left'; c.fillText(label, x + 23 * k, y + 28 * k);
        }
        if (tiered()) { // the grade stamp: the rank badge, top right of the art
          const sh = Math.min(artH * 0.42, 74 * k), sw = sh * 38 / 44;
          rankBadge(c, x + w - 12 * k - sw, y + 12 * k, sw, sh, m, P, true);
        }
        // body
        const bx = x + 18 * k, bw = w - 36 * k;
        let by = y + artH + 30 * k;
        c.textAlign = 'left'; c.textBaseline = 'middle'; c.fillStyle = P.text; c.font = `700 ${Math.round(24 * k)}px ${SANS}`;
        const nameLines = wrap(c, m.name, bw, 2);
        nameLines.forEach(l => { c.fillText(l, bx, by); by += 30 * k; });
        if (opts.meta) {
          c.fillStyle = P.dim; c.font = `500 ${Math.round(16 * k)}px ${SANS}`;
          c.fillText(fit(c, [makerName(m), providerOf(m) || t('card.local')].filter(Boolean).join(' · '), bw), bx, by); by += 30 * k;
          let px = bx;
          [m.quant, m.size_gb ? m.size_gb.toFixed(1) + 'G' : ''].filter(Boolean).forEach(tag => {
            c.font = `600 ${Math.round(15 * k)}px ${SANS}`;
            const tw = c.measureText(tag).width + 18 * k;
            if (px + tw > bx + bw) return;
            rr(c, px, by - 13 * k, tw, 26 * k, 6 * k); c.fillStyle = P.surface2; c.fill();
            c.strokeStyle = P.border; c.lineWidth = 1.5 * k; c.stroke();
            c.fillStyle = P.text; c.fillText(tag, px + 9 * k, by + 1 * k); px += tw + 8 * k;
          });
          if (m.quant || m.size_gb) by += 36 * k;
        }
        if (starsShown(m) >= 0) { stars(c, bx, by, Math.round(24 * k), starsShown(m), P); by += 34 * k; }
        if (opts.notes && m.notes) {
          c.fillStyle = P.dim; c.font = `italic 400 ${Math.round(16 * k)}px ${SANS}`;
          const room = Math.max(1, Math.floor((y + h - 44 * k - by) / (22 * k)));
          wrap(c, `“${m.notes}”`, bw, Math.min(room, big ? 8 : 4)).forEach(l => { c.fillText(l, bx, by); by += 22 * k; });
        }
        // footer
        const fy = y + h - 22 * k;
        c.fillStyle = P.border; c.fillRect(x, fy - 20 * k, w, 1.5 * k);
        c.font = `600 ${Math.round(14 * k)}px ${SANS}`; c.fillStyle = P.dim; c.textAlign = 'left';
        c.fillText(t('cat.' + safeCat(m.category)).toUpperCase(), bx, fy);
        if (m.approved !== null && m.approved !== undefined) {
          c.textAlign = 'right'; c.fillStyle = P.text; c.font = `700 ${Math.round(15 * k)}px ${DISPLAY}`;
          c.fillText(String(scoreOf(m)), x + w - 18 * k, fy);
        }
        c.restore();
        rr(c, x, y, w, h, r);
        if (frontierOf(m)) { c.strokeStyle = frontierStroke(c, x + w / 2, y + h / 2); c.lineWidth = 3 * k; }
        else { c.strokeStyle = P.border; c.lineWidth = 2 * k; }
        c.stroke();
      }

      function drawDeck(c, box, P, u, list) {
        const n = list.length, ratio = 0.7, gap = 28 * u;
        let best = { w: 0, cols: 1 };
        for (let cols = 1; cols <= n; cols++) {
          const rows = Math.ceil(n / cols);
          const w = Math.min((box.w - gap * (cols - 1)) / cols, ((box.h - gap * (rows - 1)) / rows) * ratio);
          if (w > best.w) best = { w, cols };
        }
        const cw = Math.min(best.w, 560 * u), ch = cw / ratio, cols = best.cols, rows = Math.ceil(n / cols);
        const top = box.y + (box.h - (rows * ch + (rows - 1) * gap)) / 2;
        list.forEach((m, i) => {
          const row = Math.floor(i / cols), inRow = Math.min(cols, n - row * cols);
          const left = box.x + (box.w - (inRow * cw + (inRow - 1) * gap)) / 2;
          drawCard(c, left + (i % cols) * (cw + gap), top + row * (ch + gap), cw, ch, m, P, u, n === 1);
        });
        return { shown: n, wanted: n };
      }

      // One card: on wide images, the card with its details beside it.
      function drawSingle(c, box, P, u) {
        const m = cardModel();
        if (!m) return { shown: 0, wanted: 0 };
        if (box.w < box.h * 1.25) return drawDeck(c, box, P, u, [m]);
        const ch = box.h, cw = ch * 0.7;
        drawCard(c, box.x, box.y, cw, ch, m, P, u, true);
        const x = box.x + cw + 64 * u, w = box.x + box.w - x;
        let y = box.y + 40 * u;
        c.textAlign = 'left'; c.textBaseline = 'alphabetic'; c.fillStyle = P.text;
        sized(c, 700, DISPLAY, Math.round(54 * u), m.name, w, Math.round(30 * u));
        wrap(c, m.name, w, 2).forEach(l => { c.fillText(l, x, y + 40 * u); y += 64 * u; });
        y += 20 * u;
        if (starsShown(m) >= 0) { stars(c, x, y + 20 * u, Math.round(44 * u), starsShown(m), P); y += 80 * u; }
        c.textBaseline = 'middle';
        const facts = [];
        if (m.approved !== null && m.approved !== undefined) {
          const list = ranked(m.approved), place = list.findIndex(x => x.id === m.id) + 1;
          facts.push(t('share.rankLine', { status: statusOf(m), place, n: list.length, score: scoreOf(m) }));
        }
        if (opts.meta) facts.push(...metaOf(m));
        c.font = `500 ${Math.round(28 * u)}px ${SANS}`; c.fillStyle = P.dim;
        facts.forEach(f => { c.fillText(fit(c, f, w), x, y); y += 44 * u; });
        if (opts.notes && m.notes) {
          y += 24 * u;
          c.fillStyle = P.text; c.font = `italic 400 ${Math.round(32 * u)}px ${SANS}`;
          wrap(c, `“${m.notes}”`, w, Math.max(1, Math.floor((box.y + box.h - y) / (46 * u)))).forEach(l => { c.fillText(l, x, y); y += 46 * u; });
        }
        return { shown: 1, wanted: 1 };
      }

      // ── Tiers ──
      // A rank badge: the Tiers view's notched tab, tier letter over the score.
      // Fixed rank colours; a translated grade (from stars) fades its fill, never its text.
      function rankBadge(c, x, y, w, h, m, P, lift) {
        const g = gradeFor(m), col = g.tier ? TIER_COLORS[g.tier] : TIER_COLORS.F, light = theme() === 'light';
        const path = () => { c.beginPath(); c.moveTo(x, y); c.lineTo(x + w, y); c.lineTo(x + w, y + h * 0.89); c.lineTo(x + w / 2, y + h); c.lineTo(x, y + h * 0.89); c.closePath(); };
        c.save();
        if (!g.tier) c.globalAlpha = 0.6;
        const surf = P.surface, derived = g.tier && !g.ownTier;
        // an opaque base in the badge's own shape (with a soft shadow when it sits on art)
        c.save(); if (lift) { c.shadowColor = 'rgba(0,0,0,0.35)'; c.shadowBlur = h * 0.14; c.shadowOffsetY = h * 0.04; }
        path(); c.fillStyle = surf; c.fill(); c.restore();
        path(); c.fillStyle = col + (derived ? '38' : '73'); c.fill(); // the rim: 22% / 45%
        const i = Math.max(1.5, w * 0.04);
        c.save(); c.translate(x + w / 2, y + h / 2); c.scale((w - 2 * i) / w, (h - 2 * i) / h); c.translate(-x - w / 2, -y - h / 2);
        const gr = c.createLinearGradient(x, y, x + w * 0.2, y + h);
        gr.addColorStop(0, mix(col, surf, 38)); gr.addColorStop(1, mix(col, surf, 22));
        path(); c.globalAlpha *= derived ? 0.45 : 1; c.fillStyle = gr; c.fill();
        c.restore();
        c.textAlign = 'center'; c.textBaseline = 'middle';
        c.fillStyle = mix(col, P.text, light ? 40 : 55); c.font = `900 ${Math.round(h * 0.41)}px ${DISPLAY}`;
        c.fillText(g.tier || '–', x + w / 2, y + h * 0.33);
        c.fillStyle = col + '80'; c.fillRect(x + w / 2 - w * 0.32, y + h * 0.56, w * 0.64, Math.max(1, h * 0.022));
        c.fillStyle = P.text; c.font = `900 ${Math.round(h * 0.24)}px ${DISPLAY}`;
        c.fillText(String(scoreOf(m)), x + w / 2, y + h * 0.72);
        c.restore();
      }
      const tierSetOf = () => ((grading() || {}).grading === 'tiers' || (grading() || {}).grading === 'both' ? 'tiers' : 'stars');
      // The Tiers view's rows, top to bottom, each with its cards in ladder order
      function tierRowsData() {
        const set = tierSetOf(), names = set === 'stars' ? ['5', '4', '3', '2', '1'] : TIERS;
        const rowOf = m => (set === 'stars' ? (m.rating > 0 ? String(m.rating) : '') : (tierStep(m.tier) ? m.tier : ''));
        const rows = names.map(r => {
          const own = ((grading() || {}).row_colors || {})[set] || {};
          return { r, set, own: !!own[r], color: rowColor(grading(), set, r), list: models.filter(m => rowOf(m) === r).sort((a, b) => ladderCmp(a, b) || scoreOf(b) - scoreOf(a) || a.name.localeCompare(b.name)) };
        });
        return { set, rows, loose: models.filter(m => !rowOf(m)).length };
      }
      // How the chips fit. Three layouts, tried in order: names under the logos
      // (tall rows), names beside them (short rows, e.g. square pictures), logos
      // only. Each takes the biggest logo for which every row's cards fit its
      // height, wrapping onto more lines; chips widen into free room for long names.
      function tierChipFit(c, rows, cellW, rowH, u) {
        const pad = 10 * u, room = cellW - 2 * pad, lineGap = 6 * u;
        const most = per => Math.max(1, ...rows.map(r => Math.min(per, r.list.length)));
        const longest = fs => { c.font = `600 ${Math.round(fs)}px ${SANS}`; return Math.max(0, ...rows.flatMap(r => r.list.map(m => c.measureText(m.name).width))); };
        const fits = (ch, per) => { const lines = Math.max(1, ...rows.map(r => Math.ceil(r.list.length / per))); return lines * ch + (lines - 1) * lineGap + 2 * pad <= rowH; };
        const layouts = [
          { kind: 'under', min: 60 * u, max: Math.min(rowH * 0.62, 104 * u) }, // below this, names under logos get too small to read
          { kind: 'side', min: 30 * u, max: Math.min(rowH - 2 * pad, 64 * u) },
          { kind: 'logos', min: 26 * u, max: Math.min(rowH - 2 * pad, 104 * u) },
        ];
        for (const L of layouts) {
          for (let d = L.max; d >= L.min; d -= 2 * u) {
            const fs = L.kind === 'under' ? Math.max(17 * u, d * 0.27) : L.kind === 'side' ? Math.max(16 * u, Math.min(d * 0.46, 26 * u)) : 0;
            const gap = L.kind === 'logos' ? 10 * u : L.kind === 'side' ? 14 * u : 8 * u;
            const minW = L.kind === 'under' ? Math.max(d * 1.6, 70 * u) : L.kind === 'side' ? d + 10 * u + 80 * u : d;
            const ch = L.kind === 'under' ? d + fs * 1.55 : d;
            let per = Math.max(1, Math.floor((room + gap) / (minW + gap)));
            if (!fits(ch, per)) continue;
            let cw = minW;
            if (L.kind !== 'logos') { // widen into the free room, up to the longest name
              const share = (room + gap) / most(per) - gap, text = longest(fs) + 6 * u;
              cw = Math.max(minW, Math.min(share, L.kind === 'side' ? d + 10 * u + text : text, 340 * u));
              per = Math.max(1, Math.floor((room + gap) / (cw + gap)));
            }
            return { kind: L.kind, d, fs, cw, ch, gap, pad, per, names: L.kind !== 'logos' };
          }
        }
        const d = 26 * u; // too many: one line each, the rest counted
        return { kind: 'logos', d, fs: 0, cw: d, ch: d, gap: 8 * u, pad, per: Math.max(1, Math.floor((room + 8 * u) / (d + 8 * u))), names: false, clip: true };
      }
      function tierLabel(c, x, y, w, h, row, P, u) {
        const col = row.color, txt = row.set === 'stars' ? row.r + '★' : row.r;
        const size = Math.round(Math.min(h * 0.5, w * (row.set === 'stars' ? 0.38 : 0.52)));
        c.save();
        c.textAlign = 'center'; c.textBaseline = 'middle';
        const neonOK = P.neon && contrast(col, P.bg) >= 3; // a neon outline needs a colour that shows on the night
        if (neonOK) { // Neo Skyline: a neon sign in the row's colour, on an opaque dark plate
          rr(c, x, y, w, h, 14 * u); c.fillStyle = P.bg; c.fill();
          c.fillStyle = col + '1f'; c.fill();
          c.shadowColor = col; c.shadowBlur = 18 * u;
          c.strokeStyle = col; c.lineWidth = 3.5 * u; c.stroke();
          c.font = `italic 800 ${Math.round(size * 1.12)}px ${SANS}`; c.fillStyle = col;
          c.fillText(txt, x + w / 2, y + h / 2 + 2 * u);
        } else {
          rr(c, x, y, w, h, 14 * u); c.fillStyle = col; c.fill();
          c.strokeStyle = (P.text.length === 7 ? P.text : '#ffffff') + '24'; c.lineWidth = 1.5 * u; c.stroke(); // an edge for near-black or near-white rows
          c.font = `900 ${size}px ${DISPLAY}`; c.fillStyle = bestInk(col);
          c.fillText(txt, x + w / 2, y + h / 2 + 2 * u);
        }
        c.restore();
      }
      // The tier list: one row per tier (5★–1★ when the deck grades in stars),
      // in the person's row colours. Names under the logos get dark or light ink by
      // WCAG contrast with the tint right behind them.
      function drawTierList(c, box, P, u) {
        const data = tierRowsData(), rows = data.rows, n = rows.length;
        const noteH = data.loose ? 44 * u : 0, gap = 12 * u;
        let bottom = box.y + box.h - noteH;
        // Neo Skyline: the rows end above the dense part of the city, so the F row
        // never sits on the buildings (they fade in over their top 40%)
        if (P.neon && box.H && !opts.fit) bottom = Math.min(bottom, box.H - Math.round(Math.min(box.H * 0.3, Math.max(box.H * 0.22, box.W * 0.34))) * 0.72 - noteH);
        const rowH = opts.fit ? TIER_FIT_ROW * u : Math.min((n <= 5 ? 250 : 190) * u, (bottom - box.y - gap * (n - 1)) / n); // fitted: the height fitBody planned. Five star rows may grow taller than seven tier rows
        const lw = Math.max(84 * u, Math.min(rowH * 0.95, 150 * u)), cx0 = box.x + lw + 14 * u, cellW = box.x + box.w - cx0;
        const f = tierChipFit(c, rows, cellW, rowH, u);
        let shown = 0;
        rows.forEach((row, i) => {
          const y = box.y + i * (rowH + gap), col = row.color;
          tierLabel(c, box.x, y, lw, rowH, row, P, u);
          // the cells: opaque, tinted when the row has its own colour (fading left to right)
          rr(c, cx0, y, cellW, rowH, 14 * u);
          c.fillStyle = P.surface; c.fill();
          const tint = row.own ? rowTint(col, P.surface) : null;
          const tintAt = fx => (tint ? tint.at(fx) : P.surface); // fx: 0 at the left edge, 1 at the right
          const inkAt = fx => (tint && tint.light ? INK_DARK : bestInk(tintAt(fx))); // light rows: names in black
          if (row.own) {
            const g = c.createLinearGradient(cx0, 0, cx0 + cellW, 0);
            g.addColorStop(0, tintAt(0)); g.addColorStop(1, tintAt(1));
            c.fillStyle = g; c.fill();
            if (P.neon) { c.save(); c.shadowColor = col; c.shadowBlur = 14 * u; c.strokeStyle = col + 'aa'; c.lineWidth = 2 * u; c.stroke(); c.restore(); }
            else { c.strokeStyle = contrast(col, P.surface) < 1.4 ? P.border : col + '8c'; c.lineWidth = 2 * u; c.stroke(); } // white rows on white keep an edge
          } else { c.strokeStyle = P.border; c.lineWidth = 2 * u; c.stroke(); }
          const per = f.per, lines = f.clip ? 1 : Math.max(1, Math.ceil(row.list.length / per));
          const blockH = lines * f.ch + (lines - 1) * 6 * u, top = y + (rowH - blockH) / 2;
          const list = f.clip ? row.list.slice(0, per - (row.list.length > per ? 1 : 0)) : row.list;
          list.forEach((m, j) => {
            const li = Math.floor(j / per), x = cx0 + f.pad + (j % per) * (f.cw + f.gap), mx = f.kind === 'side' ? x + f.d / 2 : x + f.cw / 2, my = top + li * (f.ch + 6 * u) + f.d / 2;
            const logo = makerImg(m);
            if (logo) logoDisc(c, mx, my, f.d / 2, logo, frontierOf(m));
            else {
              c.beginPath(); c.arc(mx, my, f.d / 2, 0, Math.PI * 2); c.fillStyle = P.surface2; c.fill();
              c.font = `400 ${Math.round(f.d * 0.56)}px ${SANS}`; c.textAlign = 'center'; c.textBaseline = 'middle'; c.fillStyle = P.text; c.fillText(emojiOf(m), mx, my + f.d * 0.04);
            }
            if (f.kind === 'side') {
              const nx = x + f.d + 10 * u;
              c.font = `600 ${Math.round(f.fs)}px ${SANS}`; c.textAlign = 'left'; c.textBaseline = 'middle';
              c.fillStyle = row.own ? inkAt((nx - cx0) / cellW) : P.text;
              c.fillText(fit(c, m.name, f.cw - f.d - 10 * u), nx, my + 1 * u);
            } else if (f.names) {
              c.font = `600 ${Math.round(f.fs)}px ${SANS}`; c.textAlign = 'center'; c.textBaseline = 'middle';
              c.fillStyle = row.own ? inkAt((mx - cx0) / cellW) : P.text;
              c.fillText(fit(c, m.name, f.cw - 2 * u), mx, my + f.d / 2 + f.fs * 0.85);
            }
            shown++;
          });
          if (f.clip && row.list.length > list.length) {
            const x = cx0 + f.pad + list.length * (f.cw + f.gap) + f.cw / 2;
            c.font = `700 ${Math.round(f.d * 0.42)}px ${SANS}`; c.textAlign = 'center'; c.textBaseline = 'middle';
            c.fillStyle = row.own ? inkAt((x - cx0) / cellW) : P.text;
            c.fillText('+' + (row.list.length - list.length), x, top + f.d / 2);
          }
          if (!row.list.length) {
            c.font = `500 ${Math.round(Math.min(22 * u, rowH * 0.3))}px ${SANS}`; c.textAlign = 'left'; c.textBaseline = 'middle';
            c.fillStyle = row.own ? inkAt(0.05) : P.dim;
            c.globalAlpha = row.own ? 0.8 : 1; c.fillText('—', cx0 + 20 * u, y + rowH / 2); c.globalAlpha = 1;
          }
        });
        if (data.loose) {
          const y = box.y + n * rowH + (n - 1) * gap + noteH / 2 + 6 * u;
          c.font = `500 ${Math.round(22 * u)}px ${SANS}`; c.textAlign = 'left'; c.textBaseline = 'middle'; c.fillStyle = P.dim;
          if (P.neon) { c.save(); c.shadowColor = P.bg; c.shadowBlur = 8 * u; }
          c.fillText(fit(c, t(data.set === 'stars' ? 'share.tiersUnrated' : 'share.tiersLoose', { n: data.loose }), box.w), box.x, y);
          if (P.neon) c.restore();
        }
        const wanted = rows.reduce((a, r) => a + r.list.length, 0);
        return { shown, wanted };
      }
      const TIER_FIT_ROW = 112; // a tier row's height when the picture is as tall as its content (HA)

      // ── Stats: the app's 📊 view, laid out for the image's shape ──
      // History comes from env.history() (the scoreboard's "history"); without
      // it, only the numbers that the cards themselves give are drawn.
      const hist = () => (env.history && env.history()) || null;
      const makerRows = () => {
        const rows = new Map();
        for (const m of models) {
          const mk = makers.makerOf(m), key = mk ? mk.id : '';
          if (!rows.has(key)) rows.set(key, { mk, kept: 0, dropped: 0, unseen: 0, n: 0 });
          const r = rows.get(key);
          r.n++;
          if (m.approved === true) r.kept++; else if (m.approved === false) r.dropped++; else r.unseen++;
        }
        return [...rows.values()].sort((a, b) => (!a.mk) - (!b.mk) || b.n - a.n || b.kept - a.kept);
      };
      // Monday-start weeks, local time: the last 12 at most, 4 at least
      function statsWeeks(h) {
        const weekStart = d => { const x = new Date(d); x.setHours(0, 0, 0, 0); x.setDate(x.getDate() - ((x.getDay() + 6) % 7)); return x; };
        const day = s => { const [y, m, d] = String(s).split('-').map(Number); return new Date(y, m - 1, d); };
        const now = weekStart(new Date()), first = h.first ? weekStart(day(h.first)) : now;
        const n = Math.min(12, Math.max(4, Math.round((now - first) / (7 * 86400000)) + 1));
        const weeks = Array.from({ length: n }, (_, i) => { const d = new Date(now); d.setDate(d.getDate() - 7 * (n - 1 - i)); return { d, added: 0, kept: 0, dropped: 0 }; });
        for (const e of h.days || []) {
          const w = weeks.find(w => w.d.getTime() === weekStart(day(e.date)).getTime());
          if (w) { w.added += e.added || 0; w.kept += e.kept || 0; w.dropped += e.dropped || 0; }
        }
        return weeks;
      }
      function panel(c, b, P, u, titleKey) { // a panel with its title; returns the box under the title
        rr(c, b.x, b.y, b.w, b.h, 18 * u); c.fillStyle = P.surface; c.fill();
        c.strokeStyle = P.border; c.lineWidth = 2 * u; c.stroke();
        const ip = 26 * u;
        c.fillStyle = P.text; c.textAlign = 'left'; c.textBaseline = 'middle';
        sized(c, 700, DISPLAY, Math.round(30 * u), t(titleKey), b.w - ip * 2, Math.round(20 * u));
        c.fillText(fit(c, t(titleKey), b.w - ip * 2), b.x + ip, b.y + ip + 16 * u);
        return { x: b.x + ip, y: b.y + ip + 52 * u, w: b.w - ip * 2, h: b.h - ip * 2 - 52 * u };
      }
      function mark(c, cx, cy, r, m) { // a card's maker logo, or its emoji
        const img = m && m.id != null ? makerImg(m) : null;
        if (img) return logoDisc(c, cx, cy, r, img);
        c.font = `400 ${Math.round(r * 1.7)}px ${SANS}`; c.textAlign = 'center'; c.textBaseline = 'middle'; c.fillStyle = P0().text;
        c.fillText(m && m.id != null ? emojiOf(m) : '🃏', cx, cy + r * 0.08);
      }
      const P0 = () => palette();

      function drawTiles(c, b, P, u, cols) {
        const h = hist(), kept = models.filter(m => m.approved === true).length, dropped = models.filter(m => m.approved === false).length;
        const tiles = [[models.length, 'stats.cards', P.text], [kept, 'stats.kept', P.green], [dropped, 'stats.dropped', P.red],
          [models.length - kept - dropped, 'stats.unseen', P.gold]];
        if (h) tiles.push([h.flips || 0, 'stats.flips', P.text]);
        tiles.push([new Set(models.map(m => (makers.makerOf(m) || {}).id).filter(Boolean)).size, 'stats.makers', P.text]);
        const rows = Math.ceil(tiles.length / cols), gap = 16 * u;
        const tw = (b.w - gap * (cols - 1)) / cols, th = (b.h - gap * (rows - 1)) / rows;
        tiles.forEach(([n, key, color], i) => {
          const r = Math.floor(i / cols), inRow = Math.min(cols, tiles.length - r * cols);
          const left = b.x + (b.w - (inRow * tw + (inRow - 1) * gap)) / 2;
          const x = left + (i % cols) * (tw + gap), y = b.y + r * (th + gap);
          rr(c, x, y, tw, th, 16 * u); c.fillStyle = P.surface; c.fill(); c.strokeStyle = P.border; c.lineWidth = 2 * u; c.stroke();
          c.textAlign = 'center'; c.textBaseline = 'middle'; c.fillStyle = color;
          c.font = `700 ${Math.round(Math.min(th * 0.42, 64 * u))}px ${DISPLAY}`; c.fillText(String(n), x + tw / 2, y + th * 0.42);
          c.fillStyle = P.dim;
          sized(c, 600, SANS, Math.round(Math.min(th * 0.17, 24 * u)), t(key), tw - 20 * u, Math.round(16 * u));
          c.fillText(fit(c, t(key), tw - 20 * u), x + tw / 2, y + th * 0.78);
        });
      }

      function drawMakers(c, b, P, u) {
        const box = panel(c, b, P, u, 'stats.byMaker'), list = makerRows();
        if (!list.length) return;
        const max = Math.max(...list.map(r => r.n)), rowH = 66 * u, gap = 12 * u;
        const fitRows = Math.max(1, Math.floor((box.h + gap) / (rowH + gap)));
        let shown = list;
        if (list.length > fitRows) { // the rest as one "Other" row
          const rest = list.slice(fitRows - 1).reduce((a, r) => ({ mk: null, kept: a.kept + r.kept, dropped: a.dropped + r.dropped, unseen: a.unseen + r.unseen, n: a.n + r.n }), { mk: null, kept: 0, dropped: 0, unseen: 0, n: 0 });
          shown = [...list.slice(0, fitRows - 1), rest];
        }
        const bmax = Math.max(max, ...shown.map(r => r.n));
        shown.forEach((r, i) => {
          const y = box.y + i * (rowH + gap), rad = 15 * u;
          const logo = r.mk && makerImgs[r.mk.id];
          if (logo) logoDisc(c, box.x + rad, y + 18 * u, rad, logo);
          else { c.font = `400 ${Math.round(24 * u)}px ${SANS}`; c.textAlign = 'center'; c.textBaseline = 'middle'; c.fillStyle = P.text; c.fillText('🃏', box.x + rad, y + 19 * u); }
          c.textAlign = 'right'; c.textBaseline = 'middle'; c.fillStyle = P.dim; c.font = `600 ${Math.round(22 * u)}px ${SANS}`;
          const count = t('stats.keptOf', { k: r.kept, n: r.n }); c.fillText(count, box.x + box.w, y + 18 * u);
          const cw = c.measureText(count).width;
          c.textAlign = 'left'; c.fillStyle = P.text; c.font = `700 ${Math.round(25 * u)}px ${SANS}`;
          c.fillText(fit(c, r.mk ? r.mk.name : t('stats.other'), box.w - rad * 2 - 14 * u - cw - 16 * u), box.x + rad * 2 + 14 * u, y + 18 * u);
          const by = y + 42 * u, bh = 14 * u;
          rr(c, box.x, by, box.w, bh, bh / 2); c.fillStyle = P.surface2; c.fill();
          c.save(); rr(c, box.x, by, box.w * r.n / bmax, bh, bh / 2); c.clip();
          let x = box.x;
          [[r.kept, P.green], [r.dropped, P.red], [r.unseen, P.gold]].forEach(([n, col]) => {
            const w = box.w * n / bmax; c.fillStyle = col; c.fillRect(x, by, w, bh); x += w;
          });
          c.restore();
        });
      }

      function drawTime(c, b, P, u) {
        const box = panel(c, b, P, u, 'stats.time'), h = hist();
        if (!h) return;
        const weeks = statsWeeks(h), n = weeks.length, legendH = 40 * u, labelH = 36 * u;
        const base = box.y + box.h - legendH - labelH, top = box.y + 30 * u, slot = box.w / n;
        const max = Math.max(1, ...weeks.flatMap(w => [w.added, w.kept, w.dropped]));
        const bw = Math.min(26 * u, (slot - 10 * u) / 3 - 3 * u), cols = [P.accent, P.green, P.red];
        c.fillStyle = P.border; c.fillRect(box.x, base, box.w, 2 * u);
        c.font = `600 ${Math.round(20 * u)}px ${SANS}`;
        const label = w => w.d.toLocaleDateString(env.lang(), { month: 'short', day: 'numeric' });
        const every = Math.max(1, Math.ceil((c.measureText(label(weeks[0])).width + 16 * u) / slot));
        weeks.forEach((w, i) => {
          const x0 = box.x + i * slot + (slot - (3 * bw + 6 * u)) / 2;
          [w.added, w.kept, w.dropped].forEach((v, j) => {
            if (!v) return;
            const bh = Math.max(3 * u, v / max * (base - top)), x = x0 + j * (bw + 3 * u);
            rr(c, x, base - bh, bw, bh, Math.min(4 * u, bw / 3)); c.fillStyle = cols[j]; c.fill();
            if (bw >= 14 * u) { c.fillStyle = P.dim; c.font = `600 ${Math.round(17 * u)}px ${SANS}`; c.textAlign = 'center'; c.textBaseline = 'bottom'; c.fillText(String(v), x + bw / 2, base - bh - 4 * u); }
          });
          if ((n - 1 - i) % every === 0) {
            c.fillStyle = P.dim; c.font = `600 ${Math.round(20 * u)}px ${SANS}`; c.textAlign = 'center'; c.textBaseline = 'middle';
            c.fillText(label(w), box.x + (i + 0.5) * slot, base + labelH / 2 + 4 * u);
          }
        });
        legend(c, box.x, box.y + box.h - legendH / 2, [[P.accent, 'stats.added'], [P.green, 'stats.kept'], [P.red, 'stats.dropped']], P, u);
      }
      function legend(c, x, y, items, P, u) {
        c.font = `600 ${Math.round(20 * u)}px ${SANS}`; c.textAlign = 'left'; c.textBaseline = 'middle';
        items.forEach(([col, key]) => {
          rr(c, x, y - 8 * u, 16 * u, 16 * u, 4 * u); c.fillStyle = col; c.fill();
          c.fillStyle = P.dim; c.fillText(t(key), x + 24 * u, y + 1 * u); x += 24 * u + c.measureText(t(key)).width + 26 * u;
        });
      }

      // Rows of cards (changes of mind, recent activity): mark, name, a line under it, and a right-hand note
      function cardRows(c, box, P, u, rows, empty) {
        if (!rows.length) {
          c.fillStyle = P.dim; c.font = `500 ${Math.round(22 * u)}px ${SANS}`; c.textAlign = 'left'; c.textBaseline = 'top';
          wrap(c, t(empty), box.w, 3).forEach((l, i) => c.fillText(l, box.x, box.y + i * 30 * u));
          return;
        }
        const rowH = 66 * u, gap = 10 * u, fitN = Math.max(1, Math.floor((box.h + gap) / (rowH + gap)));
        rows.slice(0, fitN).forEach((r, i) => {
          const y = box.y + i * (rowH + gap), cy = y + rowH / 2;
          rr(c, box.x, y, box.w, rowH, 12 * u); c.fillStyle = P.surface2; c.fill();
          mark(c, box.x + 36 * u, cy, 20 * u, r.m);
          // Narrow rows: the note moves under the name, so the name keeps the width
          const narrow = box.w < 520 * u, tx = box.x + 70 * u, right = box.x + box.w - 18 * u, sy = cy + 16 * u;
          c.textAlign = 'right'; c.textBaseline = 'middle'; c.font = `700 ${Math.round((narrow ? 18 : 20) * u)}px ${SANS}`; c.fillStyle = r.noteColor;
          const note = r.note ? fit(c, r.note, (right - tx) * (narrow ? 0.55 : 0.42)) : '', nw = note ? c.measureText(note).width : 0;
          if (note) c.fillText(note, right, narrow ? sy : cy);
          const max = right - tx - (nw && !narrow ? nw + 16 * u : 0), subMax = right - tx - (nw ? nw + 12 * u : 0);
          c.textAlign = 'left'; c.fillStyle = P.text; c.font = `700 ${Math.round(24 * u)}px ${SANS}`;
          c.fillText(fit(c, r.name, max), tx, cy - 13 * u);
          c.fillStyle = P.dim; c.font = `500 ${Math.round(19 * u)}px ${SANS}`;
          c.fillText(fit(c, r.sub, narrow ? subMax : max), tx, sy);
        });
      }
      const statusNote = (m, P) => m && m.approved === true ? [t('badge.kept'), P.green] : m && m.approved === false ? [t('badge.dropped'), P.red] : m && m.id != null ? [t('badge.new'), P.dim] : ['', P.dim];
      function drawMind(c, b, P, u) {
        const box = panel(c, b, P, u, 'stats.mind'), h = hist();
        if (!h) return;
        cardRows(c, box, P, u, (h.mind || []).map(r => {
          const m = byId(r.id) || { name: r.name }, [note, noteColor] = statusNote(m, P);
          const tally = `✓${r.kept} ✕${r.dropped}`;
          return { m, name: m.name, sub: box.w < 520 * u ? `⇄ ${r.flips} · ${tally}` : `${t('rec.flips', { n: r.flips })} · ${tally}`, note, noteColor };
        }), 'stats.mindNone');
      }
      const REC = { added: 'rec.ev.added', kept: 'rec.ev.kept', dropped: 'rec.ev.dropped', cleared: 'rec.ev.cleared', deleted: 'rec.ev.deleted' };
      function recText(e) {
        const stars = n => n > 0 ? '★'.repeat(n) : '☆';
        if (e.kind === 'added') return t(e.detail === 'import' ? 'rec.ev.imported' : 'rec.ev.added');
        if (e.kind === 'rated') {
          const to = Number(String(e.detail).split('>')[1]);
          return t('rec.ev.ratedFirst', { to: stars(to) }); // the new rating only: rows are narrow
        }
        if (e.kind === 'tiered') {
          const to = String(e.detail).split('>')[1];
          return to ? t('rec.ev.tieredFirst', { to }) : t('rec.ev.untiered');
        }
        return t(REC[e.kind] || 'rec.ev.added');
      }
      function drawRecent(c, b, P, u) {
        const box = panel(c, b, P, u, 'stats.recent'), h = hist();
        if (!h) return;
        const when = at => { const d = new Date(at); return d.toLocaleDateString(env.lang(), { month: 'short', day: 'numeric' }) + ' ' + d.toLocaleTimeString(env.lang(), { hour: '2-digit', minute: '2-digit' }); };
        const col = { kept: P.green, dropped: P.red, rated: P.gold, tiered: P.gold };
        cardRows(c, box, P, u, (h.recent || []).map(e => {
          const m = byId(e.model_id) || { name: e.name };
          return { m, name: m.name, sub: when(e.at), note: recText(e), noteColor: col[e.kind] || P.dim };
        }), 'stats.recentNone');
      }

      // ── Trends: the last 30 days as a few plain sentences, green for what
      // rose and red for what fell. From the scoreboard's history.trends,
      // which the app works out from the battle record with plain rules.
      // trendInsights() gives { rising, falling }, each [{ text, name, m }];
      // the app's Stats view lists the same sentences.
      const trendsOf = () => { const h = hist(); return h && h.trends && Array.isArray(h.trends.items) ? h.trends : null; };
      const shortDay = d => { const [y, mo, da] = String(d || '').split('-').map(Number); return y ? new Date(y, mo - 1, da).toLocaleDateString(env.lang(), { month: 'short', day: 'numeric' }) : ''; };
      const insightCount = () => (+opts.insights === 5 ? 5 : 3);
      function trendInsights() {
        const tr = trendsOf(), rising = [], falling = [];
        if (!tr) return { rising, falling, quiet: t('trends.none') };
        const card = it => byId(it.id) || { name: it.name };
        const stars = d => String(d || '').split('>').map(n => `${n}★`);
        const say = (list, key, it, vars = {}) => {
          const m = card(it), name = vars.name || m.name;
          list.push({ text: t(key, { name, from: it.from, to: it.to, n: it.flips, date: shortDay(it.date), ...vars }), name, m });
        };
        // Maker of the month: the most cards kept in the window, at least two
        const tally = new Map();
        for (const id of tr.kept_ids || []) { const m = byId(id), mk = m && makers.makerOf(m); if (mk) { const r = tally.get(mk.id) || { mk, m, n: 0 }; r.n++; tally.set(mk.id, r); } }
        const top = [...tally.values()].sort((a, b) => b.n - a.n)[0];
        let maker = top && top.n >= 2 ? { text: t('trends.s.maker', { name: top.mk.name, n: top.n }), name: top.mk.name, m: top.m } : null;
        // A tier change reads like a re-rating: "re-rated it D → S"
        const grade = it => it.why === 'tiered' ? String(it.detail || '').split('>').map(x => x || '–') : stars(it.detail);
        for (let it of tr.items) {
          const [a, b] = grade(it);
          if (it.why === 'tiered') it = { ...it, why: 'rated' };
          switch (it.kind) {
            case 'held': say(rising, 'trends.s.held', it); if (maker) { rising.push(maker); maker = null; } break;
            case 'new': say(rising, 'trends.s.new', it); break;
            case 'up': say(rising, it.why === 'rated' ? 'trends.s.upRated' : it.why === 'kept' ? 'trends.s.upKept' : 'trends.s.upPassed', it, { a, b }); break;
            case 'entered': say(rising, it.why === 'rated' ? 'trends.s.backRated' : 'trends.s.backKept', it, { a, b }); break;
            case 'down': say(falling, it.why === 'rated' ? 'trends.s.downRated' : 'trends.s.downPassed', it, { a, b }); break;
            case 'dropped': say(falling, it.from ? 'trends.s.droppedFrom' : 'trends.s.dropped', it); break;
            case 'mind': say(falling, 'trends.s.mind', it); break;
          }
        }
        if (maker) rising.splice(rising.length ? 1 : 0, 0, maker);
        const n = insightCount();
        return { rising: rising.slice(0, n), falling: falling.slice(0, n),
          quiet: rising.length + falling.length ? '' : tr.last ? t('trends.quiet', { date: shortDay(tr.last) }) : t('trends.none') };
      }
      const alpha = (hex, a) => { const h = String(hex).replace('#', ''); if (h.length !== 6) return hex; const n = parseInt(h, 16); return `rgba(${n >> 16},${(n >> 8) & 255},${n & 255},${a})`; };
      // A sentence with its model's name in bold, wrapped to w. Returns lines of [text, bold] runs.
      function richLines(c, text, name, w, size) {
        const reg = `500 ${size}px ${SANS}`, bold = `700 ${size}px ${SANS}`;
        const at = name ? text.indexOf(name) : -1;
        const runs = at < 0 ? [[text, false]] : [[text.slice(0, at), false], [name, true], [text.slice(at + name.length), false]];
        const words = [];
        runs.forEach(([s, b]) => s.split(/(\s+)/).forEach(p => { if (p) words.push([p, b]); }));
        const lines = [[]]; let lw = 0;
        for (let [p, b] of words) {
          c.font = b ? bold : reg; let pw = c.measureText(p).width;
          if (pw > w && p.trim()) { p = fit(c, p, w); pw = c.measureText(p).width; } // a long model name: cut, not run off
          if (lw + pw > w && lw > 0 && p.trim()) { lines.push([]); lw = 0; }
          if (!lines[lines.length - 1].length && !p.trim()) continue;
          lines[lines.length - 1].push([p, b]); lw += pw;
        }
        return lines;
      }
      // One insight: a tinted block with a bar in the tone's colour, the maker logo, and the sentence
      const tweetH = (c, it, w, size) => Math.max(richLines(c, it.text, it.name, w - size * 3.4, size).length * size * 1.4 + size * 1.3, size * 3.1);
      function drawTweet(c, x, y, w, it, tone, P, size) {
        const lines = richLines(c, it.text, it.name, w - size * 3.4, size), h = tweetH(c, it, w, size), r = size * 0.5;
        rr(c, x, y, w, h, r); c.fillStyle = alpha(tone, 0.10); c.fill();
        c.save(); rr(c, x, y, w, h, r); c.clip(); c.fillStyle = tone; c.fillRect(x, y, size * 0.22, h); c.restore();
        mark(c, x + size * 1.55, y + size * 1.55, size * 0.72, it.m);
        c.textAlign = 'left'; c.textBaseline = 'alphabetic'; c.fillStyle = P.text;
        lines.forEach((runs, i) => {
          let lx = x + size * 2.75; const ly = y + size * 0.65 + size * 1.05 + i * size * 1.4;
          runs.forEach(([p, b]) => { c.font = `${b ? 700 : 500} ${size}px ${SANS}`; c.fillText(p, lx, ly); lx += c.measureText(p).width; });
        });
        return h;
      }
      // A side: its heading (▲ Rising / ▼ Falling) and its sentences. Returns the height used.
      function trendSide(c, x, y, w, list, up, P, size, draw) {
        const tone = up ? P.green : P.red, head = size * 1.9, gap = size * 0.6;
        if (draw) {
          c.fillStyle = tone; c.textAlign = 'left'; c.textBaseline = 'middle';
          c.font = `700 ${Math.round(size * 1.05)}px ${DISPLAY}`; c.fillText(`${up ? '▲' : '▼'} ${t(up ? 'trends.rising' : 'trends.falling')}`, x, y + head / 2 - size * 0.2);
        }
        let h = head;
        list.forEach(it => { h += (draw ? drawTweet(c, x, y + h, w, it, tone, P, size) : tweetH(c, it, w, size)) + gap; });
        return h - gap;
      }
      // Lay out both sides in a box at a text size: side by side when wide, else stacked.
      function trendLayout(c, b, size, P, draw) {
        const ins = trendInsights(), gap = size * 1.4, sides = [[ins.rising, true], [ins.falling, false]].filter(([l]) => l.length);
        if (!sides.length) {
          if (draw) { c.fillStyle = P.dim; c.font = `500 ${size}px ${SANS}`; c.textAlign = 'left'; c.textBaseline = 'top'; wrap(c, ins.quiet, b.w, 4).forEach((l, i) => c.fillText(l, b.x, b.y + i * size * 1.4)); }
          return size * 2.8;
        }
        if (b.w >= size * 34 && sides.length === 2) {
          const cw = (b.w - gap) / 2;
          return Math.max(...sides.map(([l, up], i) => trendSide(c, b.x + i * (cw + gap), b.y, cw, l, up, P, size, draw)));
        }
        let y = 0;
        sides.forEach(([l, up]) => { y += trendSide(c, b.x, b.y + y, b.w, l, up, P, size, draw) + gap; });
        return y - gap;
      }
      const measureCtx = () => document.createElement('canvas').getContext('2d');
      function drawTrendsView(c, box, P, u) {
        // The largest text that fits, from 34 down to 20 (in image units)
        let size = 20 * u;
        for (let s = 34; s >= 20; s -= 2) { if (trendLayout(c, box, s * u, P, false) <= box.h) { size = s * u; break; } }
        trendLayout(c, box, size, P, true);
        const ins = trendInsights();
        return { shown: ins.rising.length + ins.falling.length, wanted: ins.rising.length + ins.falling.length };
      }
      // Trends, fitted: text at 26 (about 15 px on a dashboard), as tall as the sentences need
      function trendsFit(w, d) {
        const P = d ? d.P : palette(), c = d ? d.c : measureCtx();
        return trendLayout(c, { x: d ? d.x : 0, y: d ? d.y : 0, w }, 26, P, !!d);
      }

      function drawStatsView(c, box, P, u) {
        const gap = 24 * u, { x, y, w, h } = box, has = !!hist();
        const split = (b, f) => [{ ...b, h: b.h * f - gap / 2 }, { ...b, y: b.y + b.h * f + gap / 2, h: b.h * (1 - f) - gap / 2 }];
        const cols = (b, fs) => { let cx = b.x; const tw = b.w - gap * (fs.length - 1); return fs.map(f => { const r = { ...b, x: cx, w: tw * f }; cx += tw * f + gap; return r; }); };
        if (w > h * 1.3 && w >= 1400 * u) { // wide: numbers across the top, then makers | over time and changes of mind | recent
          const tilesH = 150 * u, rest = { x, y: y + tilesH + gap, w, h: h - tilesH - gap };
          drawTiles(c, { x, y, w, h: tilesH }, P, u, 6);
          if (!has) return drawMakers(c, rest, P, u);
          const [a, mid, r] = cols(rest, [0.3, 0.4, 0.3]);
          drawMakers(c, a, P, u);
          if (mid.h < 560 * u) drawTime(c, mid, P, u); // short (large branding): the chart needs the height more
          else { const [tm, mm] = split(mid, 0.5); drawTime(c, tm, P, u); drawMind(c, mm, P, u); }
          drawRecent(c, r, P, u);
        } else if (h > w * 1.3) { // tall: everything, stacked
          const tilesH = 230 * u, rest = { x, y: y + tilesH + gap, w, h: h - tilesH - gap };
          drawTiles(c, { x, y, w, h: tilesH }, P, u, 3);
          if (!has) return drawMakers(c, rest, P, u);
          const [mk, r1] = split(rest, 0.3), [tm, r2] = split(r1, 0.36), [mm, rc] = split(r2, 0.46);
          drawMakers(c, mk, P, u); drawTime(c, tm, P, u); drawMind(c, mm, P, u); drawRecent(c, rc, P, u);
        } else { // square: numbers, makers | over time
          const tilesH = 260 * u, rest = { x, y: y + tilesH + gap, w, h: h - tilesH - gap };
          drawTiles(c, { x, y, w, h: tilesH }, P, u, 3);
          if (!has) return drawMakers(c, rest, P, u);
          const [mk, tm] = cols(rest, [0.46, 0.54]);
          drawMakers(c, mk, P, u); drawTime(c, tm, P, u);
        }
        return { shown: models.length, wanted: models.length };
      }

      // ── Fit: opts.fit = { width } draws at that width with text at its
      // design size (u = 1), and as tall as the content needs, so narrow
      // places (a dashboard column) get a re-flowed layout instead of a
      // shrunken one. The Home Assistant card uses it.
      const FIT_NARROW = 560, fitRow = w => (w < FIT_NARROW ? 128 : 112); // board rows
      const fitBoardCols = w => (opts.losers && w >= 1200 ? 2 : 1);
      function fitDeck(w, n) {
        const gap = 28, cols = Math.max(1, Math.min(n, Math.floor((w + gap) / (400 + gap))));
        const cw = Math.min((w - gap * (cols - 1)) / cols, 560);
        return { ch: cw / 0.7, rows: Math.ceil(n / cols) };
      }
      const ownNumbers = () => opts.mode === 'stats' || opts.mode === 'trends' || opts.mode === 'tiers'; // no Kept/Dropped strip on these
      function fitBody(w) { // the content's height at width w
        if (opts.mode === 'stats') return statsFit(w, null);
        if (opts.mode === 'trends') return trendsFit(w, null);
        if (opts.mode === 'card') return w >= 1100 ? 640 : Math.min(w, 560) / 0.7;
        if (opts.mode === 'tiers') { // Neo Skyline: room at the bottom, so the city sits under the rows, not behind the F row
          const d = tierRowsData(), n = d.rows.length;
          return n * TIER_FIT_ROW + (n - 1) * 12 + (d.loose ? 44 : 0) + (palette().neon ? Math.round(w * 0.22) : 0);
        }
        if (opts.mode === 'board') {
          const secs = [ranked(true).slice(0, opts.top)];
          if (opts.losers) secs.push(ranked(false).slice(0, opts.top));
          const cols = fitBoardCols(w), row = fitRow(cols === 2 ? (w - 36) / 2 : w);
          const sec = l => 64 + Math.max(1, l.length) * (row + 14) - 14;
          return cols === 2 ? Math.max(...secs.map(sec)) : secs.reduce((a, l) => a + sec(l), 0) + (secs.length - 1) * 26;
        }
        const g = fitDeck(w, picks().length);
        return g.rows * g.ch + (g.rows - 1) * 28;
      }
      // Stats, fitted: the numbers, then the panels two to a row (one when narrow),
      // each as tall as its rows. With `d` ({c, x, y, P}) it draws; it always returns the height.
      function statsFit(w, d) {
        const h = hist(), gap = 24, perRow = w >= 1000 ? 2 : 1;
        const tileCols = w >= 1400 ? 6 : w >= 760 ? 3 : 2, tileRows = Math.ceil((h ? 6 : 5) / tileCols);
        const tilesH = tileRows * 130 + (tileRows - 1) * 16, head = 104; // a panel's padding and title
        const rows = n => (n ? n * 76 - 10 : 90);
        const need = {
          makers: head + Math.min(makerRows().length, 8) * 78 - 12, time: 380,
          mind: head + rows(h && h.mind ? h.mind.length : 0), recent: head + rows(h && h.recent ? h.recent.length : 0),
        };
        const panels = h ? [['makers', drawMakers], ['time', drawTime], ['mind', drawMind], ['recent', drawRecent]] : [['makers', drawMakers]];
        if (d) drawTiles(d.c, { x: d.x, y: d.y, w, h: tilesH }, d.P, 1, tileCols);
        let y = tilesH + gap;
        for (let i = 0; i < panels.length; i += perRow) {
          const row = panels.slice(i, i + perRow), rh = Math.max(...row.map(([k]) => need[k]));
          const pw = (w - gap * (row.length - 1)) / row.length;
          if (d) row.forEach(([, draw], j) => draw(d.c, { x: d.x + j * (pw + gap), y: d.y + y, w: pw, h: rh }, d.P, 1));
          y += rh + gap;
        }
        return y - gap;
      }

      // Draw the whole image on `canvas` at full size.
      async function drawImage(canvas) {
        const img = await ready();
        let W, H, u;
        if (opts.fit) { // as tall as the content: header, the stats row, the content, branding
          u = 1; W = Math.max(480, Math.round(opts.fit.width));
          const head = headHeight(1) + (opts.stats && !ownNumbers() ? 94 : 0), p = padFor(W, 1);
          H = Math.ceil(head + fitBody(W - 2 * p) + p + brandHeight(1) + (opts.brand === 'large' ? 10 : 0));
        } else {
          [W, H] = SIZES[opts.size] || SIZES.phone;
          u = Math.min(W, H) / 1080;
        }
        canvas.width = W; canvas.height = H;
        const c = canvas.getContext('2d');
        const P = palette(), pad = padFor(W, u);
        drawBackground(c, W, H, P, u, img.city);
        let y = drawHeader(c, W, P, u, pad, img);
        if (opts.stats && !ownNumbers()) y = drawStats(c, pad, y, W - pad * 2, P, u); // Stats and Trends have their own numbers
        const box = { x: pad, y, w: W - pad * 2, h: H - y - pad - brandHeight(u), W, H };
        if (opts.brand === 'large') box.h -= 10 * u;
        const res = opts.mode === 'trends' ? (opts.fit ? (trendsFit(box.w, { c, x: box.x, y: box.y, P }), { shown: 1, wanted: 1 }) : drawTrendsView(c, box, P, u))
          : opts.mode === 'stats' && opts.fit ? (statsFit(box.w, { c, x: box.x, y: box.y, P }), { shown: models.length, wanted: models.length })
          : opts.mode === 'stats' ? drawStatsView(c, box, P, u) || { shown: models.length, wanted: models.length }
          : opts.mode === 'board' ? drawBoard(c, box, P, u)
          : opts.mode === 'tiers' ? drawTierList(c, box, P, u)
          : opts.mode === 'card' ? drawSingle(c, box, P, u)
          : drawDeck(c, box, P, u, picks());
        const mark = drawBrand(c, W, H, P, u, pad, img);
        return mark ? { ...res, mark } : res;
      }

      // ── Text ──
      function buildText(format) {
        const md = format === 'markdown', lines = [];
        const head = s => lines.push(md ? `## ${s}` : s);
        const row = (m, place) => {
          const meta = opts.meta ? metaOf(m).join(' · ') : '';
          const name = md ? `**${m.name}**` : m.name;
          const gm = (grading() || {}).grading, g = gradeFor(m);
          const grade = gm === 'tiers' ? (g.tier || '–') : gm === 'both' ? `${g.tier || '–'} · ${starText(Math.round(g.stars))}` : starText(m.rating);
          return `${place ? place + '. ' : md ? '- ' : '• '}${emojiOf(m)} ${name}${meta ? ' · ' + meta : ''} · ${grade}${m.approved != null ? ' · ' + scoreOf(m) : ''}`;
        };
        const note = m => { if (opts.notes && m.notes) lines.push(md ? `   > ${m.notes}` : `   “${m.notes}”`); };
        lines.push(md ? `# ${dated()}` : `${opts.mode === 'board' ? '🏆' : opts.mode === 'tiers' ? '🪜' : opts.mode === 'stats' ? '📊' : opts.mode === 'trends' ? '📈' : '🃏'} ${dated()}`, '');
        if (opts.mode === 'trends') {
          const ins = trendInsights(), bullet = md ? '- ' : '• ';
          lines.push(t('trends.window'), '');
          [[ins.rising, 'trends.rising', '▲'], [ins.falling, 'trends.falling', '▼']].forEach(([list, key, sym]) => {
            if (!list.length) return;
            head(`${sym} ${t(key)}`);
            list.forEach(it => lines.push(bullet + (md ? it.text.replace(it.name, `**${it.name}**`) : it.text)));
            lines.push('');
          });
          if (ins.quiet) lines.push(ins.quiet);
          while (lines[lines.length - 1] === '') lines.pop();
        } else if (opts.mode === 'stats') {
          const s = deckStats(), h = hist();
          const nums = [[models.length, 'stats.cards'], [s.kept, 'stats.kept'], [s.dropped, 'stats.dropped'], [s.left, 'stats.unseen']];
          if (h) nums.push([h.flips || 0, 'stats.flips']);
          lines.push(nums.map(([n, k]) => `${t(k)} ${n}`).join(' · '), '');
          head(t('stats.byMaker'));
          makerRows().slice(0, 8).forEach(r => lines.push(`${md ? '- ' : '• '}${r.mk ? r.mk.name : t('stats.other')}: ${t('stats.keptOf', { k: r.kept, n: r.n })}`));
          if (h && h.mind && h.mind.length) {
            lines.push(''); head(t('stats.mind'));
            h.mind.slice(0, 3).forEach((r, i) => lines.push(`${i + 1}. ${(byId(r.id) || r).name} · ${t('rec.flips', { n: r.flips })}`));
          }
        } else if (opts.mode === 'tiers') {
          const d = tierRowsData();
          d.rows.forEach(r => lines.push(`${md ? '**' : ''}${d.set === 'stars' ? r.r + '★' : r.r}${md ? '**' : ''} · ${r.list.map(m => m.name).join(', ') || '—'}`));
          if (d.loose) lines.push('', t(d.set === 'stars' ? 'share.tiersUnrated' : 'share.tiersLoose', { n: d.loose }));
        } else if (opts.mode === 'board') {
          const sections = [['lb.winners', ranked(true)]];
          if (opts.losers) sections.push(['lb.losers', ranked(false)]);
          sections.forEach(([key, list], i) => {
            if (i) lines.push('');
            head(`${key === 'lb.winners' ? '▲' : '▼'} ${t(key)}`);
            list.slice(0, opts.top).forEach((m, j) => { lines.push(row(m, j + 1)); note(m); });
            if (!list.length) lines.push(t(key === 'lb.winners' ? 'lb.emptyWinners' : 'lb.emptyLosers'));
          });
        } else {
          const list = opts.mode === 'card' ? [cardModel()].filter(Boolean) : picks();
          list.forEach(m => { lines.push(row(m) + ` · ${statusOf(m)}`); note(m); });
        }
        if (opts.stats && !ownNumbers()) {
          const s = deckStats();
          lines.push('', `${t('sb.kept')} ${s.kept} · ${t('sb.dropped')} ${s.dropped} · ${t('sb.left')} ${s.left}`);
        }
        if (opts.brand !== 'off') lines.push('', md ? `${t('share.madeWith')}: [${REPO}](${REPO_URL})` : `${t('share.madeWith')}: ${REPO_URL}`);
        return lines.join('\n');
      }

      // The title with the day it's shared: "My LLM rankings · December 1, 2026"
      function dated() {
        return `${title()} · ${new Date().toLocaleDateString(env.lang(), { year: 'numeric', month: 'long', day: 'numeric' })}`;
      }

      // A post ends with a quiet credit and the tags; with branding off, just
      // the tags, without #ShuffLLM
      function postTail() {
        return opts.brand === 'off' ? [HASHTAGS] : [`${t('share.madeWith')} · ${SITE}`, `#ShuffLLM ${HASHTAGS}`];
      }

      // A short post for social sites: title, the top three, credit, tags.
      function postText(limit) {
        if (opts.mode === 'trends') { // the sentences, rising first
          const ins = trendInsights(), body = [...ins.rising.map(i => `▲ ${i.text}`), ...ins.falling.map(i => `▼ ${i.text}`)];
          const tail = postTail();
          for (let n = Math.min(4, body.length); n >= 0; n--) { const text = [dated(), '', ...body.slice(0, n), '', ...tail].join('\n'); if ([...text].length <= limit) return text; }
          return dated().slice(0, limit);
        }
        if (opts.mode === 'stats') { // the numbers and the most-kept maker
          const s = deckStats(), best = makerRows().filter(r => r.mk && r.kept).sort((a, b) => b.kept - a.kept)[0];
          const body = [`${t('stats.cards')} ${models.length} · ${t('stats.kept')} ${s.kept} · ${t('stats.dropped')} ${s.dropped}`];
          if (best) body.push(t('stats.top', { name: best.mk.name, k: best.kept, n: best.n }));
          const tail = postTail();
          for (let n = body.length; n >= 0; n--) { const text = [dated(), '', ...body.slice(0, n), '', ...tail].join('\n'); if ([...text].length <= limit) return text; }
          return dated().slice(0, limit);
        }
        if (opts.mode === 'tiers') { // the top rows, as many as fit
          const d = tierRowsData(), body = d.rows.filter(r => r.list.length).map(r => `${d.set === 'stars' ? r.r + '★' : r.r}: ${r.list.map(m => m.name).join(', ')}`);
          const tail = postTail();
          for (let n = body.length; n >= 0; n--) { const text = [dated(), '', ...body.slice(0, n), '', ...tail].join('\n'); if ([...text].length <= limit) return text; }
          return dated().slice(0, limit);
        }
        const list = opts.mode === 'board' ? ranked(true).slice(0, opts.top) : opts.mode === 'card' ? [cardModel()].filter(Boolean) : picks();
        const tail = postTail();
        for (let n = Math.min(3, list.length); n >= 0; n--) {
          const body = list.slice(0, n).map((m, i) => `${list.length > 1 ? i + 1 + '. ' : ''}${emojiOf(m)} ${m.name} ${'★'.repeat(m.rating || 0)}`.trim());
          const text = [dated(), '', ...body, '', ...tail].join('\n');
          if ([...text].length <= limit) return text;
        }
        return [dated(), '', ...tail].join('\n').slice(0, limit);
      }

      return {
        drawImage: (canvas, o) => { use(o); return drawImage(canvas); },
        buildText: (o, format) => { use(o); return buildText(format); },
        postText: (o, limit) => { use(o); return postText(limit); },
        title: o => { use(o); return title(); },
        defaultTitle: o => { use(o); return defaultTitle(); },
        picks: o => { use(o); return picks(); },
        cardModel: o => { use(o); return cardModel(); },
        ranked: (o, kept) => { use(o); return ranked(kept); },
        trendInsights: o => { use(o); return trendInsights(); },
        emojiOf: m => emojiOf(m),
        scoreOf,
      };
    },
  };
  root.ShareDraw = api;
})(typeof window !== 'undefined' ? window : globalThis);
