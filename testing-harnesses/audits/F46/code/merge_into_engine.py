#!/usr/bin/env python3
"""Fold the F46 section files (developed beside zeros3.go) into the one engine file, before the CLI/main section,
add their imports to zeros3.go's import block, and record section 18 in the source map.
usage: merge_into_engine.py REPO_DIR"""
import os, re, sys

repo = sys.argv[1]
eng = os.path.join(repo, 'zeros3.go')
s = open(eng).read()
parts = ['zeros3_volume.go', 'zeros3_snapview.go', 'zeros3_volcli.go']
imports, bodies = set(), []
for p in parts:
    t = open(os.path.join(repo, p)).read()
    m = re.search(r'\nimport \((.*?)\n\)\n', t, re.S)
    for line in m.group(1).strip().splitlines():
        imports.add(line.strip())
    head = t[:m.start()]
    head = head.replace('package main\n', '', 1).strip('\n')
    bodies.append((head + '\n' if head else '') + t[m.end():].strip('\n') + '\n')
m = re.search(r'\nimport \((.*?)\n\)\n', s, re.S)
have = {l.strip() for l in m.group(1).strip().splitlines() if l.strip()}
missing = sorted(imports - have)
if missing:
    block = m.group(1).rstrip('\n') + '\n' + '\n'.join('\t' + x for x in missing)
    s = s[:m.start()] + '\nimport (' + block + '\n)\n' + s[m.end():]
marker = '// =============================================================================\n// 17. Lifecycle / main'
i = s.find(marker)
if i < 0:
    raise SystemExit('section 17 marker not found')
s = s[:i] + '\n'.join(bodies) + '\n' + s[i:]
for p in parts:
    os.remove(os.path.join(repo, p))
open(eng, 'w').write(s)
print('merged', parts, 'imports added', missing)
