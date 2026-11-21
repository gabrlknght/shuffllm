// Tells the app a page is still open. Started from its icon (app mode), LLM
// Deckbuilder quits by itself a few minutes after the last page stops
// pinging; otherwise these pings are ignored. Never leaves this machine.
(function () {
  const ping = () => fetch('/api/alive', { cache: 'no-store' }).catch(() => {});
  ping();
  setInterval(ping, 20000);
  document.addEventListener('visibilitychange', () => { if (!document.hidden) ping(); });
})();
