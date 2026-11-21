#!/usr/bin/env python3
"""Regenerate every app icon from the two SVG masters in static/.

    python3 assets/icons/generate.py

Needs Inkscape and Pillow. The outputs are committed, so building releases
needs neither — rerun this only after changing static/icon.svg or
static/favicon.svg.

  static/icon.svg     Apple's grid (tile with margin) → macOS AppIcon.icns
  static/favicon.svg  the tile edge to edge           → Windows .exe icon,
                      Linux launcher icon, iPhone home screen, browser tab
"""
import pathlib, shutil, subprocess, tempfile
from PIL import Image

ROOT = pathlib.Path(__file__).resolve().parents[2]
OUT = ROOT / "assets" / "icons"
STATIC = ROOT / "static"
# Snap-packaged Inkscape can't see /tmp or hidden folders; use its own folder there
snap = pathlib.Path.home() / "snap" / "inkscape" / "common"
TMP = pathlib.Path(tempfile.mkdtemp(prefix="icons-", dir=snap if snap.is_dir() else None))


def render(svg, size, bg=None):
    out = TMP / f"{svg.stem}-{size}{'-bg' if bg else ''}.png"
    cmd = ["inkscape", str(svg), "--export-type=png", f"--export-filename={out}",
           f"--export-width={size}", f"--export-height={size}"]
    if bg:
        cmd += [f"--export-background={bg}", "--export-background-opacity=1"]
    subprocess.run(cmd, check=True, capture_output=True)
    return Image.open(out).convert("RGBA")


try:
    icon, tile = STATIC / "icon.svg", STATIC / "favicon.svg"

    # Windows: one PNG per size inside the .exe (see scripts/winres.py)
    win = OUT / "windows"
    win.mkdir(exist_ok=True)
    for s in (16, 20, 24, 32, 40, 48, 64, 256):
        render(tile, s).save(win / f"{s}.png", optimize=True)

    # Linux: the launcher icon (also installed by `llm-deckbuilder --install`)
    render(tile, 512).save(STATIC / "icon-512.png", optimize=True)

    # iPhone/iPad home screen: square and opaque (iOS rounds the corners)
    render(tile, 180, bg="#0e1218").convert("RGB").save(STATIC / "apple-touch-icon.png", optimize=True)

    # macOS
    mac = {s: render(icon, s) for s in (16, 32, 64, 128, 256, 512, 1024)}
    mac[1024].save(OUT / "AppIcon.icns", append_images=[mac[s] for s in (16, 32, 64, 128, 256, 512)])
    print("icons written to", OUT.relative_to(ROOT), "and static/")
finally:
    shutil.rmtree(TMP, ignore_errors=True)
