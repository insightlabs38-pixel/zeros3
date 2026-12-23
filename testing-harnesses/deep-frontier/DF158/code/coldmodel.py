#!/usr/bin/env python3
"""coldmodel.py READER.PY ARCHIVE KEY...: MODEL, not a measurement. The byte ranges the native reader needs for one file of the last
snapshot or tree, for that whole root, and for everything, joined where they are neighbours; then time and price with stated constants:
first byte 60 ms, 80 MB/s per stream, one stream; S3 Standard-IA like: 1.0 USD per million GETs, 0.01 USD per GB read."""
import json, os, sys
src = open(sys.argv[1]).read().split('if __name__ ==')[0]; ns = {}; exec(src, ns)
rd = ns['Reader']([sys.argv[2]]); a = rd.a; size = os.path.getsize(sys.argv[2])
root = [r for r in a.head['roots'] if r['kind'] != 'volume'][-1]
rows = {t: [r for r in a.rows if r[0] == t] for t in range(1, 6)}
end = rows[5][-1][4] + rows[5][-1][5]
data = [r for f, r in a.blocks if a.rec(f)[2] == 1]; meta = [r for f, r in a.blocks if a.rec(f)[2] != 1]
base = [(size - 2048, size), (end, size - 2048), (rows[2][0][4], rows[2][0][4] + rows[2][0][5]), (rows[3][0][4], rows[3][0][4] + rows[3][0][5])]
span = lambda r: (r[4], r[4] + r[5])
need_meta = base + [span(r) for r in meta] + ([span(r) for r in rows[4]] if root['kind'] == 'snapshot' else [])  # an upper bound: all metadata
head, items = rd.load((root['id'], root.get('generation', 0)))
def blocks(keys):
    out = set()
    for k in keys:
        _, l = items[k]
        recs = [f + i for f, c in zip(l['parts'][::2], l['parts'][1::2]) for i in range(c)] if 'parts' in l else []
        for x in l.get('x', []):
            n, rec = x[1] + x[3], x[2]
            while n > 0: recs.append(rec); n -= a.rec(rec)[1]; rec += 1
        for n in recs: out.add(next(r for r in data if r[3] <= n < r[3] + r[2]))
    return [span(r) for r in out]
def show(what, rs):
    rs = sorted(set(rs)); j = []
    for lo, hi in rs:
        if j and lo - j[-1][1] <= 256 << 10: j[-1][1] = max(hi, j[-1][1])
        else: j.append([lo, hi])
    b = sum(hi - lo for lo, hi in j)
    print(f"| {what} | {len(j)} | {b/1e6:.2f} | {100*b/size:.1f}% | {len(j)*0.06+b/80e6:.2f} | {1e6*(len(j)*1e-6+b/1e9*0.01):.1f} |")
print(f"\n{os.path.basename(sys.argv[2])}, {size/1e6:.2f} MB\n\n| what | requests | MB | of the file | model s | model USD per million restores |\n|---|---|---|---|---|---|")
show('list (index, header, record list)', base)
for k in sys.argv[3:]: show('one file: ' + k, need_meta + blocks([k.encode()]))
show('the last ' + root['kind'], need_meta + blocks(items))
show('the whole archive in one stream', [(0, size)])
