#!/usr/bin/env python3
"""Flag upstream docs and sources that changed since they were last checked.

    scripts/check-agent-docs.py             compare everything with the saved fingerprints
    scripts/check-agent-docs.py --update    save new fingerprints (after re-checking the entries)
    scripts/check-agent-docs.py --add-new   save fingerprints only for entries not saved yet

Two lists are checked:

  static/agents.json           coding tools: the official pages each tool's
                               cleanup steps came from (whole readable page;
                               for a Discourse forum thread, only its posts)
  scripts/browser-sources.json browser flags and prefs the app window relies
                               on: only the listed 'match' lines of each source
                               file, so unrelated edits don't raise an alarm

A SHA-256 fingerprint of each is compared with scripts/agent-docs.lock.json.
A change doesn't mean the app is wrong; it means someone should re-read that
source and update the entry (or window.go / browsers.go). A browser source
whose listed line is gone is reported as "missing". Standard library only.

Exit status: 0 nothing changed, 1 something changed or failed (details printed,
plus a Markdown report in $GITHUB_STEP_SUMMARY when run in GitHub Actions).
"""
import hashlib, html, json, os, pathlib, re, sys, time, urllib.error, urllib.request

ROOT = pathlib.Path(__file__).resolve().parents[1]
AGENTS = ROOT / "static" / "agents.json"
BROWSERS = ROOT / "scripts" / "browser-sources.json"
LOCK = ROOT / "scripts" / "agent-docs.lock.json"


def source_url(url):
    # GitHub file pages are full of changing page chrome; read the raw file instead
    m = re.match(r"https://github\.com/([^/]+)/([^/]+)/blob/(.+)", url)
    return f"https://raw.githubusercontent.com/{m[1]}/{m[2]}/{m[3]}" if m else url


def readable_text(raw):
    t = re.sub(r"(?is)<(script|style|noscript|svg|nav|header|footer)\b.*?</\1>", " ", raw)
    t = re.sub(r"(?s)<[^>]+>", " ", t)
    t = html.unescape(t)
    return re.sub(r"\s+", " ", t).strip()


RETRY_STATUS = (429, 503)  # rate limited (GitHub sends both when throttling)
RETRY_WAITS = (5, 10, 20)  # seconds, unless the server says how long; 4 attempts in all


def fetch(url):
    req = urllib.request.Request(source_url(url), headers={"User-Agent": "shuffllm-docs-check"})
    for attempt in range(len(RETRY_WAITS) + 1):
        try:
            with urllib.request.urlopen(req, timeout=30) as r:
                return r.read().decode("utf-8", "replace")
        except urllib.error.HTTPError as e:
            if e.code not in RETRY_STATUS or attempt == len(RETRY_WAITS):
                raise
            after = (e.headers or {}).get("Retry-After", "")
            wait = min(int(after), 60) if after.isdigit() else RETRY_WAITS[attempt]
            print(f"  HTTP {e.code} from {req.full_url}, retrying in {wait} s", file=sys.stderr)
            time.sleep(wait)


def matched_lines(body, needles):
    """Each needle's line plus the next one; raises if a needle is gone."""
    lines = body.splitlines()
    picked, missing = [], []
    for n in needles:
        hits = [i for i, l in enumerate(lines) if n in l]
        if not hits:
            missing.append(n)
            continue
        i = hits[0]
        picked.append(" ".join(l.strip() for l in lines[i:i + 2]))
    if missing:
        raise LookupError("missing: " + ", ".join(missing))
    return "\n".join(picked)


def entries():
    """(group, label, url, match-or-None) for every source to check."""
    for tl in json.loads(AGENTS.read_text())["tools"]:
        for url in tl.get("docs", []):
            yield "Coding tool", tl["name"], url, None
    if BROWSERS.exists():
        for src in json.loads(BROWSERS.read_text())["sources"]:
            yield "Browser", src["name"], src["url"], src["match"]


def discourse_posts(url):
    """A Discourse thread's posts only, or None if url isn't a thread.

    The thread page itself carries view counts and related topics that change
    without any new reply, so read the thread's JSON instead."""
    m = re.match(r"(https://[^/]+/t/(?:[^/?#]+/)?\d+)/?$", url)
    if not m:
        return None
    data = json.loads(fetch(m[1] + ".json?print=true"))
    posts = data["post_stream"]["posts"]
    return "\n".join(f"#{p['post_number']} {p['created_at']} {readable_text(p['cooked'])}" for p in posts)


def fingerprint(url, match):
    posts = None if match else discourse_posts(url)
    if posts is not None:
        return hashlib.sha256(posts.encode()).hexdigest()
    body = fetch(url)
    text = matched_lines(body, match) if match else readable_text(body)
    return hashlib.sha256(text.encode()).hexdigest()


def main():
    update, add_new = "--update" in sys.argv, "--add-new" in sys.argv
    lock = json.loads(LOCK.read_text()) if LOCK.exists() else {}
    new_lock, changed, failed = dict(lock), [], []
    for group, label, url, match in entries():
        if add_new and url in lock:
            continue
        try:
            fp = fingerprint(url, match)
        except LookupError as e:  # a watched flag or pref line is gone
            changed.append((group, label, url, str(e)))
            continue
        except Exception as e:  # network, 404, moved page
            failed.append((group, label, url, str(e)))
            continue
        if update or add_new or url not in lock:
            new_lock[url] = fp
        if lock.get(url) != fp:
            changed.append((group, label, url, "new" if url not in lock else "changed"))
    for group, label, url, why in changed:
        print(f"{why:8} {group:<11} {label:<26} {url}")
    for group, label, url, err in failed:
        print(f"FAILED   {group:<11} {label:<26} {url}  ({err})")
    if update or add_new:
        known = {url for _, _, url, _ in entries()}
        new_lock = {u: fp for u, fp in new_lock.items() if u in known}
        LOCK.write_text(json.dumps(new_lock, indent=1, sort_keys=True) + "\n")
        print(f"saved {len(new_lock)} fingerprints to {LOCK.relative_to(ROOT)}")
        return 0
    if os.environ.get("GITHUB_STEP_SUMMARY") and (changed or failed):
        lines = ["## Upstream sources to re-check", "",
                 "These changed (or couldn't be read) since they were last verified.",
                 "- **Coding tool**: re-read the page, update that tool's steps and `verified` date in `static/agents.json`.",
                 "- **Browser**: a flag or pref the app window uses changed or disappeared. Re-check it, update",
                 "  `window.go` / `browsers.go` and the `verified` date in `scripts/browser-sources.json`.",
                 "Then run `scripts/check-agent-docs.py --update` and commit.", ""]
        lines += [f"- {g} **{label}** ({why}): {url}" for g, label, url, why in changed]
        lines += [f"- {g} **{label}** (couldn't read: {err}): {url}" for g, label, url, err in failed]
        with open(os.environ["GITHUB_STEP_SUMMARY"], "a") as f:
            f.write("\n".join(lines) + "\n")
    if not changed and not failed:
        print("all sources unchanged")
    return 1 if (changed or failed) else 0


if __name__ == "__main__":
    sys.exit(main())
