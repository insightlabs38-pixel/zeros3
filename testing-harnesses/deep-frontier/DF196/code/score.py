"""score.py FILE...: medians over the rounds, per step and arm."""
import json, statistics as st, sys, collections
for f in sys.argv[1:]:
    d = collections.defaultdict(lambda: collections.defaultdict(list))
    for l in open(f):
        x = json.loads(l)
        for k in ("wall_ms", "requests", "cpu_s", "written", "p50_us", "p99_us", "hwm_kb", "allocated", "journal", "start_ms"):
            if k in x: d[(x["step"], k)][x["label"]].append(x[k])
    print("##", f.split("/")[-1])
    for (s, k), v in d.items():
        if k in ("hwm_kb",) and s not in ("load", "expire"): continue
        print(f"{s:18} {k:10}", "  ".join(f"{a} {st.median(w):.6g}" for a, w in v.items()))
