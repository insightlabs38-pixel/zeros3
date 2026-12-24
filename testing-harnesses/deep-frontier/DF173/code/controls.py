# controls.py PANEL_DIR FILE...: exact external coders on the very chunks the panel coded (lengths from its TSVs), one record at a time,
# and on whole files; Parquet (zstd, typed columns: a table, not the file's bytes) where pandas-free pyarrow reads the CSV.
import csv, sys, glob, os, lzma, collections, io
from concurrent.futures import ThreadPoolExecutor
import zstandard, brotli
import pyarrow as pa, pyarrow.csv as pc, pyarrow.parquet as pq
P = collections.defaultdict(list)
for t in glob.glob(sys.argv[1] + '/*.tsv'):
    for r in csv.DictReader(open(t), delimiter='\t'): P[r['file']].append(r)
xz = lambda b: len(lzma.compress(b, format=lzma.FORMAT_RAW, filters=[{'id': lzma.FILTER_LZMA2, 'preset': 9 | lzma.PRESET_EXTREME}]))
z19 = lambda b: len(zstandard.ZstdCompressor(level=19).compress(b))
br = lambda b: len(brotli.compress(b, quality=11, lgwin=22))
def one(f):
    b = open(f, 'rb').read(); n = os.path.basename(f); rs = P[n]
    at = 0; s = [0] * 5
    for r in rs:
        c = b[at:at + int(r['len'])]; at += len(c)
        for i, v in enumerate((int(r['pin']), int(r['new']), z19(c), br(c), xz(c))): s[i] += v
    assert at == len(b), n
    q = '-'
    if f.endswith('.csv'):
        try:
            i = b.index(b'\n') + 1; j = b.rindex(b'\n') + 1
            t = pc.read_csv(io.BytesIO(b[i:j]), read_options=pc.ReadOptions(autogenerate_column_names=True, block_size=1 << 26), parse_options=pc.ParseOptions(delimiter=';' if b[:200].count(b';') > 2 else ',', invalid_row_handler=lambda r: 'skip'))
            o = io.BytesIO(); pq.write_table(t, o, compression='zstd', compression_level=19); q = '%.4f' % (len(o.getvalue()) / len(b))
        except Exception as e: q = type(e).__name__
    return '%-24s %8d | per chunk: pin %.4f new %.4f zstd19 %.4f brotli11 %.4f xz9e %.4f | whole file: xz9e %.4f parquet %s' % (n, len(b), *[x / len(b) for x in s], xz(b) / len(b), q)
with ThreadPoolExecutor(4) as ex:
    for l in ex.map(one, sys.argv[2:]): print(l, flush=True)
