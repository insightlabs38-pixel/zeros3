"""usage: table.py replica.jsonl: medians over rounds, sums over the states after the first"""
import json, statistics, sys
rows = [json.loads(l) for l in open(sys.argv[1])]
med = statistics.median
for mode in ("changed", "all"):
    base = {}
    for arm in ("pin", "new", "proven"):
        def get(key, relay, states):
            rs = [r for r in rows if r["mode"] == mode and r["arm"] == arm and r["relay"] == relay and r["state"] in states]
            by = {}
            for r in rs:
                by[r["round"]] = by.get(r["round"], 0) + r[key]
            return med(by.values()), min(by.values()), max(by.values())
        n = max(r["state"] for r in rows)
        for name, states in (("first", {1}), (f"2-{n}", set(range(2, n + 1)))):
            v = {k: get(k, True, states) for k in ("content", "meta", "requests")}
            v |= {k: get(k, False, states) for k in ("wall", "client_cpu", "source_cpu", "replica_cpu", "written", "read_back")}
            b = base.setdefault(name, v)
            print(f"{mode:8} {arm:7} {name:5}", " ".join(f"{k}={x[0] / 1e6:.2f}MB" if k in ("content", "meta", "written", "read_back") else f"{k}={x[0]:.2f}[{x[1]:.2f}-{x[2]:.2f}]" for k, x in v.items()),
                  f"| meta {v['meta'][0] / b['meta'][0]:.3f} wall {v['wall'][0] / b['wall'][0]:.2f} of the pin")
        last = [r for r in rows if r["mode"] == mode and r["arm"] == arm and "replica_allocated" in r]
        print(f"{mode:8} {arm:7} store {med(r['replica_allocated'] for r in last) / 1e6:.1f} MB in {med(r['replica_files'] for r in last)} files, peak {max(r['replica_peak_mib'] for r in last)} MiB")
