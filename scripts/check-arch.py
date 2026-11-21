#!/usr/bin/env python3
"""Check every release archive holds a binary for the right OS and CPU.

    scripts/check-arch.py dist/

Reads the executable headers (ELF / Mach-O / PE); doesn't run anything.
Also checks the macOS arm64 build carries a code signature (Apple Silicon
refuses to run unsigned code; Go's linker adds an ad-hoc one), the Mac
archives hold a complete LLM Deckbuilder.app plus the Terminal shortcut, and
the Windows .exe has its icon and version details built in."""
import io, posixpath, struct, sys, tarfile, zipfile, pathlib

WANT = {
    ("linux", "amd64"): ("ELF", 62), ("linux", "arm64"): ("ELF", 183),
    ("darwin", "amd64"): ("Mach-O", 0x01000007), ("darwin", "arm64"): ("Mach-O", 0x0100000C),
    ("windows", "amd64"): ("PE", 0x8664), ("windows", "arm64"): ("PE", 0xAA64),
}

def inspect(data):
    if data[:4] == b"\x7fELF":
        return "ELF", struct.unpack_from("<H", data, 18)[0], None
    if struct.unpack_from("<I", data, 0)[0] == 0xFEEDFACF:
        cpu = struct.unpack_from("<I", data, 4)[0]
        ncmds, off, signed = struct.unpack_from("<I", data, 16)[0], 32, False
        for _ in range(ncmds):
            cmd, size = struct.unpack_from("<II", data, off)
            signed |= cmd == 0x1D  # LC_CODE_SIGNATURE
            off += size
        return "Mach-O", cpu, signed
    if data[:2] == b"MZ":
        pe = struct.unpack_from("<I", data, 0x3C)[0]
        return "PE", struct.unpack_from("<H", data, pe + 4)[0], None
    return "unknown", None, None

def windows_resources(data):
    """Resource types in a PE file's .rsrc section, e.g. {3: icon, 14: icon group, 16: version}."""
    pe = struct.unpack_from("<I", data, 0x3C)[0]
    nsec, optsz = struct.unpack_from("<H", data, pe + 6)[0], struct.unpack_from("<H", data, pe + 20)[0]
    dd = pe + 24 + (112 if struct.unpack_from("<H", data, pe + 24)[0] == 0x20B else 96)
    rva = struct.unpack_from("<I", data, dd + 16)[0]
    for i in range(nsec):
        _, vsz, va, _, raw = struct.unpack_from("<8sIIII", data, pe + 24 + optsz + 40 * i)
        if rva and va <= rva < va + vsz:
            base = raw + rva - va
            named, ids = struct.unpack_from("<HH", data, base + 12)
            return {struct.unpack_from("<I", data, base + 16 + 8 * k)[0] for k in range(named, named + ids)}
    return set()

def binary_from(path):
    """(binary bytes, problems with the archive's layout)"""
    if path.suffix == ".zip":
        with zipfile.ZipFile(path) as z:
            name = next(n for n in z.namelist() if n.endswith("llm-deckbuilder.exe"))
            data = z.read(name)
            missing = {3: "icon", 14: "icon group", 16: "version details"}.keys() - windows_resources(data)
            return data, [f"exe lacks resource type {sorted(missing)}"] if missing else []
    with tarfile.open(path) as t:
        members = {m.name: m for m in t.getmembers()}
        member = next(m for m in members.values() if m.name.endswith("/llm-deckbuilder"))
        problems = []
        if member.issym():  # macOS: shortcut into the .app
            target = posixpath.normpath(posixpath.join(posixpath.dirname(member.name), member.linkname))
            if target not in members:
                raise SystemExit(f"{path.name}: shortcut points at missing {member.linkname}")
            app = target.split("/Contents/")[0]
            for need in ("/Contents/Info.plist", "/Contents/Resources/AppIcon.icns"):
                if app + need not in members:
                    problems.append(f"missing {need.lstrip('/')} in .app")
            member = members[target]
        if not member.mode & 0o111:
            raise SystemExit(f"{path.name}: binary is not executable in the archive")
        return t.extractfile(member).read(), problems

failed = 0
archives = sorted(p for p in pathlib.Path(sys.argv[1] if len(sys.argv) > 1 else "dist").iterdir() if p.suffix in (".zip", ".gz"))
for a in archives:
    os_, arch = a.name.replace(".tar.gz", "").replace(".zip", "").split("-")[-2:]
    data, problems = binary_from(a)
    fmt, machine, signed = inspect(data)
    want = WANT[(os_, arch)]
    ok = (fmt, machine) == want and not (os_ == "darwin" and arch == "arm64" and not signed) and not problems
    note = (" signed (ad-hoc)" if signed else "") + (" .app ok" if os_ == "darwin" and not problems else "") \
        + (" icon+version ok" if os_ == "windows" and not problems else "") + "".join(f" — {p}" for p in problems)
    print(f"  {'ok ' if ok else 'BAD'} {a.name:<50} {fmt} 0x{machine:X}{note}")
    failed += not ok
if not archives:
    raise SystemExit("no archives found")
sys.exit(1 if failed else 0)
