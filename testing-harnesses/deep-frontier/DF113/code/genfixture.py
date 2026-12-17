#!/usr/bin/env python3
"""DF113 test fixtures (testdata/df113): generated Parquet whose Snappy pages span several 64 KiB fragments.
pa_frag_v1/v2: pyarrow 26, snappy; s nullable mostly-distinct strings (a dictionary page above 64 KiB, then PLAIN
fallback pages), i PLAIN int64, d BYTE_STREAM_SPLIT doubles, k low-cardinality dictionary strings."""
import sys, pyarrow as pa, pyarrow.parquet as pq
n = 20000
s = [None if i % 5 == 3 else f'user-{(i * 7919) % 100003:06d}-{"abcdefgh"[i % 8] * (i % 13)}' for i in range(n)]
t = pa.table({'s': pa.array(s, pa.string()), 'i': pa.array([i * i % 1000003 for i in range(n)], pa.int64()),
              'd': pa.array([i / 7.0 for i in range(n)], pa.float64()), 'k': pa.array([f'k{i % 37}' for i in range(n)])})
for v, name in (('1.0', 'pa_frag_v1.parquet'), ('2.0', 'pa_frag_v2.parquet')):
    pq.write_table(t, f'{sys.argv[1]}/{name}', compression='snappy', data_page_version=v, use_dictionary=['s', 'k'],
                   column_encoding={'d': 'BYTE_STREAM_SPLIT', 'i': 'PLAIN'}, dictionary_pagesize_limit=256 << 10)
# pa_nest_v1/v2 (DF113 repeated levels): l list<string> (null lists, empty lists, null elements), ls list<struct<a,b>>,
# m map<string,int32>, ll list<list<int32>> (max rep 2, def 5: 18 level symbols, stays opaque), f flat int32.
r = 12000
l = [None if i % 11 == 4 else [] if i % 7 == 2 else [None if (i + j) % 9 == 0 else f'tag-{(i * 31 + j) % 977}-{"xyz" * (j % 4)}' for j in range(i % 6)] for i in range(r)]
ls = [[{'a': (i * j) % 101, 'b': None if j % 3 == 1 else f'b{i % 53}'} for j in range(i % 4)] for i in range(r)]
m = [[(f'k{(i + j) % 17}', None if j == 2 else i + j) for j in range(i % 3)] for i in range(r)]
ll = [[[i, j, i + j][: (i + j) % 3] for j in range(i % 3)] for i in range(r)]
t = pa.table({'l': pa.array(l, pa.list_(pa.string())), 'ls': pa.array(ls, pa.list_(pa.struct([('a', pa.int32()), ('b', pa.string())]))),
              'm': pa.array(m, pa.map_(pa.string(), pa.int32())), 'll': pa.array(ll, pa.list_(pa.list_(pa.int32()))),
              'f': pa.array([i % 1000 for i in range(r)], pa.int32())})
for v, name in (('1.0', 'pa_nest_v1.parquet'), ('2.0', 'pa_nest_v2.parquet')):
    pq.write_table(t, f'{sys.argv[1]}/{name}', compression='snappy', data_page_version=v, use_dictionary=['m'])
# pa_zstd_v1/v2 (DF113 Zstandard block checkpoints): the pa_frag table with zstd pages above one 128 KiB block.
t = pa.table({'s': pa.array(s, pa.string()), 'i': pa.array([i * i % 1000003 for i in range(n)], pa.int64()),
              'd': pa.array([i / 7.0 for i in range(n)], pa.float64()), 'k': pa.array([f'k{i % 37}' for i in range(n)])})
for v, name in (('1.0', 'pa_zstd_v1.parquet'), ('2.0', 'pa_zstd_v2.parquet')):
    pq.write_table(t, f'{sys.argv[1]}/{name}', compression='zstd', data_page_version=v, use_dictionary=['k'],
                   column_encoding={'d': 'BYTE_STREAM_SPLIT'})
