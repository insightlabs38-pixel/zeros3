#!/usr/bin/env python3
"""Builds an authentic version history for one git repository: N commits of
the first-parent history of HEAD, evenly spaced, oldest first. Each version
directory holds every tracked file at that commit whose path passes the
filters (key = path with '/' replaced by '__'); files above MAXF bytes are
skipped. Env REF picks the head (default HEAD). Usage: gen_hist.py <repo> <out> <N> [exclude-prefix,...]
Writes <out>/revs.txt (the chosen commits) and <out>/NN/ per version."""
import subprocess, os, sys
repo, out, n = sys.argv[1], sys.argv[2], int(sys.argv[3])
excl = tuple(p for p in (sys.argv[4].split(',') if len(sys.argv) > 4 else []) if p)
MAXF = 8 << 20
revs = subprocess.check_output(['git', '-C', repo, 'rev-list', '--first-parent', '--reverse', os.environ.get('REF', 'HEAD')]).decode().split()
pick = open(os.environ["REVS"]).read().split() if os.environ.get("REVS") else [revs[round(i * (len(revs) - 1) / (n - 1))] for i in range(n)]
os.makedirs(out, exist_ok=True)
open(os.path.join(out, 'revs.txt'), 'w').write('\n'.join(pick) + '\n')
for i, r in enumerate(pick):
    d = os.path.join(out, f'{i:02d}')
    os.makedirs(d, exist_ok=True)
    tree = subprocess.check_output(['git', '-C', repo, 'ls-tree', '-r', '-l', r]).decode().split('\n')
    for line in tree:
        if not line:
            continue
        meta, path = line.split('\t', 1)
        _, typ, sha, size = meta.split()
        if typ != 'blob' or size == '-' or int(size) > MAXF or path.startswith(excl):
            continue
        b = subprocess.check_output(['git', '-C', repo, 'cat-file', 'blob', sha])
        open(os.path.join(d, path.replace('/', '__')), 'wb').write(b)
