#!/usr/bin/env python3
"""Shift the Source map line numbers of zeros3.go by the edits since BASE (git diff -U0 hunks).
usage: python3 -I tocshift.py BASE   (run at the repository root)"""
import re, subprocess, sys
base = sys.argv[1]
diff = subprocess.run(["git", "diff", "-U0", base, "--", "zeros3.go"], capture_output=True, text=True, check=True).stdout
hunks = [tuple(int(x or 1) for x in m.groups()) for m in re.finditer(r"^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@", diff, re.M)]
def new_line(old):
    shift = 0
    for os_, ol, ns, nl in hunks:
        if ol == 0: os_ += 1  # pure insertion after line os_
        if old >= os_ + ol: shift += nl - ol
    return old + shift
old_src = subprocess.run(["git", "show", base + ":zeros3.go"], capture_output=True, text=True, check=True).stdout.split("\n")
src = open("zeros3.go").read().split("\n")
out, in_map = [], False
for i, l in enumerate(src):
    if l.startswith("// Source map"): in_map = True
    m = re.match(r"^//(\s+)(\d+)(\s{4}.*)$", l) if in_map else None
    if m and i < 200:
        # the map at BASE claimed old line numbers; map each to its new position
        l = "//%s%d%s" % (m.group(1)[: len(m.group(1)) - (len(str(new_line(int(m.group(2))))) - len(m.group(2)))], new_line(int(m.group(2))), m.group(3))
    if in_map and l.startswith("// ====="): in_map = False
    out.append(l)
open("zeros3.go", "w").write("\n".join(out))
