#!/usr/bin/env python3
"""tocfix.py BEFORE AFTER: rewrite the "Source map" line numbers at the top of AFTER (zeros3.go)
after a patch, so harness/toc_check passes again. BEFORE is the same file before the patch, with a
valid map. Every entry's line moves by the net lines the patch added or removed above it (from
`diff` hunks); the map block itself is not resized (only numbers change). Prints one line per
moved entry and rewrites AFTER in place."""
import re, subprocess, sys
before, after = sys.argv[1], sys.argv[2]
d = subprocess.run(['diff', '-U0', before, after], capture_output=True, text=True).stdout
hunks = []  # (old_start, old_len, new_len)
for m in re.finditer(r'^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@', d, re.M):
    os_, ol = int(m.group(1)), int(m.group(2) or 1)
    nl = int(m.group(4) or 1)
    hunks.append((os_, ol, nl))
entry = re.compile(r'^(//\s+)(\d+)(\s+\S.*)$')
lines = open(after).read().split('\n')
in_map, moved, seen = False, 0, False
for i, l in enumerate(lines[:400]):
    if re.match(r'^//\s*Source map\s*$', l):
        in_map = True
        continue
    if not in_map:
        continue
    m = entry.match(l)
    if not m:
        if seen and re.match(r'^//\s*=+\s*$', l):
            break  # the bar that closes the map
        continue
    seen = True
    old = int(m.group(2))
    shift = 0
    for os_, ol, nl in hunks:
        # a pure insertion (ol == 0) after line os_ sits above old when os_ < old;
        # a change or deletion of lines [os_, os_+ol) sits above old when os_+ol <= old
        end = os_ + ol if ol else os_ + 1
        if end <= old:
            shift += nl - ol
        elif os_ <= old < os_ + ol:
            sys.exit(f'entry {old} {m.group(3).strip()!r}: the patch changes the header line itself')
    if shift:
        lines[i] = f'{m.group(1)}{old + shift}{m.group(3)}'
        moved += 1
        print(f'{old} -> {old + shift} {m.group(3).strip()[:60]}')
open(after, 'w').write('\n'.join(lines))
print(f'moved {moved} entries', file=sys.stderr)
