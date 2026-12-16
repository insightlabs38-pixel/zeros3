#!/usr/bin/env python3
"""mkman.py OUT.tsv MODE ROOT [glob...]: write a lab manifest (key, version_index, version, sha256, size, path).
MODE files: each file is its own key (granule archive), version index = sorted order.
MODE history KEY: every file is a new version of KEY, in sorted order.
MODE tree: ROOT/<snap>/<rel path>: key = rel path, version = snapshot (sorted); a snapshot re-PUTs every object."""
import sys, os, glob, hashlib
out, mode, root = sys.argv[1], sys.argv[2], sys.argv[3]
rows = []
def sha(p):
    return hashlib.sha256(open(p, 'rb').read()).hexdigest()
if mode == 'files':
    fs = sorted(glob.glob(os.path.join(root, sys.argv[4] if len(sys.argv) > 4 else '*')))
    for i, p in enumerate(fs):
        rows.append((os.path.basename(p), i, 'v%d' % i, sha(p), os.path.getsize(p), os.path.abspath(p)))
elif mode == 'history':
    key = sys.argv[4]
    fs = sorted(glob.glob(os.path.join(root, sys.argv[5] if len(sys.argv) > 5 else '*')))
    for i, p in enumerate(fs):
        rows.append((key, i, os.path.basename(p), sha(p), os.path.getsize(p), os.path.abspath(p)))
elif mode == 'tree':
    snaps = sorted(d for d in os.listdir(root) if os.path.isdir(os.path.join(root, d)))
    for i, s in enumerate(snaps):
        for dp, _, fns in os.walk(os.path.join(root, s)):
            for fn in sorted(fns):
                p = os.path.join(dp, fn)
                rows.append((os.path.relpath(p, os.path.join(root, s)), i, s, sha(p), os.path.getsize(p), os.path.abspath(p)))
with open(out, 'w') as f:
    for r in rows:
        f.write('\t'.join(map(str, r)) + '\n')
print(out, len(rows), sum(r[4] for r in rows))
