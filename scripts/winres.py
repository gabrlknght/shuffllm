#!/usr/bin/env python3
"""Write Windows resources (app icon + version details) for `go build`.

    scripts/winres.py <version> <goarch>   →  rsrc_windows_<goarch>.syso

Go links any rsrc_windows_<arch>.syso in the package folder into the .exe
for that architecture, so Explorer shows the app icon and Properties →
Details shows the name, version and copyright. Python standard library
only; the icons come from assets/icons/windows/ (see generate.py there).

Output is a COFF object with one .rsrc section: the resource directory
tree, then the data, with an ADDR32NB relocation on each data entry.
"""
import pathlib, re, struct, sys

ROOT = pathlib.Path(__file__).resolve().parents[1]
ICONS = ROOT / "assets" / "icons" / "windows"
MACHINE = {"amd64": (0x8664, 0x0003), "arm64": (0xAA64, 0x0002), "386": (0x014C, 0x0007)}  # (machine, ADDR32NB)
RT_ICON, RT_GROUP_ICON, RT_VERSION, RT_MANIFEST = 3, 14, 16, 24
LANG = 0x0409  # English (US)

MANIFEST = b"""<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <assemblyIdentity type="win32" name="HarbingerIndustries.LLMDeckbuilder" version="%s" processorArchitecture="*"/>
  <trustInfo xmlns="urn:schemas-microsoft-com:asm.v3">
    <security><requestedPrivileges><requestedExecutionLevel level="asInvoker" uiAccess="false"/></requestedPrivileges></security>
  </trustInfo>
  <compatibility xmlns="urn:schemas-microsoft-com:compatibility.v1">
    <application><supportedOS Id="{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}"/></application>
  </compatibility>
</assembly>
"""


def numeric(version):
    """v1.2.3-rc4 → (1, 2, 3, 0); anything unparseable → (0, 0, 0, 0)."""
    m = re.match(r"v?(\d+)(?:\.(\d+))?(?:\.(\d+))?", version)
    return tuple(int(g or 0) for g in m.groups()) + (0,) if m else (0, 0, 0, 0)


def utf16z(s):
    return s.encode("utf-16-le") + b"\0\0"


def pad4(b):
    return b + b"\0" * (-len(b) % 4)


def ver_block(key, value=b"", text=False, children=()):
    """One VS_VERSIONINFO node: header, key, value, children, 32-bit aligned."""
    body = pad4(b"\0" * 6 + utf16z(key)) + value
    for c in children:
        body = pad4(body) + c
    value_len = len(value) // 2 if text else len(value)
    return struct.pack("<HHH", len(body), value_len, 1 if text else 0) + body[6:]


def version_info(version):
    n = numeric(version)
    ms, ls = (n[0] << 16) | n[1], (n[2] << 16) | n[3]
    fixed = struct.pack("<13I", 0xFEEF04BD, 0x00010000, ms, ls, ms, ls,
                        0x3F, 0, 0x00040004, 1, 0, 0, 0)  # VOS_NT_WINDOWS32, VFT_APP
    strings = {
        "CompanyName": "Harbinger Industries",
        "FileDescription": "LLM Deckbuilder",
        "FileVersion": version,
        "InternalName": "llm-deckbuilder",
        "LegalCopyright": "© 2026 Harbinger Industries",
        "OriginalFilename": "llm-deckbuilder.exe",
        "ProductName": "LLM Deckbuilder",
        "ProductVersion": version,
    }
    table = ver_block("040904B0", children=[ver_block(k, utf16z(v), text=True) for k, v in strings.items()])
    return ver_block("VS_VERSION_INFO", fixed, children=[
        ver_block("StringFileInfo", text=True, children=[table]),
        ver_block("VarFileInfo", text=True, children=[
            ver_block("Translation", struct.pack("<HH", LANG, 0x04B0))]),
    ])


def icons():
    """RT_ICON entries (PNG, supported since Vista) and their RT_GROUP_ICON."""
    sizes = sorted(int(p.stem) for p in ICONS.glob("*.png"))
    if not sizes:
        raise SystemExit(f"no icons in {ICONS}")
    images, group = {}, struct.pack("<HHH", 0, 1, len(sizes))
    for i, s in enumerate(sorted(sizes, reverse=True), start=1):
        data = (ICONS / f"{s}.png").read_bytes()
        images[i] = data
        group += struct.pack("<BBBBHHIH", s % 256, s % 256, 0, 0, 1, 32, len(data), i)
    return images, group


def rsrc_section(resources):
    """resources: {type: {id: bytes}} → (section bytes, offsets needing relocation)."""
    types = sorted(resources)
    # Layout: every directory table, then the data entries, then the data.
    dirs = 16 + 8 * len(types)
    for t in types:
        dirs += (16 + 8 * len(resources[t])) + len(resources[t]) * (16 + 8)
    leaves = [(t, i) for t in types for i in sorted(resources[t])]
    entries_at = dirs
    data_at, offsets = entries_at + 16 * len(leaves), {}
    pos = data_at
    for leaf in leaves:
        offsets[leaf] = pos
        pos += len(resources[leaf[0]][leaf[1]])
        pos += -pos % 8

    out, relocs = bytearray(), []
    table = lambda n: struct.pack("<IIHHHH", 0, 0, 0, 0, 0, n)
    # root → types
    out += table(len(types))
    next_dir = 16 + 8 * len(types)
    type_dirs = {}
    for t in types:
        type_dirs[t] = next_dir
        out += struct.pack("<II", t, 0x80000000 | next_dir)
        next_dir += 16 + 8 * len(resources[t])
    # types → ids → language
    lang_dirs, entry = {}, entries_at
    for t in types:
        out += table(len(resources[t]))
        for i in sorted(resources[t]):
            lang_dirs[(t, i)] = next_dir
            out += struct.pack("<II", i, 0x80000000 | next_dir)
            next_dir += 16 + 8
    for leaf in leaves:
        out += table(1) + struct.pack("<II", LANG, entry)
        entry += 16
    assert len(out) == entries_at
    for leaf in leaves:
        relocs.append(len(out))  # OffsetToData becomes an image-relative address when linked
        out += struct.pack("<IIII", offsets[leaf], len(resources[leaf[0]][leaf[1]]), 0, 0)
    for leaf in leaves:
        assert len(out) == offsets[leaf]
        out += resources[leaf[0]][leaf[1]]
        out += b"\0" * (-len(out) % 8)
    return bytes(out), relocs


def coff(section, relocs, machine, reloc_type):
    sec_at = 20 + 40
    reloc_at = sec_at + len(section)
    sym_at = reloc_at + 10 * len(relocs)
    head = struct.pack("<HHIIIHH", machine, 1, 0, sym_at, 1, 0, 0)
    shdr = struct.pack("<8sIIIIIIHHI", b".rsrc", 0, 0, len(section), sec_at, reloc_at, 0,
                       len(relocs), 0, 0x40000040)  # initialised data, readable
    rel = b"".join(struct.pack("<IIH", off, 0, reloc_type) for off in relocs)
    sym = struct.pack("<8sIhHBB", b".rsrc", 0, 1, 0, 3, 0)  # static symbol for section 1
    return head + shdr + section + rel + sym + struct.pack("<I", 4)


def main():
    if len(sys.argv) != 3 or sys.argv[2] not in MACHINE:
        raise SystemExit(__doc__)
    version, arch = sys.argv[1], sys.argv[2]
    images, group = icons()
    n = numeric(version)
    resources = {
        RT_ICON: images,
        RT_GROUP_ICON: {1: group},
        RT_VERSION: {1: version_info(version)},
        RT_MANIFEST: {1: MANIFEST % ("%d.%d.%d.%d" % n).encode()},
    }
    section, relocs = rsrc_section(resources)
    out = ROOT / f"rsrc_windows_{arch}.syso"
    out.write_bytes(coff(section, relocs, *MACHINE[arch]))
    print(f"→ {out.name} ({len(section)} bytes, {len(images)} icon sizes, version {version})")


if __name__ == "__main__":
    main()
