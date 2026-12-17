#!/usr/bin/env python3
"""Re-derive the line numbers of a file's source/test map after edits.

remap.py OLD NEW: OLD is the file as of the last commit whose map was right
(git show HEAD:zeros3.go > old), NEW is edited in place. Each map entry's
header line in OLD is found again in NEW (the same text, preceded by a
"// ===" divider, nearest the old line) and the number is rewritten."""
import re, sys
old = open(sys.argv[1]).read().split('\n')
new = open(sys.argv[2]).read().split('\n')
entry = re.compile(r'^//(\s+)(\d+)(\s{4}\S.*)$')
out, changed = [], 0
for i, line in enumerate(new):
    m = entry.match(line)
    if m and i < 400:
        n = int(m.group(2))
        if n <= 1 or n > len(old):
            out.append(line); continue
        text = old[n - 1]
        cands = [j + 1 for j in range(1, len(new)) if new[j] == text and new[j - 1].startswith('// ===')]
        if not cands:
            sys.exit(f'header {text!r} (entry {n}) not found')
        k = min(cands, key=lambda c: abs(c - n))
        if k != n:
            w = len(m.group(1)) + len(m.group(2))
            line = '//' + str(k).rjust(w) + m.group(3)
            changed += 1
    out.append(line)
open(sys.argv[2], 'w').write('\n'.join(out))
print(f'{changed} entries renumbered')
