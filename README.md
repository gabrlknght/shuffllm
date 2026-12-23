<p align="center">
  <img src="static/logo.svg" width="112" alt="">
</p>

<h1 align="center">ShuffLLM</h1>

<p align="center">
  <b>Your local LLMs, rated and tidy.</b><br>
  Swipe, flip and star the models on your machine, see how they stack up, and share the results.
</p>

<p align="center">
  <a href="https://github.com/gabrlknght/shuffllm/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/gabrlknght/shuffllm?label=release&color=5b9cff"></a>
  <a href="#what-the-09-beta-is-and-where-it-falls-short"><img alt="Status: beta" src="https://img.shields.io/badge/status-beta-ffb347"></a>
  <a href="LICENSE"><img alt="License: GPL v3" src="https://img.shields.io/badge/license-GPLv3-5b9cff"></a>
  <img alt="Go 1.26+" src="https://img.shields.io/badge/go-1.26%2B-00add8">
  <br>
  <img alt="Platforms: Linux, macOS, Windows, Docker, Home Assistant" src="https://img.shields.io/badge/platforms-Linux%20%7C%20macOS%20%7C%20Windows%20%7C%20Docker%20%7C%20Home%20Assistant-8a96a8">
  <img alt="CPU: x86-64 and ARM64" src="https://img.shields.io/badge/cpu-x86--64%20%7C%20ARM64-8a96a8">
  <img alt="7 languages" src="https://img.shields.io/badge/languages-7-8a96a8">
  <img alt="Your data stays on your machine" src="https://img.shields.io/badge/data-stays%20on%20your%20machine-34d399">
  <a href="#privacy--security"><img alt="No telemetry" src="https://img.shields.io/badge/telemetry-none-34d399"></a>
</p>

<p align="center">
  <a href="https://ko-fi.com/sevendaysin"><img src="https://ko-fi.com/img/githubbutton_sm.svg" alt="Support ShuffLLM on Ko-fi"></a>
</p>

<p align="center">
  <img src="docs/screenshots/deck-dark.png" width="860" alt="ShuffLLM in the dark theme: a fanned hand of model cards with keep and drop buttons, a compact scoreboard and a toolbar">
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/diagrams/flow-dark.svg">
    <img src="docs/diagrams/flow-light.svg" width="860" alt="How ShuffLLM works, in five steps: bring them in (Import finds the models on your machines), judge them (keep or drop each one as you use it), look back (Stats, Trends and Ranks), clean up (commands remove what you dropped), show off (share images and Home Assistant). When new models come out, import and deal again.">
  </picture>
</p>

<p align="center">
  <b>Start</b> · <a href="#why-i-made-this">Why I made this</a> · <a href="#what-the-09-beta-is-and-where-it-falls-short">Where the beta falls short</a> · <a href="#how-i-built-it">How I built it</a> · <a href="#a-quick-tour">A quick tour</a> · <a href="#get-it">Get it</a> · <a href="#faq">FAQ</a><br>
  <b>Use it</b> · <a href="#importing-models">Importing models</a> · <a href="#reviewing">Reviewing</a> · <a href="#sharing">Sharing</a> · <a href="#cleanup-instructions">Cleanup instructions</a> · <a href="#languages">Languages</a><br>
  <b>Run it</b> · <a href="#configuration">Configuration</a> · <a href="#run-it-on-your-network">Your network</a> · <a href="#docker">Docker</a> · <a href="#where-your-deck-lives">Where your deck lives</a><br>
  <b>More</b> · <a href="#privacy--security">Privacy &amp; security</a> · <a href="#security-what-its-built-to-resist">Security in detail</a> · <a href="#accessibility">Accessibility</a> · <a href="#api">API</a> · <a href="#development">Development</a> · <a href="#help-make-it-better">Help make it better</a> · <a href="#support">Support</a> · <a href="#license">License</a>
</p>

---

> [!NOTE]
> **Where are GPT, Claude and Gemini?** ShuffLLM only finds models on your own machines: the local servers and model folders you point it at, like Ollama, LM Studio and llama.cpp. It makes no outside requests, apart from a version check you can say yes to, and never signs in to a cloud service, so it can't pull frontier models into your deck by itself. That's on purpose, since privacy comes first here. You can still add them by hand: click **Add model**, type the name (GPT-5.5, Claude Opus 5.5), and pick OpenAI, Anthropic or Google Gemini as the maker to get its logo. They become **Frontier** cards, with their own look, and cleanup instructions leave them out, since there's nothing on your computer to remove. Any cloud model can be one: set **Runs** to Frontier on its card. Then rate them as you use them, next to your local models.

> [!IMPORTANT]
> **ShuffLLM 0.9 is a beta, because its cleanup is narrower than I planned.** Only Ollama models get a removal command, and only JSON settings files are cleaned automatically. LM Studio, llama.cpp, FastFlowLM, vLLM and other servers get written steps you follow by hand. The beta's strength is rating, comparing and sharing your models. [Where the beta falls short](#what-the-09-beta-is-and-where-it-falls-short) has the details and what 1.0 adds.

## Why I made this

Every week brings new models, each with benchmarks declaring it "the best at x or y" on metrics I'd never heard of. They're informative, but I found it easier to try a quant myself and see what it can do. I'm also wary that some models are tuned to score well on benchmarks, which over time seems to win good press more than it gives us better models.

After testing them myself? A few were solid. Most totally weren't. But they piled up, and I lost track of which ones to keep. ShuffLLM started as a personal tool to keep my LLM collection tidy, since those files are HUGE, too! Right now it handles part of the cleanup, but it overachieves at tracking stats and usage, and I'm very happy to share that with everyone in the 0.9.1 public release.

ShuffLLM keeps it hands-on. Your own experience and your own verdicts decide what stays. Once you've sorted your deck, ✦ Instructions turns your drops into cleanup commands for Ollama and your coding tools' JSON settings, and steps to follow by hand for other runtimes. The commands don't reach every runtime yet, and that's what I'm working on for 1.0.

## What the 0.9 beta is, and where it falls short

I set out to build a tool that cleans up after your models: rate them, drop the losers, and have your AI assistant clear them out of every runtime and app on your machine. This beta doesn't do all of that yet, which is why it's 0.9 and not 1.0. I'd rather you read it here than find out halfway through a cleanup.

What the beta does well is everything before the cleanup. You rate models by using them, Stats, Trends, Ranks and the tier list show how they compare over time, and the share images and the Home Assistant card put your results where other people can see them. If you want a scoreboard for your local models, that part is ready.

The cleanup reaches less than the original plan:

- **Only Ollama gets a removal command.** That's `ollama rm`, on this computer or on a saved server you pick. Every other source gets written steps you follow by hand: LM Studio, FastFlowLM, llama.cpp's `models.ini`, loose `.gguf` files, the Hugging Face cache, and vLLM, LocalAI, KoboldCpp and other OpenAI-compatible servers. The steps for that last group are generic, because ShuffLLM can't see how you started the server or where it keeps its files.
- **Only JSON settings files are cleaned by command.** Of the coding tools the beta offers, that's Claude Code, Cline, OpenCode and Pi. Codex keeps its models in a TOML file, so the beta lists what to edit by hand. The untested tools behind `?untested=1` are the same story: Zed's JSON gets cleaned, while Continue, Aider and Goose (YAML) and Kilo (JSON with comments) are by hand. Roo and Cursor keep model settings inside the app, so there's no file to clean.
- **Nothing beyond coding tools.** Open WebUI, LiteLLM, llama-swap, Jan and other front ends aren't checked. If one of them lists a model you removed, you'll need to take it out yourself.
- **The testing is narrower than "over 1,000 runs" sounds.** Every lab scenario is a pretend computer running Ollama, with settings files for Pi, OpenCode, Claude Code and Codex. The steps for LM Studio, llama.cpp, FastFlowLM, vLLM and the Hugging Face cache have never been scored in the lab.

**Mea culpa.** The original design handed the whole cleanup to an AI assistant, which could read any config and work out any runtime from the steps ShuffLLM wrote. When small local models turned out too unreliable to trust with deleting files ([Why commands, not an AI prompt?](#why-commands-not-an-ai-prompt)), I replaced the assistant with commands ShuffLLM writes itself. Commands are safer and do the same thing every time. They also only reach what I've written them for, and in 0.9 that's Ollama and JSON files. Everything else fell back to instructions for a person instead of an agent. That's a real step down from what I meant to ship, and I want it said plainly.

### Next, in 1.0

1.0 is in the works, and it's 1.0 once these land. In the order I expect them:

1. **llama.cpp presets.** A command that removes a model's section from `models.ini`, with a backup, in the same style as the JSON clean-up.
2. **FastFlowLM and LM Studio.** Removal commands that run after a check confirms the model is really downloaded (`flm list`, `lms ls`).
3. **YAML and TOML settings,** so Codex, Continue, Aider and Goose get cleaned like the JSON ones.
4. **Lab scenarios with llama.cpp and LM Studio models,** so their steps get scored the way Ollama's are.

If your setup is one of the by-hand cases, a [cleanup run report](https://github.com/gabrlknght/shuffllm/issues/new?template=cleanup-run.yml) tells me which to do first.

## How I built it

I built ShuffLLM with a mix of local and frontier AI. The first draft came from Qwen3.6:35b running on my own machine, which felt right for an app about local models. From there I moved to Claude, Anthropic's frontier model, in Claude Code, to rework and extend it.

I decided what the app should do and how it should look, sound and feel, and I dogfooded it at every stage. Each build went onto my own machines and my own model collection before the next change, and anything that didn't work or didn't feel right went back. Claude wrote most of the code as it stands today, along with the tests and the translations, and before release we ran a security review and fixed what it found. Claude is credited as a co-author on those commits, so you can see it in the history.

The whole app is open source under the GPLv3, so you can read every line and judge it for yourself. The app itself doesn't use AI. It never sends your models, ratings or notes to an AI service. The cleanup is a set of commands you read and run yourself.

## A quick tour

<details open>
<summary><b>Features and screenshots</b></summary>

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
      <p>Show all, kept, dropped or new cards, and the deck reshuffles. Search covers names, quants, providers and notes.</p>
      <h3>Browse the whole deck</h3>
      <p>Flow scrolls through every card. Grid shows them all at once: hold a card's ✕ to delete it, or ☑ Select several to delete or duplicate them together.</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>Clean up</h3>
      <p><b>✦ Instructions</b> writes the commands that remove your dropped Ollama models and their entries in your coding tools' JSON settings, and leaves your keepers alone. Other runtimes get steps to follow by hand. Check first, then copy and run.</p>
      <h3>Light or dark, any screen</h3>
      <p>Both themes work on desktop, tablet and phone.</p>
    </td>
    <td width="50%"><img src="docs/screenshots/instr-light.png" alt="The cleanup dialog: what to remove, the coding tools to clean up, and the Check and Remove commands, each with a Copy button"></td>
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

<p align="center"><img src="docs/screenshots/ranks-dark.png" width="860" alt="Ranks: winners on the left with gold, silver and bronze place tiles, losers on the right, each with stars and a score"></p>

</details>

### Tier list

**🪜 Tiers** lines your cards up in rows S to F. Drag a card into a row, or select it and press a tier letter. The order inside a row is your ladder, and it breaks ties on Ranks. Grade with stars, with tiers, or with both: in Both, a slider sets how much each counts when a card has a star rating and a tier. Each row can take its own colour, and the card's rank badge keeps the standard colour for its tier, so a shared image reads the same from any deck. A moved card glows, shows how far it climbed or fell, and plays a rising or falling tone.

<p align="center"><img src="docs/screenshots/tiers-dark.png" width="860" alt="The Tiers view in the dark theme: rows S to F with coloured labels, cards with a notched rank badge showing the tier and score, grading set to Both with a 50:50 slider, and two unplaced cards in the New row"></p>

### Stats and battle records

**📊 Stats** shows your deck by maker: Qwen, Gemma, Llama, Mistral, DeepSeek, Liquid AI and 19 more, recognised from each model's name and shown as the card's art. It also charts what you added, kept and dropped each week, lists the models you changed your mind on most, and shows recent activity. Every card keeps a **battle record** on its back: when it was added, kept, dropped and re-rated. A swipe you undo straight away doesn't count.

**📈 Trends**, a view of its own beside Stats, sums up your last 30 days in a few plain sentences: a green **Rising** list (your #1 holding, the maker of the month, newcomers, and climbers with the reason they climbed) and a red **Falling** list (cards that slipped and why, drops, and the ones you keep changing your mind on). It's worked out from your own keeps, drops and ratings with plain rules, so it's instant, private and never makes anything up.

<p align="center"><img src="docs/screenshots/trends-light.png" width="860" alt="The Trends view: a green Rising list (Devstral Small 2507 new at #1, Mistral AI maker of the month, then Qwen3-30B-A3B, Gemma 3 27B and gpt-oss-20b new at #2 to #4) and a red Falling list (Mistral Small 3.2 24B slipped from #1 to #5 as newer favourites moved ahead, and two models you changed your mind on)"></p>

<table>
  <tr>
    <td width="70%"><img src="docs/screenshots/stats-dark.png" alt="The Stats view: tiles for cards, kept, dropped, new, changes of mind and makers; the deck by maker with logos and kept, dropped and new bars; a weekly chart of cards added, kept and dropped; the cards you changed your mind on most; and recent activity"></td>
    <td width="30%"><img src="docs/screenshots/record-dark.png" alt="The back of a Mistral card: maker recognised from the name, card art set to the maker logo, and its battle record: added by Import, dropped, re-rated, kept"></td>
  </tr>
</table>

### Share what you found

**⤴ Share** turns your Ranks, your tier list, a hand-picked deck or a single card into an image for a phone, a square post or a desktop, or into a plain-text or Markdown list. Post it straight to X, Bluesky, Mastodon, Reddit, Threads or LinkedIn.

<p align="center"><img src="docs/screenshots/share-dark.png" width="860" alt="The Share dialog: options for what to share, size, theme and branding on the left, a live preview of a phone-sized Ranks image on the right, with save, copy and post buttons"></p>

<table>
  <tr>
    <td width="28%" align="center"><img src="docs/screenshots/share-board-phone.png" alt="A phone-sized share image: Ranks with winners and losers, deck totals and ShuffLLM branding"><br><sub>Phone · Ranks</sub></td>
    <td width="36%" align="center"><img src="docs/screenshots/share-deck-square.png" alt="A square share image: six kept models laid out as trading cards in the light theme"><br><sub>Square · deck</sub></td>
    <td width="36%" align="center"><img src="docs/screenshots/share-card-desktop.png" alt="A desktop-sized share image: one card with its rank, score, details and note beside it"><br><sub>Desktop · one card</sub></td>
  </tr>
  <tr>
    <td width="28%" align="center"><img src="docs/screenshots/share-tiers-phone.png" alt="A phone-sized tier list in Neo Skyline: neon S to F labels, each card's logo and name in its row, the city along the bottom"><br><sub>Phone · tier list, Neo Skyline</sub></td>
    <td width="72%" colspan="2" align="center"><img src="docs/screenshots/share-tiers-square.png" width="420" alt="A square tier list in the light theme: coloured S to F labels, names beside the logos, tinted rows for the rows given their own colour"><br><sub>Square · tier list, light</sub></td>
  </tr>
</table>

### On your Home Assistant dashboard

The [Home Assistant integration](https://github.com/gabrlknght/ha-shuffllm) puts your Ranks, tier list, Stats and Trends on a dashboard card that updates within a second of every swipe. Left on **Follow Home Assistant**, it looks like a built-in card in your light or dark theme. Tabs switch between your view, Stats and Trends.

<p align="center"><img src="docs/screenshots/ha-dashboard-dark.png" width="860" alt="A Home Assistant dashboard in the dark theme with three ShuffLLM cards drawn like built-in cards, each with Ranks, Stats and Trends tabs: My LLM rankings, My LLM stats with tiles, makers and a chart, and My LLM trends with the last 30 days' changes"></p>

<table>
  <tr>
    <td width="50%"><img src="docs/screenshots/ha-dashboard-light.png" alt="The same Home Assistant dashboard in the light theme"><br><sub>Follow Home Assistant, light</sub></td>
    <td width="50%"><img src="docs/screenshots/ha-themes.png" alt="Three cards in the ShuffLLM look: Ranks in the Clear theme on the dashboard's colours, a deck in Neo Skyline, and one card in Light"><br><sub>Clear, Neo Skyline and Light</sub></td>
  </tr>
</table>

### Help is always one key away

Press <kbd>?</kbd> any time for Help: every feature, the keyboard shortcuts and fixes for common problems. A short tour walks through the toolbar on your first visit, and Help can start it again.

<table>
  <tr>
    <td width="50%"><img src="docs/screenshots/help-dark.png" alt="The Help dialog in the dark theme: a map of the five steps (bring them in, judge them, look back, clean up, show off) joined by arrows, then the help for each step in that order"></td>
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
> ShuffLLM is free, open-source software, provided as is, without warranty of any kind. You download and use it at your own risk: its author, Avik Nandy, and Harbinger Industries are not liable for any damage or loss that results. The GPLv3 license has the full terms.

| Method | Steps |
|---|---|
| **Download** | Get your system's archive from [Releases](https://github.com/gabrlknght/shuffllm/releases), extract it and run it. It opens in its own window (on macOS, a tab in your default browser). |
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/docker-dark.svg"><img src="docs/icons/docker-white.svg" width="16" height="16" alt="" align="top"></picture> **Docker** | `docker compose up --build -d`, then open <http://localhost:9876> |
| **From source** | `go run .` (Go 1.26+, no C compiler needed) |

<table>
  <tr>
    <th width="50%"><picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/linux-dark.svg"><img src="docs/icons/linux-white.svg" width="56" height="56" alt=""></picture><br>Linux</th>
    <th width="50%"><picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/apple-dark.svg"><img src="docs/icons/apple-white.svg" width="56" height="56" alt=""></picture><br>macOS</th>
  </tr>
  <tr>
    <td valign="top">

**Download** `…-linux-amd64.tar.gz` (x86-64) or `…-linux-arm64.tar.gz` (ARM64)

```bash
tar -xzf shuffllm-*-linux-*.tar.gz
cd shuffllm-*-linux-*/
./shuffllm
```

**Add it to your app menu** with `./shuffllm --install`. It copies the program to `~/.local/bin` and adds a launcher, no `sudo` needed. `--uninstall` removes both and keeps your cards.

</td>
    <td valign="top">

**Download** `…-darwin-arm64.tar.gz` (Apple silicon) or `…-darwin-amd64.tar.gz` (Intel)

Open the archive and drag **ShuffLLM** into Applications. The `shuffllm` file beside it is the same program, for Terminal.

**First launch.** The app isn't signed with an Apple Developer ID yet, so macOS blocks it once. Open it and dismiss the warning, then click **Open Anyway** in **System Settings → Privacy & Security**. Or run:

```bash
xattr -dr com.apple.quarantine \
  "/Applications/ShuffLLM.app"
```

Control-click → Open no longer works for unsigned apps on macOS 15.

It opens in its own window from Chrome, Edge, Brave, Chromium or Vivaldi, whichever is installed and *isn't* your default browser (Chrome when you browse with Safari or Zen, say). The window never comes from the browser you browse with: the Dock gives each app one icon, so a second copy of your own browser would catch your clicks and links. With no such browser installed, it opens as a tab. Close the window or tab and the app quits a few seconds later. `APP_WINDOW=1` makes the window from your default browser anyway.

</td>
  </tr>
  <tr>
    <th width="50%"><picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/windows-dark.svg"><img src="docs/icons/windows-white.svg" width="56" height="56" alt=""></picture><br>Windows</th>
    <th width="50%"><picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/docker-dark.svg"><img src="docs/icons/docker-white.svg" width="56" height="56" alt=""></picture><br>Docker</th>
  </tr>
  <tr>
    <td valign="top">

**Download** `…-windows-amd64.zip` (x86-64) or `…-windows-arm64.zip` (ARM64)

Extract the zip and double-click `shuffllm.exe`. It opens in an app window of your default browser, or of Edge if your default can't make one. Close that window, or the console window, to quit.

**First launch.** The app isn't code-signed yet, so SmartScreen warns you the first time. Click **More info → Run anyway**.

</td>
    <td valign="top">

**Run it** from a copy of this repository:

```bash
git clone https://github.com/gabrlknght/shuffllm
cd shuffllm
docker compose up --build -d
```

Then open <http://localhost:9876>. Every browser signs in once with the access key, which you can read with:

```bash
docker compose exec shuffllm cat /data/access-key
```

Your deck lives on a Docker volume, so rebuilds keep it. [Docker](#docker) below covers the port, your own key and model files.

</td>
  </tr>
</table>

<details open>
<summary><b>How the app window works</b></summary>

On Windows and Linux, the app opens in its own window, with no tabs or address bar, using your default browser with a separate profile. On macOS it opens in a tab (see the macOS install notes above). Your everyday browsing, history, sign-ins and extensions stay out of it. Close the window to quit. Links to other sites open in your normal browser. Starting the app again while it runs opens another window.

| Your default browser | The app window |
|---|---|
| Chrome, Edge, Brave, Chromium, Vivaldi | An app window (`--app`) |
| Firefox, Zen, LibreWolf, Floorp, Waterfox | A separate instance. Zen uses compact mode, and the others hide their tab strip and toolbars |
| Anything else, such as Safari | An installed browser from the rows above, or else a tab |

The default browser comes from `xdg-settings` on Linux (deb, tarball, Flatpak and Snap installs all work), the https handler on Windows, and LaunchServices on macOS.

The window carries ShuffLLM's own icon where the system allows:

| System | Taskbar and Alt+Tab icon |
|---|---|
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/linux-dark.svg"><img src="docs/icons/linux-white.svg" width="16" height="16" alt="" align="top"></picture>&nbsp;Linux | ShuffLLM's, with any supported browser. The window is named `shuffllm`, and a hidden launcher entry (`~/.local/share/applications/shuffllm-window.desktop`, plus the icon) ties that name to the icon, even if you never ran `--install`. Flatpak browsers get a second hidden entry, because desktops such as Cinnamon match Flatpak windows only against Flatpak entries. Snap browsers keep the browser's icon on Cinnamon, which matches Snap windows by app id |
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/windows-dark.svg"><img src="docs/icons/windows-white.svg" width="16" height="16" alt="" align="top"></picture>&nbsp;Windows | Chrome and Edge app windows use the app's icon from its web manifest. Firefox-family windows show the browser's icon |
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/apple-dark.svg"><img src="docs/icons/apple-white.svg" width="16" height="16" alt="" align="top"></picture>&nbsp;macOS | The icon of the Chromium browser that shows the window (or a tab, with none installed besides your default) |

In a tab, started from a terminal, the app runs until <kbd>Ctrl</kbd>+<kbd>C</kbd>. Started from its icon, it quits a few minutes after you close its last tab (on macOS, a few seconds). A tab left open from an earlier run reconnects and reloads, and the app reuses it instead of opening another. `--browser` always uses a tab, and `LLM_DECK_BROWSER` picks a specific browser for the window.

</details>

<details>
<summary><b>Verify your download</b></summary>

Each release includes a `SHA256SUMS` file. Run this in the download folder:

| System | Command |
|---|---|
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/linux-dark.svg"><img src="docs/icons/linux-white.svg" width="16" height="16" alt="" align="top"></picture>&nbsp;Linux | `sha256sum -c SHA256SUMS --ignore-missing` |
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/apple-dark.svg"><img src="docs/icons/apple-white.svg" width="16" height="16" alt="" align="top"></picture>&nbsp;macOS | `shasum -a 256 -c SHA256SUMS --ignore-missing` |
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/windows-dark.svg"><img src="docs/icons/windows-white.svg" width="16" height="16" alt="" align="top"></picture>&nbsp;Windows (PowerShell) | `(Get-FileHash .\shuffllm-v0.9.1-windows-amd64.zip).Hash`, then compare with `SHA256SUMS` |
</details>

### Updating

Once a day, if you said yes when the deck asked, ShuffLLM checks for a new version and shows a note with a link to its release. You can change this in **About → New versions**. Your deck is never touched by an update.

<img src="docs/screenshots/update-ask-dark.png" width="420" alt="The question the deck asks once: Hear about new versions? ShuffLLM can ask GitHub once a day whether a newer version is out, and tell you here. Nothing about you or your deck is sent. You can change this any time in About. Buttons: Yes, tell me, and No thanks.">

No thanks means it never asks GitHub. [Privacy & security](#privacy--security) covers what the check sends.

| Method | To update |
|---|---|
| **Download** | Quit ShuffLLM, download the new archive from [Releases](https://github.com/gabrlknght/shuffllm/releases), and use the new program in place of the old one. On Linux, if you added it to the app menu, run `./shuffllm --install` from the new folder. If it runs as a service, run `--uninstall-service` with the old program, then `--install-service` with the new one |
| **Docker** | In your `shuffllm` folder: `git pull`, then `docker compose up --build -d`. The deck stays on its volume |
| **From source** | `git pull`, then `go run .` |

### Where your deck lives

| OS | Location |
|---|---|
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/linux-dark.svg"><img src="docs/icons/linux-white.svg" width="16" height="16" alt="" align="top"></picture>&nbsp;Linux | `~/.local/share/shuffllm/models.db` |
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/apple-dark.svg"><img src="docs/icons/apple-white.svg" width="16" height="16" alt="" align="top"></picture>&nbsp;macOS | `~/Library/Application Support/shuffllm/models.db` |
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/windows-dark.svg"><img src="docs/icons/windows-white.svg" width="16" height="16" alt="" align="top"></picture>&nbsp;Windows | `%AppData%\shuffllm\models.db` |
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/docker-dark.svg"><img src="docs/icons/docker-white.svg" width="16" height="16" alt="" align="top"></picture>&nbsp;Docker | the `shuffllm_model-data` volume (`/data/models.db`) |

Set `DB_DIR` to move it. Delete the folder to start over.

## FAQ

<details>
<summary><b>Does it send my data anywhere?</b></summary>

No. Your deck is one file on your own computer. The app only contacts the model servers you add or scan for, and GitHub once a day for the latest version number if you said yes to that. There's no telemetry. [Privacy & security](#privacy--security) lists exactly what it reads and stores.

</details>

<details>
<summary><b>Does it delete my models?</b></summary>

No. It writes the commands that remove the Ollama models you dropped, and steps for other runtimes, starting with a check that changes nothing. You run them yourself. Nothing is deleted unless you run them.

</details>

<details>
<summary><b>I ran the cleanup. Do the cards go away by themselves?</b></summary>

The next time you open the app, it checks each card's source and lists the cards whose model is gone. The ones you dropped come ticked, and you decide. Removing them can be undone. A server that's switched off never counts as gone, so a rig that's down won't empty your deck. If you reinstall a model later, Import brings its card back.

</details>

<details>
<summary><b>Was this vibe-coded?</b></summary>

It was built with AI, and I say so up front. Qwen3.6:35b wrote the first draft locally, then I reworked and extended it with Claude in Claude Code. I set the direction and tested every build on my own machines. It's GPLv3, so you can read the code, and the commits credit Claude as co-author.

</details>

<details>
<summary><b>Why not just use a spreadsheet?</b></summary>

You could! I wanted something I'd actually keep using. It imports your models for you, remembers every keep and drop with dates, and writes the cleanup steps at the end. A spreadsheet does none of that on its own.

</details>

<details>
<summary><b>Which runtimes does it support?</b></summary>

Ollama, LM Studio, llama.cpp (including the router's `models.ini`), loose `.gguf` files in common folders, and any OpenAI-compatible server such as vLLM, LocalAI or KoboldCpp. Servers on other machines work too. See [Importing models](#importing-models).

</details>

<details>
<summary><b>macOS or Windows warns me when I open it.</b></summary>

The app isn't code-signed yet. On macOS, approve it once under **System Settings → Privacy & Security → Open Anyway**. On Windows, click **More info → Run anyway**. Every release includes SHA256 checksums if you'd like to [verify the download](#get-it) first.

</details>

<details>
<summary><b>Can I use it from my phone?</b></summary>

Yes. Run it as a background service (`--install-service`) or in [Docker](#docker) on one machine, then open it from your phone's browser and sign in once with the access key.

</details>

<details>
<summary><b>Is it a benchmark?</b></summary>

No, on purpose. Benchmarks rank models in general. This is for deciding which models earn a place on your own hardware, for the work you do.

</details>

<details>
<summary><b>Will it stay free?</b></summary>

Yes. It's GPLv3 with no paid tier. Tips on [Ko-fi](https://ko-fi.com/sevendaysin) are welcome and never required.

</details>

## Importing models

**⟳ Import** adds a card for every model your tools know about. It runs by itself the first time. It only adds missing cards, never changes your ratings or notes, and gives a model found by two tools one card.

<details open>
<summary><b>Where Import looks</b></summary>

| Source | Found | Card details |
|---|---|---|
| **Ollama** | `localhost:11434` | quant, size, parameters, family |
| **LM Studio** | `localhost:1234` | quant, context, architecture, vision |
| **llama.cpp router** | `~/models.ini` | quant, size, context, MTP, vision |
| **`.gguf` files** | `~/models`, the LM Studio, Hugging Face, llama.cpp, Jan and GPT4All folders, `MODEL_DIRS` | read from the file header, never the weights |
| **Saved servers** | ⚙ Sources | any of the above, or an OpenAI-compatible server, on any machine |
| **OpenAI-compatible** (vLLM, LocalAI, KoboldCpp…) | `OPENAI_ENDPOINTS` | name and quant |

</details>

<details>
<summary><b>How duplicates are avoided</b></summary>

- Cards match by import source, file path, and name or alias, ignoring case.
- llama-server's aliases and launch arguments link its models to `models.ini` entries and files on disk.
- Two quants of one model get two cards, e.g. `Qwen3.8 Flash Next (UD-IQ4_XS)`.
- Paths from other machines include the host name, since one path on two machines is two files.
- A deleted imported card stays deleted. If Import finds its model again, it asks whether to add the card back. <kbd>Shift</kbd>+click Import brings them all back without asking.
- When the app opens, cards whose model is gone from a source that answered are offered for removal. Removing them that way doesn't hide them from Import.
</details>

### Servers on other machines

In **⚙ Sources**, enter an address like `192.168.1.20:8080` and an API key if needed. **Test** shows what's there ("✓ llama.cpp · 14 models"). **Save** brings in its models right away, and every Import checks it from then on.

**📡 Scan my network** checks the usual model-server ports on your own private /24 and lists what answers. Click **Add** on a result and its models arrive straight away. The scan only runs when you click it. In Docker the app can't see your network, so Sources asks for the network to scan first (it fills in a guess from the address you opened it on) and remembers it. **Change** next to it edits it later. `SCAN_SUBNETS` sets it instead, and then it can't be changed from the page.

Each server's **Name** shows on its cards ("Ollama @ rig") and in the cleanup dialog's computer picker, so give each machine a name you'll recognise. Renaming a server renames its cards too. Test builds before 0.9 saved scanned servers that had no hostname under the first part of their address ("192"), so several machines looked the same. The app now renames those to the whole address when it starts, and you can rename them from there.

> [!NOTE]
> A server must listen on `0.0.0.0`, not `127.0.0.1`, for other machines to reach it. Cards from other machines show no file size.

## Reviewing

| View | Use it for |
|---|---|
| <img src="static/favicon.svg" width="18" alt="" align="top"> **Deck** | Judging new models one at a time |
| 🌀 **Flow** | Scrolling through everything, with ✕ and ✓ on each card |
| 📋 **Grid** | Comparing, editing and tidying up: hold ✕ to delete a card, or ☑ Select several (Shift+click for a range, Ctrl/⌘+A for all) to delete or ⧉ duplicate (Ctrl/⌘+D) |
| 🏆 **Ranks** | Your 10 best and 10 worst |
| 🪜 **Tiers** | Dragging cards into rows S to F, and ordering them within a row |
| 📊 **Stats** | Your deck by maker, your choices week by week, and the models you changed your mind on |
| 📈 **Trends** | What rose and fell in the last 30 days, and why |

Ranks scores 50 points per keep plus up to 50 for the grade, so every score is 0 to 100. How the grade counts depends on the deck's grading, which you set at the top of the Tiers view:

| Grading | The grade's points |
|---|---|
| **Stars** (the default) | 10 per star |
| **Tiers** | S 50, A 43, B 36, C 29, D 21, E 14, F 7 (even steps of 50 ÷ 7) |
| **Both** | Whichever the card has; with both, the slider's mix (50:50 to start) |

A card with no grade scores 0 for it, so even an F ranks above an ungraded card. Ties go to the card further left in its Tiers row. Unreviewed models aren't ranked. The grading lives with your deck, so other devices, share images and the Home Assistant card all score the same way.

#### Tiers

Drag a card into a row, on a touch screen too. Or click a card and press <kbd>S</kbd> <kbd>A</kbd> <kbd>B</kbd> <kbd>C</kbd> <kbd>D</kbd> <kbd>E</kbd> <kbd>F</kbd> (<kbd>1</kbd> to <kbd>5</kbd> when grading in stars, where the rows are 5★ to 1★), <kbd>N</kbd> to send it back to New, and <kbd>←</kbd> <kbd>→</kbd> to move it along its row. A card's keep status changes with one click on its label. Every move can be undone.

Hover over a row's letter and its swatch sets the row's colour. A coloured row is tinted all the way across, in the app and in share images. Text on a coloured row is dark or light, whichever has the higher contrast (WCAG 4.5:1 or better), and light colours keep their names in black. The rank badge on each card keeps the standard colour for its tier: S rose, A orange, B yellow, C green, D blue, E violet, F grey. A badge for a grade worked out from the other scale (≈ A for a 4.5★ card) has a lighter fill.

### Themes

The theme button steps through **Dark**, **Light** and **Neo Skyline**, a neon city at night: a dark logo with orange neon letters, cards lit in their status colour (green kept, amber new, red dropped), code rain in each card's art, and lights that swell and flicker now and then. Behind it all is a city at night, edge to edge: lit windows, neon signs and billboards, searchlights, an elevated road, rain, and a starry sky with satellites, drones and the odd fast flyer crossing it.

<p align="center">
  <img src="docs/screenshots/neo-deck.png" width="860" alt="ShuffLLM in the Neo Skyline theme: the fanned deck in front of a night skyline, with orange neon logo letters and a top card lit green for kept">
</p>

Neo Skyline adds an effects button:

| Effects | What moves |
|---|---|
| **Full** | Rain, code rain, flickering lights, twinkling stars, and the city's traffic, searchlights and beacons |
| **Calm** | Flickering lights only. The code rain, stars and city stay still |
| **Off** | Nothing. A steady glow |

It starts on Full, on Calm in Firefox-based browsers such as Zen and LibreWolf, which draw the moving rain less cheaply, and on Off if your system asks for reduced motion. Whatever you pick with the effects button is kept. Nothing runs while the tab is in the background, code rain runs only on the top card in the deck (at most 8 cards in Flow and Grid), and the background card grid is left out, since the skyline covers it. Share images and the Home Assistant card can use Neo Skyline too, as still pictures with the same stars and city.

### Sharing

**⤴ Share** turns your deck into something to post:

<details open>
<summary><b>Share images, sizes and branding</b></summary>

| Share | Image |
|---|---|
| 🏆 **Ranks** | Your top 3, 5 or 10, with the losers if you like |
| 🪜 **Tiers** | Your tier list, in your row colours |
| 🃏 **Deck** | Up to 12 cards you pick, laid out as trading cards |
| 🂠 **One card** | A single card, with its rank and score |
| 📊 **Stats** | Your numbers, makers, swipes over time and changes of mind |
| 📈 **Trends** | What rose and what fell in the last 30 days, 3 or 5 sentences each |

Each comes in three sizes: phone (1080 × 1920), square (1080 × 1080) and desktop (1920 × 1080), in the dark, light or Neo Skyline theme. Under the title, the image shows the month and year; type your own subtitle in its place, or a single `-` to leave the line out. Save it as JPG or PNG, or copy it. Under **As text**, the same list comes as plain text or Markdown, to copy or save.

The X, Bluesky, Mastodon, Reddit, Threads and LinkedIn buttons open that site's post box with a short list filled in, headed with the day you share it. It ends with "Made with ShuffLLM · shuffllm.app" and #ShuffLLM #LocalLLM #homelab; with branding off, just #LocalLLM #homelab. A link can't carry an image, so the button copies it first: paste it into the post. Browsers only copy images on `https` or `localhost`, so when you open the deck over your network on plain `http`, the button saves the image as a JPG instead, to attach to the post. A note under the buttons says which one happens.

Branding has three settings. **Large** shows the logo, the GitHub link and the Made by Harbinger badge along the bottom. **Small**, the default, is one line. **Off** removes it from both the image and the text, along with the logo beside the title. When the deck grades in tiers or both, Ranks rows end in each card's rank badge and a shared card carries it as a stamp. Provider details and deck totals can be switched off, and notes stay out unless you tick them. The image is drawn in the app and goes nowhere until you save, copy or post it.

</details>

### Home Assistant

**Share → 🏠 Home Assistant** walks through showing your deck on a Home Assistant dashboard with the [ShuffLLM integration](https://github.com/gabrlknght/ha-shuffllm): the app's address, a read-only token for it, and the card's YAML to paste. The token can read your rankings and nothing else; making a new one replaces it, and revoking it cuts Home Assistant off.

The card draws with the same code as Share, so it shows Ranks, a deck, one card, Stats or Trends, with optional tabs to switch between them. Every option is in Home Assistant's card editor:

<p align="center"><img src="docs/screenshots/ha-editor.png" width="560" alt="Home Assistant's card editor for the ShuffLLM card: the sensor, what to show, shape, theme, title, subtitle, places on the board, and switches for the bottom of the board, totals, details, notes, tap to open the app, the Stats and Trends tabs, and branding, with a live preview"></p>

Double-click a card, or click its ✎ icon, to flip it over and edit its details, status, rating and notes, or to delete it.

Keeping, dropping, adding and deleting a card each play a short sound. The speaker button in the header mutes them, and the app remembers your choice.

Icons under the quant show what a model can do: vision, thinking, coding and reasoning. Import fills them in from what it detects (a vision projector, names like "coder" or "-r1"), and you can change them in the edit form. Search finds them too, so typing "vision" lists your vision models.

<details open>
<summary><b>Keyboard shortcuts</b></summary>

| Keys | Action |
|---|---|
| <kbd>←</kbd> / <kbd>→</kbd> | Deck: drop / keep. Flow: previous / next |
| <kbd>↑</kbd> / <kbd>↓</kbd> | Scroll a long note on the card in front (the top card, Flow's centre card or the focused grid card) |
| <kbd>Home</kbd> <kbd>End</kbd> <kbd>PgUp</kbd> <kbd>PgDn</kbd> | Flow: first, last, back 5, forward 5 |
| <kbd>Enter</kbd> | Open the focused card |
| <kbd>R</kbd> | Deck: bring up a random card 🎲 |
| <kbd>Ctrl</kbd>+<kbd>Z</kbd> / <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Z</kbd> | Undo / redo |
| <kbd>/</kbd> | Search |
| <kbd>?</kbd> | Open or close Help |
| <kbd>Esc</kbd> | Close or clear |

<kbd>⌘</kbd> replaces <kbd>Ctrl</kbd> on macOS.

</details>

## Cleanup instructions

After a round, **✦ Instructions** glows. It writes the commands that remove the models you dropped, in two blocks, each with its own **Copy** button. In 0.9 the commands cover Ollama models and JSON settings files. Everything else gets steps you follow by hand (see [Where the beta falls short](#what-the-09-beta-is-and-where-it-falls-short)).

1. **Check** changes nothing. It lists your models (`ollama list`) and counts the entries in your coding tools' settings that name a dropped model.
2. **Remove** runs `ollama rm` for each dropped model, cleans those entries out of the settings files, then lists your models again so you can see they're gone.

Paste each block into a terminal on the computer the models are on. The dialog:

- covers one computer at a time. When your dropped models are spread across machines (saved servers under ⚙ Sources), pick the computer (listed by its server's name and address), run its commands there, then pick the next
- cleans up the coding tools you tick. The beta offers the ones that have been through a real cleanup: Claude Code, Cline, OpenCode, Pi and Codex so far. Steps for others (Aider, Continue, Cursor, Goose, Zed and more) are drafted in `static/agents.json`. Open the app with `?untested=1` to try them, and tell us how it went
- cleans settings with one `node` command, so it needs Node.js, which those tools need anyway. It only touches plain JSON files, backs up each file it changes to `<file>.shuffllm.bak`, removes only the entries that name a dropped model, and checks the file still parses. A file with comments, or a YAML or TOML file like Codex's `config.toml`, is listed for you to edit by hand
- never touches a kept model. If a kept model's name would also match, say you drop `qwen3:4b` but keep `hf.co/me/qwen3:4b`, that name is left out of the clean-up and listed to do by hand
- lists everything a 0.9 command doesn't reach, with the steps to do it yourself: LM Studio and FastFlowLM models, `models.ini` sections, loose `.gguf` files, the Hugging Face cache, models on vLLM, LocalAI, KoboldCpp and other OpenAI-compatible servers, cards added by hand, and any model whose name or path has characters that aren't safe in a command

You can choose to delete the model files or only remove their config entries. The commands are built in your browser. They've been run for real in bash on Linux. On Windows 11, the same lines, pasted unchanged into PowerShell 5.1 and Git Bash, gave the same results on test copies of Pi, OpenCode and Zed settings ([TESTING.md](TESTING.md)). zsh on macOS and a real Windows cleanup are next.

The commands can delete files and change settings, so they stay hidden until you tick a box acknowledging that you review and run them at your own risk. The box resets each time you open the dialog.

Tips:
- Run **Check** first and read what it prints: which dropped models are there, and how many entries each settings file has for them.
- `Error: model '…' not found` from `ollama rm` means that model was already gone. The other lines still run.
- "not plain JSON, left alone" means nothing in that file was changed. Edit it by hand, and tell us which app wrote it.
- To undo a settings clean-up, copy `<file>.shuffllm.bak` back over the file.

### Why commands, not an AI prompt?

ShuffLLM was built to hand this job to your AI assistant. It wrote a prompt that told an agent how to remove each model, and before this release that prompt went through real cleanups on macOS, Linux and Windows and over 1,000 scored runs in a [prompt lab](https://github.com/gabrlknght/shuffllm-lab).

Large models handled it. In the lab's final and most realistic round, Qwen3.6 35B-A3B ran it clean in 10 of 12 runs, and Gemma 4 12B came close at 9 of 12. But the small local models most people would run it with didn't, often enough: on a 32 GB laptop, Gemma 4 12B stalled halfway in Pi and changed a kept model's settings in OpenCode, and in the lab, 4B and 9B models ran it clean in at most 5 of 12 runs. Deleting files is the wrong place for "usually works".

The commands do the same job the same way every time, and you can read every one before you run it. The AI-guided cleanup isn't gone. It continues in [shuffllm-lab](https://github.com/gabrlknght/shuffllm-lab), and comes back to the app once models clear a fixed bar across engines and apps, offered only for the setups that cleared it. [TESTING.md](TESTING.md) has the numbers.

## Languages

English, Español, Français, Deutsch, Português (Brasil), 日本語 and 简体中文. The app follows your browser's language. Switch with **🌐** in the header or the menu in the footer.

Model names and notes stay as you wrote them. Privacy & terms stays in English so the legal wording is exact. The cleanup commands are the same in every language.

To improve a translation, copy `static/i18n/en.json`, translate the values (keep `{placeholders}` and HTML tags) and open a pull request.

## Configuration

Nothing needs configuring. These environment variables change the defaults:

<details open>
<summary><b>Environment variables</b></summary>

| Variable | Default | Purpose |
|---|---|---|
| `PORT` | `9876` | Port |
| `HOST` | `127.0.0.1` (`0.0.0.0` with `--serve`) | Listen address. Any address other than loopback turns on the access key |
| `ACCESS_KEY` | made on first start | The key other devices sign in with, 8 characters or more. `off` turns sign-in off, and on a network address also needs `ALLOW_OPEN_NETWORK=1` |
| `VIEW_KEY` | | A second key, 8 characters or more, for people who may only look: no changes, no servers, paths or machine names, no cleanup commands |
| `ALLOW_OPEN_NETWORK` | | `1` lets `ACCESS_KEY=off` run on a network address. The page then shows a warning |
| `ALLOW_PUBLIC_SOURCES` | | `1` lets the app connect to model servers outside your computer and network. Cloud metadata addresses stay blocked |
| `DB_DIR` | per-OS folder | Database folder |
| `NO_BROWSER` | | `1` skips opening a browser |
| `APP_WINDOW` | on | `0` opens a tab instead of the app window. `1` on macOS lets your default browser make the window |
| `LLM_DECK_BROWSER` | your default | The browser for the app window, as a path or command name. Chromium- or Firefox-based |
| `OLLAMA_URL` | `http://localhost:11434` | Ollama address, or `off` |
| `LMSTUDIO_URL` | `http://localhost:1234` | LM Studio address, or `off` |
| `OPENAI_ENDPOINTS` | | Extra servers: `label\|url[\|apikey]`, comma-separated |
| `SEED_INI` | `~/models.ini` | llama.cpp router config to import |
| `MODEL_DIRS` | | More `.gguf` folders, `:`-separated (`;` on Windows) |
| `GGUF_SCAN` | on | `off` skips the folder scan |
| `HF_HUB_CACHE`, `HF_HOME`, `LLAMA_CACHE` | standard | Hugging Face and llama.cpp caches |
| `SCAN_SUBNETS` | your /24 | Networks to scan, private and `/22` or smaller, up to 4. In Docker you can set them under Sources instead. This setting wins and locks them |
| `SCAN_PORTS` | `11434,1234,8080,8000,5001,1337` | Ports to scan |
| `ALLOWED_HOSTS` | | Extra host names for reaching the app. IPs, `localhost`, one-word names and `.lan`, `.local`, `.home.arpa` and `.internal` names always work |
| `SCAN` | on | `off` turns off the network scan |
| `SOURCES_LOCKED` | | `1` fixes the list of servers: nobody can add, change, remove or test one through the app, and there's no scan. Import still checks the saved servers |
| `READ_ONLY` | | `1` lets nobody change the deck through the app, this computer included. For a deck that's only for showing |
| `UPDATE_CHECK` | asks once | `on` checks GitHub once a day for a new version, `off` never does. Either way the deck doesn't ask. Without it, the answer is kept in the deck and can be changed in About |

</details>

<details open>
<summary><b>Command-line flags</b></summary>

| Flag | Purpose |
|---|---|
| `--no-browser` | Don't open a browser or window |
| `--browser` | Open a tab in your default browser instead of the app window |
| `--serve` | Serve your network: no window, listen on all addresses, other devices sign in with the access key |
| `--install-service`, `--uninstall-service` | Run in the background at login and serve your network, or stop that (all systems, no sudo) |
| `--app` | In a browser tab: quit a few minutes after the last tab closes (on macOS, a few seconds). Automatic for the macOS app |
| `--install`, `--uninstall` | Linux: add to or remove from the app menu |
| `--version`, `--help` | Print the version, or all flags and settings |

</details>

## Run it on your network

Keep one deck running on a homelab box and open it from your laptop, phone or anything else on your network:

```bash
shuffllm --install-service     # run in the background, start at login (no sudo)
shuffllm --uninstall-service   # remove it again (keeps your cards)
```

| System | Installs |
|---|---|
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/linux-dark.svg"><img src="docs/icons/linux-white.svg" width="16" height="16" alt="" align="top"></picture>&nbsp;Linux | A systemd user service. For a headless box, also run `loginctl enable-linger $USER` so it keeps running while you're logged out |
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/apple-dark.svg"><img src="docs/icons/apple-white.svg" width="16" height="16" alt="" align="top"></picture>&nbsp;macOS | A LaunchAgent. Logs go to `~/Library/Logs/shuffllm.log` |
| <picture><source media="(prefers-color-scheme: light)" srcset="docs/icons/windows-dark.svg"><img src="docs/icons/windows-white.svg" width="16" height="16" alt="" align="top"></picture>&nbsp;Windows | A Task Scheduler task that starts at logon, with no console window. Allow it on private networks when Windows asks |

<details open>
<summary><b>Settings, access key and HTTPS</b></summary>

The service keeps the settings you had when you installed it (`PORT`, `MODEL_DIRS` and the rest). To change them, set them and install again. It prints the addresses other devices can use and the access key. To run it in the foreground instead, or from your own init system, use `shuffllm --serve`.

**Access key.** Other devices sign in once with the access key, and with **Remember this device** ticked (the default) that browser stays signed in for a year, including when you open the deck from a Home Assistant dashboard. Untick it on a shared computer to stay signed in only until the browser closes. A browser on the machine running the app never needs the key, but anything arriving through a reverse proxy does, even a proxy on the same machine. The key is made on first start and saved as `access-key` in the data folder. The **?** tour shows it on that machine. Set your own with `ACCESS_KEY`, or turn sign-in off with `ACCESS_KEY=off` if everyone on your network may edit the deck. Failed sign-ins are limited to 10 a minute per device and 60 a minute in all.

**HTTPS.** The app speaks plain HTTP, which is fine on a home network you trust. To reach it from outside your home, put it behind a reverse proxy with HTTPS (Caddy, Traefik, nginx) or a private network such as Tailscale, and add that host name to `ALLOWED_HOSTS`. Don't forward the port to the internet. Copying a share image to the clipboard needs HTTPS or `localhost`. Saving the image works everywhere.

</details>

Docker works too. See below.

## Docker

```bash
docker compose up --build -d     # start
docker compose logs -f           # logs
docker compose down              # stop (keeps your deck; never add -v)
```

`SHUFFLLM_PORT` (default `9876`) sets the port. `SHUFFLLM_BIND=0.0.0.0` makes it reachable from other devices. Put both in `.env`, as in `.env.example`.

<details open>
<summary><b>Access key and user</b></summary>

In Docker, every browser signs in once with the access key, because the container can't tell your own machine from others. `docker compose up -d` runs in the background, so it doesn't print the key. Read it with either of these:

```bash
docker compose logs shuffllm | grep "Access key"
docker compose exec shuffllm cat /data/access-key
```

The key is made on the first start and kept on the data volume, so rebuilds and restarts keep it. For a key you choose and know, set `ACCESS_KEY` in `.env` (8 characters or more). `ACCESS_KEY=off` turns sign-in off.

The app never runs as root in the container. Set `APP_UID` and `APP_GID` in `.env` to your own `id -u` and `id -g` to run it as your user, or leave them unset to use the image's `shuffllm` user. On start, the container hands `/data` to that user, then drops root before the app starts.

</details>

<details>
<summary><b>Model files and <code>models.ini</code> in Docker</b></summary>

Copy `docker-compose.override.example.yml` to `docker-compose.override.yml`. It mounts `~/models.ini` and `~/models` read-only.

Containers can't reach Ollama or LM Studio on `127.0.0.1`. Start Ollama with `OLLAMA_HOST=0.0.0.0` or turn on LM Studio's **Serve on Local Network**, then add them as saved servers. Or use the native app.
</details>

## Privacy & security

- It listens on `127.0.0.1` only, unless you change `HOST` or use `--serve`. On your network, other devices must sign in with the access key (an HttpOnly, SameSite=Lax cookie; changes from other sites are refused by an Origin check), and failed sign-ins are rate-limited.
- Your deck is one local SQLite file. There are no accounts, telemetry or analytics.
- New versions: the deck asks once whether to tell you about them. Only after a yes does the app ask GitHub's releases API for the latest version number, once a day, with no cookie, ID or deck data. Change it in About, or set `UPDATE_CHECK`.
- Apart from that, it makes no outside requests, since fonts and everything else are built in. It only contacts model servers you add or scan, and only on your computer and network (loopback, private, link-local and 100.64/10 addresses), checked on each connection after DNS. `ALLOW_PUBLIC_SOURCES=1` allows others. It never connects to cloud metadata addresses.
- It only reads model lists. Removing a model happens when you run the cleanup commands yourself, in your own terminal. For a model on another machine, the dialog gives you the commands to run there. ShuffLLM never connects to it to delete anything.
- Model names and paths go into a command only when they're safe in a shell. A model whose name or path holds shell characters gets no command, only "check it by hand". The settings clean-up backs up each file it changes and never removes a kept model's entries.
- `VIEW_KEY` gives people a view-only key: they see the deck, Ranks, the tier list, Stats and Trends, without servers, paths, machine names or the controls to change anything.
- `SCAN=off`, `SOURCES_LOCKED=1` and `READ_ONLY=1` take abilities away: no network scan, a fixed list of servers, or no changes at all.
- `audit.log` in the data folder (owner-only) records sign-ins, network scans and changes to the networks to scan, saved servers added, changed or removed, the Home Assistant token, and cleanup commands copied. Never keys or the commands' text.
- A saved server's API key is only ever sent to that server's own address.
- The app window's browser profile is kept beside your deck in `window-<browser>/`. Snap and Flatpak browsers keep it in their own folders, as `shuffllm-window` under `~/snap/<name>/common/` or `~/.var/app/<id>/`. Background services, telemetry and first-run pages are turned off, since the window only shows this local page.
- Share images and text are drawn in the app. Nothing goes to a social site unless you post it there yourself.
- Import reads `.gguf` headers and sizes. It never changes, moves or uploads model files.
- The API never returns saved API keys. The database stores them as plain text, readable only by your user account.
- The app refuses requests from other websites, non-JSON request bodies and unknown host names (DNS rebinding). Pages carry a strict Content-Security-Policy and can't be embedded.

## Security: what it's built to resist

ShuffLLM can scan your network for model servers, and it writes instructions that tell an AI assistant how to delete files. Both could be misused, so this section says what it does to prevent that, how to check each claim, and what it can't prevent. [SECURITY.md](SECURITY.md) has the full threat model, and how to report a problem privately.

**Who could misuse it:**
- someone else who can reach the app on your network;
- a device on your network pretending to be a model server, and giving its models hostile names;
- someone who installs ShuffLLM to map an office network;
- anyone who sees an image or text you share.

**What it does about each:**

| Protection | What it stops | How to check it |
|---|---|---|
| The app never removes anything. It only reads model lists (HTTP GET). Removal happens when you run the cleanup commands yourself, in your own terminal | The app being used to delete models anywhere | Search the Go code for outgoing requests: every one is a GET to a model list |
| For a model on another computer, the dialog gives you the commands to run on that computer. Ollama commands always point at `127.0.0.1` | The app reaching across the network to delete anything | `describeSource` and `buildCommands` in `static/index.html` |
| The dialog names the computer to run each set of commands on, and **Check** changes nothing, so you see which models and settings entries are there before you remove anything | Running cleanup on the wrong machine, for example a deck opened on a laptop whose models live on a server | The cleanup dialog |
| Model names and paths go into a command only when they're safe in a shell. A model whose name or path holds shell characters (`;`, `\|`, `$`, backticks, quotes and the like) gets no command, only "check it by hand". Import logs such a model and notes it in `audit.log` | A fake model server naming a model `qwen3:4b; curl … \| sh` | `node --test scripts/prompt-safety.test.mjs` and `go test -run 'UnsafeReason\|ImportFlags'` (the page's check and the app's copy, on the same cases in `scripts/prompt-safety-cases.json`; both in CI). Fuzz it: `go test -run '^$' -fuzz FuzzUnsafeReason -fuzztime 60s` |
| The settings clean-up touches only plain JSON files. It backs each one up to `<file>.shuffllm.bak` before changing it, removes only the entries that name a dropped model, leaves out any name a kept model would also match, and checks the file still parses | A cleanup breaking a coding tool's settings, or removing a kept model | `node --test scripts/clean-commands.test.mjs` runs the exact command through bash on Pi and OpenCode settings shaped like real ones |
| It connects only to your own computer and network: loopback, private, link-local and 100.64/10 addresses, checked on each connection after DNS. Cloud metadata addresses are always refused. `ALLOW_PUBLIC_SOURCES=1` allows public servers | Being turned into a probe of the internet or of a cloud machine's credentials | `go test -run 'OwnNetwork\|PublicAddresses'` |
| The network scan runs only when you click it, only on private networks of /22 or smaller (at most 4), on 6 model-server ports, with read-only requests and a 30-second limit, one scan at a time. In Docker only the owner can set which networks, and `SCAN_SUBNETS` locks them. Each scan and each change is logged | Broad scanning. It finds nothing that nmap or curl wouldn't | `go test -run ScanNetworks`, `scan.go`, `audit.log` |
| On your network, other devices sign in with a random access key (~59 bits). Failed sign-ins are rate-limited, requests from other websites are refused, unknown host names are refused (DNS rebinding), and pages carry a strict Content-Security-Policy | Strangers on the network, and malicious web pages, changing your deck | `go test -run 'Access\|Login\|AllowedHost\|SecureMiddleware'` |
| `ACCESS_KEY=off` on a network address also needs `ALLOW_OPEN_NETWORK=1`, and the page then shows a red warning | Opening the deck to everyone by mistake | `go test -run OpenNetworkNeedsTwoSettings` |
| `VIEW_KEY` gives people a key that only lets them look: no changes, no servers, paths or machine names, and no scan or cleanup commands | Sharing the deck without sharing control over it | `go test -run ViewOnlyKey` |
| `SCAN=off` turns the scan off. `SOURCES_LOCKED=1` fixes the server list (no adding, changing, testing or scanning). `READ_ONLY=1` refuses every change, from anyone, this computer included. Each refusal is logged | An installation doing more than its owner wants, for example a deck shown on an office screen | `go test -run 'ReadOnly\|SourcesLocked\|ScanOff'` |
| A saved server's API key is only ever sent to that server's own address, and the API never returns it | Someone who can edit the deck pointing a saved server at their own machine to collect its key | `go test -run StoredKeyStaysWithItsAddress` |
| The Home Assistant token is read-only, opens only the scoreboard, and is stored hashed | A leaked token changing anything | `go test -run 'Integration\|Token'` |
| Share images and text, and the Home Assistant scoreboard, show "Ollama", not "Ollama @ finance-server" | Your network's machine names ending up in a public post | `providerOf` in `static/share-draw.js`, `publicProvider` in `integration.go` |
| `audit.log` in the data folder, readable only by your account, records sign-ins and failed ones, network scans and changes to the networks to scan, servers added, changed or removed, the Home Assistant token, cleanup commands copied (for which computer, how many models), models imported with unsafe names, and requests the lock-down settings refused. Never keys or the commands' text | Not knowing who did what | `go test -run AuditLog` |
| Each release lists what it's built from (an SBOM, `shuffllm-<version>.spdx.json`) and carries signed build provenance: proof that an archive came from this repository's release workflow at a given commit | A tampered download passing as a release | `gh attestation verify shuffllm-<version>-linux-amd64.tar.gz --repo gabrlknght/shuffllm` (GitHub CLI 2.49 or newer), and `SHA256SUMS` |

**What it can't prevent:**
- **The person at the keyboard.** The commands are text. Whoever copies them can change them, or skip ShuffLLM and run `ollama rm` themselves. The app's checks protect an honest user from mistakes and from other people's tampering. They can't restrain the person running the commands.
- **Commands nobody reads.** Run **Check** first, and read **Remove** before you paste it. If you hand the commands to an AI assistant instead of a terminal, what it does with them is up to the assistant.
- **Changed copies.** ShuffLLM is GPLv3, so anyone can change the code. These protections cover the releases published here.
- **Anyone who already controls a machine.** They don't need ShuffLLM. It gives them nothing that standard tools don't.

To report a security problem, use **Report a vulnerability** under the repository's Security tab, as [SECURITY.md](SECURITY.md) explains.

## Accessibility

The app targets WCAG 2.2 AA. Everything works by keyboard with visible focus. Every control has a tooltip that also shows on focus. Labels, live announcements and dialog focus follow standard practice. Both themes meet AA contrast, and `prefers-reduced-motion` turns off the animations.

If something doesn't work with your assistive technology, please open an issue.

## API

JSON on `http://localhost:9876/api`:

<details open>
<summary><b>All endpoints</b></summary>

| Method | Path | Does |
|---|---|---|
| `GET` · `POST` | `/api/models` | List cards · add one |
| `GET` · `PUT` · `DELETE` | `/api/models/:id` | Get, update or delete a card. `DELETE ?gone=1` doesn't hide it from Import |
| `POST` | `/api/models/restore` | Re-create a deleted card (undo) |
| `POST` | `/api/seed` | Import. `?restore=1` brings back deleted imports |
| `POST` | `/api/seed/restore` | Bring back chosen deleted imports, then import |
| `GET` | `/api/missing` | Imported cards whose model is gone (read-only) |
| `GET` · `POST` | `/api/sources` | List saved servers, without keys · add one |
| `PUT` · `DELETE` | `/api/sources/:id` | Update or remove a saved server |
| `POST` | `/api/sources/test` | Probe an address |
| `POST` | `/api/sources/scan` | Scan the local network |
| `PUT` | `/api/sources/scan/networks` | Set the networks to scan (`{"networks": "192.168.1.0/24"}`, empty clears). Refused while `SCAN_SUBNETS` is set |
| `GET` | `/api/stats` · `/api/version` | Counts · app version |
| `GET` | `/api/history` | Every card's battle record, oldest first. `?model=:id` for one card |
| `POST` | `/api/show` · `/api/open` | From this computer: open another window · open a link in your normal browser (app window only) |
| `POST` · `GET` | `/api/login` · `/api/network` | Sign in with the access key · how the app is reachable (the key only on this machine) |
| `GET` | `/api/events` | One open connection per page. Carries this run's id, so pages reload into a new run |

</details>

## Development

Testing, from unit tests to real cleanups, is described in [TESTING.md](TESTING.md).

```bash
go run .                            # run from source
go test ./...                       # unit tests
make release VERSION=v0.9.2-rc1     # all six archives into dist/
make smoke VERSION=v0.9.2-rc1       # run this machine's archive end to end
python3 scripts/check-arch.py dist  # check every archive's CPU, layout, signature and icon
make icons                          # redo app icons from static/icon.svg (needs Inkscape, Pillow)
```

<details open>
<summary><b>Project layout</b></summary>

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

</details>

<details open>
<summary><b>Upstream checks and releases</b></summary>

Coding tools and browsers change. A monthly workflow (`.github/workflows/agent-docs.yml`) runs `scripts/check-agent-docs.py` and opens an issue listing anything that changed:

- **Coding tools:** each docs page in `static/agents.json`, compared as a whole.
- **Browsers:** each flag and pref the app window uses (Chromium switches, Firefox command-line options and prefs, Zen's compact-mode prefs), listed in `scripts/browser-sources.json`. Only the lines that define them are compared, so unrelated upstream edits don't raise an alarm. A line that disappears is reported as missing.

Re-check what's listed and update `static/agents.json` or `window.go`/`browsers.go`. Then run `scripts/check-agent-docs.py --update` and commit, so the fix ships in the next release. `--add-new` records only entries that haven't been saved yet.

Go changes too. A weekly workflow (`.github/workflows/go-upstream.yml`) runs `scripts/check-go-upstream.sh`: `govulncheck` on the Go version pinned in `go.mod`, plus a check for a newer patch of it. If either finds something, it opens one `maintenance` issue, and closes it once the check is clean again. Run the script before tagging too: a release stops at `govulncheck`.

To release, push a tag such as `v0.9.2`. A tag with a hyphen, such as `v1.0.0-rc1`, becomes a pre-release. CI runs vet, tests and `govulncheck`, checks every archive, and smoke-tests the real archive on Linux x86-64 and ARM64, macOS Apple silicon and Intel, and Windows. It publishes only if everything passes. **Actions → Release → Run workflow** runs the same checks without publishing.

</details>

## Help make it better

AI wrote much of the code, but "built with AI" doesn't mean "nobody checked". The cleanup feature started as a prompt for your AI assistant, and before this release it went through real cleanups on macOS, Linux and Windows and over 1,000 scored runs in a prompt lab, against local models from 4B to 35B. Every prompt change had to beat the one before it. That testing is also why 0.9 ships commands instead: the small local models most people run didn't follow the prompt reliably enough to be trusted with deleting files. The numbers are all in [TESTING.md](TESTING.md), weak spots included.

The AI-guided cleanup continues in the lab, and it only gets better from what it meets in the wild. There are far more engines, coding tools, models and computers out there than I can test alone. That's where you come in.

- **Try it, and tell me how it went.** What felt good, what got in your way, what you expected to find and didn't. Open an [issue](https://github.com/gabrlknght/shuffllm/issues).
- **Report a cleanup run.** Ran the cleanup commands? Fill in the [cleanup run form](https://github.com/gabrlknght/shuffllm/issues/new?template=cleanup-run.yml): your OS and shell, the coding tools you ticked, and what the commands printed. "It just worked" helps as much as a failure, and a settings file that came back "not plain JSON, left alone" is especially useful to hear about. A coding tool is offered once its settings have been through a real cleanup, so your run can be the one that adds it.
- **Help bring back the AI cleanup.** The prompt lab has its own repository, [shuffllm-lab](https://github.com/gabrlknght/shuffllm-lab), with the code, every prompt version and every scored run. Point it at your own server and your model of choice, and send your runs as a pull request: its CONTRIBUTING.md says how. Results from engines, models and quants I haven't tried are the most useful of all.
- **Translations, bug reports and ideas** all help. Pull requests are welcome.

### What the testing needs next

The AI-guided cleanup comes back once models clear a fixed bar across engines and apps, and then only for the setups that cleared it. The lab's results so far are solid but narrow: mostly one engine (llama.cpp) serving the models under test, one GPU server, a handful of models, one quant each, and pretend computers that only ever hold Ollama models. The same model can act differently in another engine, so each new result moves that day closer. In order, the next runs are:

1. **Other inference engines.** The same models in Ollama, LM Studio, vLLM and MLX. Each formats prompts and parses tool calls its own way, and Ollama's small default context has already broken real cleanups.
2. **Smaller quants of the best model.** Qwen3.6 35B-A3B at Q4 and Q5, so people with 24 GB or less know what to expect.
3. **More models,** so the scale in [TESTING.md](TESTING.md#which-model-to-pick) has more than three points.
4. **Real runs of the cleanup commands** in zsh on macOS, and a real cleanup on Windows. PowerShell and Git Bash already gave the same results as Linux on test copies of settings files.

Each prompt version takes about three hours of GPU time for 108 lab runs, then evenings of reading transcripts to find out why runs failed. Every result goes into TESTING.md, failures included. If you run the lab on a setup I haven't, your numbers go in too, credited to you.

Thank you, in advance, for helping.

## Support

ShuffLLM is free and open source, and it stays that way: no paid tier, no locked features, and the test data stays public.

If it keeps your homelab tidy or makes trying models more fun, you can support it on Ko-fi, once or monthly. Tips go mostly toward [the testing above](#what-the-testing-needs-next): more engines, quants and models in the lab, and more real cleanups. The rest keeps the app maintained, translated and up to date with new runtimes and coding tools. Tips never decide which models come out on top or what gets published.

[![ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/sevendaysin)

## License

[GPL-3.0-only](LICENSE). You can use, study, change and share it. If you distribute it or a modified version, include the source and keep it under GPLv3.

**No warranty, no liability.** ShuffLLM is free, open-source software, provided as is, without warranty of any kind. You download and use it at your own risk: its author, Avik Nandy, and Harbinger Industries are not liable for any damage or loss that results. The GPLv3 license has the full terms.

The Harbinger Industries name and logo aren't covered by the license. The bundled Inter, Orbitron and Saira fonts use the SIL Open Font License 1.1.

<details open>
<summary><b>Logo and sound credits</b></summary>

The coding-tool logos in `static/tool-icons` are their owners' trademarks. They're shown only to identify each tool in the cleanup dialog. Each comes from the tool's own repository or site, Simple Icons (CC0) or LobeHub Icons (MIT), and `static/agents.json` records the source of each one as `icon_source`.

The maker logos in `static/makers` come from [LobeHub Icons](https://github.com/lobehub/lobe-icons) and are used under the MIT License (`static/makers/LICENSE.txt`), except Thinking Machines Lab's wordmark, which LobeHub doesn't have yet. They're trademarks of their owners, shown only to say who made each model. ShuffLLM isn't affiliated with or endorsed by any of them.

The sound effects in `static/sounds` come from [Pixabay](https://pixabay.com) and are used under the [Pixabay Content License](https://pixabay.com/service/license-summary/): free to use in apps like this one, with no attribution required. They're credited anyway, and they aren't covered by the GPL. The About page credits them in the app too:

| Sound | Plays when | By |
|---|---|---|
| [Sample confirm success 04](https://pixabay.com/sound-effects/film-special-effects-sample-confirm-success04-kofi-by-miraclei-360152/) | You keep a model | [MiraclEI](https://pixabay.com/users/miraclei-45186201/) |
| [Sample error fail 03](https://pixabay.com/sound-effects/film-special-effects-sample-error-fail03-kofi-by-miraclei-360130/) | You drop a model | [MiraclEI](https://pixabay.com/users/miraclei-45186201/) |
| [New notification 3](https://pixabay.com/sound-effects/film-special-effects-new-notification-3-398649/) | A card is added or imported | [DRAGON-STUDIO](https://pixabay.com/users/dragon-studio-38165424/) |
| [Bamboo whoosh](https://pixabay.com/sound-effects/film-special-effects-bamboo-whoosh-429156/) | A card is deleted | [denielcz](https://pixabay.com/users/denielcz-50993549/) |

Most of these sounds are by **MiraclEI**. Thank you! Find more of their work at https://pixabay.com/users/miraclei-45186201/

</details>

---

<p align="center">
  <a href="https://ko-fi.com/sevendaysin"><img src="https://ko-fi.com/img/githubbutton_sm.svg" alt="Support ShuffLLM on Ko-fi"></a>
</p>

<p align="center">
  <a href="https://harbinger-industries.net"><img src="static/badges/made-by-harbinger-black.svg" height="40" alt="Made by Harbinger"></a><br>
  <sub>© 2026 Harbinger Industries · Licensed under GPLv3</sub>
</p>
