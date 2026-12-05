import csv
from pathlib import Path
def read(f):
    return list(csv.DictReader(open("raw/"+f),delimiter="\t"))
scope={r["case"]:r for r in read("scope-pairs.tsv") if r["variant"]=="scope-lazy"}
stack={r["case"]:r for r in read("stack-pairs.tsv") if r["variant"]=="scope-oracle"}
native={(r["family"],r["lane"]):r for r in read("native-timing-pairs.tsv")}
sig={r["case"]:r for r in read("signature-gated-pairs.tsv") if r["variant"]=="signature-gated"}
num=lambda r,k:float(r[k])
ms=lambda r,k:f'{num(r,k)/1e6:.2f}'
mb=lambda r,k:f'{num(r,k)/1e6:.3g}'
A=lambda r:f"{mb(r,'stock_B')} → {mb(r,'variant_B')}"
ratio=lambda r:f"{num(r,'median_ratio'):.2f} ({num(r,'min_ratio'):.2f}–{num(r,'max_ratio'):.2f})"
print("""# MA62: Scoped snapshots and report accounting

**Verdict: EFFECTIVE.** Tested closed DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43` lines 93,018–93,686. The core patch removes whole-graph copies during partition search and corrects a diagnostic pin undercount. It does not change planning policy, data formats or engine defaults on this branch.

## Selection and memory

Cumulative MB allocated per solve, not peak RSS. Prepared graph timings exclude fixture generation.

| Case | Stock → scoped MB | Paired wall-time ratio (range) |
|---|---:|---:|""")
for name in ("local/8192","global/2048","global/8192"):
    r=scope[name]; print(f"| Isolated {name} | {A(r)} | {ratio(r)} |")
for f in ("text-wide","ladder-wide","group-true"):
    for lane in ("local","global"):
        r=native[f,lane]; print(f"| {f} {lane} | {A(r)} | {ratio(r)} |")
r=stack["global/8192"]
print(f"""
The local stress lane is deliberately a many-small-partition control. Independent MA61 oracle storage is still quadratic on that global shape; layering its oracle-compact patch reduced global/8,192 allocation all the way to {mb(r,'variant_B')} MB, with exact synthetic choices and evaluator transitions. Neither that compound speedup nor the best single native case is a whole-optimizer estimate.

## Diagnostic correction and alternate experiments

- **Native pin undercount:** on a real scoped CDC alternate with an outside dependent at depth 2, stock charged 4,096 metadata bytes but showed 1 pin where 2 were required. The correction restores the missing pin and removes the corresponding CDC count. The baseline fails the targeted assertion; ordinary req=1 CDC and excluded req=0 nodes stay correctly classified. Logical bytes and chosen plans do not change.
- **Report probe work:** removing the second feature walk left every tested report field unchanged; native kernels were not a uniform improvement (paired time ratios {", ".join(k+": "+ratio(native[k,"report"]) for k in ("text-wide","ladder-wide","group-true"))}). Keep it as a separate prototype. Touch-scratch reuse had little effect on ordinary small touches and is not selected.
- **Settled signatures:** gated scratch preserved the canonical digest and exact key binding (changed outside refs and prices still miss; missing identities stay ineligible). Warm 512-node isolated signature allocation fell from {num(sig['512'],'stock_B')/1000:.1f} to {num(sig['512'],'variant_B')/1000:.2f} kB. A real settled cache lifecycle passed, but there is no isolated native optimizer speed claim. Preserve the gated patch independently.

## Qualification

Four native families produced 22 identical normalized plan/report rows; the 20 published records and byte-exact whole/range reads matched through reopen. Noncontiguous ordinal restore, report probes, numeric occupancy, cache lifecycle, archive interruption/reopen/fail-closed, focused race, vet and single-file build passed. No broad root suite or real media failure was claimed. All diffs reconstruct their exact tested source.

[Method and caveats](METHOD.md) · [Reproduction](REPRODUCE.md) · [Native receipts](raw/native-exact.txt) · [Native timing](raw/native-timing-pairs.tsv) · [Core patch](patches/selected.patch)""")
