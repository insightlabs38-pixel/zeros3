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
start = next(i for i, l in enumerate(new) if re.match(r"^//\s*Source map\s*$", l))
changed = 0
for i in range(start, start + 200):
    m = ent.match(new[i])
    if not m:
        continue
    n = mp.get(int(m[2]))
    if n is None:
        sys.exit(f"line {m[2]} ({m[4]}) not carried")
    if n != int(m[2]):
        new[i] = f"//{str(n).rjust(len(m[1]) - 2 + len(m[2]))}{m[3]}{m[4]}"
        changed += 1
open(sys.argv[2], "w").write("\n".join(new)); print("entries renumbered:", changed)
