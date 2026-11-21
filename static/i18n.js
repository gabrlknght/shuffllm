// Interface translations. Strings live in i18n/<code>.json (built into the
// app; fetched from it, never from the internet). English is the fallback
// for anything missing. Markup uses data-i18n / data-i18n-html /
// data-i18n-attr; scripts use i18n.t('key', { n: 2, name: 'x' }).
(function () {
  const LANGS = {
    'en': 'English',
    'es': 'Español',
    'fr': 'Français',
    'de': 'Deutsch',
    'pt-BR': 'Português (Brasil)',
    'ja': '日本語',
    'zh-CN': '简体中文',
  };
  // English names, for asking an AI assistant to reply in the user's language
  const ENGLISH_NAMES = { 'en': 'English', 'es': 'Spanish', 'fr': 'French', 'de': 'German', 'pt-BR': 'Brazilian Portuguese', 'ja': 'Japanese', 'zh-CN': 'Simplified Chinese' };

  let lang = 'en', dict = {}, fallback = {};
  const listeners = [];

  function choose() {
    let saved = null;
    try { saved = localStorage.getItem('lang'); } catch (e) {}
    if (saved && LANGS[saved]) return saved;
    for (const want of (navigator.languages || [navigator.language || 'en'])) {
      const w = String(want);
      if (LANGS[w]) return w;
      const base = w.split('-')[0].toLowerCase();
      const hit = Object.keys(LANGS).find(c => c.toLowerCase() === base || c.split('-')[0] === base);
      if (hit) return hit;
    }
    return 'en';
  }

  async function fetchDict(code) {
    try {
      const r = await fetch(`i18n/${code}.json`, { cache: 'no-cache' });
      return r.ok ? await r.json() : {};
    } catch (e) { return {}; }
  }

  function format(s, vars) {
    if (s && typeof s === 'object') { // plural forms: { one, few, many, other }
      const n = vars && typeof vars.n === 'number' ? vars.n : 0;
      let form = 'other';
      try { form = new Intl.PluralRules(lang).select(n); } catch (e) {}
      s = s[form] ?? s.other ?? Object.values(s)[0];
    }
    if (typeof s !== 'string') return '';
    return vars ? s.replace(/\{(\w+)\}/g, (m, k) => (vars[k] !== undefined ? vars[k] : m)) : s;
  }

  function t(key, vars) {
    const s = dict[key] !== undefined ? dict[key] : fallback[key];
    return s === undefined ? key : format(s, vars);
  }

  // Apply translations to marked-up elements.
  //   data-i18n="key"            → textContent
  //   data-i18n-html="key"       → innerHTML (our own dictionaries only)
  //   data-i18n-attr="title:key;placeholder:key;aria-label:key"
  function apply(root) {
    root = root || document;
    root.querySelectorAll('[data-i18n]').forEach(el => { el.textContent = t(el.dataset.i18n); });
    root.querySelectorAll('[data-i18n-html]').forEach(el => { el.innerHTML = t(el.dataset.i18nHtml); });
    root.querySelectorAll('[data-i18n-attr]').forEach(el => {
      el.dataset.i18nAttr.split(';').forEach(pair => {
        const [attr, key] = pair.split(':').map(x => x && x.trim());
        if (!attr || !key) return;
        const text = t(key);
        // the page's tooltip system owns titles once it has adopted them
        if (attr === 'title' && typeof window.setTip === 'function' && (el.dataset.tip !== undefined)) window.setTip(el, text);
        else el.setAttribute(attr, text);
      });
    });
    document.documentElement.lang = lang;
    document.querySelectorAll('select.lang-select').forEach(s => { s.value = lang; });
  }

  async function setLang(code, save = true) {
    if (!LANGS[code]) code = 'en';
    lang = code;
    if (save) { try { localStorage.setItem('lang', code); } catch (e) {} }
    dict = code === 'en' ? fallback : await fetchDict(code);
    apply(document);
    listeners.forEach(fn => { try { fn(lang); } catch (e) { console.error(e); } });
  }

  // Fill every <select class="lang-select"> and wire it up
  function initSelects() {
    document.querySelectorAll('select.lang-select').forEach(sel => {
      if (sel.dataset.ready) return;
      sel.dataset.ready = '1';
      sel.innerHTML = Object.entries(LANGS).map(([c, n]) => `<option value="${c}" lang="${c}">${n}</option>`).join('');
      sel.value = lang;
      sel.addEventListener('change', () => setLang(sel.value));
    });
  }

  const ready = (async () => {
    fallback = await fetchDict('en');
    lang = choose();
    dict = lang === 'en' ? fallback : await fetchDict(lang);
    const go = () => { initSelects(); apply(document); };
    document.readyState === 'loading' ? document.addEventListener('DOMContentLoaded', go) : go();
  })();

  window.i18n = {
    t, apply, setLang, ready, LANGS,
    lang: () => lang,
    englishName: c => ENGLISH_NAMES[c || lang],
    onChange: fn => listeners.push(fn),
    locale: () => lang,
  };
})();
