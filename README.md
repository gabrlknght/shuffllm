<p align="center">
  <img src="static/logo.svg" width="112" alt="">
</p>

<h1 align="center">LLM Deckbuilder</h1>

<p align="center">
  <b>Swipe, flip and rate your local LLMs like trading cards.</b><br>
  Keep the models that earn a place, drop the ones that don't, then let an AI assistant tidy up the rest.
</p>

<p align="center">
  <a href="LICENSE"><img alt="License: GPL v3" src="https://img.shields.io/badge/license-GPLv3-5b9cff"></a>
  <img alt="Go 1.26+" src="https://img.shields.io/badge/go-1.26%2B-00add8">
  <img alt="Platforms: Linux, macOS, Windows" src="https://img.shields.io/badge/platforms-Linux%20%7C%20macOS%20%7C%20Windows-8a96a8">
  <img alt="Your data stays on your machine" src="https://img.shields.io/badge/data-stays%20on%20your%20machine-34d399">
</p>

<p align="center">
  <img src="docs/screenshots/deck-dark.png" width="860" alt="LLM Deckbuilder in the dark theme: a fanned hand of model cards with keep and drop buttons, a compact scoreboard and a toolbar">
</p>

---

## Why

New benchmarks arrive every week: leaderboards, indices and charts where models trade places by a fraction of a point. They can't tell you which models feel right for the work you do, on the machine you have.

**LLM Deckbuilder takes a simpler, hands-on approach. It gathers the models you already run into a deck of cards, and you judge them the way you'd judge any tool: by using them.** It isn't a benchmark and doesn't try to be: just a light, fun way to find the models you enjoy and the ones that run well on your system.

## A quick tour

<table>
  <tr>
    <td width="50%" valign="top">
      <h3>1 · Import your models</h3>
      <p>One click pulls in everything your tools know about: Ollama, LM Studio, llama.cpp, <code>.gguf</code> files on disk and servers elsewhere on your network.</p>
      <h3>2 · Swipe to judge</h3>
      <p>Drag right to keep, left to drop, or press <kbd>←</kbd>&nbsp;<kbd>→</kbd>. Rate with stars and leave yourself a note. Changed your mind? <kbd>Ctrl</kbd>+<kbd>Z</kbd>.</p>
    </td>
    <td width="50%"><img src="docs/screenshots/swipe-light.png" alt="A card mid-swipe to the right with a green LIKE stamp, in the light theme"></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screenshots/shuffle.gif" alt="Animation: changing the filter gathers the fanned cards into a pile and deals them back out, flipping face-up one by one"></td>
    <td width="50%" valign="top">
      <h3>3 · Shuffle, filter, search</h3>
      <p>Switch between everything, kept, dropped and not yet reviewed: the deck gathers up and deals the new hand. Search names, quants, providers and notes.</p>
      <h3>4 · Browse the whole deck</h3>
      <p>Flow view puts the centred card face-on with the rest angled away; Grid shows every card at once.</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>5 · Clean up your setup</h3>
      <p>When a round is done, <b>✦ Instructions</b> writes a prompt for the AI assistant of your choice that removes the models you dropped: per-model steps, your keepers marked off-limits, and safety rules.</p>
      <h3>6 · Anywhere, either theme</h3>
      <p>Light and dark themes, a flipping card-grid background you can dial up or down, and layouts for desktop, tablet and phone.</p>
    </td>
    <td width="50%"><img src="docs/screenshots/instr-light.png" alt="The cleanup instructions dialog with options and a generated prompt"></td>
  </tr>
</table>

<p align="center"><img src="docs/screenshots/leaderboard-dark.png" width="860" alt="Leaderboard: best winners on the left with gold, silver and bronze place tiles, biggest losers on the right, each with stars and a score"></p>

<table>
  <tr>
    <td width="36%" align="center"><img src="docs/screenshots/mobile.png" alt="The app on a phone in dark and light themes"></td>
    <td width="64%"><img src="docs/screenshots/grid-light.png" alt="Grid view in the light theme with rated model cards"><br><img src="docs/screenshots/flow-dark.png" alt="Flow view in the dark theme: the centred card faces the viewer, the rest of the deck angles away"></td>
  </tr>
</table>

## Contents

- [Features](#features) · [Quick start](#quick-start) · [Importing your models](#importing-your-models) · [Reviewing](#reviewing) · [Cleanup instructions](#cleanup-instructions)
- [Configuration](#configuration) · [Docker](#docker) · [Privacy & security](#privacy--security) · [Accessibility](#accessibility) · [API](#api) · [Development](#development) · [License](#license)

## Features

| | Feature | What it does |
|---|---|---|
| <img src="static/favicon.svg" width="20" alt=""> | **Deck** | A fanned hand of cards. Drag, swipe or press <kbd>←</kbd>/<kbd>→</kbd> to drop or keep the top card; click any fanned card to bring it to the top. |
| 🌀 | **Flow** | Browse the whole deck with the centred card facing you, by drag, arrow keys, <kbd>Shift</kbd>+scroll or a scrubber. |
| 📋 | **Grid** | Every card at once; a size slider packs more or fewer per row. |
| ⟳ | **Import** | Builds cards from Ollama, LM Studio, llama.cpp, OpenAI-compatible servers and `.gguf` files, de-duplicated by name, alias and file. |
| ⚙ | **Sources** | Save model servers on other machines (with API keys), test them, or scan your local network to find them. |
| ✦ | **Cleanup instructions** | Turns your verdicts into a prompt that tells an AI assistant how to remove the models you dropped, safely. |
| ↶ ↷ | **Undo / redo** | Step back and forth through keeps, drops, edits, deletes and added cards. |
| 🏆 | **Leaderboard** | Your top 10 winners and bottom 10 losers, ranked from your keeps, drops and star ratings, on split-flap tiles. |
| 🔢 | **Scoreboard** | Split-flap counters for kept, to review and dropped. |
| 🔍 | **Search & filters** | Search names, quants, providers and notes; filter by kept, dropped or not yet reviewed. |
| 🌐 | **7 languages** | English, Español, Français, Deutsch, Português (Brasil), 日本語 and 简体中文: picked from your browser, switchable from the header or footer. |
| 🌗 | **Light & dark** | Cross-fading themes and an animated card-grid background whose strength you set with a dial. |
| 📱 | **Responsive** | Desktop, tablet and phone, in portrait and landscape. |
| ♿ | **Accessible** | Keyboard operable, screen-reader labelled, WCAG 2.2 AA contrast. |
| 🔒 | **Local-first** | A single binary and a single SQLite file. No accounts, no telemetry, no outside requests. |

## Quick start

| Method | Steps |
|---|---|
| **Download** (easiest) | Get the archive for your OS from [Releases](https://github.com/gabrlknght/llm-deckbuilder/releases), extract it and run `llm-deckbuilder`. Your browser opens to the app. macOS and Windows ask for a [one-time approval](#download). |
| **Docker** | `docker compose up --build -d`, then open <http://localhost:9876> |
| **From source** | `go run .` (Go 1.26+, no C compiler needed) |

### Download

Get the archive for your system from [Releases](https://github.com/gabrlknght/llm-deckbuilder/releases):

| System | Archive |
|---|---|
| Linux (x86-64 / ARM64) | `llm-deckbuilder-<version>-linux-amd64.tar.gz` / `-linux-arm64.tar.gz` |
| macOS (Apple silicon / Intel) | `llm-deckbuilder-<version>-darwin-arm64.tar.gz` / `-darwin-amd64.tar.gz` |
| Windows (x86-64 / ARM64) | `llm-deckbuilder-<version>-windows-amd64.zip` / `-windows-arm64.zip` |

Each archive holds one folder with the program and this README. Run it and your browser opens to the app. Launching it again just reopens your browser.

- **From a terminal** it runs until you press <kbd>Ctrl</kbd>+<kbd>C</kbd>.
- **From its icon** (the Mac app, or the Linux app-menu entry) there's no terminal, so it quits by itself a few minutes after you close its last browser tab.

<details open>
<summary><b>🐧 Linux</b></summary>

```bash
tar -xzf llm-deckbuilder-v1.0.0-linux-amd64.tar.gz
./llm-deckbuilder-v1.0.0-linux-amd64/llm-deckbuilder
```
**Add it to your app menu** (with its icon) by running it once with `--install`:
```bash
./llm-deckbuilder-v1.0.0-linux-amd64/llm-deckbuilder --install
```
This copies the program to `~/.local/bin` and adds a launcher. No `sudo` needed. `llm-deckbuilder --uninstall` removes both and keeps your cards.
</details>

<details open>
<summary><b>🍎 macOS</b> — one-time approval</summary>

Double-click the archive, then drag **LLM Deckbuilder** (the app with the LLM card icon) into **Applications**. Opening it starts the app in the background and opens your browser. It has no Dock icon and quits by itself a few minutes after you close its last tab. The `llm-deckbuilder` file next to it is a shortcut to the same program for use in Terminal.

The builds aren't signed with an Apple Developer ID yet, so macOS blocks the first launch ("Apple could not verify…"). Approve it once, either way:

**System Settings:** open the app once and dismiss the warning. Then go to **System Settings → Privacy & Security**, scroll to **Security**, click **Open Anyway** next to LLM Deckbuilder, confirm, and open it again.

**Terminal:** clear the download flag, then open it:
```bash
xattr -dr com.apple.quarantine "/Applications/LLM Deckbuilder.app"
open "/Applications/LLM Deckbuilder.app"
```

Control-click → **Open** no longer works for unsigned apps on macOS 15. Intel Macs use the `darwin-amd64` archive the same way.
</details>

<details open>
<summary><b>🪟 Windows</b> — SmartScreen</summary>

Right-click the zip → **Extract All**, then double-click `llm-deckbuilder.exe` (it has the LLM card icon). A console window shows it's running; close that window to quit. The build isn't code-signed yet, so the first launch shows **"Windows protected your PC"**: click **More info → Run anyway**.

The app only listens on `127.0.0.1`, so Windows Firewall won't ask unless you set `HOST=0.0.0.0`.
</details>

<details>
<summary><b>Verify your download</b></summary>

Each release has a `SHA256SUMS` file. In the folder with your download:

| System | Command |
|---|---|
| Linux | `sha256sum -c SHA256SUMS --ignore-missing` |
| macOS | `shasum -a 256 -c SHA256SUMS --ignore-missing` |
| Windows (PowerShell) | `(Get-FileHash .\llm-deckbuilder-v1.0.0-windows-amd64.zip).Hash` and compare with the line in `SHA256SUMS` |
</details>

### Where your deck is stored

| OS | Location |
|---|---|
| Linux | `~/.local/share/llm-deckbuilder/models.db` |
| macOS | `~/Library/Application Support/llm-deckbuilder/models.db` |
| Windows | `%AppData%\llm-deckbuilder\models.db` |
| Docker | the `llm-reviewer_model-data` volume (`/data/models.db`) |

Override with `DB_DIR`. To start fresh, delete that folder.

## Importing your models

Click **⟳ Import** to create cards for every model your tools know about. It runs automatically the first time, when your deck is empty. Import only **adds** missing cards: ratings, notes and edits are never touched, and the same model found by two tools gets one card.

| Source | Found | Card details |
|---|---|---|
| **Ollama** | automatically, `localhost:11434` | quant, size, parameters, family |
| **LM Studio** | automatically, `localhost:1234` | quant, context, architecture, vision |
| **llama.cpp router** (`models.ini`) | automatically if `~/models.ini` exists | quant, size, context, MTP, vision |
| **`.gguf` files** | `~/models`, LM Studio, Hugging Face cache, llama.cpp cache, Jan, GPT4All, plus `MODEL_DIRS` | name, quant, size, parameters, architecture, context, vision, read from the file header (never the weights) |
| **Saved servers** | ⚙ Sources | llama.cpp, Ollama, LM Studio or any OpenAI-compatible server, on this or another machine |
| **OpenAI-compatible** (vLLM, LocalAI, Jan, KoboldCpp…) | `OPENAI_ENDPOINTS` | name and quant; llama-server adds size, context and vision |

<details>
<summary><b>How duplicates are avoided</b></summary>

- Cards are matched by import source, by resolved file path, and by name or alias (case-insensitive).
- llama-server's aliases and launch arguments link its models to `models.ini` entries and files on disk; models it loads by Hugging Face repo name are matched to the cached file.
- Two quants of the same model become two cards, e.g. `Qwen3.8 Flash Next (UD-IQ4_XS)`.
- Paths from servers on other machines are qualified with their host, since the same path on two machines is two different files.
- Deleting an imported card hides it from future imports. **Shift+click** Import to bring deleted cards back.
</details>

### Servers on other machines

Open **⚙ Sources** to add a llama.cpp rig, an Ollama box or any OpenAI-compatible server elsewhere on your network:

1. Enter its address (`192.168.1.20:8080`) and an API key if it needs one. The type is detected automatically.
2. **Test** shows what it finds, e.g. "✓ llama.cpp · 14 models" or "🔑 needs an API key".
3. **Save & import**. Saved servers are included in every Import.

Or click **📡 Scan my network**: it checks the usual model-server ports (11434, 1234, 8080, 8000, 5001, 1337) on your own private /24 network, confirms what answers, and lists hostnames, types and model counts. It runs only when you click, and only on private address ranges.

> [!NOTE]
> A server must listen on `0.0.0.0` (not `127.0.0.1`) to be reachable from other machines. API keys are stored in the app's database and never returned by its API. Files on other machines can't be measured, so those cards show no size.

## Reviewing

| View | Best for |
|---|---|
| <img src="static/favicon.svg" width="18" alt="" align="top"> **Deck** | Working through new models one at a time |
| 🌀 **Flow** | Browsing everything and reviewing in place (✕ and ✓ move to the next card) |
| 📋 **Grid** | An overview, comparing ratings, editing |
| 🏆 **Leaderboard** | Seeing your best and worst at a glance |

**How the leaderboard ranks:** a keep is worth 50 points, plus 10 per star, so kept models score 50–100 and dropped ones 0–50. Best winners are your kept models, highest first; biggest losers are your dropped models, lowest first (up to 10 each, ties alphabetical). Models you haven't reviewed aren't ranked, and the board follows your search.

Click or tap a card for its details: name, provider, category, emoji, quant, size, a 1–5 star rating and notes. Cards can be deleted from the same dialog.

### Keyboard shortcuts

| Keys | Action |
|---|---|
| <kbd>←</kbd> / <kbd>→</kbd> | Deck: drop / keep the top card · Flow: previous / next card |
| <kbd>Home</kbd> / <kbd>End</kbd> · <kbd>PgUp</kbd> / <kbd>PgDn</kbd> | Flow: first / last card · back / forward 5 |
| <kbd>Enter</kbd> | Open the focused or centred card |
| <kbd>Ctrl</kbd>+<kbd>Z</kbd> | Undo |
| <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Z</kbd> · <kbd>Ctrl</kbd>+<kbd>Y</kbd> | Redo |
| <kbd>/</kbd> | Search |
| <kbd>Esc</kbd> | Close a tooltip or dialog, or clear the search |

On macOS, <kbd>⌘</kbd> works in place of <kbd>Ctrl</kbd>. Shortcuts never fire while you're typing.

## Cleanup instructions

After a round of reviewing, **✦ Instructions** glows. It writes a prompt for the AI assistant of your choice (an agent with shell access, or a chat assistant that gives you steps to run) that removes the models you dropped:

| Part of the prompt | What it covers |
|---|---|
| **Per-model steps** | From where each card came from: the `models.ini` section to delete (and llama-server to reload), `ollama rm`, LM Studio, the Hugging Face cache repo, every part of a split `.gguf`, commands to run on another machine, or "find it first" for cards added by hand |
| **Keep list** | Your kept models, marked off-limits, with a guard for the same file appearing under two names |
| **Safety rules** | Check before changing anything, confirm each change, back up configs, no `sudo`, finish with a summary and the space freed |
| **Options** | Delete files or only unregister them; agent or step-by-step; include or leave out the keep list |

Copy it, or download it as Markdown. The prompt is built in your browser and goes nowhere unless you paste it somewhere.

## Languages

The interface is available in **English, Español, Français, Deutsch, Português (Brasil), 日本語 and 简体中文**. It follows your browser's language the first time; switch any time with **🌐** in the header or the menu next to the version in the footer, and your choice is remembered.

- Model names, notes and messages from model servers aren't translated.
- **Privacy & terms** stays in English so its legal wording is exact; other languages show a short note saying so.
- The cleanup prompt is written in English, which AI assistants follow most reliably, with an option to ask the assistant to reply in your language.
- Translations live in `static/i18n/<code>.json`. Improvements from native speakers are very welcome: copy `en.json`, translate the values (keep `{placeholders}` and HTML tags), and open a pull request.

## Configuration

Everything works without configuration. These settings are environment variables:

| Variable | Default | Purpose |
|---|---|---|
| `PORT` | `9876` | Port to listen on |
| `HOST` | `127.0.0.1` | Address to listen on. `0.0.0.0` exposes the app to your network, and it has no login |
| `DB_DIR` | per-OS data folder | Where the database lives |
| `NO_BROWSER` | — | Set to `1` to skip opening a browser |
| `OLLAMA_URL` | `http://localhost:11434` | Ollama address, or `off` |
| `LMSTUDIO_URL` | `http://localhost:1234` | LM Studio address, or `off` |
| `OPENAI_ENDPOINTS` | — | Extra servers: `label\|url[\|apikey]`, comma-separated |
| `SEED_INI` | `~/models.ini` | llama.cpp router preset to import |
| `MODEL_DIRS` | — | Extra folders to scan for `.gguf` files (`:`-separated; `;` on Windows) |
| `GGUF_SCAN` | on | `off` disables the folder scan |
| `HF_HUB_CACHE`, `HF_HOME`, `LLAMA_CACHE` | standard locations | Hugging Face and llama.cpp cache folders |
| `SCAN_SUBNETS` | your /24 | Networks to scan (private, `/22` or smaller); required in Docker |
| `SCAN_PORTS` | `11434,1234,8080,8000,5001,1337` | Ports the network scan tries |
| `ALLOWED_HOSTS` | — | Extra host names you use to reach the app (comma-separated). IP addresses, `localhost`, single-word names and `.lan` / `.local` / `.home.arpa` / `.internal` names are always accepted |

| Flag | Purpose |
|---|---|
| `--no-browser` | Don't open a browser window |
| `--version` | Print the version |
| `--help` | List flags and settings |

## Docker

```bash
docker compose up --build -d     # start in the background
docker compose logs -f           # follow the logs
docker compose down              # stop (your deck is kept; never add -v)
```

| Variable | Default | Purpose |
|---|---|---|
| `REVIEWER_PORT` | `9876` | Port on your machine |
| `REVIEWER_BIND` | `127.0.0.1` | Set `0.0.0.0` to reach it from other devices |

Put these in a `.env` file next to `docker-compose.yml` (see `.env.example`).

<details>
<summary><b>Reading model files and <code>models.ini</code> from Docker</b></summary>

Copy `docker-compose.override.example.yml` to `docker-compose.override.yml` and adjust the mounts. It mounts `~/models.ini` and `~/models` read-only at the same paths and sets `MODEL_DIRS`.

On Linux, Ollama and LM Studio listen on `127.0.0.1` by default, which containers can't reach. Start Ollama with `OLLAMA_HOST=0.0.0.0` (LM Studio: enable **Serve on Local Network**), add them as saved servers, or use the native binary, which reaches `localhost` directly.
</details>

## Privacy & security

- Runs on your computer and listens on `127.0.0.1` only, unless you change `HOST`.
- Your deck stays in one local SQLite file. No accounts, no telemetry, no update checks, no analytics.
- No outside requests: fonts and everything else are built in. The only network traffic is to model servers you configure or choose to scan.
- Import reads `.gguf` headers and sizes only, and never modifies, moves or uploads model files.
- API keys are never returned by the API. They are stored as plain text in the database, which is readable only by your user account.
- Other websites can't drive the app: requests from another site are refused, request bodies must be JSON, and requests addressed to unknown domains (DNS rebinding) are rejected.
- Every page is served with a strict Content-Security-Policy, and the app can't be embedded in other sites.

The app's **Privacy & terms** page has the details.

## Accessibility

Built to WCAG 2.2 AA:

- Fully keyboard operable with visible focus, including cards, the star rating, the background dial and every dialog.
- Accessible tooltips on every control: they appear on hover and keyboard focus, stay while hovered and close with <kbd>Esc</kbd>.
- Labelled controls, linked form labels, live notifications, and dialogs that manage focus.
- AA contrast in both themes; `prefers-reduced-motion` turns off flips, deals and the background animation.

Found something that doesn't work with your assistive technology? Please open an issue.

## API

The app is a small JSON API on `http://localhost:9876/api`.

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/models` | All cards |
| `POST` | `/api/models` | Add a card |
| `GET` · `PUT` · `DELETE` | `/api/models/:id` | Get, update or delete a card (deleted imports stay hidden from Import) |
| `POST` | `/api/models/restore` | Re-create a deleted card exactly (used by undo) |
| `POST` | `/api/seed` | Import from every source; `?restore=1` also brings back deleted imports |
| `GET` · `POST` | `/api/sources` | List saved servers (keys never returned) · add one |
| `PUT` · `DELETE` | `/api/sources/:id` | Update or remove a saved server |
| `POST` | `/api/sources/test` | Probe an address: type, model count, needs a key |
| `POST` | `/api/sources/scan` | Scan the local network for model servers |
| `GET` | `/api/stats` | Kept, dropped and unreviewed counts |
| `GET` | `/api/version` | App name and version |

## Development

```bash
go run .              # run from source at http://localhost:9876
go test ./...         # unit tests
make build            # local binary
make release          # all six platforms into dist/ (archives + SHA256SUMS)
make icons            # redo the app icons after editing static/icon.svg (needs Inkscape + Pillow)
```

| Path | What's there |
|---|---|
| `main.go` | Server, storage, card API, startup |
| `seed.go` · `importers.go` · `gguf.go` | Import engine, HTTP sources, `.gguf` header parser and folder scan |
| `sources.go` · `scan.go` | Saved servers and network scan |
| `launcher.go` · `appmode.go` · `install.go` | Browser launch, single-instance handling, quitting when started from an icon, Linux `--install` |
| `static/` | The interface, built into the binary: `index.html`, `bg-cards.js`, `i18n.js` + `i18n/` (translations), About and Privacy pages, fonts, badges, logo and icons (`icon.svg`, `favicon.svg`) |
| `assets/` | App icons for each system (`icons/`, made by `icons/generate.py`) and the macOS `Info.plist` |
| `docs/screenshots/` | Images used in this README |
| `.github/workflows/release.yml` | Checks on every platform, then the release |
| `scripts/` | `smoke.sh` (run a release archive end to end), `check-arch.py` (archive checks), `winres.py` (Windows icon and version details) |
| `DATA-SAFETY.md` | Rules for changing storage paths without losing anyone's deck |

### Testing a build

```bash
make release VERSION=v1.0.0-rc1     # build all six archives
make smoke VERSION=v1.0.0-rc1       # run this machine's archive through the smoke test
python3 scripts/check-arch.py dist  # OS, CPU, executable bit, Mac .app contents, Windows icon
```

`scripts/smoke.sh <archive>` unpacks a release archive the way a user would, then checks the program runs (`--version`), starts the server, serves the page, fonts and translations, sends its security headers, adds a card through the API, refuses a cross-site write, and runs an import.

### Releasing

Push a version tag. Nothing is published unless every check passes:

| Check | Where |
|---|---|
| `go vet`, unit tests, `govulncheck` (known vulnerabilities) | Linux |
| Every archive: right OS and CPU, executable bit kept, Windows icon and version details | Linux |
| Mac archives built here so `LLM Deckbuilder.app` is signed as a whole; signature verified | macOS |
| Windows reads the `.exe`'s version details and icon | Windows |
| Smoke test of the real archive | Linux x86-64 · Linux ARM64 (emulated) · macOS Apple silicon · macOS Intel (Rosetta 2) · Windows x86-64 |

```bash
git tag v1.0.0 && git push origin v1.0.0     # a hyphenated tag (v1.1.0-rc1) is marked as a pre-release
```

The same checks run on pull requests and from **Actions → Release → Run workflow** (leave the tag empty to test without publishing).

## License

LLM Deckbuilder is free software, released under the [GNU General Public License v3.0](LICENSE) (`GPL-3.0-only`).

| You can | If you distribute it or a modified version, you must |
|---|---|
| Use it for any purpose | Keep the copyright and license notices |
| Study and change the code | Provide the source code |
| Share copies | License your changes under GPLv3 too |

It comes with no warranty. The Harbinger Industries name and logo aren't covered by the license. The bundled Inter and Orbitron fonts are licensed separately under the SIL Open Font License 1.1 (`static/fonts/`).

---

<p align="center">
  <a href="https://harbinger-industries.net"><img src="static/badges/made-by-harbinger-black.svg" height="40" alt="Made by Harbinger"></a><br>
  <sub>© 2026 Harbinger Industries · Licensed under GPLv3</sub>
</p>
