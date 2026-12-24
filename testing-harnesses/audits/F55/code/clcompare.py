#!/usr/bin/env python3
"""Compare guest-cluster censuses (qcow2.py clusters) of successive images: what a new image shares with the one
before it, at the same guest offset, anywhere, and as identical host (compressed) bytes."""
import json, sys
def load(p):
    return [json.loads(l) for l in open(p)]
prev = None
for p in sys.argv[1:]:
    cur = load(p)
    data = [r for r in cur if 'l' in r and not r['z']]
    lb = sum(1 for r in data) * 65536
    out = dict(image=p.split('.')[0], data_clusters=len(data), host_bytes=sum(r['n'] for r in data))
    if prev:
        pos = {r['c']: r['l'] for r in prev if 'l' in r}
        anyl = {r['l'] for r in prev if 'l' in r}
        anyh = {r['h'] for r in prev if 'h' in r}
        same = [r for r in data if pos.get(r['c']) == r['l']]
        moved = [r for r in data if pos.get(r['c']) != r['l'] and r['l'] in anyl]
        new = [r for r in data if r['l'] not in anyl]
        out.update(same_pos=len(same), moved=len(moved), new=len(new),
                   host_same_bytes=sum(r['n'] for r in data if r['h'] in anyh),
                   new_host_bytes=sum(r['n'] for r in new))
    print(json.dumps(out))
    prev = cur
