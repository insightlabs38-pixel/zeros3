#!/usr/bin/env python3
"""pooled.py OPSDIR FILE...: per (prefix, regime, lane, variant) of DF98 lane lines,
foreground latency percentiles pooled over every rep's operations (OPSDIR/<tag>.ops.jsonl),
plus medians over reps of GETs, GET MB, bg-whole p50, HWM. A/A rows are the variant 'aa'."""
import json, sys, os, statistics as st, collections
od = sys.argv[1]; rows = collections.defaultdict(list)
for fn in sys.argv[2:]:
    for line in open(fn):
        try: d = json.loads(line)
        except ValueError: continue
        pfx, rtt, bw, lane, var, rep = d["tag"].split("-")
        rows[(pfx, f"{rtt}/{bw}", lane, var)].append(d)
def pct(v, f): v = sorted(v); return v[min(len(v) - 1, int(f * len(v)))] if v else None
print("prefix regime lane variant reps ops p50 p90 p95 p99 p99.5 max mean | gets getMB wall_s user_s bg_p50 hwmMB bad")
for k in sorted(rows):
    lat = []; bad = 0
    for d in rows[k]:
        p = os.path.join(od, d["tag"] + ".ops.jsonl")
        if os.path.exists(p):
            for l in open(p):
                o = json.loads(l)
                if o.get("class", "") in ("sparse", "clustered", "range", "whole", ""): lat.append(o.get("ms", 0))
        bad += int(d.get("bad", 0) or 0)
    med = lambda f: st.median([float(d[f]) for d in rows[k] if d.get(f) not in (None, "")]) if any(d.get(f) not in (None, "") for d in rows[k]) else float("nan")
    q = [pct(lat, f) for f in (.5, .9, .95, .99, .995)]
    print(k[0], k[1], k[2], k[3], len(rows[k]), len(lat), *("%.1f" % x if x is not None else "-" for x in q),
          "%.1f" % max(lat) if lat else "-", "%.1f" % (sum(lat) / len(lat)) if lat else "-", "|",
          "%.0f" % med("gets"), "%.1f" % (med("get_bytes") / 1e6), "%.3f" % med("wall_s"), "%.3f" % med("user_s"),
          "%.1f" % med("bg-whole_p50"), "%.0f" % (med("hwm_kb") / 1024), bad)
