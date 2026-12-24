# Per-record ceilings of external coders (lab oracle only): zstd-19, xz-9e, brotli-11, and the same after a byte shuffle of rows of R.
import sys, os, csv, lzma, zstandard, brotli, collections
d = sys.argv[1]
rows = list(csv.DictReader(open(os.path.join(d, 'records.tsv')), delimiter='\t'))
zc = zstandard.ZstdCompressor(level=19)
def shuf(b, R):
    n = len(b)//R
    return b''.join(bytes(b[j:n*R:R]) for j in range(R)) + b[n*R:]
acc = collections.defaultdict(lambda: collections.Counter())
for r in rows:
    b = open(os.path.join(d, f"{r['file']}.{int(r['rec']):04d}"), 'rb').read()
    R = int(r['R']); a = acc[r['file']]
    a['len'] += len(b); a['inc'] += int(r['incumbent']); a['row'] += min(int(r['row']), int(r['incumbent']))
    a['zstd19'] += min(len(b), len(zc.compress(b)))
    a['xz'] += min(len(b), len(lzma.compress(b, preset=9 | lzma.PRESET_EXTREME)))
    a['brotli11'] += min(len(b), len(brotli.compress(b, quality=11)))
    if R > 0:
        s = shuf(b, R)
        a['shuf+zstd19'] += min(len(b), len(zc.compress(s)))
        a['shuf+xz'] += min(len(b), len(lzma.compress(s, preset=9 | lzma.PRESET_EXTREME)))
    else:
        a['shuf+zstd19'] += min(len(b), len(zc.compress(b))); a['shuf+xz'] += min(len(b), len(lzma.compress(b, preset=9)))
keys = ['inc', 'row', 'zstd19', 'xz', 'brotli11', 'shuf+zstd19', 'shuf+xz']
print('file'.ljust(28), *[k.rjust(11) for k in keys])
for f, a in acc.items():
    print(f.ljust(28), *[f"{a[k]/a['len']:11.3f}" for k in keys])
