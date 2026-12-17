#!/usr/bin/env python3
# tocshift.py BASE_REV [FILE] : move the FILE (default zeros3.go) "Source map" line numbers by the inserted/deleted lines of
# `git diff -U0 BASE_REV -- zeros3.go` (the map was correct at BASE_REV). toc_check verifies the result.
import re, subprocess, sys
F = sys.argv[2] if len(sys.argv) > 2 else "zeros3.go"
d = subprocess.run(["git", "diff", "-U0", sys.argv[1], "--", F], capture_output=True, text=True).stdout
hunks = [(int(m[1]), int(m[2] or 1), int(m[4] or 1)) for m in re.finditer(r'^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@', d, re.M)]
def mp(L):
    return L + sum(nc - oc for os_, oc, nc in hunks if (os_ + oc - 1 < L if oc else os_ < L))
lines = open(F).read().split("\n")
for i in range(90, 400):
    m = re.match(r'^(//\s+)(\d+)(\s+)(\S.*)$', lines[i])
    if m and mp(int(m[2])) != int(m[2]):
        n = str(mp(int(m[2]))); w = len(m[2]) + len(m[3])
        pre = m[1][:len(m[1]) - max(0, len(n) - len(m[2]))] if len(n) > len(m[2]) else m[1] + " " * (len(m[2]) - len(n))
        lines[i] = pre + n + m[3] + m[4]
open(F, "w").write("\n".join(lines))
