"""DF36 summary: frozen rules R2-R4 (FROZEN.md) from the engine-only A/B lines and the signed panel rows.
usage: python3 -I summarize.py ENGINE_AB.txt PANEL.jsonl"""
import json, re, statistics, sys
from collections import defaultdict

ab = defaultdict(lambda: defaultdict(list))  # (store, size) -> variant -> [(cpu, bytes)]
for line in open(sys.argv[1]):
    m = re.match(r"(\w+) (\S+) (\d+) cpu/op=(\d+)us .*B/op=(\d+)", line)
    if m:
        v, st, sz, cpu, b = m.groups()
        ab[(st.split("df36-")[-1], int(sz))][v].append((int(cpu), int(b)))
print("engine-only (medians): store size  inc_cpu cand_cpu ratio  inc_B cand_B ratio")
r2, r3, tot = [], [], [0, 0]
for (st, sz), d in sorted(ab.items()):
    if not d.get("inc") or not d.get("cand"):
        continue
    ic, cc = statistics.median(x[0] for x in d["inc"]), statistics.median(x[0] for x in d["cand"])
    ib, cb = statistics.median(x[1] for x in d["inc"]), statistics.median(x[1] for x in d["cand"])
    szs = "whole" if sz > 1 << 40 else f"{sz >> 10}k"
    print(f"  {st:16} {szs:5} {ic:8.0f} {cc:8.0f} {cc / ic:5.2f}  {ib:8.0f} {cb:8.0f} {cb / max(ib, 1):5.2f}")
    tot[0] += ic; tot[1] += cc
    r3.append((cc / ic <= 1.15, st, szs, cc / ic))
    if st.endswith("-opt") and sz == 4096 and ib > 100_000:
        r2.append((cc / ic <= 0.70 and cb / ib <= 0.50, st, cc / ic, cb / ib))
print("R2", "NOT EVALUABLE" if not r2 else ("PASS" if all(x[0] for x in r2) else "FAIL"), [(s, round(a, 2), round(b, 2)) for _, s, a, b in r2])
bad = [x for x in r3 if not x[0]]
print("R3 cells", "PASS" if not bad else "FAIL", [(s, z, round(r, 2)) for _, s, z, r in bad], "sum ratio %.3f" % (tot[1] / max(tot[0], 1)),
      "PASS" if tot[1] <= 1.05 * tot[0] else "FAIL")

rows = [json.loads(l) for l in open(sys.argv[2])]
agg = defaultdict(lambda: defaultdict(lambda: [0.0, 0, 0, 0.0]))
for r in rows:
    a = agg[r["work"]][r["variant"]]
    a[0] += r["cpu_us_op"]; a[1] += r["gets"]; a[2] += r["bytes_in"]; a[3] += r["p99_us"]
print("signed panel: work  inc_cpu_us cand_cpu_us ratio  gets inc/cand  bytes inc/cand  p99sum ratio")
r4 = True
for w in sorted(agg):
    i, c = agg[w].get("inc"), agg[w].get("cand")
    if not i or not c:
        continue
    ratio = c[0] / i[0]
    gb = all(abs(c[k] - i[k]) <= 0.05 * max(i[k], 1) for k in (1, 2))
    r4 &= ratio <= 1.05 and gb
    print(f"  {w:18} {i[0]:10.0f} {c[0]:10.0f} {ratio:5.2f}  {i[1]}/{c[1]}  {i[2]}/{c[2]}  {c[3] / max(i[3], 1):5.2f}{'' if ratio <= 1.05 and gb else '  <-'}")
print("R4", "PASS" if r4 else "FAIL")
