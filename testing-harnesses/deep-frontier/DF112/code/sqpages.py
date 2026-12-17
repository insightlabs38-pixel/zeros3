#!/usr/bin/env python3
"""DF112 SQLite page identity probe over a version TSV (key, vi, vN, sha, size, path); reads bytes only.
Per version: page size, pages, page kinds, pages equal at the same number in the previous version, equal
anywhere in any earlier version (relocated), new pages, and for changed same-number pages the differing bytes
and how many of the page's cell payloads (>= 16 B, by cell pointer) exist byte-exact in an earlier version."""
import sys, struct, collections, zlib
def pages(b):
    ps = struct.unpack('>H', b[16:18])[0]; ps = 65536 if ps == 1 else ps
    return ps, [b[i:i+ps] for i in range(0, len(b) - len(b) % ps, ps)]
def kind(pg, i):
    o = 100 if i == 0 else 0
    t = pg[o] if len(pg) > o else 0
    return {2: 'idx-int', 5: 'tab-int', 10: 'idx-leaf', 13: 'tab-leaf'}.get(t, 'other')
def cells(pg, i):
    o = 100 if i == 0 else 0
    t = pg[o]
    if t not in (2, 5, 10, 13): return []
    n = struct.unpack('>H', pg[o+3:o+5])[0]; h = 12 if t in (2, 5) else 8
    ptrs = [struct.unpack('>H', pg[o+h+2*k:o+h+2*k+2])[0] for k in range(min(n, (len(pg)-o-h)//2))]
    s = sorted(set(p for p in ptrs if 0 < p < len(pg)))
    out = []
    for k, p in enumerate(s):
        e = s[k+1] if k+1 < len(s) else len(pg)
        out.append(pg[p:e])
    return out
rows = [l.rstrip('\n').split('\t') for l in open(sys.argv[1])]
seen = set(); seencell = set(); prev = None
for r in rows:
    b = open(r[5], 'rb').read(); ps, pgs = pages(b)
    same = reloc = new = 0; diffb = 0; kinds = collections.Counter(); ck = cr = 0; newbytes = 0; cz = 0
    for i, pg in enumerate(pgs):
        kinds[kind(pg, i)] += 1
        if prev and i < len(prev) and prev[i] == pg: same += 1
        elif pg in seen: reloc += 1
        else:
            new += 1; newbytes += len(pg)
            if prev and i < len(prev): diffb += sum(1 for x, y in zip(pg, prev[i]) if x != y)
            for c in cells(pg, i):
                if len(c) >= 16:
                    ck += 1; cr += c in seencell
    for i, pg in enumerate(pgs):
        seen.add(pg)
        for c in cells(pg, i):
            if len(c) >= 16: seencell.add(c)
    fl = struct.unpack('>I', b[36:40])[0]
    print(f"{r[0]}\tv{r[1]}\tsize={len(b)}\tps={ps}\tpages={len(pgs)}\tfree={fl}\tsame_pos={same}\trelocated={reloc}\tnew={new}\tnew_z6={len(zlib.compress(b''.join(p for i,p in enumerate(pgs) if p not in (prev or [])) or b'',6))}\tdiff_bytes_in_new_same_no={diffb}\tnew_cells={ck}\treused_cells={cr}\t" + ' '.join(f'{k}={v}' for k, v in sorted(kinds.items())))
    prev = pgs
