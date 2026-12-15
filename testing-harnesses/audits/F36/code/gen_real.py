#!/usr/bin/env python3
"""Builds the real version sets from this repository: 40 commits of
research/next touching zeros3.go or zeros3_test.go, evenly spaced (listed in
real-revs.txt). dev = non-test .go and .md files, held = *_test.go files
(testing-harnesses and testdata left out). Usage: gen_real.py <repo> <out>."""
import subprocess, os, sys
repo, out = sys.argv[1], sys.argv[2]
revs = open(os.path.join(os.path.dirname(__file__), 'real-revs.txt')).read().split()
for i, r in enumerate(revs):
    files = subprocess.check_output(['git', '-C', repo, 'ls-tree', '-r', '--name-only', r]).decode().split('\n')
    for s in ('dev', 'held'):
        os.makedirs(f'{out}/{s}/{i:02d}', exist_ok=True)
    for f in files:
        if not f or f.startswith(('testing-harnesses', 'testdata')):
            continue
        s = 'held' if f.endswith('_test.go') else 'dev' if f.endswith(('.go', '.md')) else None
        if s:
            b = subprocess.check_output(['git', '-C', repo, 'show', f'{r}:{f}'])
            open(f'{out}/{s}/{i:02d}/' + f.replace('/', '__'), 'wb').write(b)
