#!/usr/bin/env python3
"""srcmap.py FILE ORIG [--add 'HEADER_PREFIX|description']...: rewrite the "Source map" of zeros3.go.

ORIG is the file before the edit (git show BASE:zeros3.go), whose map is correct: every row of ORIG's map is
re-pointed at the header line it named in ORIG (found again in FILE by its exact text), and --add inserts a row
for a new section whose header line starts with HEADER_PREFIX. FILE's own map block is replaced. Run
harness/toc_check afterwards.
"""
import re, sys

path, orig = sys.argv[1], sys.argv[2]
adds = [a.split("|", 1) for a in sys.argv[4::2]] if len(sys.argv) > 3 else []
row = re.compile(r"^//\s+(\d+)\s+(\S.*\S|\S)\s*$")


def block(L):
    s = next(i for i, l in enumerate(L) if re.match(r"^//\s*Source map\s*$", l))
    i = s
    while not row.match(L[i]):
        i += 1
    j = i
    while row.match(L[j]):
        j += 1
    return i, j


olines = open(orig).read().split("\n")
lines = open(path).read().split("\n")
oi, oj = block(olines)
rows = [(int(row.match(l).group(1)), row.match(l).group(2)) for l in olines[oi:oj]]
heads = [None] + [olines[n - 1] for n, _ in rows[1:]]
assert all(h.startswith("// ") for h in heads[1:])
entries = [(heads[k], rows[k][1]) for k in range(len(rows))]
for prefix, desc in adds:
    h = next(l for l in lines if l.startswith(prefix))
    entries.append((h, desc))
ni, nj = block(lines)
body = lines[:ni] + ["ROW"] * len(entries) + lines[nj:]
pos = [(rows[0][0], entries[0][1])] + sorted((body.index(h) + 1, d) for h, d in entries[1:])
out = lines[:ni] + ["//   %6d    %s" % (n, d) for n, d in pos] + lines[nj:]
open(path, "w").write("\n".join(out))
print("rows", len(pos), "added", len(adds))
