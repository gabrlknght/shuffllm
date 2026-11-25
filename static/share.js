// ── Share ──
// Turns the leaderboard, a hand-picked deck or a single card into an image
// (phone, square or desktop size) or preformatted text. You can save it,
// copy it, or open a social site's post box. Everything is drawn here, in
// the page, from the deck already loaded. Nothing is uploaded, and the app
// itself contacts no social site. A site's post link can't carry an image,
// so its button copies the image first, ready to paste into the post.
//
// Uses the main page's globals: models, t, esc, scoreOf, categoryIcon,
// safeCat, showToast.
(function () {
  const REPO = 'github.com/gabrlknght/llm-deckbuilder';
  const REPO_URL = 'https://' + REPO;
  const MAKER = 'harbinger-industries.net';
  const SIZES = { phone: [1080, 1920], square: [1080, 1080], desktop: [1920, 1080] };
  const MAX_PICKS = 12;
  const HASHTAGS = '#LocalLLM #homelab';
  const HI_MARK = 'M227.483,59.584L300.175,228.405L351.417,255.416L337.117,197.024L436.424,195.038L436.821,254.224L484.885,227.61L505.541,116.784L537.716,115.593L498.788,255.416L553.605,228.802L625.503,60.776L444.368,59.584L439.602,137.44L319.242,138.235L298.189,59.981L227.483,59.584Z';
  const EMOJI = '"Apple Color Emoji","Segoe UI Emoji","Noto Color Emoji"';
  const SANS = `"Inter",system-ui,sans-serif,${EMOJI}`;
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
  };
  const PODIUM = ['#fbbf24', '#d6dde8', '#e09a5b'];

  // Post buttons. {text} is URL-encoded; limit is the site's post length.
  const SOCIAL = [
    { id: 'x', name: 'X', limit: 280, url: s => `https://x.com/intent/post?text=${s}`,
      icon: 'M14.234 10.162 22.977 0h-2.072l-7.591 8.824L7.251 0H.258l9.168 13.343L.258 24H2.33l8.016-9.318L16.749 24h6.993zm-2.837 3.299-.929-1.329L3.076 1.56h3.182l5.965 8.532.929 1.329 7.754 11.09h-3.182z' },
    { id: 'bluesky', name: 'Bluesky', limit: 300, url: s => `https://bsky.app/intent/compose?text=${s}`,
      icon: 'M5.202 2.857C7.954 4.922 10.913 9.11 12 11.358c1.087-2.247 4.046-6.436 6.798-8.501C20.783 1.366 24 .213 24 3.883c0 .732-.42 6.156-.667 7.037-.856 3.061-3.978 3.842-6.755 3.37 4.854.826 6.089 3.562 3.422 6.299-5.065 5.196-7.28-1.304-7.847-2.97-.104-.305-.152-.448-.153-.327 0-.121-.05.022-.153.327-.568 1.666-2.782 8.166-7.847 2.97-2.667-2.737-1.432-5.473 3.422-6.3-2.777.473-5.899-.308-6.755-3.369C.42 10.04 0 4.615 0 3.883c0-3.67 3.217-2.517 5.202-1.026' },
    { id: 'mastodon', name: 'Mastodon', limit: 500, url: (s, inst) => `https://${inst}/share?text=${s}`,
      icon: 'M23.268 5.313c-.35-2.578-2.617-4.61-5.304-5.004C17.51.242 15.792 0 11.813 0h-.03c-3.98 0-4.835.242-5.288.309C3.882.692 1.496 2.518.917 5.127.64 6.412.61 7.837.661 9.143c.074 1.874.088 3.745.26 5.611.118 1.24.325 2.47.62 3.68.55 2.237 2.777 4.098 4.96 4.857 2.336.792 4.849.923 7.256.38.265-.061.527-.132.786-.213.585-.184 1.27-.39 1.774-.753a.057.057 0 0 0 .023-.043v-1.809a.052.052 0 0 0-.02-.041.053.053 0 0 0-.046-.01 20.282 20.282 0 0 1-4.709.545c-2.73 0-3.463-1.284-3.674-1.818a5.593 5.593 0 0 1-.319-1.433.053.053 0 0 1 .066-.054c1.517.363 3.072.546 4.632.546.376 0 .75 0 1.125-.01 1.57-.044 3.224-.124 4.768-.422.038-.008.077-.015.11-.024 2.435-.464 4.753-1.92 4.989-5.604.008-.145.03-1.52.03-1.67.002-.512.167-3.63-.024-5.545zm-3.748 9.195h-2.561V8.29c0-1.309-.55-1.976-1.67-1.976-1.23 0-1.846.79-1.846 2.35v3.403h-2.546V8.663c0-1.56-.617-2.35-1.848-2.35-1.112 0-1.668.668-1.67 1.977v6.218H4.822V8.102c0-1.31.337-2.35 1.011-3.12.696-.77 1.608-1.164 2.74-1.164 1.311 0 2.302.5 2.962 1.498l.638 1.06.638-1.06c.66-.999 1.65-1.498 2.96-1.498 1.13 0 2.043.395 2.74 1.164.675.77 1.012 1.81 1.012 3.12z' },
    { id: 'reddit', name: 'Reddit', limit: 40000, url: (s, inst, title) => `https://www.reddit.com/submit?selftext=true&title=${title}&text=${s}`,
      icon: 'M12 0C5.373 0 0 5.373 0 12c0 3.314 1.343 6.314 3.515 8.485l-2.286 2.286C.775 23.225 1.097 24 1.738 24H12c6.627 0 12-5.373 12-12S18.627 0 12 0Zm4.388 3.199c1.104 0 1.999.895 1.999 1.999 0 1.105-.895 2-1.999 2-.946 0-1.739-.657-1.947-1.539v.002c-1.147.162-2.032 1.15-2.032 2.341v.007c1.776.067 3.4.567 4.686 1.363.473-.363 1.064-.58 1.707-.58 1.547 0 2.802 1.254 2.802 2.802 0 1.117-.655 2.081-1.601 2.531-.088 3.256-3.637 5.876-7.997 5.876-4.361 0-7.905-2.617-7.998-5.87-.954-.447-1.614-1.415-1.614-2.538 0-1.548 1.255-2.802 2.803-2.802.645 0 1.239.218 1.712.585 1.275-.79 2.881-1.291 4.64-1.365v-.01c0-1.663 1.263-3.034 2.88-3.207.188-.911.993-1.595 1.959-1.595Zm-8.085 8.376c-.784 0-1.459.78-1.506 1.797-.047 1.016.64 1.429 1.426 1.429.786 0 1.371-.369 1.418-1.385.047-1.017-.553-1.841-1.338-1.841Zm7.406 0c-.786 0-1.385.824-1.338 1.841.047 1.017.634 1.385 1.418 1.385.785 0 1.473-.413 1.426-1.429-.046-1.017-.721-1.797-1.506-1.797Zm-3.703 4.013c-.974 0-1.907.048-2.77.135-.147.015-.241.168-.183.305.483 1.154 1.622 1.964 2.953 1.964 1.33 0 2.47-.81 2.953-1.964.057-.137-.037-.29-.184-.305-.863-.087-1.795-.135-2.769-.135Z' },
    { id: 'threads', name: 'Threads', limit: 500, url: s => `https://www.threads.net/intent/post?text=${s}`,
      icon: 'M18.263 11.097c-.03-3.486-1.92-5.586-5.111-5.586-2.13 0-3.922.963-4.863 2.499l2.062 1.438c.535-.843 1.272-1.543 2.628-1.543 1.528 0 2.318.85 2.544 2.431a15 15 0 0 0-2.236-.173c-4.125 0-6.068 1.867-6.068 4.336s1.943 3.99 4.804 3.99c3.139 0 5.013-2.115 5.781-4.735.798.361 1.348 1.204 1.348 2.47 0 3.387-3.907 5.232-7.22 5.232-4.885 0-8.077-3.207-8.077-8.424 0-6.392 4.223-10.487 9.9-10.487 3.808 0 5.69 1.671 6.97 3.914l2.108-1.475C21.44 2.078 18.331 0 13.663 0 6.227 0 1.168 5.277 1.168 12.934c0 7 4.953 11.066 10.856 11.066 4.878 0 9.809-2.846 9.809-7.716 0-2.545-1.46-4.231-3.569-5.187m-6.33 4.855c-1.077 0-2.026-.512-2.026-1.453 0-1.483 1.822-1.934 3.606-1.934.678 0 1.34.045 1.927.173-.422 1.927-1.671 3.215-3.508 3.214Z' },
    { id: 'linkedin', name: 'LinkedIn', limit: 3000, url: s => `https://www.linkedin.com/feed/?shareActive=true&text=${s}`, mono: 'in' },
  ];

  // ── Options (remembered in this browser) ──
  const DEFAULTS = { mode: 'board', size: 'phone', theme: '', brand: 'large', top: 5, losers: false, meta: true, notes: false, stats: true, title: '', picks: [], card: null, text: 'plain' };
  let opts = { ...DEFAULTS };
  try { Object.assign(opts, JSON.parse(localStorage.getItem('shareOpts') || '{}')); } catch (e) {}
  const save = () => { try { localStorage.setItem('shareOpts', JSON.stringify(opts)); } catch (e) {} };

  const $ = id => document.getElementById(id);
  const ranked = (kept) => models.filter(m => m.approved === kept)
    .sort((a, b) => kept ? scoreOf(b) - scoreOf(a) || a.name.localeCompare(b.name) : scoreOf(a) - scoreOf(b) || a.name.localeCompare(b.name));
  const byId = id => models.find(m => m.id === id);
  const emojiOf = m => m.emoji || categoryIcon(m.category);
  const starText = n => '★'.repeat(n || 0) + '☆'.repeat(5 - (n || 0));
  const makerName = m => (makers.makerOf(m) || {}).name || '';
  const metaOf = m => [makerName(m), m.provider, m.quant, m.size_gb ? m.size_gb.toFixed(1) + ' GB' : ''].filter(Boolean);
  const statusOf = m => m.approved === true ? t('sb.kept') : m.approved === false ? t('sb.dropped') : t('filter.unseen');
  const theme = () => opts.theme || document.documentElement.getAttribute('data-theme') || 'dark';

  function defaultTitle() {
    if (opts.mode === 'board') return t('share.titleBoard');
    if (opts.mode === 'card') return t('share.titleCard'); // the card itself shows the name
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
    const fonts = ['700 40px Orbitron', '900 40px Orbitron', '400 40px Inter', '600 40px Inter', '700 40px Inter'];
    await Promise.all(fonts.map(f => document.fonts.load(f).catch(() => {})));
    const P = PALETTES[theme()];
    const [logo, badge] = await Promise.all([loadImg('logo.svg'), loadImg(P.badge)]);
    // Maker logos for the cards that show one
    const ids = [...new Set(models.filter(makers.showsLogo).map(m => makers.makerOf(m).id))];
    const imgs = await Promise.all(ids.map(id => loadImg(makers.logoURL(makers.byId[id]))));
    makerImgs = Object.fromEntries(ids.map((id, i) => [id, imgs[i]]));
    return { logo, badge };
  }
  let makerImgs = {};
  const makerImg = m => makers.showsLogo(m) ? makerImgs[makers.makerOf(m).id] || null : null;
  // A maker's logo on a white disc, as on the cards in the app
  function logoDisc(c, cx, cy, r, img) {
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
  function wrap(c, text, max, lines) {
    const words = String(text).split(/\s+/).filter(Boolean), out = [];
    let line = '';
    for (let i = 0; i < words.length; i++) {
      const test = line ? line + ' ' + words[i] : words[i];
      if (c.measureText(test).width <= max || !line) { line = test; continue; }
      out.push(line); line = words[i];
      if (out.length === lines - 1) { line = words.slice(i).join(' '); break; }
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

  function drawBackground(c, W, H, P, u) {
    c.fillStyle = P.bg; c.fillRect(0, 0, W, H);
    const g = c.createRadialGradient(W * 0.5, -H * 0.1, 0, W * 0.5, -H * 0.1, Math.max(W, H) * 0.9);
    g.addColorStop(0, P.glow); g.addColorStop(1, 'rgba(0,0,0,0)');
    c.fillStyle = g; c.fillRect(0, 0, W, H);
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
    const foil = c.createLinearGradient(0, 0, W, 0);
    foil.addColorStop(0, '#4cc9f0'); foil.addColorStop(0.5, '#7aa2ff'); foil.addColorStop(1, '#f28fd0');
    c.fillStyle = foil; c.fillRect(0, 0, W, 10 * u);
  }

  // Header: logo, title, subtitle. Returns the y below it.
  function drawHeader(c, W, P, u, pad, img) {
    const y = pad + 10 * u, logo = 96 * u;
    let x = pad;
    if (img.logo) { c.drawImage(img.logo, x, y, logo, logo); x += logo + 26 * u; }
    const max = W - x - pad;
    c.fillStyle = P.text; c.textAlign = 'left'; c.textBaseline = 'alphabetic';
    sized(c, 700, DISPLAY, Math.round(58 * u), title(), max, Math.round(30 * u));
    c.fillText(fit(c, title(), max), x, y + 54 * u);
    c.font = `500 ${Math.round(28 * u)}px ${SANS}`; c.fillStyle = P.dim;
    const date = new Date().toLocaleDateString(i18n.lang(), { year: 'numeric', month: 'long' });
    c.fillText(fit(c, t('share.imgSub', { date }), max), x, y + 94 * u);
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
      c.fillText(fit(c, label, cw - nw - 80 * u), cx + 66 * u + nw, y + h / 2 + 1 * u);
    });
    return y + h + 30 * u;
  }

  // Branding along the bottom. Returns its height (0 when off).
  function brandHeight(u) { return opts.brand === 'large' ? 170 * u : opts.brand === 'small' ? 76 * u : 0; }
  function drawBrand(c, W, H, P, u, pad, img) {
    if (opts.brand === 'off') return;
    c.textBaseline = 'middle';
    if (opts.brand === 'small') {
      const y = H - 46 * u;
      c.font = `500 ${Math.round(24 * u)}px ${SANS}`;
      const txt = `${t('share.madeWith')} · ${REPO}`;
      const tw = c.measureText(txt).width, mh = 26 * u, total = mh * 2 + 14 * u + tw;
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
    c.fillText(fit(c, 'LLM Deckbuilder', max), x, cy - 34 * u - gap);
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
    const cols = sections.length > 1 && box.w > box.h * 1.3 ? 2 : 1;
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
          drawRow(c, x, y, colW, rowH, m, i + 1, win, P, u, beside);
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
    const scoreW = Math.max(c.measureText('100').width, (c.font = ptsFont(k), c.measureText(t('share.pts')).width));
    const text = 18 * k + 2 * tw + tw * 0.12 + 22 * k + 76 * k;
    const right = w - 18 * k - scoreW - 18 * k;
    c.font = `400 ${Math.round(30 * k)}px ${SANS}`;
    const starW = c.measureText('★★★★★').width + 20 * k;
    return { k, th, tw, scoreW, text, right, starW };
  }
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
    if (rowLogo) logoDisc(c, cx - 46 * k, y + h / 2, 27 * k, rowLogo);
    else c.fillText(emojiOf(m), cx - 46 * k, y + h / 2 + 2 * k);
    c.textAlign = 'center'; c.fillStyle = P.dim;
    const sx = x + w - 18 * k - g.scoreW / 2;
    c.font = scoreFont(k); c.fillText(String(scoreOf(m)), sx, y + h / 2 - 8 * k);
    c.font = ptsFont(k); c.fillText(t('share.pts'), sx, y + h / 2 + 17 * k);
    const right = x + g.right, starSize = Math.round(30 * k), starW = g.starW;
    const max = besideStars ? right - starW - cx : right - cx;
    if (besideStars) stars(c, right, y + h / 2, starSize, m.rating, P, 'right');
    const meta = opts.meta ? metaOf(m).join(' · ') : '';
    const twoLines = meta || !besideStars;
    c.textAlign = 'left'; c.fillStyle = P.text; c.font = `700 ${Math.round(34 * k)}px ${SANS}`;
    c.fillText(fit(c, m.name, max), cx, y + h / 2 - (twoLines ? 16 * k : 0));
    if (twoLines) {
      let mx = cx;
      if (!besideStars) mx += stars(c, cx, y + h / 2 + 22 * k, Math.round(24 * k), m.rating, P) + 14 * k;
      if (meta) {
        c.fillStyle = P.dim; c.font = `500 ${Math.round(23 * k)}px ${SANS}`; c.textAlign = 'left';
        c.fillText(fit(c, meta, (besideStars ? right - starW : right) - mx), mx, y + h / 2 + 22 * k); // never under the stars
      }
    }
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
    c.strokeStyle = 'rgba(255,255,255,0.07)'; c.lineWidth = 2 * k;
    for (let d = -artH; d < w; d += 18 * k) { c.beginPath(); c.moveTo(x + d, y + artH); c.lineTo(x + d + artH, y); c.stroke(); }
    c.textAlign = 'center'; c.textBaseline = 'middle';
    c.globalAlpha = 0.22; c.font = `400 ${Math.round(34 * k)}px ${SANS}`; c.fillStyle = '#fff';
    c.fillText(emojiOf(m), x + w - 30 * k, y + artH - 28 * k);
    c.globalAlpha = 1; c.font = `400 ${Math.round(artH * 0.46)}px ${SANS}`;
    const artLogo = makerImg(m);
    if (artLogo) logoDisc(c, x + w / 2, y + artH / 2 + 2 * k, artH * 0.3, artLogo);
    else c.fillText(emojiOf(m), x + w / 2, y + artH / 2 + 4 * k);
    if (m.approved !== null && m.approved !== undefined) {
      const kept = m.approved === true, label = (kept ? '✓ ' : '✕ ') + statusOf(m).toUpperCase();
      c.font = `700 ${Math.round(15 * k)}px ${SANS}`;
      const lw = c.measureText(label).width + 22 * k;
      rr(c, x + 12 * k, y + 12 * k, lw, 30 * k, 15 * k); c.fillStyle = kept ? '#047857' : '#b91c1c'; c.fill();
      c.fillStyle = '#fff'; c.textAlign = 'left'; c.fillText(label, x + 23 * k, y + 28 * k);
    }
    // body
    const bx = x + 18 * k, bw = w - 36 * k;
    let by = y + artH + 30 * k;
    c.textAlign = 'left'; c.textBaseline = 'middle'; c.fillStyle = P.text; c.font = `700 ${Math.round(24 * k)}px ${SANS}`;
    const nameLines = wrap(c, m.name, bw, 2);
    nameLines.forEach(l => { c.fillText(l, bx, by); by += 30 * k; });
    if (opts.meta) {
      c.fillStyle = P.dim; c.font = `500 ${Math.round(16 * k)}px ${SANS}`;
      c.fillText(fit(c, [makerName(m), m.provider || t('card.local')].filter(Boolean).join(' · '), bw), bx, by); by += 30 * k;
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
    stars(c, bx, by, Math.round(24 * k), m.rating, P); by += 34 * k;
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
    rr(c, x, y, w, h, r); c.strokeStyle = P.border; c.lineWidth = 2 * k; c.stroke();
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
    stars(c, x, y + 20 * u, Math.round(44 * u), m.rating, P); y += 80 * u;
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

  // Draw the whole image on `canvas` at full size.
  async function drawImage(canvas) {
    const img = await ready();
    const [W, H] = SIZES[opts.size] || SIZES.phone;
    canvas.width = W; canvas.height = H;
    const c = canvas.getContext('2d');
    const P = PALETTES[theme()], u = Math.min(W, H) / 1080, pad = 64 * u;
    drawBackground(c, W, H, P, u);
    let y = drawHeader(c, W, P, u, pad, img);
    if (opts.stats) y = drawStats(c, pad, y, W - pad * 2, P, u);
    const box = { x: pad, y, w: W - pad * 2, h: H - y - pad - brandHeight(u) };
    if (opts.brand === 'large') box.h -= 10 * u;
    const res = opts.mode === 'board' ? drawBoard(c, box, P, u)
      : opts.mode === 'card' ? drawSingle(c, box, P, u)
      : drawDeck(c, box, P, u, picks());
    drawBrand(c, W, H, P, u, pad, img);
    return res;
  }

  // ── Text ──
  function buildText(format) {
    const md = format === 'markdown', lines = [];
    const head = s => lines.push(md ? `## ${s}` : s);
    const row = (m, place) => {
      const meta = opts.meta ? metaOf(m).join(' · ') : '';
      const name = md ? `**${m.name}**` : m.name;
      return `${place ? place + '. ' : md ? '- ' : '• '}${emojiOf(m)} ${name}${meta ? ' · ' + meta : ''} · ${starText(m.rating)}${m.approved != null ? ' · ' + scoreOf(m) : ''}`;
    };
    const note = m => { if (opts.notes && m.notes) lines.push(md ? `   > ${m.notes}` : `   “${m.notes}”`); };
    lines.push(md ? `# ${title()}` : `${opts.mode === 'board' ? '🏆' : '🃏'} ${title()}`, '');
    if (opts.mode === 'board') {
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
    if (opts.stats) {
      const s = deckStats();
      lines.push('', `${t('sb.kept')} ${s.kept} · ${t('sb.dropped')} ${s.dropped} · ${t('sb.left')} ${s.left}`);
    }
    if (opts.brand !== 'off') lines.push('', md ? `${t('share.madeWith')}: [${REPO}](${REPO_URL})` : `${t('share.madeWith')}: ${REPO_URL}`);
    return lines.join('\n');
  }

  // A short post for social sites: title, the top three, tags, link.
  function postText(limit) {
    const list = opts.mode === 'board' ? ranked(true).slice(0, opts.top) : opts.mode === 'card' ? [cardModel()].filter(Boolean) : picks();
    const tail = [HASHTAGS];
    if (opts.brand !== 'off') tail.push(`${t('share.madeWith')} ${REPO_URL}`);
    for (let n = Math.min(3, list.length); n >= 0; n--) {
      const body = list.slice(0, n).map((m, i) => `${list.length > 1 ? i + 1 + '. ' : ''}${emojiOf(m)} ${m.name} ${'★'.repeat(m.rating || 0)}`.trim());
      const text = [title(), '', ...body, '', ...tail].join('\n');
      if ([...text].length <= limit) return text;
    }
    return [title(), '', ...tail].join('\n').slice(0, limit);
  }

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
    $('shareTitle').value = opts.title || '';
    $('shareTitle').placeholder = defaultTitle();
    $('shareBoardOpts').hidden = opts.mode !== 'board';
    $('shareDeckOpts').hidden = opts.mode !== 'deck';
    $('shareCardOpts').hidden = opts.mode !== 'card';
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
    refresh();
  };
  window.closeShare = function () { $('shareModal').classList.remove('open'); };

  function blob(type) {
    return new Promise(res => $('shareCanvas').toBlob(res, type, 0.92));
  }
  function fileName(ext) {
    const slug = title().toLowerCase().normalize('NFKD').replace(/[^\w]+/g, '-').replace(/^-|-$/g, '').slice(0, 40) || 'deck';
    const [W, H] = SIZES[opts.size];
    return `llm-deckbuilder-${slug}-${W}x${H}.${ext}`;
  }
  function download(b, name) {
    const a = document.createElement('a');
    a.href = URL.createObjectURL(b); a.download = name;
    document.body.appendChild(a); a.click(); a.remove();
    setTimeout(() => URL.revokeObjectURL(a.href), 10000);
  }
  async function copyImage() {
    if (!navigator.clipboard || !window.ClipboardItem) return false;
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
    const copied = await copyImage();
    const url = s.url(encodeURIComponent(postText(s.limit)), instance, encodeURIComponent(title()));
    showToast(t(copied ? 'share.postCopied' : 'share.postSave', { site: s.name }), 4000);
    window.openExternal ? window.openExternal(url) : window.open(url, '_blank', 'noopener');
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
    });
    ['losers', 'meta', 'notes', 'stats'].forEach(k => $('shareOpt-' + k).addEventListener('change', e => set(k, e.target.checked)));
    $('shareTop').addEventListener('change', e => set('top', +e.target.value));
    $('shareCard').addEventListener('change', e => { opts.title = ''; set('card', +e.target.value); });
    let typing;
    $('shareTitle').addEventListener('input', e => { opts.title = e.target.value; save(); clearTimeout(typing); typing = setTimeout(refresh, 150); });
    $('sharePicks').addEventListener('change', e => {
      const boxes = [...$('sharePicks').querySelectorAll('input:checked')];
      if (boxes.length > MAX_PICKS) { e.target.checked = false; showToast(t('share.pickMax', { max: MAX_PICKS })); return; }
      opts.picks = boxes.map(b => +b.value);
      save();
      $('sharePickCount').textContent = t('share.pickCount', { n: boxes.length, max: MAX_PICKS });
      refresh();
    });
    $('sharePosts').innerHTML = SOCIAL.map(s => `<button type="button" class="share-post" data-post="${s.id}" title="${esc(t('share.postTo', { site: s.name }))}" aria-label="${esc(t('share.postTo', { site: s.name }))}">
        ${s.icon ? `<svg viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path d="${s.icon}"/></svg>` : `<span class="share-mono" aria-hidden="true">${s.mono}</span>`}
      </button>`).join('');
    if (navigator.canShare && navigator.canShare({ files: [new File([''], 'x.png', { type: 'image/png' })] })) $('shareNative').hidden = false;
    document.addEventListener('keydown', e => {
      if (e.key === 'Escape' && modal.classList.contains('open')) { e.stopImmediatePropagation(); closeShare(); }
    }, true);
    if (window.i18n) i18n.onChange(() => { if (modal.classList.contains('open')) { syncControls(); refresh(); } });
  }
  document.readyState === 'loading' ? document.addEventListener('DOMContentLoaded', wire) : wire();

  // For tests and the README screenshots
  window.shareDebug = { drawImage, buildText, postText, opts: () => opts, set };
})();
