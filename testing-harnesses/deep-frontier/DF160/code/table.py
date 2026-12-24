# table.py FILE: medians over the rounds of bench.py
import json, statistics as st, sys
g = {}
for l in open(sys.argv[1]):
    if l.startswith("{"): d = json.loads(l); g.setdefault(d["job"], {}).setdefault(d["target"], []).append(d)
names = ["zeros3", "zeros3-again", "zeros3-api", "qemu-raw", "qemu-qcow2"]
print("| job | " + " | ".join(names) + " |\n|" + "---|" * 6)
for j, t in g.items():
    row = []
    for n in names:
        m = lambda k: st.median(d.get(k, 0) for d in t[n])
        what = f"{m('mbps'):.0f} MB/s" if "1m" in j else f"{m('iops'):.0f}/s"
        row.append(f"{what}, {m('p50_us'):.0f}/{m('p99_us'):.0f}" + (f", sync {m('sync_p50_us'):.0f}/{m('sync_p99_us'):.0f}" if "sync" in j else "") + f", cpu {m('server_cpu_us'):.0f}")
    print(f"| {j} | " + " | ".join(row) + " |")
print("throughput, p50/p99 us, server CPU us per request; peak MB of the serving processes:", {n: max(d["hwm_mb"] for t in g.values() for d in t[n]) for n in names})
