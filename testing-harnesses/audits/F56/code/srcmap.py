#!/usr/bin/env python3
"""srcmap.py FILE ORIG [--add 'HEADER_PREFIX|description']...: rewrite the "Source map" line numbers of zeros3.go.

ORIG is the file before the edit (git show BASE:zeros3.go): its rows name the header lines.

Every existing row keeps its description and is re-pointed at the section header line it named before (found again
by its exact text); --add inserts a row for a new section whose header line starts with HEADER_PREFIX. Rows are kept
in file order. Run harness/toc_check afterwards.
"""
import re, sys

path, orig = sys.argv[1], sys.argv[2]
adds = [a.split("|", 1) for a in sys.argv[4::2]] if len(sys.argv) > 3 else []
olines = open(orig).read().split("\n")
lines = open(path).read().split("\n")
row = re.compile(r"^//\s+(\d+)\s+(\S.*\S|\S)\s*$")
start = next(i for i, l in enumerate(lines) if re.match(r"^//\s*Source map\s*$", l))
rows, i = [], start + 1
first = None
while True:
    l = lines[i]
    m = row.match(l)
    if m:
        if first is None:
            first = i
        rows.append((int(m.group(1)), m.group(2)))
    elif first is not None and re.match(r"^//\s*=+\s*$", l):
        end = i
        break
    i += 1
last = first + len(rows)
# header text of every row (row 1 anchors the package doc: keep its number)
heads = [None] + [olines[n - 1] for n, _ in rows[1:]]
assert all(h.startswith("// ") for h in heads[1:]), [h for h in heads[1:] if not h.startswith("// ")]
entries = [(heads[k], rows[k][1]) for k in range(len(rows))]
for prefix, desc in adds:
    h = next(l for l in lines if l.startswith(prefix))
    entries.append((h, desc))
body = lines[:first] + ["ROW"] * len(entries) + lines[last:]
pos = []
for h, desc in entries:
    if h is None:
        pos.append((rows[0][0], desc))
    else:
        pos.append((body.index(h) + 1, desc))
pos = [pos[0]] + sorted(pos[1:])
out = lines[:first] + ["//   %6d    %s" % (n, d) for n, d in pos] + lines[last:]
open(path, "w").write("\n".join(out))
print("rows", len(pos), "added", len(adds))
