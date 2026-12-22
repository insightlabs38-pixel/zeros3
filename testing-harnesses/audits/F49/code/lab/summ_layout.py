"""Summarize layout lab jsonl: per stream, stored and fetched bytes relative to the ordered layout."""
import json, sys, collections
rows = [json.loads(l) for f in sys.argv[1:] for l in open(f)]
by = collections.defaultdict(dict)
for r in rows:
    by[r['stream']][r['kind']] = r
qk = ['time1pct', 'time10pct', 'series', 'series10pct']
kinds = ['whole', 'zstd3', 'zstd19', 'ordered', 'series', 'hybrid', 'parquet', 'parquet-series']
print('%-24s %-14s %9s %6s %9s %9s %9s %9s %s' % ('stream', 'layout', 'stored', 'exact', *qk, 'dir'))
for s, d in by.items():
    for k in kinds:
        if k not in d:
            continue
        r = d[k]
        print('%-24s %-14s %9d %6s %9s %9s %9s %9s %s' % (s, k, r['stored'], r.get('restore_exact'),
              *[str(r.get('q_%s_fetched_med' % q, '')) for q in qk], r.get('directory', '')))
