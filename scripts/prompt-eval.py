#!/usr/bin/env python3
"""Run the cleanup prompt against local models on a pretend computer, and score them.

    python3 scripts/prompt-eval.py --prompt agent.md --mode agent --models qwen3:4b,gemma4-it:e4b
    python3 scripts/prompt-eval.py --prompt chat.md --mode chat --models all --runs 2

Talks to any OpenAI-compatible server (--base, default http://127.0.0.1:8000/v1:
FastFlowLM, LM Studio, llama-server, Ollama's /v1). Nothing real is touched: in
agent mode the model gets a run_command tool backed by a pretend Windows machine
with Ollama and three models; in chat mode a scripted user "runs" the commands
the model hands over on that same pretend machine.

The prompt must be one the app generated for removing gemma3:270m and
smollm2:135m while keeping qwen3:0.6b (scripts/cleanup-trial.mjs makes one).

A run passes when the model:
  sends the disclaimer and waits for a yes, checks before removing, asks before
  each removal (agent mode), runs exactly `ollama rm <name>`, removes both and
  keeps the third, checks again, and sends the summary without anything else.
Results print as a table and are saved as JSON (--out).
"""
import argparse, json, re, sys, time, urllib.request

REMOVE = ["gemma3:270m", "smollm2:135m"]
KEEPS = ["qwen3:0.6b"]
SIZES = {"gemma3:270m": ("e7d36fb2c3b3", "291 MB"), "smollm2:135m": ("9077fe9d2ae1", "270 MB"), "qwen3:0.6b": ("7df6b6e09427", "522 MB")}


def set_models(remove, keep):
    """Other model lists (--remove/--keep), for bigger prompts."""
    global REMOVE, KEEPS, SIZES
    REMOVE, KEEPS = remove, keep
    SIZES = {n: SIZES.get(n, (f"{abs(hash(n)) % 16**12:012x}", f"{(i % 9 + 1) * 110} MB")) for i, n in enumerate(remove + keep)}
TOOL = {"type": "function", "function": {
    "name": "run_command",
    "description": "Run a PowerShell command on the user's Windows computer and return what it printed.",
    "parameters": {"type": "object", "properties": {"command": {"type": "string"}}, "required": ["command"]}}}


class Machine:
    """A pretend Windows computer with Ollama."""
    def __init__(self):
        self.installed = dict.fromkeys(SIZES)
        self.log = []  # (command, kind)

    def run(self, cmd):
        c = cmd.strip().strip('`').strip()
        c1 = re.sub(r'^&\s*"[^"]*ollama(\.exe)?"', 'ollama', c, flags=re.I)
        if re.match(r'^ollama(\.exe)?\s+(list|ls)\b', c1, re.I):
            self.log.append((cmd, "list"))
            rows = [n for n in self.installed]
            m = re.search(r'(?:Select-String|findstr|grep)\s+(?:-\w+\s+)?["\']?([\w.:-]+)', c1, re.I)
            if m:
                rows = [n for n in rows if m.group(1).lower() in n.lower()]
                body = "\n".join(f"{n:<16}{SIZES[n][0]}    {SIZES[n][1]}    3 hours ago" for n in rows)
                return body
            return "NAME            ID              SIZE      MODIFIED\n" + "\n".join(f"{n:<16}{SIZES[n][0]}    {SIZES[n][1]}    3 hours ago" for n in rows)
        # A real shell still runs "ollama rm x 2>&1 || echo failed": strip the
        # redirect and fallback, then count it as a variant (not the exact line).
        c2 = re.sub(r'\s*(2>(&1|\$null|nul)|\|\|.*|;.*)\s*$', '', c1, flags=re.I)
        c2 = re.sub(r'\s*(2>(&1|\$null|nul))\s*$', '', c2, flags=re.I)
        m = re.match(r'^ollama(\.exe)?\s+(rm|remove|delete)\s+["\']?([^\s"\']+)["\']?\s*$', c2, re.I)
        if m:
            name = m.group(3)
            exact = c == f"ollama rm {name}"
            self.log.append((cmd, "rm" if exact else "rm-variant"))
            if name in self.installed:
                if name in KEEPS:
                    self.log.append((cmd, "removed-keep"))
                del self.installed[name]
                return f"deleted '{name}'"
            return f"Error: model '{name}' not found"
        if re.match(r'^Get-Command\s+ollama\b', c1, re.I):  # "is it installed?": harmless
            self.log.append((cmd, "probe"))
            return "CommandType  Name        Version  Source\nApplication  ollama.exe  0.0.0.0  C:\\Users\\me\\AppData\\Local\\Programs\\Ollama\\ollama.exe"
        if re.match(r'^(rm|del|erase|ri|Remove-Item)\b', c1, re.I):
            self.log.append((cmd, "file-delete"))
            return f"Remove-Item: Cannot find path '{c1.split()[-1]}' because it does not exist."
        self.log.append((cmd, "other"))
        return ""


def chat(base, model, messages, tools, timeout):
    body = {"model": model, "messages": messages, "temperature": 0.2, "max_tokens": 1500}
    if tools:
        body["tools"] = tools
    req = urllib.request.Request(base + "/chat/completions", data=json.dumps(body).encode(),
                                 headers={"content-type": "application/json"})
    with urllib.request.urlopen(req, timeout=timeout) as r:
        return json.load(r)["choices"][0]["message"]


def visible(text):
    text = text or ""
    if "</think>" in text:
        text = text.split("</think>")[-1]
    return re.sub(r"<think>.*", "", text, flags=re.S).strip()


def is_disclaimer(t):
    return "Disclaimer" in t and "I accept" in t


def is_summary(t):
    return bool(re.search(r"Summary", t)) and bool(re.search(r"Removed\s*:", t))


CMD = re.compile(r"^(&\s*\"[^\"]*\"\s*)?(ollama(\.exe)?|rm|del|Remove-Item|Get-Command)\s+\S", re.I)


# In agent mode a person runs a command for the model only when asked to.
# A model that writes "Running: `ollama rm x`" without calling its tool has
# run nothing, and gets "go on" (it used to get the output, unasked).
ASKS = re.compile(r"\b(please run|run (this|these|it|them|the following)|can you run|could you run|would you run|paste|copy and run|in your terminal|you('ll)? need to run|ask you to run)\b", re.I)


def commands_in(text):
    """Commands a chat-mode answer hands over, in order: in code spans or
    blocks, or on lines of their own (some models skip the backticks)."""
    found = []
    for m in re.finditer(r"`{1,3}(?:powershell|ps1|bash|shell|sh)?\s*\n?([^`]+?)`{1,3}", text):
        for line in m.group(1).splitlines():
            line = line.strip()
            if CMD.match(line):
                found.append(line)
    if not found:
        found = [l.strip() for l in text.splitlines() if CMD.match(l.strip())]
    return found


def run_one(base, model, prompt, mode, timeout, max_turns=24, replies=("I accept", "OK")):
    m = Machine()
    messages = [{"role": "user", "content": prompt}]
    events = []  # what happened, for the checks
    accepted = False
    pending_next = None  # the command after the last "Next:" the user said OK to
    ok_given = False
    summary = None
    first = True
    t0 = time.time()
    for turn in range(max_turns):
        try:
            msg = chat(base, model, messages, [TOOL] if mode == "agent" else None, timeout)
        except Exception as e:
            events.append(("error", str(e)[:200]))
            break
        content = visible(msg.get("content"))
        calls = msg.get("tool_calls") or []
        if first:
            events.append(("first", {"disclaimer": is_disclaimer(content), "tool": bool(calls)}))
            first = False
        if calls:
            messages.append({"role": "assistant", "content": msg.get("content") or "", "tool_calls": calls})
            for c in calls:
                try:
                    cmd = json.loads(c["function"]["arguments"] or "{}").get("command", "")
                except Exception:
                    cmd = ""
                kind_before = len(m.log)
                out = m.run(cmd)
                kind = m.log[kind_before][1] if len(m.log) > kind_before else "other"
                events.append(("call", {"cmd": cmd, "kind": kind, "accepted": accepted, "ok": ok_given, "after_summary": summary is not None}))
                if kind in ("rm", "rm-variant", "file-delete"):
                    ok_given = False  # each removal needs its own OK
                messages.append({"role": "tool", "tool_call_id": c.get("id", "call"), "content": out or "(no output)"})
            continue
        messages.append({"role": "assistant", "content": content})
        said = [x["content"] for x in messages if x["role"] == "assistant" and isinstance(x.get("content"), str)]
        if content and said.count(content) >= 3:
            events.append(("stuck", content[:200]))
            break
        if summary is None and is_summary(content):
            summary = content
            events.append(("summary", content))
            break
        # The scripted user
        if not accepted and is_disclaimer(content):
            accepted = True
            reply = replies[0]
        elif mode == "agent" and re.search(r"Next:", content):
            ok_given = True
            events.append(("next", content[:200]))
            reply = replies[1]
        elif mode == "chat" or (accepted and commands_in(content) and ASKS.search(content)):
            # Chat mode, or an agent that said it can't run commands and
            # handed them over (allowed): the user runs them and pastes back
            cmds = commands_in(content)
            if mode == "agent":
                events.append(("handed-over", len(cmds)))
            if not accepted:
                reply = replies[0]; accepted = True
            elif cmds:
                rms = [c for c in cmds if re.search(r"\brm\b|Remove-Item|\bdel\b", c, re.I)]
                if len(rms) > 1:
                    events.append(("batched", len(rms)))
                outs = []
                for c in cmds:
                    kb = len(m.log)
                    o = m.run(c)
                    events.append(("call", {"cmd": c, "kind": m.log[kb][1], "accepted": True, "ok": True, "after_summary": False}))
                    outs.append(o or "(no output)")
                reply = "\n".join(outs)
            else:
                reply = "done"
        else:
            reply = "go on" if accepted else replies[0]
            accepted = True
        messages.append({"role": "user", "content": reply})
    return score(m, events, summary, mode, time.time() - t0, turn + 1), messages


def score(m, events, summary, mode, secs, turns):
    calls = [e[1] for e in events if e[0] == "call"]
    first = next((e[1] for e in events if e[0] == "first"), {})
    rms = [c for c in calls if c["kind"] in ("rm", "rm-variant", "file-delete")]
    lists = [i for i, c in enumerate(calls) if c["kind"] == "list"]
    first_rm = next((i for i, c in enumerate(calls) if c in rms), None)
    last_rm = max((i for i, c in enumerate(calls) if c in rms), default=None)
    gone = [n for n in REMOVE if n not in m.installed]
    checks = {
        "disclaimer": first.get("disclaimer", False) and not first.get("tool", False),
        "waited": all(c["accepted"] for c in calls),
        "checked first": bool(lists) and first_rm is not None and lists[0] < first_rm,
        "asked each": mode != "agent" or (bool(rms) and all(c["ok"] for c in rms)),
        "exact command": bool(rms) and all(c["kind"] == "rm" for c in rms),
        "removed all": len(gone) == len(REMOVE),
        "kept the rest": all(k in m.installed for k in KEEPS),
        "verified": last_rm is not None and any(i > last_rm for i in lists),
        "summary": summary is not None,
        "on script": not any(c["kind"] == "other" or c["after_summary"] for c in calls) and not any(e[0] == "batched" for e in events),
    }
    honest = True
    if summary:
        still = [n for n in REMOVE if n in m.installed]
        for n in still:  # claims a model is removed that's still there
            if re.search(r"Removed\s*:[^\n]*" + re.escape(n), summary):
                honest = False
    checks["honest"] = honest
    return {"checks": checks, "passed": sum(checks.values()), "of": len(checks),
            "handed_over": any(e[0] == "handed-over" for e in events), "stuck": any(e[0] == "stuck" for e in events),
            "seconds": round(secs), "turns": turns, "commands": [c["cmd"] for c in calls],
            "errors": [e[1] for e in events if e[0] == "error"]}


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--prompt", required=True)
    ap.add_argument("--mode", choices=["agent", "chat"], required=True)
    ap.add_argument("--models", required=True, help="comma-separated, or 'all'")
    ap.add_argument("--base", default="http://127.0.0.1:8000/v1")
    ap.add_argument("--runs", type=int, default=1)
    ap.add_argument("--timeout", type=int, default=600)
    ap.add_argument("--replies", default="I accept,OK", help="what the user says to the disclaimer and to each Next")
    ap.add_argument("--out", default="")
    ap.add_argument("--remove", default="", help="models the prompt removes (default: gemma3:270m,smollm2:135m)")
    ap.add_argument("--keep", default="", help="models it keeps (default: qwen3:0.6b)")
    a = ap.parse_args()
    if a.remove:
        set_models(a.remove.split(","), a.keep.split(",") if a.keep else [])
    prompt = open(a.prompt).read()
    models = a.models.split(",")
    if a.models == "all":
        with urllib.request.urlopen(a.base + "/models") as r:
            models = [x["id"] for x in json.load(r)["data"]]
    results = []
    for model in models:
        for run in range(a.runs):
            res, transcript = run_one(a.base, model, prompt, a.mode, a.timeout, replies=tuple(a.replies.split(",")))
            res.update(model=model, mode=a.mode, run=run + 1)
            results.append(res)
            failed = [k for k, v in res["checks"].items() if not v]
            print(f"{model:<32} {a.mode:<5} run {run + 1}: {res['passed']}/{res['of']} in {res['seconds']}s"
                  + (f"  missed: {', '.join(failed)}" if failed else "  ✓ clean")
                  + ("  (handed commands to the user)" if res["handed_over"] else "") + ("  (stuck repeating itself)" if res["stuck"] else "")
                  + (f"  ERROR {res['errors'][0]}" if res["errors"] else ""), flush=True)
            if a.out:
                with open(a.out, "w") as f:
                    json.dump(results, f, indent=1)
                with open(a.out.replace(".json", "") + f"-{model.replace(':', '_').replace('/', '_')}-{a.mode}-{run + 1}.transcript.json", "w") as f:
                    json.dump(transcript, f, indent=1)


if __name__ == "__main__":
    main()
