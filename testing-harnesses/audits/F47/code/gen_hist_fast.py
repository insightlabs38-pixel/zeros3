#!/usr/bin/env python3
"""gen_hist.py with one `git cat-file --batch` per version (same commit selection: N evenly spaced first-parent
commits of HEAD, oldest first; key = path with '/' -> '__'; files above 8 MiB skipped).
usage: gen_hist_fast.py <repo> <out> <N> [exclude-prefix,...]"""
import os, subprocess, sys
repo, out, n = sys.argv[1], sys.argv[2], int(sys.argv[3])
excl = tuple(p for p in (sys.argv[4].split(',') if len(sys.argv) > 4 else []) if p)
MAXF = 8 << 20
revs = subprocess.check_output(['git', '-C', repo, 'rev-list', '--first-parent', '--reverse', 'HEAD']).decode().split()
pick = [revs[round(i * (len(revs) - 1) / (n - 1))] for i in range(n)]
os.makedirs(out, exist_ok=True)
open(os.path.join(out, 'revs.txt'), 'w').write('\n'.join(pick) + '\n')
for i, r in enumerate(pick):
    d = os.path.join(out, f'{i:02d}')
    os.makedirs(d, exist_ok=True)
    blobs = []
    for line in subprocess.check_output(['git', '-C', repo, 'ls-tree', '-r', '-l', r]).decode().split('\n'):
        if not line:
            continue
        meta, path = line.split('\t', 1)
        _, typ, sha, size = meta.split()
        if typ == 'blob' and size != '-' and int(size) <= MAXF and not path.startswith(excl):
            blobs.append((sha, path))
    p = subprocess.Popen(['git', '-C', repo, 'cat-file', '--batch'], stdin=subprocess.PIPE, stdout=subprocess.PIPE)
    for sha, path in blobs:
        p.stdin.write((sha + '\n').encode()); p.stdin.flush()
        hdr = p.stdout.readline().split()
        nb = int(hdr[2]); b = p.stdout.read(nb); p.stdout.read(1)
        open(os.path.join(d, path.replace('/', '__')), 'wb').write(b)
    p.stdin.close(); p.wait()
