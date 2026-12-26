#!/usr/bin/env python3
"""map.py PIN_ZEROS3_GO: renumbers the source map of ./zeros3.go. An entry of the pin points at a line; it is found again by its text and the next four lines."""
import re, sys
old, new = open(sys.argv[1]).read().split("\n"), open("zeros3.go").read().split("\n")
ent = re.compile(r"^//( +)(\d+)(    )(\S.*)$")
def entries(l):
    at = next(i for i, x in enumerate(l) if x == "// Source map")
    return {m[4]: i for i in range(at, at + 200) if (m := ent.match(l[i]))}
MINE = "Patches: differences of contents as VCDIFF files, made from rows, applied to any root (`zeros3 patch`, DF210)"
if MINE not in entries(new):
    new.insert(entries(new)["CLI dispatch, HTTP server/startup, and main"], f"//{0:>9}    {MINE}")
where = {}
for i in range(len(new) - 4):
    where.setdefault(tuple(new[i:i + 5]), []).append(i + 1)
def find(n):
    l = where.get(tuple(old[n - 1:n + 4]), [])
    assert l, (n, old[n - 1])
    return min(l, key=lambda x: abs(x - n))
o = entries(old)
for what, i in entries(new).items():
    n = next(k + 1 for k, x in enumerate(new) if x.startswith("// 16zz. Patches")) if what == MINE else find(int(ent.match(old[o[what]])[2]))
    if what in o and int(ent.match(old[o[what]])[2]) == 1: n = 1
    new[i] = f"//{n:>9}    {what}"
open("zeros3.go", "w").write("\n".join(new))
