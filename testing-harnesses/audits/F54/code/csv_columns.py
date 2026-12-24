# Oracle 3b: per CDC record of a CSV, lines of the modal field count become columns (split at commas, joined by
# newlines), everything else stays as rows; each part is coded by zstd-19 and by xz. Against the same coders on the record
# and the incumbent pack writer's size (lab records.tsv).
import sys, os, csv, lzma, zstandard, collections
d = sys.argv[1]
zc = zstandard.ZstdCompressor(level=19)
def z(b): return len(zc.compress(b)) if b else 0
def x(b): return len(lzma.compress(b, preset=9 | lzma.PRESET_EXTREME)) if b else 0
acc = collections.defaultdict(collections.Counter)
for r in csv.DictReader(open(os.path.join(d, 'records.tsv')), delimiter='\t'):
    b = open(os.path.join(d, f"{r['file']}.{int(r['rec']):04d}"), 'rb').read()
    a = acc[r['file']]; a['len'] += len(b); a['inc'] += int(r['incumbent']); a['zrow'] += z(b); a['xrow'] += x(b)
    lines = b.split(b'\n'); body = lines[1:-1]
    k = collections.Counter(l.count(b',') for l in body).most_common(1)[0][0] if body else 0
    keep = [l for l in body if l.count(b',') == k]; rest = b'\n'.join([lines[0]] + [l for l in body if l.count(b',') != k] + [lines[-1]])
    cols = list(zip(*[l.split(b',') for l in keep])) if keep and k > 0 else []
    parts = [b'\n'.join(c) for c in cols] + [rest]
    a['zcol'] += sum(z(p) for p in parts) + 2 * len(parts); a['xcol'] += sum(x(p) for p in parts) + 2 * len(parts)
for f, a in acc.items():
    L = a['len']
    print(f"{f:32s} {L:9d} incumbent {a['inc']/L:.3f}  zstd19 rows {a['zrow']/L:.3f} cols {a['zcol']/L:.3f}  xz rows {a['xrow']/L:.3f} cols {a['xcol']/L:.3f}")
