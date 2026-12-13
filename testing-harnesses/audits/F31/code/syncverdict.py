#!/usr/bin/env python3
# Applies FROZEN_SYNC.md to raw/sync.jsonl: medians of 3 seeds per (arm, BG), ratios to INC in the same cell.
import json, statistics as st, sys
from collections import defaultdict
g = defaultdict(list)
for l in open(sys.argv[1] if len(sys.argv) > 1 else 'raw/sync.jsonl'):
    r = json.loads(l); g[(r['arm'], r['bg'])].append(r)
def w(r): return sum(r[k]['n'] for k in ('put_small', 'put_med', 'ingest'))
M = {'fs_per_write': lambda r: r['fsync_n'] / w(r), 'put_small_p99': lambda r: r['put_small']['p99'],
     'put_med_p99': lambda r: r['put_med']['p99'], 'ingest_p99': lambda r: r['ingest']['p99'],
     'read_p99': lambda r: r['read']['p99'], 'drops_errs': lambda r: r['drops'] + r['errs'],
     'fsync_s_per_s': lambda r: r['fsync_s'] / r['wall'], 'dsync_exec_over_req': lambda r: r['dsync_exec'] / max(1, r['dsync_req']),
     'io_w_mb': lambda r: r['io_w_mb'], 'cpu_s': lambda r: r['cpu_s']}
med = {k: {m: st.median(f(r) for r in v) for m, f in M.items()} for k, v in g.items()}
print('| bg | arm | fsyncs/write | put_small p99 | put_med p99 | ingest p99 | read p99 | fsync s/s | dirSync exec/req | write MiB | CPU-s | drops |')
print('|---|---|---|---|---|---|---|---|---|---|---|---|')
verd = {}
for bg in ('none', 'maint'):
    b = med[('INC', bg)]
    for arm in ('INC', 'SW1', 'SW16', 'B32'):
        m = med[(arm, bg)]
        print(f"| {bg} | {arm} | {m['fs_per_write']:.3f} | {m['put_small_p99']:.0f} | {m['put_med_p99']:.0f} | {m['ingest_p99']:.0f} | {m['read_p99']:.1f} | {m['fsync_s_per_s']:.2f} | {m['dsync_exec_over_req']:.3f} | {m['io_w_mb']:.0f} | {m['cpu_s']:.1f} | {m['drops_errs']:.0f} |")
        if arm == 'INC': continue
        r = {x: m[x] / b[x] for x in ('fs_per_write', 'put_small_p99', 'put_med_p99', 'ingest_p99', 'read_p99')}
        grp = r['fs_per_write'] <= 0.85
        lat = all(r[x] <= 1.10 for x in ('put_small_p99', 'put_med_p99', 'ingest_p99'))
        fair = r['read_p99'] <= 1.10 and m['drops_errs'] <= b['drops_errs']
        verd.setdefault(arm, []).append((bg, grp, lat, fair, {k: round(v, 2) for k, v in r.items()}))
print()
for arm, cells in verd.items():
    if all(c[1] for c in cells): v = 'better grouping at no cost' if all(c[2] and c[3] for c in cells) else 'trade-off'
    else: v = 'no gain'
    print(f'- {arm}: {v}; ' + '; '.join(f'{c[0]}: grouping {c[1]}, latency {c[2]}, fairness {c[3]}, ratios {c[4]}' for c in cells))
