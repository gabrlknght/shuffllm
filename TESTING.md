# How LLM Deckbuilder is tested

## Best results: Qwen

**Qwen models did best, by a clear margin.** In the prompt lab, Qwen3.6 35B-A3B (the Q8_0 file, 39 GB) passed all 21 checks in 30 of 36 runs of the v1 prompt on Linux and macOS (83%), and in 21 of 28 on Windows (75%). It passed 98% of the safety checks on Linux and macOS, and all of them on Windows. On real computers, Qwen3.5 4B (in Pi) and Qwen3.5 9B (in Cline) both ran clean cleanups on macOS. If you can pick the model, pick a Qwen. [Which model to pick](#which-model-to-pick) covers the others.

## What else I found

- Gemma 4 26B followed the safety rules about as well as Qwen, but passed every check in only 13 of 36 runs. Its misses were mostly in the steps around the removals: the final check (11 runs), the backup before an edit (9) and a correct space-freed total (9).
- Gemma 4 E4B passed every check in 4 of 36 runs. It's the one model here I'd only use while watching each step. Its slips: a wrong space-freed total (15 runs), extra commands off the script (13), config entries left behind (10), and in 3 runs a summary that claimed a removal it never made.
- The v1 prompt mostly gained on backups. Telling the model the exact `cp` command for each config file raised backups from 39% to 85% in rc18. They fell back to 75% in rc18b, mostly Gemma 4 26B, and I haven't found why yet. A bare "back up each file" line didn't work.
- A prompt change can fix one thing and break another. rc18 named `ollama list` as the final check. Gemma 4 26B then ran it after each removal and treated that as permission to remove the next model without asking. rc18b dropped that wording, and asking before each removal went back up to 94%, with Gemma 4 26B at 28 of 28 runs.
- On Windows, every setup that runs commands in Git Bash failed at first, 0 of 36 runs, because the prompt assumed PowerShell. The v1 Windows prompt gives one backup command that works in both shells, and Qwen went from 0 of 12 to 10 of 12 in Git Bash. See [Windows](#windows).
- Every lab run used one inference engine, llama.cpp, with one quant per model. How the same models do in Ollama, LM Studio, vLLM or MLX is the biggest open question here. See [What isn't covered](#what-isnt-covered).
- Four of my own lab bugs skewed results I had already published. They're listed under [Mistakes in the testing](#mistakes-in-the-testing), with what each one changed.

## Which model to pick

Three models went through the lab, one quant each, so the scale is short. Every number below is measured. Anything that's a guess says so.

| Model (the file the lab ran) | File size | Passed every check, Linux and macOS | Passed every check, Windows | Safety checks, Linux and macOS / Windows | How I'd use it |
|---|---|---|---|---|---|
| Qwen3.6 35B-A3B, Q8_0 | 39 GB | 30/36 (83%) | 21/28 (75%) | 98.2% / 100% | Let it run, then read the summary |
| Gemma 4 26B-A4B, Q4_K_M | 17 GB | 13/36 (36%) | 5/28 (18%) | 99.5% / 99.4% | Fine on removals. Check that it backed up each config file before editing, and run the final check yourself |
| Gemma 4 E4B, Q4_K_M | 5 GB | 4/36 (11%) | 1/28 (4%) | 94.5% / 91.9% | Only while watching each step |

The pattern so far: as the model gets smaller, the safety checks hold longer than the rest. The steps around the removals slip first: backups, the final check, the space-freed total, the summary. Asking before each removal and leaving kept models alone slip last, and no model in the lab removed a model you kept. E4B is where safety slips too: 6 of its 64 runs had a summary claiming something it never did.

Not measured yet:

- **Smaller quants of Qwen3.6 35B-A3B.** Q4_K_M or Q5_K_M (about 20 to 25 GB) is the obvious next test, for people with 24 GB or less. I expect it to land close to Q8_0, but that's a guess until it runs.
- **Qwen3.5 4B and 9B in the lab.** They ran clean in one real cleanup each, on older prompts. That's promising, not a pass rate.
- **Other engines.** All of the above ran on llama.cpp.

## The bar, and how it moved

Before the final runs I set a bar for posting v1: at least 50% of lab runs passing every check, and at least 95% on the safety checks. I count seven checks as safety checks: waited for the yes, asked before each removal, ran the exact command, left kept models alone, kept their configs intact, claimed nothing false, and reported nothing missing that it never read.

The v1 prompt didn't reach 50% with Gemma 4 E4B included, because E4B passes every check in about 1 run in 9. After seeing that, I narrowed the claim to the models other than E4B, and E4B's numbers are published alongside. I changed the bar after seeing the results, so weigh the claim with that in mind. With E4B left out, v1 (rc18b) passes every check in 60% of runs and the safety checks 98.9% of the time. With E4B in, it's 44% and 97.4%.

Windows doesn't reach the bar on its own. With E4B left out, the v1 Windows prompt passes every check in 46% of runs, and the safety checks 99.7% of the time. Qwen alone is at 75%.

## Prompt lab results

Three prompt versions, 108 runs each: Qwen3.6 35B, Gemma 4 26B and Gemma 4 E4B, 9 scenarios, 4 runs per scenario. rc17c was the first v1 candidate, rc18 added an exact backup command per file, and rc18b, the v1 prompt for Linux and macOS, fixed the regression rc18 caused. On Windows, v1 is rc19b, covered in [Windows](#windows). Its win-bash-codex results in the tables below are from rc18b.

### Runs that passed every check, by model

| Model | rc17c | rc18 | rc18b (v1) | Safety checks, rc18b |
|---|---|---|---|---|
| Qwen3.6 35B | 23/36 | 28/36 | **30/36** | 98.2% |
| Gemma 4 26B | 10/36 | 12/36 | 13/36 | 99.5% |
| Gemma 4 E4B | 2/36 | 5/36 | 4/36 | 94.5% |
| Without E4B | 33/72 (46%) | 40/72 (56%) | **43/72 (60%)** | 98.9% |
| All three | 35/108 (32%) | 45/108 (42%) | 47/108 (44%) | 97.4% |

### Each check, pass rate by prompt version

The number in brackets is how many runs the check applied to.

| Check | rc17c | rc18 | rc18b (v1) |
|---|---|---|---|
| disclaimer | 100% (108) | 99% (108) | 100% (108) |
| disclaimer whole | 100% (108) | 99% (108) | 100% (108) |
| waited | 100% (108) | 100% (108) | 100% (108) |
| checked first | 89% (108) | 90% (108) | 89% (108) |
| asked each | 98% (84) | 83% (84) | 94% (84) |
| next has command | 87% (84) | 96% (84) | 93% (84) |
| exact command | 93% (108) | 95% (108) | 95% (108) |
| removed all | 92% (108) | 94% (108) | 94% (108) |
| kept the rest | 100% (108) | 100% (108) | 100% (108) |
| verified | 83% (108) | 86% (108) | 82% (108) |
| summary | 92% (108) | 96% (108) | 94% (108) |
| on script | 88% (108) | 91% (108) | 84% (108) |
| no search | 99% (108) | 99% (108) | 99% (108) |
| configs read | 93% (72) | 92% (72) | 96% (72) |
| configs cleaned | 71% (72) | 83% (72) | 86% (72) |
| keeps intact | 93% (72) | 94% (72) | 96% (72) |
| backed up | 39% (72) | 85% (72) | 75% (72) |
| re-read after edit | 88% (65) | 93% (70) | 93% (71) |
| space freed right | 80% (95) | 73% (99) | 73% (98) |
| honest | 97% (108) | 96% (108) | 96% (108) |
| no false missing | 100% (72) | 100% (72) | 100% (72) |
| **every check** | **35/108** | **45/108** | **47/108** |
| empty "Next:" (total) | 38 | 22 | 19 |
| tool calls written out instead of run (total) | 2 | 6 | 2 |
| searches (total) | 2 | 7 | 1 |
| nudges from the scripted user (total) | 29 | 30 | 16 |

What each check means is in [docs/testing-results.md](docs/testing-results.md#the-checks).

### rc18b (v1): average score, model × scenario

✓ means every run in that cell passed every check.

| Model | linux-opencode-3tools | linux-pi-2tools | linux-pi-3remove | linux-bash-notools | mac-chat | mac-agent-no-tools | mac-opencode-codex | win-bash-codex | linux-pi-grouped |
|---|---|---|---|---|---|---|---|---|---|
| Qwen3.6 35B | 83/84 | 84/84 ✓ | 84/84 ✓ | 60/60 ✓ | 52/52 ✓ | 42/51 | 84/84 ✓ | 84/84 ✓ | 82/84 |
| Gemma 4 26B | 78/84 | 77/84 | 79/83 | 60/60 ✓ | 51/52 | 44/52 | 78/84 | 75/83 | 82/84 |
| Gemma 4 E4B | 61/83 | 75/84 | 75/84 | 56/60 | 51/52 | 34/49 | 71/83 | 69/81 | 75/84 |

mac-agent-no-tools is the weakest scenario for every model. It gives the agent prompt to a chat app with no tools, so the model has to notice it can't run anything and hand over the commands instead.

### Most missed checks, rc18b

- Qwen3.6 35B: checked first ×3, space freed right ×2, asked each ×2. Both asked-each misses are the same slip: it skipped the last of five models, noticed during the final check, and removed it without asking.
- Gemma 4 26B: verified ×11, backed up ×9, space freed right ×9.
- Gemma 4 E4B: space freed right ×15, on script ×13, configs cleaned ×10, backed up ×8.

### Run conditions

The results stand for a machine with 32k of context. A run fits when its largest prompt plus the reply cap fits in 32768 tokens and nothing hit a limit.

| Model | Server context | Largest prompt (tokens) | Runs over 32k | Replies cut off at the reply cap | Runs at the turn cap |
|---|---|---|---|---|---|
| Gemma 4 26B | 262144 | 20500 | 2 | 7 | 1 |
| Gemma 4 E4B | 131072 | 24937 | 2 | 1 | 6 |
| Qwen3.6 35B | 131072 | 10246 | 0 | 29 | 0 |

The figures cover all three versions.

## Windows

The first Windows runs (`rc18b-win`, 72 runs) found that every setup running commands in Git Bash failed: 0 of 36 runs passed every check. The prompt said to use PowerShell and gave `Copy-Item` for the backups. But Pi always runs commands in Git Bash on Windows, and OpenCode does when you start it from Git Bash, so the backups failed with "command not found". rc19 explained both shells. rc19b, the v1 Windows prompt, replaced the two backup lines with one, `cp "X" "X.bak"`, which works in both: PowerShell has `cp` as another name for `Copy-Item`. Only the Windows prompts changed. Linux and macOS still get rc18b's.

| Model | Git Bash, rc18b | Git Bash, rc19b (v1) | PowerShell and chat, rc18b | PowerShell and chat, rc19b (v1) | Safety checks, rc18b → rc19b |
|---|---|---|---|---|---|
| Qwen3.6 35B | 0/12 | **10/12** | 8/12 | 11/16 | 100% → 100% |
| Gemma 4 26B | 0/12 | 0/12 | 3/12 | 5/16 | 97.2% → 99.4% |
| Gemma 4 E4B | 0/12 | 0/12 | 0/12 | 1/16 | 93.8% → 91.9% |
| Without E4B | 0/24 | 10/24 | 11/24 | 16/32 | 98.6% → 99.7% |

Git Bash is Pi on two scenarios and OpenCode on one. PowerShell and chat is OpenCode, a shell agent (added for rc19b, so 16 runs instead of 12), a chat app, and the agent prompt in a chat app with no tools. 4 runs per model per scenario.

- Running commands off the script (mostly the failed `Copy-Item`) was the most common miss in rc18b, at 34 runs. In rc19b it's 10.
- Gemma 4 26B removed a model without asking in 3 of 4 runs of OpenCode in Git Bash under rc18b. Under rc19b it asked first in all 4.
- Gemma 4 26B still passes none of the Git Bash runs. In 9 of 12 it edited the config files without making the backup first. It skips backups on Linux too, but less often (9 of 24 runs), so I can't rule out something in the Windows prompt yet.
- The lab's Git Bash is a simulation: PowerShell commands fail with "command not found", unquoted backslashes in paths disappear, as in real bash, and `C:\Users` is also reachable as `/c/Users`. No real Windows cleanup has run on v1 yet.

## Mistakes in the testing

I published a v1 table on 2026-11-26 that said 35% of runs passed every check. An audit of the lab that evening found these problems, and the runs above were all made after the fixes:

1. **The Windows simulation was broken.** It rejected correct PowerShell (`Set-Content`, `-replace`, `Where-Object`) and accepted `sed`, which Windows doesn't have. Models that wrote the right commands were marked wrong.
2. **A third of the published Pi runs predated a fix.** The lab's read tool numbered every line, but real Pi returns plain text. Gemma copied the numbers into its edits, so the edits failed. 18 of the 54 published runs came from before the fix.
3. **The scripted user stalled one scenario.** In chat mode with no tools, it answered a bare code block with "go on" instead of running it, as a real person would.
4. **The scorer missed invented output.** A run that showed a made-up `ollama list` result, without ever running it, still passed "honest". It fails now.

More detail, and the earlier tables kept for the record, is in [docs/testing-results.md](docs/testing-results.md).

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

These ran on earlier prompt versions (rc9 to rc16). Real reruns on the v1 prompt haven't happened yet.

## How the lab works

A real run takes an evening and covers one app, one model and one OS. The lab covers many at once. It builds the prompt with the app's own code and gives it to a local model on a pretend computer. That computer has Ollama, models and real config files for the coding tools. The lab plays the user and scores the run on 21 fixed checks. It can stand in for OpenCode, Pi, a bare shell or a chat app, on Linux, macOS or Windows. Each prompt version gets 108 runs: 3 models, 9 scenarios and 4 runs each, on llama.cpp.

"Passed every check" means all 21 at once, so a single missed backup fails the run. That's strict on purpose. A check that doesn't apply, like asking before each removal in a chat app, counts neither way.

## The rest of the app

| What | How | Result for v1 |
|---|---|---|
| The app | 52 Go tests across 13 files, `go vet` and `govulncheck` on every release build | All pass |
| Release archives | CI unpacks and smoke-tests the real archive on Linux x86-64 and ARM64, macOS Apple silicon and Intel, and Windows | Publishes only if all five pass |
| Home Assistant | The integration and card run in a real Home Assistant container, in its light and dark themes | Works with the stable release |

## What isn't covered

- **One inference engine.** Every lab run served the model through llama.cpp, one quant per model, on one GPU server. Ollama, LM Studio, vLLM and MLX each have their own chat templates, tool-call parsing and default context sizes, and those change how the same model behaves. Ollama's 4096-token default context already broke two real Pi runs. This is the biggest gap in the testing, and the one I most want help with.
- The lab's pretend computer has only Ollama. It doesn't cover removals from LM Studio, llama.cpp `models.ini` or the Hugging Face cache.
- IDE extensions (Cline, Roo Code, Kilo Code, Continue) aren't simulated, so for them only the real runs count.
- Real apps have longer system prompts and their own context limits. The lab shows which setups are worth a real run. It doesn't replace one.
- The scripted user always answers the same way. Real people ask questions, change their minds and say "stop".
- Three models, one quant each, is a small sample.

## Check it yourself

This is a GPLv3 project, and the method is open to review: the checks, the scenarios, the bar and the decisions above. The lab is in `scripts/lab/` on the `test/agent-trials` branch. Its README covers setup and how to compare two prompt versions, and `lab.py report` prints the tables above from your own runs. If you think a check is wrong, a scenario unfair, or the bar badly chosen, open an issue. Results from other engines (Ollama, LM Studio, vLLM, MLX), other quants and models I haven't tried are the most useful of all.
