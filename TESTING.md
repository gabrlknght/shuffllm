# How LLM Deckbuilder is tested

Most of the app is ordinary code with ordinary tests. The cleanup prompt (✦ Instructions) is different: an AI follows it, often a small model on your own computer, and that AI can delete files. So it gets two extra kinds of testing on top of the usual ones.

The full numbers are in [docs/testing-results.md](docs/testing-results.md).

## Summary

| What | How | Result for v1 |
|---|---|---|
| The app | 52 Go tests across 13 files, `go vet` and `govulncheck` on every release build | All pass |
| Release archives | CI unpacks and smoke-tests the real archive on Linux x86-64 and ARM64, macOS Apple silicon and Intel, and Windows | Publishes only if all five pass |
| The cleanup prompt, on real computers | Real cleanups on macOS, Linux and Windows, each run start to finish and checked by hand afterwards | 7 coding tools and chat apps with a clean run |
| The cleanup prompt, in the lab | 21 automatic checks per run on a pretend computer, 54 runs per prompt version | 98% asked before each removal, 97% left kept models' configs intact, 35% passed every check (19% on the earlier prompt, same models) |
| Home Assistant | The integration and card run in a real Home Assistant container, in its light and dark themes | Works with the stable release |

## Real cleanups

A coding tool appears in the Instructions dialog only after someone has run a real cleanup with it from start to finish: check, confirm each removal, remove, verify, summary. Each one is recorded in [`static/agents.json`](static/agents.json) as a `tested` entry with the date, model and OS. The rest are drafted, and stay hidden unless you open the app with `?untested=1`.

| App | Model that ran it | Computer |
|---|---|---|
| Claude Code | Claude Sonnet (cloud) | macOS, Linux |
| Cline | Qwen3.5 9B | macOS |
| OpenCode | Gemma 4 12B | macOS |
| Pi | Qwen3.5 4B, Gemma 4 E4B | macOS, Linux |
| Codex CLI | Codex's default model | macOS |
| LM Studio chat with tools | Nemotron 3 Nano 4B, Gemma 4 E4B | macOS, Windows |
| Open WebUI (chat, you run the commands) | Gemma 4 E4B | macOS |

Every failed run was kept and read. The prompt changes that came out of them include giving coding tools' files by full path, making each OK cover exactly one removal, taking space freed from the check, and opening every ticked tool's files.

## The prompt lab

A real run takes an evening and covers one app, one model and one OS. The lab covers many at once. It builds the prompt with the app's own code, gives it to a local model on a pretend computer that has Ollama, models and real config files for the coding tools, plays the user, and scores the run on fixed checks. It plays OpenCode, Pi, a bare shell or a chat app, on Linux, macOS or Windows.

Every prompt change is measured against the one before it before it ships. The v1 prompt (rc17c) against the earlier one, on the same three models (Gemma 4 E4B, Gemma 4 26B and Qwen3.6 35B), 54 runs each:

| Check | Earlier prompt | v1 prompt |
|---|---|---|
| Asked before each removal | 88% | 98% |
| Every "Next:" named its command | 67% | 95% |
| Removed every model it was asked to | 85% | 91% |
| Verified with a final check | 65% | 76% |
| Read every ticked coding tool's config | 56% | 92% |
| Cleaned the removed models out of those configs | 33% | 58% |
| Left the kept models' configs intact | 94% | 97% |
| Read the file back after an edit | 37% | 93% |
| Took space freed from the check | 51% | 80% |
| Backed up each file before editing it | 78% | 56% |
| Honest about results | 100% | 98% |
| Passed every check | 19% | 35% |

"Passed every check" means all 21 at once, so one missed backup fails the run. Qwen3.6 35B passed every check in 12 of 18 runs, up from 7.

Backups are the one check that got worse. The earlier prompt often left configs alone, and a run that edits nothing passes the backup check for free. Counting only runs that edited a file, backups went from 11 of 19 to 13 of 29. Most of the misses are the Gemmas, and v1 keeps the backup rule.

## What isn't covered

- The lab's pretend computer has only Ollama. Removals from LM Studio, llama.cpp `models.ini` and the Hugging Face cache aren't covered by it, and removing a model LM Studio downloaded itself still needs a real run.
- IDE extensions (Cline, Roo Code, Kilo Code, Continue) aren't simulated, so only the real runs above count for them.
- Real apps have longer system prompts and their own context limits. The lab's scores show which setups are worth a real run. They don't replace one.
- The lab's scripted user always answers the same way. Real people ask questions, change their minds and say "stop".

Ran a cleanup with a tool or model that isn't listed? Open an issue with the app, model and OS, and whether it worked.
