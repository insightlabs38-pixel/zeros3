#!/usr/bin/env python3
"""rounds.py PROXY_JSONL LABEL [GAP_MS]: dependency rounds per client operation.
Requests of one label are split into operations at idle gaps (> 250 ms with nothing in flight;
loadgen runs with -gap 400ms). Within an operation, a request's round is 1 + the highest round of
any request that finished before it started (its possible dependencies); the operation's depth
is its highest round. Also reports unique and fetched remote bytes per operation."""
import json, sys
path, label = sys.argv[1], sys.argv[2]
gap = float(sys.argv[3]) if len(sys.argv) > 3 else 250.0
reqs = []
for l in open(path):
    try:
        r = json.loads(l)
    except Exception:
        continue
    if r.get('label') == label:
        reqs.append((r['t0'], r['t0'] + r['tot_ms'], r.get('resp_b', 0), r.get('path', ''), r.get('range', '')))
reqs.sort()
ops, cur, end = [], [], 0.0
for q in reqs:
    if cur and q[0] > end + gap:
        ops.append(cur); cur = []
    end = max(end, q[1]) if cur else q[1]
    cur.append(q)
if cur:
    ops.append(cur)
depths = []
for i, op in enumerate(ops):
    rnd = []
    # O(n log n): requests sorted by start; a running max of rounds over requests already finished
    import heapq
    fin, best = [], 0
    for q in op:
        while fin and fin[0][0] <= q[0]:
            best = max(best, heapq.heappop(fin)[1])
        r = best + 1
        rnd.append(r)
        heapq.heappush(fin, (q[1], r))
    objs = len({q[3] for q in op})
    span = max(q[1] for q in op) - op[0][0]
    depths.append(max(rnd))
    print(json.dumps({'op': i, 'requests': len(op), 'depth': max(rnd), 'objects': objs, 'resp_bytes': sum(q[2] for q in op), 'span_ms': round(span, 1)}))
if depths:
    s = sorted(depths)
    print(json.dumps({'label': label, 'ops': len(ops), 'requests': len(reqs), 'depth_p50': s[len(s) // 2], 'depth_max': s[-1],
                      'depth_hist': {d: depths.count(d) for d in sorted(set(depths))}}))
