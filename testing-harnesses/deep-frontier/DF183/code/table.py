# usage: table.py raw/move.jsonl
import json, statistics as st, sys
for fn in sys.argv[1:]:
  rows={}; s=None
  for l in open(fn):
    d=json.loads(l)
    if "store" in d: s=d["store"]; continue
    rows.setdefault((s,d["mode"]),[]).append(d)
  for (s,m),x in rows.items():
    M=lambda f:round(st.median(map(f,x)),1)
    X=lambda f:round(max(map(f,x)),1)
    fails=lambda k:sum(sum(d[k]["failed"].values()) for d in x)
    print(f"{s:28}{m:8} n={len(x)} readgap {M(lambda d:d['reads']['longest_without_success_ms'])}/{X(lambda d:d['reads']['longest_without_success_ms'])} readmax {X(lambda d:d['reads']['max_ms'])} p99 {M(lambda d:d['reads']['p99_ms'])} rfail {fails('reads')} | writegap {M(lambda d:d['writes']['longest_without_success_ms'])}/{X(lambda d:d['writes']['longest_without_success_ms'])} wfail {fails('writes')} | long {set(d['long_download'] for d in x)} lost {sum(d['lost'] for d in x)} ver {set(d.get('dest_verify_exit') for d in x)} total {M(lambda d:d['steps']['total'])} rss {M(lambda d:d['peak_rss_mb'])}", end=" ")
    r=[d["report"] for d in x if d["report"]]
    if r: print({k:round(st.median([y.get(k,0) for y in r]),1) for k in("bytes","copied_bytes","verified_bytes","source_read_bytes","write_pause_ms","copy_ms","verify_ms","open_ms")},end="")
    print()
