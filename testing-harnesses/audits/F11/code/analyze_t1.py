#!/usr/bin/env python3
"""analyze_t1.py EVIDENCE.json STALE_COSTS.json STEPS.sh OUTDIR

Summarizes one t1run evidence file: heavy tail by wall and CPU, sleep-dominated tests (wall >> CPU),
aggregate cost per subsystem family, skip reasons versus the allow-skip list of qualify's steps.sh,
and what `validate.sh fast` (t1run -fast 1) selects under the committed (stale) cost database
compared with costs measured in this run."""
import collections, json, re, sys, os
ev = json.load(open(sys.argv[1])); stale = json.load(open(sys.argv[2])); steps = open(sys.argv[3]).read(); out = sys.argv[4]
os.makedirs(out, exist_ok=True)
R = ev["results"]
def fam(t):
    m = re.match(r'(Test|Fuzz)(DF\d+|FBJ?\d+R?|GF\d+|B\d+|C\d+|P\d+[A-C]?|Authority|Rep|G1|Z\d+|F\d+|[A-Z][a-z]+)', t)
    return m.group(2) if m else t[:12]
lines = []
P = lambda *a: lines.append(" ".join(str(x) for x in a))
st = collections.Counter(r["status"] for r in R)
wall = sum(r["seconds"] for r in R); cpu = sum(r.get("cpu_seconds", 0) for r in R)
P(f"run: {ev['command']}  go={ev['go_version']} cpus={ev['cpus']} jobs={ev['jobs']} head={ev.get('git_head','')[:12]} bin={ev['test_binary_sha256'][:16]}")
P(f"selected {ev['selected']} pass {st['pass']} skip {st['skip']} fail {st['fail']} exit {ev['exit']} build {ev['build_seconds']:.1f}s wall {ev['wall_seconds']:.1f}s")
P(f"sum of per-test wall {wall:.0f}s, per-test CPU {cpu:.0f}s (process_cpu_seconds {ev.get('process_cpu_seconds',0):.0f})")
srt = sorted(R, key=lambda r: -r["seconds"])
for k in (10, 25, 50, 100):
    P(f"top {k} tests by wall: {sum(r['seconds'] for r in srt[:k]):.0f}s = {100*sum(r['seconds'] for r in srt[:k])/wall:.0f}% of summed wall")
P(f"tests <=1s: {sum(1 for r in R if r['seconds']<=1)}  summing {sum(r['seconds'] for r in R if r['seconds']<=1):.0f}s")
P("\n## top 40 by wall: wall_s cpu_s rss_mib disk_mib status test")
for r in srt[:40]:
    P(f"{r['seconds']:7.1f} {r.get('cpu_seconds',0):7.1f} {r.get('max_rss_kib',0)//1024:6d} {r.get('disk_mib',0):6d} {r['status']:4s} {r['test']}")
P("\n## sleep-dominated (wall >= 5s and CPU < 25% of wall): wall_s cpu_s test")
for r in srt:
    if r["seconds"] >= 5 and r.get("cpu_seconds", 0) < 0.25 * r["seconds"]:
        P(f"{r['seconds']:7.1f} {r.get('cpu_seconds',0):7.1f} {r['test']}")
P("\n## top 25 by CPU: cpu_s wall_s test")
for r in sorted(R, key=lambda r: -r.get("cpu_seconds", 0))[:25]:
    P(f"{r.get('cpu_seconds',0):7.1f} {r['seconds']:7.1f} {r['test']}")
agg = collections.defaultdict(lambda: [0, 0.0, 0.0])
for r in R:
    a = agg[fam(r["test"])]; a[0] += 1; a[1] += r["seconds"]; a[2] += r.get("cpu_seconds", 0)
P("\n## families by summed wall: n wall_s cpu_s family")
for k, (n, w, c) in sorted(agg.items(), key=lambda kv: -kv[1][1])[:30]:
    P(f"{n:5d} {w:8.0f} {c:8.0f} {k}")
allow = re.search(r"allowskip='([^']*)'", steps).group(1)
are = re.compile(allow)
skips = [r for r in R if r["status"] == "skip"]
reason = collections.Counter()
outside = []
for r in skips:
    o = r.get("output", "")
    m = re.findall(r"ZEROS3_[A-Z0-9_]+", o)
    reason[m[0] if m else re.sub(r"\s+", " ", o.strip().splitlines()[-1] if o.strip() else "?")[:70]] += 1
    if not are.match(r["test"]):
        outside.append(r)
P(f"\n## skips: {len(skips)}; outside qualify allow-skip list: {len(outside)}")
for k, v in reason.most_common(60):
    P(f"{v:4d} {k}")
P("\n## skips outside the allow-skip list (test: reason)")
for r in outside:
    o = r.get("output", "").strip().splitlines()
    P(f"{r['test']}: {(' '.join(x.strip() for x in o if 'SKIP' not in x)[:140]) if o else ''}")
names = [r["test"] for r in R]
meas = {r["test"]: r["seconds"] for r in R}
sel_stale = [t for t in names if not (t in stale and stale[t]["s"] > 1)]
sel_new = [t for t in names if meas[t] <= 1]
unknown = [t for t in names if t not in stale]
P(f"\n## fast lane (-fast 1): committed cost DB knows {len(names)-len(unknown)} of {len(names)} tests; unknown {len(unknown)} are included")
P(f"stale DB selects {len(sel_stale)} tests, measured summed wall {sum(meas[t] for t in sel_stale):.0f}s, of which unknown {sum(meas[t] for t in unknown):.0f}s")
P(f"refreshed DB selects {len(sel_new)} tests, measured summed wall {sum(meas[t] for t in sel_new):.0f}s")
P("heaviest unknown tests (measured wall): " + ", ".join(f"{t} {meas[t]:.0f}s" for t in sorted(unknown, key=lambda t: -meas[t])[:12]))
open(os.path.join(out, "t1_summary.txt"), "w").write("\n".join(lines) + "\n")
with open(os.path.join(out, "t1_per_test.tsv"), "w") as f:
    f.write("test\tstatus\twall_s\tcpu_s\trss_mib\tdisk_mib\tstart_s\tfamily\tin_committed_costs\n")
    for r in sorted(R, key=lambda r: r["test"]):
        f.write(f"{r['test']}\t{r['status']}\t{r['seconds']:.2f}\t{r.get('cpu_seconds',0):.2f}\t{r.get('max_rss_kib',0)//1024}\t{r.get('disk_mib',0)}\t{r.get('start',0):.1f}\t{fam(r['test'])}\t{int(r['test'] in stale)}\n")
print("\n".join(lines[:12]))
