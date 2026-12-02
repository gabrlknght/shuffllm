// ── Sound effects ──
// Short sounds for keeping, dropping, adding and deleting cards. Played
// through Web Audio so they start instantly and can overlap. The files are
// built into the app (static/sounds); credits are on the About page.
// The speaker button in the header mutes them, remembered in this browser.
(function () {
  const FILES = {
    like: 'sounds/miraclei-sample_confirm_success04_kofi_by_miraclei-360152.mp3',
    nope: 'sounds/miraclei-sample_error_fail03_kofi_by_miraclei-360130.mp3',
    add: 'sounds/dragon-studio-new-notification-3-398649.mp3',
    trash: 'sounds/denielcz-bamboo-whoosh-429156.mp3',
  };
  const VOLUME = { like: 0.5, nope: 0.45, add: 0.5, trash: 0.4 };
  let ctx = null, buffers = {}, on = true;
  try { on = localStorage.getItem('sound') !== 'off'; } catch (e) {}

  // Browsers only allow audio after the person interacts with the page.
  function unlock() {
    if (ctx) { if (ctx.state === 'suspended') ctx.resume(); return; }
    const AC = window.AudioContext || window.webkitAudioContext;
    if (!AC) return;
    ctx = new AC();
    for (const [name, url] of Object.entries(FILES)) {
      fetch(url).then(r => r.arrayBuffer()).then(b => ctx.decodeAudioData(b)).then(buf => { buffers[name] = buf; }).catch(() => {});
    }
  }
  ['pointerdown', 'keydown', 'touchstart'].forEach(ev => addEventListener(ev, unlock, { capture: true, passive: true }));

  function play(name) {
    if (!on || !ctx || !buffers[name]) return;
    if (ctx.state === 'suspended') ctx.resume();
    const src = ctx.createBufferSource(), gain = ctx.createGain();
    src.buffer = buffers[name];
    gain.gain.value = VOLUME[name] || 0.5;
    src.connect(gain).connect(ctx.destination);
    src.start();
  }

  function sync() {
    const btn = document.getElementById('soundBtn');
    if (!btn) return;
    btn.setAttribute('aria-pressed', String(on));
    btn.classList.toggle('muted', !on);
    const label = window.i18n ? i18n.t(on ? 'sound.mute' : 'sound.unmute') : (on ? 'Mute sounds' : 'Turn sounds on');
    btn.setAttribute('aria-label', label);
    if (typeof window.setTip === 'function') window.setTip(btn, label); else btn.title = label;
  }

  function toggle() {
    on = !on;
    try { localStorage.setItem('sound', on ? 'on' : 'off'); } catch (e) {}
    sync();
    if (on) { unlock(); setTimeout(() => play('like'), 60); }
  }

  // A card moving on the Tiers view: two soft notes, rising or falling.
  // Made on the spot (no file), so it starts with no delay.
  function tone(dir) {
    if (!on || !ctx) return;
    if (ctx.state === 'suspended') ctx.resume();
    const notes = dir === 'up' ? [523.25, 783.99] : [587.33, 392.0], t0 = ctx.currentTime;
    notes.forEach((f, i) => {
      const osc = ctx.createOscillator(), gain = ctx.createGain(), at = t0 + i * 0.075;
      osc.type = 'triangle';
      osc.frequency.setValueAtTime(f, at);
      gain.gain.setValueAtTime(0.0001, at);
      gain.gain.exponentialRampToValueAtTime(0.12, at + 0.015);
      gain.gain.exponentialRampToValueAtTime(0.0001, at + 0.16);
      osc.connect(gain).connect(ctx.destination);
      osc.start(at); osc.stop(at + 0.18);
    });
  }

  window.sfx = { play, tone, toggle, enabled: () => on };
  document.readyState === 'loading' ? document.addEventListener('DOMContentLoaded', sync) : sync();
  // Again once the translations are in (sync above may run first), and on each change
  if (window.i18n) { i18n.ready.then(sync); i18n.onChange(sync); }
})();
