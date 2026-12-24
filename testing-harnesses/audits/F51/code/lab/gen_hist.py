#!/usr/bin/env python3
"""Authentic version history from a bare git repo: N evenly spaced first-parent commits of HEAD, oldest first.
Each version is a directory of regular files; key = path with '/' -> '__'; files above 8 MiB skipped.
usage: [REV=ref] [LAST=n] gen_hist.py <bare-repo> <out> <N>   (after F47 code/gen_hist_fast.py)
F50: LAST=n restricts the choice to the newest n first-parent commits (versions of one branch's recent life).
F51: SKIPNEWEST=n drops the newest n commits first (an older window of the same project)."""
import os, subprocess, sys
repo, out, n = sys.argv[1], sys.argv[2], int(sys.argv[3])
MAXF = 8 << 20
revs = subprocess.check_output(['git', '-C', repo, 'rev-list', '--first-parent', '--reverse', os.environ.get('REV', 'HEAD')]).decode().split()
if int(os.environ.get('SKIPNEWEST', '0')) > 0:
    revs = revs[:-int(os.environ['SKIPNEWEST'])]
if int(os.environ.get('LAST', '0')) > 0:
    revs = revs[-int(os.environ['LAST']):]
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
        if typ == 'blob' and size != '-' and int(size) <= MAXF:
            blobs.append((sha, path))
    p = subprocess.Popen(['git', '-C', repo, 'cat-file', '--batch'], stdin=subprocess.PIPE, stdout=subprocess.PIPE)
    for sha, path in blobs:
        p.stdin.write((sha + '\n').encode()); p.stdin.flush()
        hdr = p.stdout.readline().split()
        nb = int(hdr[2]); b = p.stdout.read(nb); p.stdout.read(1)
        open(os.path.join(d, path.replace('/', '__')), 'wb').write(b)
    p.stdin.close(); p.wait()
