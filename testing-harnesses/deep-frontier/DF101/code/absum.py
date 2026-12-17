#!/usr/bin/env python3
# absum.py DIR N : D82-I2 A/B/A/A summary of TestDF101LabAuth rows (A = pin, B = candidate; fresh process per run).
# Median over rounds of: warm pass CPU, last quiet pass, quiet-phase wall sum, steady pass (after-reclaim),
# final allocation (census end).
import glob, json, statistics as st, sys
d, n = sys.argv[1], sys.argv[2]
arms = {}
for f in sorted(glob.glob(f"{d}/n{n}-r*-*.txt")):
    arm = f.rsplit("-", 1)[1][:-4]
    rows = {}; ver = None; alloc = None
    for ln in open(f):
        tag, _, js = ln.partition(" ")
        if tag == "DF101ROW":
            r = json.loads(js); rows[r["Epoch"]] = r
        elif tag == "DF101VERIFY":
            ver = json.loads(js)["ms"]
        elif tag == "DF101CENSUS-END":
            alloc = json.loads(js)["Total"]["Alloc"]
    q = [e for e in rows if e.startswith("quiet")]
    rest = [e for e in rows if e.startswith("restart")]
    if not rows: continue
    arms.setdefault(arm, []).append(dict(warm=rows["warm"]["CPU"], qcpu=rows[q[-1]]["CPU"], qwall=rows[q[-1]]["Wall"],
        restart=rows[rest[0]]["CPU"] if rest else None, verify=ver, alloc=alloc,
        qsum=sum(rows[e]["Wall"] for e in q), ar=rows["after-reclaim"]["CPU"], arw=rows["after-reclaim"]["Wall"],
        ast=rows["after-restart"]["CPU"], churn=rows["after-churn"]["CPU"]))
print("arm\truns\twarm_cpu_ms\tlast_quiet_cpu_ms\tlast_quiet_wall_ms\tquiet_wall_sum_ms\tsteady_cpu_ms\tsteady_wall_ms\tafter_restart_cpu_ms\tafter_churn_cpu_ms\trestart_cpu_ms\tverify_ms\talloc_end_MB")
for arm, rs in sorted(arms.items()):
    med = lambda k: st.median(r[k] for r in rs if r[k] is not None)
    print(f"{arm}\t{len(rs)}\t{med('warm'):.0f}\t{med('qcpu'):.1f}\t{med('qwall'):.1f}\t{med('qsum'):.0f}\t{med('ar'):.1f}\t{med('arw'):.1f}\t{med('ast'):.1f}\t{med('churn'):.0f}\t{med('restart'):.0f}\t{med('verify'):.0f}\t{med('alloc')/1e6:.1f}")
