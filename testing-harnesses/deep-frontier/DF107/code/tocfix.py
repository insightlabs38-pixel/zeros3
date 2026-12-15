#!/usr/bin/env python3
"""tocfix.py BASE [FILE]: rewrite the Source/Test map of FILE (default zeros3.go) from the map at git revision BASE:
each entry's line is found again by the text of the section-header line it named at BASE (which must still occur
exactly once right after a '// ===' divider, or exactly once anywhere). Run at the repository root: python3 -I tocfix.py BASE"""
import re, subprocess, sys
base, path = sys.argv[1], (sys.argv[2] if len(sys.argv) > 2 else "zeros3.go")
old = subprocess.run(["git", "show", f"{base}:{path}"], capture_output=True, text=True, check=True).stdout.split("\n")
cur = open(path).read().split("\n")
entry = re.compile(r"^//(\s+)(\d+)(\s{4}.*)$")
bar = re.compile(r"^//\s*=+\s*$")
def mapped(lines):
    out, on = [], False
    for i, l in enumerate(lines[:300]):
        if re.match(r"^//\s*(Source map|Test map)\s*$", l): on = True; continue
        if on and bar.match(l) and out: break
        m = entry.match(l) if on else None
        if m: out.append((i, int(m.group(2))))
    return out
heads, anyl = {}, {}
for i, l in enumerate(cur):
    anyl.setdefault(l, []).append(i + 1)
    if i > 0 and bar.match(cur[i - 1]) and l.startswith("//"):
        heads.setdefault(l, []).append(i + 1)
oldmap, curmap = mapped(old), mapped(cur)
assert len(oldmap) == len(curmap), "map entry count changed"
for (_, n_old), (ci, _) in zip(oldmap, curmap):
    text = old[n_old - 1]
    hits = heads.get(text, []) or anyl.get(text, [])
    if len(hits) != 1:
        sys.exit(f"section header {text!r} found {len(hits)} times")
    m = entry.match(cur[ci])
    new = str(hits[0])
    pad = m.group(1)[: max(1, len(m.group(1)) - (len(new) - len(m.group(2))))] if len(new) >= len(m.group(2)) else m.group(1) + " " * (len(m.group(2)) - len(new))
    cur[ci] = f"//{pad}{new}{m.group(3)}"
open(path, "w").write("\n".join(cur))
