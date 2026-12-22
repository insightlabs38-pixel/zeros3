#!/usr/bin/env python3
"""Fold zeros3_protect.go (developed beside zeros3.go) into the one engine file as section 16j, just before
section 17 (lifecycle/main); add its imports to zeros3.go's import block; renumber the source map at the top of
the file for every line the hooks and the section moved, and add the section's row.
usage: merge_into_engine.py REPO_DIR"""
import difflib, os, re, sys

repo = sys.argv[1]
eng = os.path.join(repo, 'zeros3.go')
part = os.path.join(repo, 'zeros3_protect.go')
s = open(eng).read()
t = open(part).read()
m = re.search(r'\nimport \((.*?)\n\)\n', t, re.S)
imports = {l.strip() for l in m.group(1).strip().splitlines() if l.strip()}
body = t[m.end():].strip('\n') + '\n'
body = body.replace('// 18. Pack protection sets', '// 16j. Pack protection sets', 1)
mm = re.search(r'\nimport \((.*?)\n\)\n', s, re.S)
have = {l.strip() for l in mm.group(1).strip().splitlines() if l.strip()}
missing = sorted(imports - have)
if missing:
    block = mm.group(1).rstrip('\n') + '\n' + '\n'.join('\t' + x for x in missing)
    s = s[:mm.start()] + '\nimport (' + block + '\n)\n' + s[mm.end():]
marker = '// =============================================================================\n// 17. Lifecycle / main'
i = s.find(marker)
if i < 0:
    raise SystemExit('section 17 marker not found')
s = s[:i] + body + '\n' + s[i:]
# Renumber the source map: old line -> new line through the diff of the pre-merge base (git HEAD) and the new text.
import subprocess
old = subprocess.check_output(['git', '-C', repo, 'show', 'HEAD:zeros3.go']).decode().split('\n')
new = s.split('\n')
mp = {}
for tag, i1, i2, j1, j2 in difflib.SequenceMatcher(None, old, new, autojunk=False).get_opcodes():
    if tag == 'equal':
        for x in range(i2 - i1):
            mp[i1 + x + 1] = j1 + x + 1
lines = s.split('\n')
start = next(n for n, l in enumerate(lines) if l.strip() == '//   -----    ---------')
sec = next(n for n, l in enumerate(lines) if l.startswith('// 16j. Pack protection sets')) + 1  # 1-based title line
rows = []
n = start + 1
while re.match(r'//\s+\d+    \S', lines[n]):
    mt = re.match(r'//(\s+)(\d+)(\s+)(.*)', lines[n])
    ol = int(mt.group(2))
    est = mp.get(ol)
    text = old[ol - 1]
    cands = [x + 1 for x, l in enumerate(new) if l == text]
    if est is None and not cands:
        raise SystemExit(f'source map line {ol} did not survive the merge')
    nl = min(cands, key=lambda c: abs(c - (est or ol))) if cands else est
    rows.append((nl, mt.group(4)))
    n += 1
end = n
rows.append((sec, 'Pack protection sets: per-pack RS(k,m) columns, slice digests, domains, repair (`zeros3 protect`, F47)'))
rows.sort()
# the new row itself moves every line below the map down by one
rows = [(a + 1 if a > start + 1 else a, b) for a, b in rows]
lines[start + 1:end] = ['//%9d    %s' % (a, b) for a, b in rows]
s = '\n'.join(lines)
open(eng, 'w').write(s)
os.remove(part)
print('merged; imports added', missing, '; source map rows', len(rows))
