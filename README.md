<p align="center">
  <img src="static/logo.svg" width="112" alt="">
</p>

<h1 align="center">LLM Deckbuilder</h1>

<p align="center">
  <b>Swipe, flip and rate your LLMs like trading cards.</b><br>
  Keep the models that earn a place, drop the rest, then have an AI assistant clean them up.
</p>

<p align="center">
  <a href="LICENSE"><img alt="License: GPL v3" src="https://img.shields.io/badge/license-GPLv3-5b9cff"></a>
  <img alt="Go 1.26+" src="https://img.shields.io/badge/go-1.26%2B-00add8">
  <img alt="Platforms: Linux, macOS, Windows" src="https://img.shields.io/badge/platforms-Linux%20%7C%20macOS%20%7C%20Windows-8a96a8">
  <img alt="Your data stays on your machine" src="https://img.shields.io/badge/data-stays%20on%20your%20machine-34d399">
</p>

<p align="center">
  <a href="https://ko-fi.com/Z8P22B24DK"><img src="https://ko-fi.com/img/githubbutton_sm.svg" alt="Support LLM Deckbuilder on Ko-fi"></a>
</p>

<p align="center">
  <img src="docs/screenshots/deck-dark.png" width="860" alt="LLM Deckbuilder in the dark theme: a fanned hand of model cards with keep and drop buttons, a compact scoreboard and a toolbar">
</p>

---

## Why

Benchmarks rank models by fractions of a point. They can't tell you which ones suit your work on your hardware.

**LLM Deckbuilder takes a simpler, hands-on approach. It turns the models you already have into a deck of cards, and you judge them by using them.** It isn't a benchmark. It's a quick way to find the models you like and the ones your machine runs well.

## A quick tour

<table>
  <tr>
    <td width="50%" valign="top">
      <h3>Import your models</h3>
      <p>One click finds them in Ollama, LM Studio, llama.cpp, <code>.gguf</code> files on disk, and servers on other machines.</p>
      <h3>Swipe to judge</h3>
      <p>Drag right to keep, left to drop, or press <kbd>←</kbd>&nbsp;<kbd>→</kbd>. Add stars and a note. <kbd>Ctrl</kbd>+<kbd>Z</kbd> undoes.</p>
    </td>
    <td width="50%"><img src="docs/screenshots/swipe-light.png" alt="A card mid-swipe to the right with a green LIKE stamp, in the light theme"></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screenshots/shuffle.gif" alt="Animation: changing the filter gathers the fanned cards into a pile and deals them back out, flipping face-up one by one"></td>
    <td width="50%" valign="top">
      <h3>Filter and search</h3>
      <p>Show all, kept, dropped or unseen cards, and the deck reshuffles. Search covers names, quants, providers and notes.</p>
      <h3>Browse the whole deck</h3>
      <p>Flow scrolls through every card. Grid shows them all at once.</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>Clean up</h3>
      <p><b>✦ Instructions</b> writes a prompt for your AI assistant that removes the models you dropped, from your model servers and your coding tools, and leaves your keepers alone.</p>
      <h3>Light or dark, any screen</h3>
      <p>Both themes work on desktop, tablet and phone.</p>
    </td>
    <td width="50%"><img src="docs/screenshots/instr-light.png" alt="The cleanup instructions dialog with options, coding tools to clean up, and a generated prompt"></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screenshots/flip.gif" alt="Animation: a card lifts out of the deck, turns over to show its back, and grows into the edit form, then turns back into the deck"></td>
    <td width="50%" valign="top">
      <h3>Flip a card to edit it</h3>
      <p>Double-click a card and it turns over. Its back is the edit form: status, capabilities, maker, emoji, rating and notes, and the card's battle record.</p>
      <h3>See what each model can do</h3>
      <p>Icons for vision, thinking, coding and reasoning sit under the quant. Import fills them in, and you can change them.</p>
    </td>
  </tr>
</table>

<p align="center"><img src="docs/screenshots/leaderboard-dark.png" width="860" alt="Leaderboard: best winners on the left with gold, silver and bronze place tiles, biggest losers on the right, each with stars and a score"></p>

### Stats and battle records

**📊 Stats** shows your deck by maker: Qwen, Gemma, Llama, Mistral, DeepSeek, Liquid AI and 19 more, recognised from each model's name and shown as the card's art. It also charts what you added, kept and dropped each week, lists the models you changed your mind on most, and shows recent activity. Every card keeps a **battle record** on its back: when it was added, kept, dropped and re-rated. A swipe you undo straight away doesn't count.

### Share what you found

**⤴ Share** turns your leaderboard, a hand-picked deck or a single card into an image for a phone, a square post or a desktop, or into a plain-text or Markdown list. Post it straight to X, Bluesky, Mastodon, Reddit, Threads or LinkedIn.

<p align="center"><img src="docs/screenshots/share-dark.png" width="860" alt="The Share dialog: options for what to share, size, theme and branding on the left, a live preview of a phone-sized leaderboard image on the right, with save, copy and post buttons"></p>

<table>
  <tr>
    <td width="28%" align="center"><img src="docs/screenshots/share-board-phone.png" alt="A phone-sized share image: the leaderboard with best winners and biggest losers, deck totals and LLM Deckbuilder branding"><br><sub>Phone · leaderboard</sub></td>
    <td width="36%" align="center"><img src="docs/screenshots/share-deck-square.png" alt="A square share image: six kept models laid out as trading cards in the light theme"><br><sub>Square · deck</sub></td>
    <td width="36%" align="center"><img src="docs/screenshots/share-card-desktop.png" alt="A desktop-sized share image: one card with its rank, score, details and note beside it"><br><sub>Desktop · one card</sub></td>
  </tr>
</table>

### Help is always one key away

Press <kbd>?</kbd> any time for Help: every feature, the keyboard shortcuts and fixes for common problems. A short tour walks through the toolbar on your first visit, and Help can start it again.

<table>
  <tr>
    <td width="50%"><img src="docs/screenshots/help-dark.png" alt="The Help dialog in the dark theme, with sections for the flow, reviewing, cards, importing, cleanup instructions and sharing"></td>
    <td width="50%"><img src="docs/screenshots/tour-light.png" alt="The quick tour in the light theme: the Share button is spotlighted and a card explains what it does"></td>
  </tr>
</table>

### Open it from any device

Run it as a service on a homelab box and open it from your laptop or phone. Other devices sign in once with an access key. See [Run it on your network](#run-it-on-your-network).

<p align="center"><img src="docs/screenshots/signin-light.png" width="560" alt="The sign-in page other devices see: enter the access key to open the deck"></p>

<table>
  <tr>
    <td width="36%" align="center"><img src="docs/screenshots/mobile.png" alt="The app on a phone in dark and light themes"></td>
    <td width="64%"><img src="docs/screenshots/grid-light.png" alt="Grid view in the light theme with rated model cards"><br><img src="docs/screenshots/flow-dark.png" alt="Flow view in the dark theme: the centred card faces the viewer, the rest of the deck angles away"></td>
  </tr>
</table>

## Get it

> [!IMPORTANT]
> LLM Deckbuilder is free, open-source software, provided as is, without warranty of any kind. You download and use it at your own risk: its author, Avik Nandy, and Harbinger Industries are not liable for any damage or loss that results. The GPLv3 license has the full terms.

| Method | Steps |
|---|---|
| **Download** | Get your system's archive from [Releases](https://github.com/gabrlknght/llm-deckbuilder/releases), extract it and run it. It opens in its own window. |
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/docker-dark.svg"><img src="docs/icons/docker-white.svg" width="16" height="16" alt="" align="top"></picture> **Docker** | `docker compose up --build -d`, then open <http://localhost:9876> |
| **From source** | `go run .` (Go 1.26+, no C compiler needed) |

| System | Archive |
|---|---|
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/linux-dark.svg"><img src="docs/icons/linux-white.svg" width="16" height="16" alt="" align="top"></picture> Linux (x86-64 / ARM64) | `llm-deckbuilder-<version>-linux-amd64.tar.gz` / `-linux-arm64.tar.gz` |
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/apple-dark.svg"><img src="docs/icons/apple-white.svg" width="16" height="16" alt="" align="top"></picture> macOS (Apple silicon / Intel) | `llm-deckbuilder-<version>-darwin-arm64.tar.gz` / `-darwin-amd64.tar.gz` |
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/windows-dark.svg"><img src="docs/icons/windows-white.svg" width="16" height="16" alt="" align="top"></picture> Windows (x86-64 / ARM64) | `llm-deckbuilder-<version>-windows-amd64.zip` / `-windows-arm64.zip` |

The app opens in its own window, with no tabs or address bar, using your default browser with a separate profile. Your everyday browsing, history, sign-ins and extensions stay out of it. Close the window to quit. Links to other sites open in your normal browser. Starting the app again while it runs opens another window.

| Your default browser | The app window |
|---|---|
| Chrome, Edge, Brave, Chromium, Vivaldi | An app window (`--app`) |
| Firefox, Zen, LibreWolf, Floorp, Waterfox | A separate instance. Zen uses compact mode, and the others hide their tab strip and toolbars |
| Anything else, such as Safari | An installed browser from the rows above, or else a tab |

The default browser comes from `xdg-settings` on Linux (deb, tarball, Flatpak and Snap installs all work), the https handler on Windows, and LaunchServices on macOS.

The window carries LLM Deckbuilder's own icon where the system allows:

| System | Taskbar and Alt+Tab icon |
|---|---|
| Linux | LLM Deckbuilder's, with any supported browser. The window is named `llm-deckbuilder`, and a hidden launcher entry (`~/.local/share/applications/llm-deckbuilder-window.desktop`, plus the icon) ties that name to the icon, even if you never ran `--install`. Flatpak browsers get a second hidden entry, because desktops such as Cinnamon match Flatpak windows only against Flatpak entries. Snap browsers keep the browser's icon on Cinnamon, which matches Snap windows by app id |
| Windows | Chrome and Edge app windows use the app's icon from its web manifest. Firefox-family windows show the browser's icon |
| macOS | The browser's icon, because the window belongs to the browser |

In a tab, started from a terminal, the app runs until <kbd>Ctrl</kbd>+<kbd>C</kbd>. Started from its icon, it quits a few minutes after you close its last tab. A tab left open from an earlier run reconnects and reloads, and the app reuses it instead of opening another. `--browser` always uses a tab, and `LLM_DECK_BROWSER` picks a specific browser for the window.

<details open>
<summary><picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/linux-dark.svg"><img src="docs/icons/linux-white.svg" width="18" height="18" alt="" align="top"></picture> <b>Linux</b></summary>

```bash
tar -xzf llm-deckbuilder-v1.0.0-linux-amd64.tar.gz
./llm-deckbuilder-v1.0.0-linux-amd64/llm-deckbuilder            # run it
./llm-deckbuilder-v1.0.0-linux-amd64/llm-deckbuilder --install  # or add it to your app menu
```
`--install` copies the program to `~/.local/bin` and adds a launcher, no `sudo` needed. `--uninstall` removes both and keeps your cards.
</details>

<details open>
<summary><picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/apple-dark.svg"><img src="docs/icons/apple-white.svg" width="18" height="18" alt="" align="top"></picture> <b>macOS</b></summary>

Open the archive and drag **LLM Deckbuilder** into Applications. Its window belongs to the browser it uses, so the Dock shows that browser's icon. Safari can't make an app window, so with Safari as your default it uses Chrome, Edge, Brave, Firefox or Zen if you have one, or else a Safari tab. The `llm-deckbuilder` file beside it is the same program, for Terminal.

The app isn't signed with an Apple Developer ID yet, so macOS blocks the first launch. Approve it once:

- **System Settings.** Open the app and dismiss the warning. In **System Settings → Privacy & Security**, click **Open Anyway** next to LLM Deckbuilder.
- **Terminal.** Run `xattr -dr com.apple.quarantine "/Applications/LLM Deckbuilder.app"`, then open the app.

Control-click → Open no longer works for unsigned apps on macOS 15.
</details>

<details open>
<summary><picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/windows-dark.svg"><img src="docs/icons/windows-white.svg" width="18" height="18" alt="" align="top"></picture> <b>Windows</b></summary>

Extract the zip and double-click `llm-deckbuilder.exe`. It opens in an app window of your default browser, or of Edge if your default can't make one. Close that window, or the console window, to quit. The app isn't code-signed yet, so SmartScreen warns you the first time. Click **More info → Run anyway**.
</details>

<details>
<summary><b>Verify your download</b></summary>

Each release includes a `SHA256SUMS` file. Run this in the download folder:

| System | Command |
|---|---|
| Linux | `sha256sum -c SHA256SUMS --ignore-missing` |
| macOS | `shasum -a 256 -c SHA256SUMS --ignore-missing` |
| Windows (PowerShell) | `(Get-FileHash .\llm-deckbuilder-v1.0.0-windows-amd64.zip).Hash`, then compare with `SHA256SUMS` |
</details>

### Where your deck lives

| OS | Location |
|---|---|
| Linux | `~/.local/share/llm-deckbuilder/models.db` |
| macOS | `~/Library/Application Support/llm-deckbuilder/models.db` |
| Windows | `%AppData%\llm-deckbuilder\models.db` |
| Docker | the `llm-reviewer_model-data` volume (`/data/models.db`) |

Set `DB_DIR` to move it. Delete the folder to start over.

## Importing models

**⟳ Import** adds a card for every model your tools know about. It runs by itself the first time. It only adds missing cards, never changes your ratings or notes, and gives a model found by two tools one card.

| Source | Found | Card details |
|---|---|---|
| **Ollama** | `localhost:11434` | quant, size, parameters, family |
| **LM Studio** | `localhost:1234` | quant, context, architecture, vision |
| **llama.cpp router** | `~/models.ini` | quant, size, context, MTP, vision |
| **`.gguf` files** | `~/models`, the LM Studio, Hugging Face, llama.cpp, Jan and GPT4All folders, `MODEL_DIRS` | read from the file header, never the weights |
| **Saved servers** | ⚙ Sources | any of the above, or an OpenAI-compatible server, on any machine |
| **OpenAI-compatible** (vLLM, LocalAI, KoboldCpp…) | `OPENAI_ENDPOINTS` | name and quant |

<details>
<summary><b>How duplicates are avoided</b></summary>

- Cards match by import source, file path, and name or alias, ignoring case.
- llama-server's aliases and launch arguments link its models to `models.ini` entries and files on disk.
- Two quants of one model get two cards, e.g. `Qwen3.8 Flash Next (UD-IQ4_XS)`.
- Paths from other machines include the host name, since one path on two machines is two files.
- A deleted imported card stays deleted. <kbd>Shift</kbd>+click Import to bring them back.
</details>

### Servers on other machines

In **⚙ Sources**, enter an address like `192.168.1.20:8080` and an API key if needed. **Test** shows what's there ("✓ llama.cpp · 14 models"). **Save** brings in its models right away, and every Import checks it from then on.

**📡 Scan my network** checks the usual model-server ports on your own private /24 and lists what answers. Click **Add** on a result and its models arrive straight away. The scan only runs when you click it.

> [!NOTE]
> A server must listen on `0.0.0.0`, not `127.0.0.1`, for other machines to reach it. Cards from other machines show no file size.

## Reviewing

| View | Use it for |
|---|---|
| <img src="static/favicon.svg" width="18" alt="" align="top"> **Deck** | Judging new models one at a time |
| 🌀 **Flow** | Scrolling through everything, with ✕ and ✓ on each card |
| 📋 **Grid** | Comparing and editing |
| 🏆 **Leaderboard** | Your 10 best and 10 worst |
| 📊 **Stats** | Your deck by maker, your choices week by week, and the models you changed your mind on |

The leaderboard scores 50 points per keep plus 10 per star. Unreviewed models aren't ranked.

### Sharing

**⤴ Share** turns your deck into something to post:

| Share | Image |
|---|---|
| 🏆 **Leaderboard** | Your top 3, 5 or 10, with the biggest losers if you like |
| 🃏 **Deck** | Up to 12 cards you pick, laid out as trading cards |
| 🂠 **One card** | A single card, with its rank and score |

Each comes in three sizes: phone (1080 × 1920), square (1080 × 1080) and desktop (1920 × 1080), in the dark or light theme. Save it as JPG or PNG, or copy it. Under **As text**, the same list comes as plain text or Markdown, to copy or save.

The X, Bluesky, Mastodon, Reddit, Threads and LinkedIn buttons copy the image, then open that site's post box with a short list filled in. Paste the image into the post. Sites don't accept images through a link.

Branding along the bottom has three settings. **Large** shows the logo, the GitHub link and the Made by Harbinger badge. **Small** is one line. **Off** removes it from both the image and the text. Provider details and deck totals can be switched off, and notes stay out unless you tick them. The image is drawn in the app and goes nowhere until you save, copy or post it.

Double-click a card, or click its ✎ icon, to flip it over and edit its details, status, rating and notes, or to delete it.

Keeping, dropping, adding and deleting a card each play a short sound. The speaker button in the header mutes them, and the app remembers your choice.

Icons under the quant show what a model can do: vision, thinking, coding and reasoning. Import fills them in from what it detects (a vision projector, names like "coder" or "-r1"), and you can change them in the edit form. Search finds them too, so typing "vision" lists your vision models.

| Keys | Action |
|---|---|
| <kbd>←</kbd> / <kbd>→</kbd> | Deck: drop / keep. Flow: previous / next |
| <kbd>Home</kbd> <kbd>End</kbd> <kbd>PgUp</kbd> <kbd>PgDn</kbd> | Flow: first, last, back 5, forward 5 |
| <kbd>Enter</kbd> | Open the focused card |
| <kbd>R</kbd> | Deck: bring up a random card 🎲 |
| <kbd>Ctrl</kbd>+<kbd>Z</kbd> / <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Z</kbd> | Undo / redo |
| <kbd>/</kbd> | Search |
| <kbd>?</kbd> | Open or close Help |
| <kbd>Esc</kbd> | Close or clear |

<kbd>⌘</kbd> replaces <kbd>Ctrl</kbd> on macOS.

## Cleanup instructions

After a round, **✦ Instructions** glows. It writes a prompt for an AI agent with shell access, or for a chat assistant that tells you what to run. The prompt:

- gives removal steps for each dropped model, based on where it came from (`models.ini`, `ollama rm`, LM Studio, the Hugging Face cache, split `.gguf` files, other machines)
- lists your kept models as off-limits
- tells the assistant to check first, confirm each change, back up configs and skip `sudo`
- optionally covers the coding tools you tick: Aider, Claude Code, Cline, Codex CLI, Continue, Cursor, Goose, Kilo Code, Open WebUI, OpenCode, Pi, Roo Code and Zed, with each tool's config locations and docs links

You can choose to delete files or only unregister them. The prompt is built in your browser. Copy it or download it as Markdown.

The prompt can delete files and change settings, so it stays hidden until you tick a box acknowledging that you review and run it at your own risk. The box resets each time you open the dialog. The prompt also ends with a disclaimer, and asks your assistant to show it to you and wait for you to reply "I accept" before it changes anything.

## Languages

English, Español, Français, Deutsch, Português (Brasil), 日本語 and 简体中文. The app follows your browser's language. Switch with **🌐** in the header or the menu in the footer.

Model names and notes stay as you wrote them. Privacy & terms stays in English so the legal wording is exact. The cleanup prompt is in English, which assistants follow best, and can ask for replies in your language.

To improve a translation, copy `static/i18n/en.json`, translate the values (keep `{placeholders}` and HTML tags) and open a pull request.

## Configuration

Nothing needs configuring. These environment variables change the defaults:

| Variable | Default | Purpose |
|---|---|---|
| `PORT` | `9876` | Port |
| `HOST` | `127.0.0.1` (`0.0.0.0` with `--serve`) | Listen address. Any address other than loopback turns on the access key |
| `ACCESS_KEY` | made on first start | The key other devices sign in with, 8 characters or more. `off` turns sign-in off |
| `DB_DIR` | per-OS folder | Database folder |
| `NO_BROWSER` | | `1` skips opening a browser |
| `APP_WINDOW` | on | `0` opens a tab instead of the app window |
| `LLM_DECK_BROWSER` | your default | The browser for the app window, as a path or command name. Chromium- or Firefox-based |
| `OLLAMA_URL` | `http://localhost:11434` | Ollama address, or `off` |
| `LMSTUDIO_URL` | `http://localhost:1234` | LM Studio address, or `off` |
| `OPENAI_ENDPOINTS` | | Extra servers: `label\|url[\|apikey]`, comma-separated |
| `SEED_INI` | `~/models.ini` | llama.cpp router config to import |
| `MODEL_DIRS` | | More `.gguf` folders, `:`-separated (`;` on Windows) |
| `GGUF_SCAN` | on | `off` skips the folder scan |
| `HF_HUB_CACHE`, `HF_HOME`, `LLAMA_CACHE` | standard | Hugging Face and llama.cpp caches |
| `SCAN_SUBNETS` | your /24 | Networks to scan, private and `/22` or smaller. Required in Docker |
| `SCAN_PORTS` | `11434,1234,8080,8000,5001,1337` | Ports to scan |
| `ALLOWED_HOSTS` | | Extra host names for reaching the app. IPs, `localhost`, one-word names and `.lan`, `.local`, `.home.arpa` and `.internal` names always work |

| Flag | Purpose |
|---|---|
| `--no-browser` | Don't open a browser or window |
| `--browser` | Open a tab in your default browser instead of the app window |
| `--serve` | Serve your network: no window, listen on all addresses, other devices sign in with the access key |
| `--install-service`, `--uninstall-service` | Run in the background at login and serve your network, or stop that (all systems, no sudo) |
| `--app` | In a browser tab: quit a few minutes after the last tab closes. Automatic for the macOS app |
| `--install`, `--uninstall` | Linux: add to or remove from the app menu |
| `--version`, `--help` | Print the version, or all flags and settings |

## Run it on your network

Keep one deck running on a homelab box and open it from your laptop, phone or anything else on your network:

```bash
llm-deckbuilder --install-service     # run in the background, start at login (no sudo)
llm-deckbuilder --uninstall-service   # remove it again (keeps your cards)
```

| System | Installs |
|---|---|
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/linux-dark.svg"><img src="docs/icons/linux-white.svg" width="16" height="16" alt="" align="top"></picture> Linux | A systemd user service. For a headless box, also run `loginctl enable-linger $USER` so it keeps running while you're logged out |
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/apple-dark.svg"><img src="docs/icons/apple-white.svg" width="16" height="16" alt="" align="top"></picture> macOS | A LaunchAgent. Logs go to `~/Library/Logs/llm-deckbuilder.log` |
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/windows-dark.svg"><img src="docs/icons/windows-white.svg" width="16" height="16" alt="" align="top"></picture> Windows | A Task Scheduler task that starts at logon, with no console window. Allow it on private networks when Windows asks |

The service keeps the settings you had when you installed it (`PORT`, `MODEL_DIRS` and the rest). To change them, set them and install again. It prints the addresses other devices can use and the access key. To run it in the foreground instead, or from your own init system, use `llm-deckbuilder --serve`.

**Access key.** Other devices sign in once with the access key, and that browser stays signed in for a year. A browser on the machine running the app never needs the key, but anything arriving through a reverse proxy does, even a proxy on the same machine. The key is made on first start and saved as `access-key` in the data folder. The **?** tour shows it on that machine. Set your own with `ACCESS_KEY`, or turn sign-in off with `ACCESS_KEY=off` if everyone on your network may edit the deck. Failed sign-ins are limited to 10 a minute per device and 60 a minute in all.

**HTTPS.** The app speaks plain HTTP, which is fine on a home network you trust. To reach it from outside your home, put it behind a reverse proxy with HTTPS (Caddy, Traefik, nginx) or a private network such as Tailscale, and add that host name to `ALLOWED_HOSTS`. Don't forward the port to the internet. Copying a share image to the clipboard needs HTTPS or `localhost`. Saving the image works everywhere.

Docker works too. See below.

## Docker

```bash
docker compose up --build -d     # start
docker compose logs -f           # logs
docker compose down              # stop (keeps your deck; never add -v)
```

`REVIEWER_PORT` (default `9876`) sets the port. `REVIEWER_BIND=0.0.0.0` makes it reachable from other devices. Put both in `.env`, as in `.env.example`.

In Docker, every browser signs in once with the access key, because the container can't tell your own machine from others. `docker compose up -d` runs in the background, so it doesn't print the key. Read it with either of these:

```bash
docker compose logs llm-reviewer | grep "Access key"
docker compose exec llm-reviewer cat /data/access-key
```

The key is made on the first start and kept on the data volume, so rebuilds and restarts keep it. For a key you choose and know, set `ACCESS_KEY` in `.env` (8 characters or more). `ACCESS_KEY=off` turns sign-in off.

The app never runs as root in the container. Set `APP_UID` and `APP_GID` in `.env` to your own `id -u` and `id -g` to run it as your user, or leave them unset to use the image's `llm-reviewer` user. On start, the container hands `/data` to that user, then drops root before the app starts.

<details>
<summary><b>Model files and <code>models.ini</code> in Docker</b></summary>

Copy `docker-compose.override.example.yml` to `docker-compose.override.yml`. It mounts `~/models.ini` and `~/models` read-only.

Containers can't reach Ollama or LM Studio on `127.0.0.1`. Start Ollama with `OLLAMA_HOST=0.0.0.0` or turn on LM Studio's **Serve on Local Network**, then add them as saved servers. Or use the native app.
</details>

## Privacy & security

- It listens on `127.0.0.1` only, unless you change `HOST` or use `--serve`. On your network, other devices must sign in with the access key (HttpOnly, SameSite=Strict cookie), and failed sign-ins are rate-limited.
- Your deck is one local SQLite file. There are no accounts, telemetry, analytics or update checks.
- It makes no outside requests, since fonts and everything else are built in. It only contacts model servers you add or scan.
- The app window's browser profile is kept beside your deck in `window-<browser>/`. Snap and Flatpak browsers keep it in their own folders, as `llm-deckbuilder-window` under `~/snap/<name>/common/` or `~/.var/app/<id>/`. Background services, telemetry and first-run pages are turned off, since the window only shows this local page.
- Share images and text are drawn in the app. Nothing goes to a social site unless you post it there yourself.
- Import reads `.gguf` headers and sizes. It never changes, moves or uploads model files.
- The API never returns saved API keys. The database stores them as plain text, readable only by your user account.
- The app refuses requests from other websites, non-JSON request bodies and unknown host names (DNS rebinding). Pages carry a strict Content-Security-Policy and can't be embedded.

## Accessibility

The app targets WCAG 2.2 AA. Everything works by keyboard with visible focus. Every control has a tooltip that also shows on focus. Labels, live announcements and dialog focus follow standard practice. Both themes meet AA contrast, and `prefers-reduced-motion` turns off the animations.

If something doesn't work with your assistive technology, please open an issue.

## API

JSON on `http://localhost:9876/api`:

| Method | Path | Does |
|---|---|---|
| `GET` · `POST` | `/api/models` | List cards · add one |
| `GET` · `PUT` · `DELETE` | `/api/models/:id` | Get, update or delete a card |
| `POST` | `/api/models/restore` | Re-create a deleted card (undo) |
| `POST` | `/api/seed` | Import. `?restore=1` brings back deleted imports |
| `GET` · `POST` | `/api/sources` | List saved servers, without keys · add one |
| `PUT` · `DELETE` | `/api/sources/:id` | Update or remove a saved server |
| `POST` | `/api/sources/test` | Probe an address |
| `POST` | `/api/sources/scan` | Scan the local network |
| `GET` | `/api/stats` · `/api/version` | Counts · app version |
| `GET` | `/api/history` | Every card's battle record, oldest first. `?model=:id` for one card |
| `POST` | `/api/show` · `/api/open` | From this computer: open another window · open a link in your normal browser (app window only) |
| `POST` · `GET` | `/api/login` · `/api/network` | Sign in with the access key · how the app is reachable (the key only on this machine) |
| `GET` | `/api/events` | One open connection per page. Carries this run's id, so pages reload into a new run |

## Development

```bash
go run .                            # run from source
go test ./...                       # unit tests
make release VERSION=v1.0.0-rc1     # all six archives into dist/
make smoke VERSION=v1.0.0-rc1       # run this machine's archive end to end
python3 scripts/check-arch.py dist  # check every archive's CPU, layout, signature and icon
make icons                          # redo app icons from static/icon.svg (needs Inkscape, Pillow)
```

| Path | Contents |
|---|---|
| `main.go` | Server, storage, card API |
| `seed.go`, `importers.go`, `gguf.go` | Import |
| `sources.go`, `scan.go` | Saved servers, network scan |
| `window.go`, `browsers.go` | The app window: default-browser detection, Chromium and Firefox-family launch |
| `launcher.go`, `appmode.go`, `install.go` | Browser launch, single instance, auto-quit, Linux install |
| `static/` | The interface, built into the binary |
| `assets/` | App icons and the macOS `Info.plist` |
| `scripts/` | Smoke test, archive checks, Windows resources |
| `static/agents.json` | Where each coding tool keeps its model settings, with sources and the date checked |
| `scripts/browser-sources.json` | The browser flags and prefs the app window relies on, with their upstream sources |
| `DATA-SAFETY.md` | Rules for changing storage without losing anyone's deck |

Coding tools and browsers change. A monthly workflow (`.github/workflows/agent-docs.yml`) runs `scripts/check-agent-docs.py` and opens an issue listing anything that changed:

- **Coding tools:** each docs page in `static/agents.json`, compared as a whole.
- **Browsers:** each flag and pref the app window uses (Chromium switches, Firefox command-line options and prefs, Zen's compact-mode prefs), listed in `scripts/browser-sources.json`. Only the lines that define them are compared, so unrelated upstream edits don't raise an alarm. A line that disappears is reported as missing.

Re-check what's listed and update `static/agents.json` or `window.go`/`browsers.go`. Then run `scripts/check-agent-docs.py --update` and commit, so the fix ships in the next release. `--add-new` records only entries that haven't been saved yet.

To release, push a tag such as `v1.0.0`. A tag with a hyphen, such as `v1.1.0-rc1`, becomes a pre-release. CI runs vet, tests and `govulncheck`, checks every archive, and smoke-tests the real archive on Linux x86-64 and ARM64, macOS Apple silicon and Intel, and Windows. It publishes only if everything passes. **Actions → Release → Run workflow** runs the same checks without publishing.

## Support

LLM Deckbuilder is free and open source, and it stays that way. If it keeps your homelab tidy or just makes trying models more fun, you can buy me a coffee on Ko-fi. It helps keep the app maintained, translated and up to date with new runtimes and coding tools.

[![ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/Z8P22B24DK)

Bug reports, translations and ideas help just as much. Open an issue or a pull request.

## License

[GPL-3.0-only](LICENSE). You can use, study, change and share it. If you distribute it or a modified version, include the source and keep it under GPLv3.

**No warranty, no liability.** LLM Deckbuilder is free, open-source software, provided as is, without warranty of any kind. You download and use it at your own risk: its author, Avik Nandy, and Harbinger Industries are not liable for any damage or loss that results. The GPLv3 license has the full terms.

The Harbinger Industries name and logo aren't covered by the license. The bundled Inter and Orbitron fonts use the SIL Open Font License 1.1.

The coding-tool logos in `static/tool-icons` are their owners' trademarks. They're shown only to identify each tool in the cleanup dialog. Each comes from the tool's own repository or site, Simple Icons (CC0) or LobeHub Icons (MIT), and `static/agents.json` records the source of each one as `icon_source`.

The maker logos in `static/makers` come from [LobeHub Icons](https://github.com/lobehub/lobe-icons) and are used under the MIT License (`static/makers/LICENSE.txt`). They're trademarks of their owners, shown only to say who made each model. LLM Deckbuilder isn't affiliated with or endorsed by any of them.

The sound effects in `static/sounds` come from [Pixabay](https://pixabay.com) and are used under the [Pixabay Content License](https://pixabay.com/service/license-summary/): free to use in apps like this one, with no attribution required. They're credited anyway, and they aren't covered by the GPL. The About page credits them in the app too:

| Sound | Plays when | By |
|---|---|---|
| [Sample confirm success 04](https://pixabay.com/sound-effects/film-special-effects-sample-confirm-success04-kofi-by-miraclei-360152/) | You keep a model | [MiraclEI](https://pixabay.com/users/miraclei-45186201/) |
| [Sample error fail 03](https://pixabay.com/sound-effects/film-special-effects-sample-error-fail03-kofi-by-miraclei-360130/) | You drop a model | [MiraclEI](https://pixabay.com/users/miraclei-45186201/) |
| [New notification 3](https://pixabay.com/sound-effects/film-special-effects-new-notification-3-398649/) | A card is added or imported | [DRAGON-STUDIO](https://pixabay.com/users/dragon-studio-38165424/) |
| [Bamboo whoosh](https://pixabay.com/sound-effects/film-special-effects-bamboo-whoosh-429156/) | A card is deleted | [denielcz](https://pixabay.com/users/denielcz-50993549/) |

Most of these sounds are by **MiraclEI**. Thank you! Find more of their work at https://pixabay.com/users/miraclei-45186201/

---

<p align="center">
  <a href="https://harbinger-industries.net"><img src="static/badges/made-by-harbinger-black.svg" height="40" alt="Made by Harbinger"></a><br>
  <sub>© 2026 Harbinger Industries · Licensed under GPLv3</sub>
</p>
