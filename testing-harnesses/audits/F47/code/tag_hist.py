#!/usr/bin/env python3
"""Version history from git tags (one version directory per tag, in the given order): every blob of the tag's
tree up to 8 MiB, key = path with '/' replaced by '__'. usage: tag_hist.py REPO OUT TAG [TAG ...]"""
import os, subprocess, sys
repo, out, tags = sys.argv[1], sys.argv[2], sys.argv[3:]
MAXF = 8 << 20
os.makedirs(out, exist_ok=True)
open(os.path.join(out, 'revs.txt'), 'w').write('\n'.join(tags) + '\n')
for i, tag in enumerate(tags):
    d = os.path.join(out, f'{i:02d}')
    os.makedirs(d, exist_ok=True)
    tree = subprocess.check_output(['git', '-C', repo, 'ls-tree', '-r', '-l', tag]).decode().split('\n')
    blobs = []
    for line in tree:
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
        n = int(hdr[2]); b = p.stdout.read(n); p.stdout.read(1)
        open(os.path.join(d, path.replace('/', '__')), 'wb').write(b)
    p.stdin.close(); p.wait()
