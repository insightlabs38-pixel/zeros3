"""Evaluate DF51 frozen rules (FROZEN.md) on h51 lane outputs.
usage: python3 -I rules51.py L1.tsv L2.jsonl"""
import collections, json, math, statistics, sys
l1, l2 = sys.argv[1], sys.argv[2]
cpu = collections.defaultdict(lambda: collections.defaultdict(list)); wall = collections.defaultdict(lambda: collections.defaultdict(list))
alloc = collections.defaultdict(lambda: collections.defaultdict(list)); hashes = collections.defaultdict(lambda: collections.defaultdict(set))
for line in open(l1):
    f = line.rstrip("\n").split("\t")
    if len(f) < 10: continue
    a, fam = f[0], f[3]
    cpu[fam][a].append(float(f[7])); wall[fam][a].append(float(f[8])); alloc[fam][a].append(int(f[6])); hashes[fam][a].add(f[9])
ok = True
def rule(name, cond, text):
    global ok
    ok &= cond; print(f"{name}\t{'PASS' if cond else 'FAIL'}\t{text}")
fams = sorted(cpu)
comp = [f for f in fams if f != "H51-rnd"]
r = {f: statistics.median(cpu[f]["cand"]) / statistics.median(cpu[f]["base"]) for f in fams}
w = {f: statistics.median(wall[f]["cand"]) / statistics.median(wall[f]["base"]) for f in fams}
b = {f: statistics.median(alloc[f]["cand"]) / statistics.median(alloc[f]["base"]) for f in fams}
gm = math.exp(sum(math.log(r[f]) for f in comp) / len(comp))
for f in fams:
    print(f"L1\t{f}\tn={len(cpu[f]['base'])}/{len(cpu[f]['cand'])}\tcpu base {statistics.median(cpu[f]['base']):.3f} cand {statistics.median(cpu[f]['cand']):.3f} ratio {r[f]:.3f}\twall {w[f]:.3f}\tbytes {b[f]:.5f}\tpacks {'identical' if hashes[f]['base'] == hashes[f]['cand'] else 'differ'}")
rule("R2", gm <= 0.92 and all(r[f] <= 1.03 for f in comp) and r.get("H51-rnd", 1) <= 1.05, f"geomean {gm:.3f} (<= 0.92), max {max(r[f] for f in comp):.3f} (<= 1.03), rnd {r.get('H51-rnd', float('nan')):.3f} (<= 1.05)")
rule("R3", all(b[f] <= 1.005 for f in fams), "max bytes " + f"{max(b.values()):.5f}; differing packs: " + ",".join(f for f in fams if hashes[f]["base"] != hashes[f]["cand"]))
rule("R6", all(len(hashes[f]["cand"]) == 1 for f in fams), "cand distinct hashes " + str({f: len(hashes[f]["cand"]) for f in fams}))
gw = math.exp(sum(math.log(w[f]) for f in fams) / len(fams))
rule("R7", gw <= 1.05, f"wall geomean {gw:.3f}")
runs = collections.defaultdict(lambda: collections.defaultdict(list))
for line in open(l2):
    x = json.loads(line); runs[x["family"]][x["arm"]].append(x)
c2 = {}; bt = {}; fa = {}; sb = collections.defaultdict(float)
for f, a in sorted(runs.items()):
    mb, mc = statistics.mean(y["maint_cpu_s"] for y in a["base"]), statistics.mean(y["maint_cpu_s"] for y in a["cand"])
    c2[f] = mc / mb
    bt[f] = sum(y["byte_epochs"] for y in a["cand"]) / sum(y["byte_epochs"] for y in a["base"])
    fa[f] = max(yc["epochs_detail"][-1]["alloc"] / yb["epochs_detail"][-1]["alloc"] for yb, yc in zip(sorted(a["base"], key=lambda y: y["seed"]), sorted(a["cand"], key=lambda y: y["seed"])))
    for arm in ("base", "cand"): sb[arm] += sum(y["byte_epochs"] for y in a[arm])
    print(f"L2\t{f}\tn={len(a['base'])}/{len(a['cand'])}\tcpu base {mb:.2f} cand {mc:.2f} ratio {c2[f]:.3f}\tfinal alloc max {fa[f]:.4f}\tbyte-time {bt[f]:.4f}")
g2 = math.exp(sum(math.log(v) for v in c2.values()) / len(c2))
rule("R4", g2 <= 0.95 and all(v <= 1.05 for v in c2.values()), f"geomean {g2:.3f} (<= 0.95), max {max(c2.values()):.3f} (<= 1.05)")
rule("R5", all(v <= 1.010 for v in fa.values()) and all(v <= 1.005 for v in bt.values()) and sb["cand"] / sb["base"] <= 1.002, f"max final alloc {max(fa.values()):.4f}, max byte-time {max(bt.values()):.4f}, aggregate {sb['cand'] / sb['base']:.4f}")
print("ALL", "PASS" if ok else "FAIL", "(R1 = no FAIL line in the lane logs; checked separately)")
