#!/usr/bin/env python3
"""DF115 generated writer/layout variants of authentic histories (lab only; labelled g-/hg-, not authentic).
Usage: gen113.py DATA SRC_FAMILY WRITER [OUT_FAMILY]. Rewrites every version of SRC with one writer configuration;
values, row order and versions are the authentic ones. Run with the pyarrow/polars/duckdb venv (-I)."""
import hashlib, os, sys
import pyarrow as pa, pyarrow.parquet as pq
def ints(t): return [f.name for f in t.schema if pa.types.is_integer(f.type)]
def strs(t): return [f.name for f in t.schema if pa.types.is_string(f.type) or pa.types.is_large_string(f.type)]
def flts(t): return [f.name for f in t.schema if pa.types.is_floating(f.type)]
def pa_write(**kw):
    def w(t, p):
        kw2 = dict(kw)
        if kw2.pop('delta', False):
            kw2['use_dictionary'] = False
            kw2['column_encoding'] = {**{c: 'DELTA_BINARY_PACKED' for c in ints(t)}, **{c: 'DELTA_LENGTH_BYTE_ARRAY' for c in strs(t)}}
        if kw2.pop('bss', False):
            kw2['use_dictionary'] = False
            kw2['column_encoding'] = {c: 'BYTE_STREAM_SPLIT' for c in flts(t) + ints(t)}
        pq.write_table(t, p, **kw2)
    return w
def polars_write(**kw):
    def w(t, p):
        import polars as pl
        pl.from_arrow(t).write_parquet(p, **kw)
    return w
def duck_write(codec):
    def w(t, p):
        import duckdb
        con = duckdb.connect(); con.register('t', t)
        con.execute(f"COPY t TO '{p}' (FORMAT PARQUET, COMPRESSION {codec})")
    return w
W = {
  'pa-zstd': pa_write(compression='zstd'), 'pa-lz4': pa_write(compression='lz4'), 'pa-brotli': pa_write(compression='brotli'),
  'pa-gzip': pa_write(compression='gzip'), 'pa-none': pa_write(compression='none'),
  'pa-plain': pa_write(compression='snappy', use_dictionary=False), 'pa-v2': pa_write(compression='snappy', data_page_version='2.0'),
  'pa-delta': pa_write(compression='snappy', delta=True), 'pa-bss': pa_write(compression='snappy', bss=True),
  'pa-rg': pa_write(compression='snappy', row_group_size=4096), 'pa-page64k': pa_write(compression='snappy', data_page_size=64 << 10),
  'polars': polars_write(), 'polars-snappy': polars_write(compression='snappy'),
  'duck': duck_write('snappy'), 'duck-brotli': duck_write('brotli'), 'duck-lz4': duck_write('lz4'),
  'polars-brotli': polars_write(compression='brotli'), 'polars-lz4': polars_write(compression='lz4'),
  'pa-brotli-q5': pa_write(compression='brotli', compression_level=5), 'pa-brotli-q9': pa_write(compression='brotli', compression_level=9), 'duck-zstd': duck_write('zstd'),
}
def main():
    data, src, writer = sys.argv[1:4]
    fam = sys.argv[4] if len(sys.argv) > 4 else f'g-{src[2:]}-{writer}'
    rows = [l.rstrip('\n').split('\t') for l in open(os.path.join(data, src + '.tsv'))]
    od = os.path.join(data, fam); os.makedirs(od, exist_ok=True); out = []
    for key, vi, c, _, _, path in rows:
        t = pq.read_table(path)
        p = os.path.join(od, f'{os.path.basename(key)}.v{vi}')
        W[writer](t, p)
        b = open(p, 'rb').read()
        out.append((key, vi, f'{writer}:{c}', hashlib.sha256(b).hexdigest(), len(b), os.path.abspath(p)))
    with open(os.path.join(data, fam + '.tsv'), 'w') as f:
        for r in out: f.write('\t'.join(map(str, r)) + '\n')
    print(fam, len(out), sum(int(r[4]) for r in out))
main()
