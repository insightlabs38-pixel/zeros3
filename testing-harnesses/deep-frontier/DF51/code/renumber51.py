"""Renumber zeros3.go's Source map after edits: an entry whose line is no longer preceded by a section divider
moves to the line, nearest to its old number, that holds the old line's text after a divider.
usage: python3 -I renumber51.py OLD_ZEROS3_GO NEW_ZEROS3_GO   (rewrites NEW in place)"""
import re, sys
old = open(sys.argv[1]).read().split('\n'); new = open(sys.argv[2]).read().split('\n')
bar = re.compile(r'^//\s*=+\s*$'); ent = re.compile(r'^(//\s+)(\d+)(\s+\S.*)$')
start = next(i for i, l in enumerate(new) if re.match(r'^//\s*Source map\s*$', l)); seen = False; n_changed = 0
for i in range(start + 1, len(new)):
    m = ent.match(new[i])
    if not m:
        if bar.match(new[i]) and seen: break
        continue
    seen = True; n = int(m.group(2))
    if n == 1 or bar.match(new[n - 2]): continue
    c = [j for j, l in enumerate(new) if l == old[n - 1] and j > 0 and bar.match(new[j - 1])]
    j = min(c, key=lambda j: abs(j + 1 - n)); new[i] = m.group(1) + str(j + 1) + m.group(3); n_changed += 1
open(sys.argv[2], 'w').write('\n'.join(new)); print('renumbered', n_changed)
