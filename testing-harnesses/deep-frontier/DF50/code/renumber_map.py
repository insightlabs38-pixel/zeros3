#!/usr/bin/env python3
"""Renumbers the zeros3.go source map (comments only) by carrying each entry's line from a reference revision
whose map was correct (the DF49 close) through a line diff. usage: python3 -I renumber_map.py OLD NEW"""
import difflib, re, sys
old = open(sys.argv[1]).read().split("\n"); new = open(sys.argv[2]).read().split("\n")
ent = re.compile(r"^(//\s+)(\d+)(\s+)(\S.*\S|\S)\s*$")
sm = difflib.SequenceMatcher(None, old, new, autojunk=False)
mp = {}
for tag, i1, i2, j1, j2 in sm.get_opcodes():
    if tag == "equal":
        for k in range(i2 - i1):
            mp[i1 + k + 1] = j1 + k + 1
def entries(L):
    start = next(i for i, l in enumerate(L) if re.match(r"^//\s*Source map\s*$", l))
    return [(i, ent.match(L[i])) for i in range(start, start + 200) if ent.match(L[i])]
olds = entries(old)
changed = 0
for (i, m), (_, om) in zip(entries(new), olds):
    assert m[4] == om[4], (m[4], om[4])
    n = mp.get(int(om[2]))
    if n is None:
        sys.exit(f"line {om[2]} ({m[4]}) not carried")
    if n != int(m[2]):
        new[i] = f"//{str(n).rjust(len(m[1]) - 2 + len(m[2]))}{m[3]}{m[4]}"
        changed += 1
open(sys.argv[2], "w").write("\n".join(new)); print("entries renumbered:", changed)
