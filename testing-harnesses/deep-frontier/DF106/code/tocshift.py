#!/usr/bin/env python3
"""Rewrite the Source map of zeros3.go from BASE's map, shifted by the edits since BASE (git diff -U0 hunks).
Edits must not touch the map's section dividers. usage: python3 -I tocshift.py BASE   (at the repository root)"""
import re, subprocess, sys
base = sys.argv[1]
diff = subprocess.run(["git", "diff", "-U0", base, "--", "zeros3.go"], capture_output=True, text=True, check=True).stdout
hunks = []
for m in re.finditer(r"^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@", diff, re.M):
    os_, ol, nl = int(m.group(1)), int(m.group(2) or 1), int(m.group(4) or 1)
    hunks.append((os_ + (1 if ol == 0 else 0), ol, nl))
def new_line(old):
    return old + sum(nl - ol for s, ol, nl in hunks if old >= s + ol)
ent = re.compile(r"^//(\s+)(\d+)(\s{4}\S.*)$")
def entries(lines):
    out, on = {}, False
    for i, l in enumerate(lines[:300]):
        if l.startswith("// Source map"): on = True
        elif on and l.startswith("// ====="): break
        elif on and ent.match(l): out[ent.match(l).group(3)] = (i, int(ent.match(l).group(2)))
    return out
old = entries(subprocess.run(["git", "show", base + ":zeros3.go"], capture_output=True, text=True, check=True).stdout.split("\n"))
src = open("zeros3.go").read().split("\n")
for title, (i, _) in entries(src).items():
    n = new_line(old[title][1])
    src[i] = "//" + " " * (3 + 6 - len(str(n))) + str(n) + title
open("zeros3.go", "w").write("\n".join(src))
