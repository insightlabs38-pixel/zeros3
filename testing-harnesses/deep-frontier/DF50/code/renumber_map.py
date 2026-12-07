#!/usr/bin/env python3
"""Renumbers the zeros3.go source map (comments only): each entry points at the line of its section title,
which follows a '// ===' divider. usage: python3 -I renumber_map.py zeros3.go"""
import re, sys
p = sys.argv[1]; L = open(p).read().split("\n")
bar = re.compile(r"^//\s*=+\s*$"); ent = re.compile(r"^(//\s+)(\d+)(\s+)(\S.*\S|\S)\s*$")
start = next(i for i, l in enumerate(L) if re.match(r"^//\s*Source map\s*$", l))
titles = {}
for i in range(1, len(L)):
    if bar.match(L[i - 1]) and L[i].startswith("// "):
        titles.setdefault(L[i][3:].strip(), i + 1)
changed = 0
for i in range(start, start + 200):
    m = ent.match(L[i])
    if not m or m[4] == "Subsystem":
        continue
    t = m[4]
    n = 1 if m[2] == "1" else next((v for k, v in titles.items() if k == t or k.startswith(t)), None)
    if n is None:
        sys.exit(f"no section for {t!r}")
    if int(m[2]) != n:
        w = len(m[1]) + len(m[2]) + len(m[3]) - 1
        L[i] = (f"//{str(n).rjust(w - 2 - len(m[3]) + len(m[3]))}" if False else f"//{str(n).rjust(len(m[1]) - 2 + len(m[2]))}{m[3]}{t}")
        changed += 1
open(p, "w").write("\n".join(L)); print("entries renumbered:", changed)
