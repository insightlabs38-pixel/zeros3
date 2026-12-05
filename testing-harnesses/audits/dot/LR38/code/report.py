from pathlib import Path
import csv
R=Path("raw")
def read(name):
    with (R/(name+".tsv")).open() as f:
        return list(csv.DictReader(f,delimiter="\t"))
def use(rows,**kw):
    return next(x for x in rows if all(x[k]==v for k,v in kw.items()))
def i(x):return int(float(x))
def m(x):return f"{float(x)/1e6:,.1f}"
def mib(x):return f"{float(x)/1024:.0f}"
def rat(x):return f"{float(x):.2f}×"
s=read("schedule-pairs")
n=read("compact-native-pairs")
p=read("probe-pairs")
c=read("model-summary")
q=(R/"qualification-selection.txt").read_text().strip()
assert q=="interleaved no",q
low=min(float(r["oracle_regret_room_pct_upper"]) for r in c)
high=max(float(r["oracle_regret_room_pct_upper"]) for r in c)
assert all(r["best_delta_pct"]=="0.0" for r in c)
lines=[]
for f in ("text-wide","binary-wide","ladder-wide","group-true"):
    z=use(n,family=f,variant="interleaved")
    lines.append(f"| {f} | {m(z['baseline_B'])} → {m(z['variant_B'])} MB | {rat(z['med_ratio'])} ({rat(z['min_ratio'])}–{rat(z['max_ratio'])}) | {mib(z['baseline_rss_kib'])} → {mib(z['variant_rss_kib'])} MiB |")
sched=[]
for f in ("dense-9","hetero-9"):
    z=use(s,family=f)
    sched.append(f"| {f} | {z['base_builds']} → {z['candidate_builds']} | {m(z['base_alloc'])} → {m(z['candidate_alloc'])} MB | {rat(z['paired_ratio'])} |")
pr=[]
for f in ("text-wide","binary-wide","group-true"):
    z=use(p,family=f,control="plain")
    pr.append(rat(z["paired_ratio"]))
z=use(n,family="group-true",variant="interleaved")
note=f"{m(z['baseline_B'])} → {m(z['variant_B'])} MB allocated, {mib(z['baseline_rss_kib'])} → {mib(z['variant_rss_kib'])} MiB peak on the grouped lane only"
d=use(s,family="dense-9");h=use(s,family="hetero-9")
schedules=f"{d['base_builds']} to {d['candidate_builds']} dense builds; {h['base_builds']} to {h['candidate_builds']} heterogeneous builds"
md=f"""# LR38: Fixed-budget matcher reuse and exact compact index slots

**Verdict: PROMISING for one memory-sensitive lane; no default change recommended.** Closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43. [Seven full PDFs and one complete backup-storage article](SOURCES.md) informed fixed-order cache replay, scheduling, and exact physical slot experiments.

## Fixed-order cache policies did not help

I reconstructed actual eviction and opcode-index build behavior from 20 native captures across five dataset/discovery lanes and two worker counts. At 48 MiB, serial LRU replay matched every lookup and victim. None of the nine alternate policies reduced weighted rebuild cost in any of the ten serial runs. Even with future knowledge and fractional residency, modeled headroom was only **{low:.1f}–{high:.1f}% of rebuild cost** at the observed demand order. The one-/four-worker traces distinguished native hits from joins and did not observe delayed joins on these workloads. Results do not preclude a different execution order.

## A smaller verification window reversed on the holdout

On the five-version panel, all six sizes made the same 864 builds because that panel did not enter base-major index construction. A nine-version positive control did. Three alternating pairs compare 64 MiB → 1 MiB target windows; candidate hashes, encodes, verified counts and work matched.

| Cohort | Index builds | Allocated during generation | Paired elapsed ratio |
| --- | ---: | ---: | ---: |
"""+ "\n".join(sched)+f"""

The smaller batch trades off inter-phase reuse against coalescing bases within one verification window; no universal cap follows. The generated dense panel saved allocations but did not establish a wall-time win. Keep the stock window and [retain the tested ablation](patches/warm-window.patch).

## Exact six-byte slots cut allocation, but are not a general speedup

Both layouts keep every 24-bit anchor tag and exact offset, preserving every slot and match program. Interleaved publication also passed the native record oracle. They pack only a single source below 16 MiB, falling back to the original dense table otherwise. No persisted layout or validation changes.

| Native fixture | Allocated, stock → interleaved | Paired elapsed ratio and range | Process peak RSS |
| --- | ---: | ---: | ---: |
"""+ "\n".join(lines)+f"""

The grouped fixture uses previously acquired release data; it had 69 encodes, unlike the wider generated panels. Packed bytes did not improve projected retained-cache rebuild counts on the measured streams. The split layout did not solve the time tradeoff. The separate low-tag-first probe passed exactness; two follow-up pairs were slower than both stock and the original interleaved layout (vs stock: {", ".join(pr)} for text, binary and grouped cases). See [raw timings](raw/probe-pairs.tsv), not a universal CPU or memory claim.

The [interleaved patch](patches/interleaved.patch) passed exact slot/match, shared-flight and eviction controls, normal and race suites, vet and standalone compilation. The default engine, eviction rule and verification window stay unchanged on other branches. See [method](METHOD.md), [reproduction](REPRODUCE.md) and [MA60 handoff](NEXT.md).
"""
Path("README.md").write_text(md)
(R/"verdict.txt").write_text("PROMISING memory-only exact layout; LRU retained, small verification window fails heterogenous holdout\n")
notes=[
["001","authIdxCache.get","Exact event trace tracks hit/first build/join/eviction","low","research","Twenty native trace captures and independent counters","Repeat builds 384/864, 448/1008, 510/1150 in region","Five workload/discovery lanes; one and four workers","phase-summary.tsv","high","CONFIRMED","","Use native phase and real retention bytes before proposing cache tuning"],
["002","authIdxCache.get","Cost-aware replacement fails fixed-order native gate","medium","research","Exact LRU replay, measured policy costs and a fractional oracle",f"Zero tested alternates beat LRU; fixed-order optimistic headroom {low:.1f} to {high:.1f}%","Ten serial native traces at unchanged 48 MiB","model-summary.tsv","high","NEGATIVE_WITH_EVIDENCE","","Retain LRU; not a conclusion for different schedules"],
["003","rgWarmBlockBytes;rgGraph.warmVerify","Small window lowers dense rebuilds but breaks mixed coalescing","medium","resource","All candidate hashes, encodes, verification and work exact",schedules,"Two distinct generated over-four-candidate controls; first panel didn't run warm build","schedule-pairs.tsv","high","NEGATIVE_WITH_EVIDENCE","warm-window","Retain default; measure cohort-aware partition separately"],
["004","dwDcoreIndex;authIdxCache.get","Packing exact slot width with interleaved bytes","medium","resource","Full 24-bit tag, lossless offset; dense fallback and all slot checks",note,"Three generated and one release-derived native lanes; CPU tradeoff on small-object cases","compact-native-pairs.tsv","high","PROTOTYPE","interleaved","Optional resource patch only; qualify production profile before adoption"],
["005","dwDcoreIndex;authIdxCache.get","Split exact low positions/tags and high tag words","low","resource","Stream split retains full tag and slot geometry","Allocations fall; elapsed not clear or regresses and no added semantics","Matched native time, allocation and RSS; slot oracle","compact-native-pairs.tsv","high","PROTOTYPE","split","Keep as independent alternate, not default"],
["006","dwDcoreIndex.probeAt","Staged tag comparisons with same lossless load","low","performance","Full tag still checked; private prefetch accumulator does not affect selection","Paired elapsed vs stock "+", ".join(pr),"Two paired screens and exact slot controls","probe-pairs.tsv","medium","NEGATIVE_WITH_EVIDENCE","probe","Not a separate qualified default; preserve code and phase comparisons"],
]
with (R/"admissions.tsv").open("w",newline="") as f:
    csv.writer(f,delimiter="\t",lineterminator="\n").writerows([["id","symbols","mechanism","severity","class","contract","effect","scope","evidence","confidence","status","patch","next"],*notes])
