# ptrace.py PROXYLOG LABEL [LABEL...]: summarize the proxy's request records
# of the given labels: counts per verb, bytes each way, range sizes, max
# in-flight, connections, serial depth estimate (busy periods), faults.
import json, sys, collections
labels = set(sys.argv[2:])
n = collections.Counter(); rb = qb = 0; sizes = collections.Counter(); conns = set(); faults = collections.Counter()
t0 = t1 = None; maxin = 0; st = collections.Counter(); busy = 0.0; spans = []
for l in open(sys.argv[1]):
    r = json.loads(l)
    if r["label"] not in labels:
        continue
    n[r["m"]] += 1; rb += r["resp_b"]; qb += r["req_b"]; conns.add(r["conn"]); st[r["st"]] += 1
    maxin = max(maxin, r["infl"])
    if r.get("fault"): faults[r["fault"]] += 1
    if r.get("range"):
        a, z = r["range"][6:].split("-"); sizes[int(z) - int(a) + 1] += 1
    s, e = r["t0"], r["t0"] + r["tot_ms"]
    spans.append((s, e))
    t0 = s if t0 is None else min(t0, s); t1 = e if t1 is None else max(t1, e)
spans.sort(); cur = None
for s, e in spans:
    if cur is None or s > cur[1]:
        if cur: busy += cur[1] - cur[0]
        cur = [s, e]
    else:
        cur[1] = max(cur[1], e)
if cur: busy += cur[1] - cur[0]
print(json.dumps({"labels": sorted(labels), "requests": sum(n.values()), "verbs": dict(n), "status": {str(k): v for k, v in st.items()},
                  "resp_bytes": rb, "req_bytes": qb, "conns": len(conns), "max_inflight": maxin, "span_ms": round((t1 or 0) - (t0 or 0), 1),
                  "busy_ms": round(busy, 1), "range_sizes_top": sizes.most_common(4), "faults": dict(faults)}))
