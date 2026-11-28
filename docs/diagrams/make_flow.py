#!/usr/bin/env python3
"""docs/diagrams/flow-dark.svg and flow-light.svg: the five steps of using
ShuffLLM, the same map as the Help dialog and the About page, for the README.

    python3 -I docs/diagrams/make_flow.py
"""
import os
from xml.sax.saxutils import escape as x

HERE = os.path.dirname(os.path.abspath(__file__))
STEPS = [("1", "⟳", "Bring them in", ["Import finds the models", "on your machines"]),
         ("2", "✓✕", "Judge them", ["Keep or drop each one", "as you use it"]),
         ("3", "📊", "Look back", ["Stats, Trends", "and Ranks"]),
         ("4", "✦", "Clean up", ["Your AI assistant removes", "what you dropped"]),
         ("5", "⤴", "Show off", ["Share images and", "Home Assistant"])]
THEMES = {
    "dark": dict(bg="#10141b", card="#161c25", line="#2b3442", ink="#e6ebf2", dim="#8a96a8", accent="#5b9cff", ok="#34d399", no="#f87171"),
    "light": dict(bg="#eef1f5", card="#ffffff", line="#d6dce4", ink="#18202b", dim="#5b6678", accent="#1f6fe0", ok="#0a7f56", no="#c53030"),
}
W, H, cw, ch, gap, top = 900, 236, 148, 132, 28, 22
x0 = (W - (5 * cw + 4 * gap)) / 2
for name, c in THEMES.items():
    o = [f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" width="{W}" height="{H}" role="img" aria-label="How ShuffLLM works: bring your models in, judge them, look back, clean up, show off, then import again when new models come out">',
         f'<style>text{{font-family:Inter,"Segoe UI",system-ui,-apple-system,sans-serif}}.t{{font-size:14px;font-weight:700;fill:{c["ink"]}}}.d{{font-size:11.5px;fill:{c["dim"]}}}.r{{font-family:ui-monospace,Menlo,monospace;font-size:11px;font-weight:800;fill:{c["accent"]}}}.i{{font-size:22px;fill:{c["ink"]}}}</style>',
         f'<rect width="{W}" height="{H}" rx="14" fill="{c["bg"]}"/>']
    for k, (n, ico, title, desc) in enumerate(STEPS):
        cx = x0 + k * (cw + gap)
        o.append(f'<rect x="{cx}" y="{top}" width="{cw}" height="{ch}" rx="10" fill="{c["card"]}" stroke="{c["line"]}"/>')
        o.append(f'<text class="r" x="{cx + 9}" y="{top + 16}">{n}</text>')
        o.append(f'<text class="r" transform="rotate(180 {cx + cw - 13} {top + ch - 12})" x="{cx + cw - 17}" y="{top + ch - 8}">{n}</text>')
        if ico == "✓✕":
            o.append(f'<text class="i" x="{cx + cw / 2 - 13}" y="{top + 44}" text-anchor="middle" style="fill:{c["ok"]};font-weight:800">✓</text>')
            o.append(f'<text class="i" x="{cx + cw / 2 + 13}" y="{top + 44}" text-anchor="middle" style="fill:{c["no"]};font-weight:800">✕</text>')
        else:
            o.append(f'<text class="i" x="{cx + cw / 2}" y="{top + 44}" text-anchor="middle">{ico}</text>')
        o.append(f'<text class="t" x="{cx + cw / 2}" y="{top + 72}" text-anchor="middle">{x(title)}</text>')
        for i, d in enumerate(desc):
            o.append(f'<text class="d" x="{cx + cw / 2}" y="{top + 92 + i * 15}" text-anchor="middle">{x(d)}</text>')
        if k < 4:
            ax = cx + cw + 7
            ay = top + ch / 2
            o.append(f'<path d="M{ax} {ay}h{gap - 14}M{ax + gap - 20} {ay - 5}l6 5-6 5" fill="none" stroke="{c["accent"]}" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>')
    # the loop: from the last card back to the first
    lx1, lx2, ly = x0 + 4 * (cw + gap) + cw / 2, x0 + cw / 2, top + ch + 40
    o.append(f'<path d="M{lx1} {top + ch + 6}V{ly - 8}q0 8-8 8H{lx2 + 8}q-8 0-8-8V{top + ch + 8}" fill="none" stroke="{c["dim"]}" stroke-width="1.6" stroke-dasharray="5 4"/>')
    o.append(f'<path d="M{lx2 - 5} {top + ch + 13}l5-6 5 6" fill="none" stroke="{c["dim"]}" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/>')
    label = "New models come out: import and deal again"
    o.append(f'<rect x="{W / 2 - 150}" y="{ly - 10}" width="300" height="20" fill="{c["bg"]}"/>')
    o.append(f'<text class="d" x="{W / 2}" y="{ly + 4}" text-anchor="middle">{label}</text>')
    o.append('</svg>')
    open(os.path.join(HERE, f"flow-{name}.svg"), "w").write("\n".join(o))
print("flow-dark.svg, flow-light.svg")
