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
