// Loaded by every page. Never talks to anything but this app.
//
// 1. Tells the app a page is still open. Started from its icon (app mode),
//    LLM Deckbuilder quits by itself a few minutes after the last page stops
//    pinging. In the app window, a closing page says "bye", so the app
//    quits right away unless the page comes straight back (a reload).
// 2. In the app window, links to other sites open in your normal browser,
//    where you're signed in, rather than in the window's own blank profile.
//    window.openExternal(url) does the same for scripts (e.g. share links).
// 3. One open connection (/api/events) carries this run's id. If the app
//    stops, the browser reconnects every 2 seconds. When a new run answers,
//    the page reloads into it, and that run reuses this tab instead of
//    opening another.
(function () {
  let inWindow = false, boot = null;
  fetch('/api/version', { cache: 'no-store' }).then(r => r.json()).then(v => { inWindow = !!v.window; }).catch(() => {});
  // Browsers allow only 6 connections per host. A page kept in the
  // back/forward cache would hold its stream open, and a few trips between
  // pages could use them all up and stall loading, so the stream closes
  // when the page is hidden away and reopens when it comes back.
  let events = null;
  const listen = () => {
    if (events) return;
    try {
      events = new EventSource('/api/events');
      events.onmessage = e => {
        if (boot === null) boot = e.data;
        else if (e.data !== boot) location.reload();
      };
    } catch (e) { events = null; }
  };
  listen();
  addEventListener('pagehide', () => { if (events) { events.close(); events = null; } });
  addEventListener('pageshow', e => { if (e.persisted) listen(); });

  const ping = () => fetch('/api/alive', { cache: 'no-store' }).catch(() => {});
  ping();
  setInterval(ping, 20000);
  document.addEventListener('visibilitychange', () => { if (!document.hidden) ping(); });
  addEventListener('pageshow', e => { if (e.persisted) ping(); });
  addEventListener('pagehide', () => { try { navigator.sendBeacon('/api/alive?bye'); } catch (e) {} });

  window.openExternal = function (url) {
    if (!inWindow) { window.open(url, '_blank', 'noopener'); return; }
    fetch('/api/open', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ url }) })
      .then(r => { if (!r.ok) window.open(url, '_blank', 'noopener'); })
      .catch(() => window.open(url, '_blank', 'noopener'));
  };

  document.addEventListener('click', e => {
    if (!inWindow || e.defaultPrevented || e.button !== 0) return;
    const a = e.target.closest && e.target.closest('a[href]');
    if (!a || a.hasAttribute('download')) return;
    let u;
    try { u = new URL(a.href, location.href); } catch (err) { return; }
    if (u.origin === location.origin || u.protocol !== 'https:') return;
    e.preventDefault();
    window.openExternal(u.href);
  }, true);
})();
