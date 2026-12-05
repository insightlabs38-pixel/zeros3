from pathlib import Path
import csv
import re
R=Path("raw")
def read(name):
    with (R/(name+".tsv")).open() as f:return list(csv.DictReader(f,delimiter="\t"))
def one(rows,**kw):
    return next(z for z in rows if all(z[k]==v for k,v in kw.items()))
def time(x):return f"{float(x)/1e6:.2f}"
def mb(x):return f"{float(x)/1e6:.2f}"
def us(x):return f"{float(x)/1000:.1f}"
def kb(x):return f"{float(x)/1000:.1f}"
def integer(x):return f"{int(float(x)):,}"
p=read("partition-pairs")
s=read("survivor-pairs")
h=read("holder-pairs")
n=read("native-partition-pairs")
flat=one(p,shape="singleton",nodes="65536",mode="flat")
dense=one(p,shape="connected",nodes="65536",mode="flat")
surv=one(s,case="32768-2-keep1",mode="prefix")
holder=one(h,case="64",mode="holder")
small=one(n,family="small-8192")
wide=R/"rep-wide-enum-check.txt"
opts=[int(x) for x in re.findall(r"largest_group_cdc_bytes=\d+ options=(\d+)",wide.read_text())]
assert len(opts)==6 and len(set(opts))==1 and opts[0]>14,opts
native_text="\n".join(
    f"| {r['family']} | {r['nodes']} / {r['partitions']} | {us(r['stock_ns'])} → {us(r['candidate_ns'])} µs | {kb(r['stock_B'])} → {kb(r['candidate_B'])} kB |"
    for r in n)
sout=f"""{mb(flat['stock_B'])} to {mb(flat['variant_B'])} MB for 65,536 singleton partitions"""
pr=f"""{mb(surv['stock_B'])} to {mb(surv['candidate_B'])} MB; {time(surv['stock_ns'])} to {time(surv['candidate_ns'])} ms for 32,768 nodes"""
report=f"""# MA60: Exact graph bookkeeping and representation admission

**Verdict: EFFECTIVE.** Closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43, lines 92,273–92,694. Qualified three exact bookkeeping changes and a separate representation-enumeration correctness patch. The search-budget prototype deliberately changes which moves are attempted and is not selected.

## Representation options could disappear

The optimizer asked for every valid representation by setting an extreme negative savings threshold. Around **8.59 GiB of modeled CDC cost** (9,223,372,028 bytes on the measured Go build), multiplying by that threshold and converting to signed bytes produced a negative bound. Migration's price filter then silently removed valid optimizer options.

The test constructs real structural and codec candidates and changes only the estimated aggregate price; it does not allocate a store that large. Stock offered **14 options** under actual prices and **zero** in modeled-large dry and staged runs. [Explicit enumeration](patches/rep-enumeration.patch) preserves all 14, and preserves all {opts[0]} on the wider cohort that also exercises progressive abandonment. Direct migration still rejects representations that miss its normal price threshold. Structural verification, format and readback are unchanged. No data corruption or realized storage gain is claimed.

## Exact bookkeeping

| Isolated kernel | Stock → candidate time | Allocated/op |
| --- | ---: | ---: |
| 65,536 isolated partitions | {time(flat['stock_ns'])} → {time(flat['variant_ns'])} ms | {mb(flat['stock_B'])} → {mb(flat['variant_B'])} MB |
| 65,536 connected nodes | {time(dense['stock_ns'])} → {time(dense['variant_ns'])} ms | {mb(dense['stock_B'])} → {mb(dense['variant_B'])} MB |
| 32,768 survivor candidates, keep 1 | {time(surv['stock_ns'])} → {time(surv['candidate_ns'])} ms | {mb(surv['stock_B'])} → {mb(surv['candidate_B'])} MB |
| Shared-group key, 64 members | {us(holder['stock_ns'])} → {us(holder['candidate_ns'])} µs | {integer(holder["stock_B"])} → {integer(holder["candidate_B"])} B |

Flat member backing retains exact minimum-root order. Prefix identities are interned once per node, not once per edge. The holder key exactly preserves the old decimal bytes and first-improving search order; it drops from {integer(holder['stock_allocs'])} allocations to {integer(holder['candidate_allocs'])}. The owner and small-top-K ablations are preserved but not selected. See [paired ranges](raw/partition-pairs.tsv), [survivors](raw/survivor-pairs.tsv) and [key controls](raw/holder-pairs.tsv).

| Native partition phase | Nodes / partitions | Median time | Allocation |
| --- | ---: | ---: | ---: |
{native_text}

Native partition timings exclude graph construction and solving. Full native scoped, staged, current and joint placement plan receipts were exact; the price-enumeration tests separately exercise real representations.

## Work limits

A native part used nine transitions with a nominal budget of one. A larger shared-group case used **67,616** under a 32,768 budget and captured the full modeled 1 MiB shared saving. [The bounded trial](patches/budget-trial.patch) stayed within **32,768** but found no improving prefix at that cap. Retaining rollback and depth safety is a real tradeoff; do not silently change default optimizer behavior or call this a global hard-cap implementation.

The [selected exact bundle](patches/selected.patch) and independent enumeration fix passed focused native tests, targeted race checks and standalone builds. [Reproduce](REPRODUCE.md) or continue with [MA61](NEXT.md). Neither is merged or validated against the moving development head.
"""
Path("README.md").write_text(report)
notes=[
("001","rgGraph.partition","Flat exact partition order and member backing","performance",sout,"partition-pairs.tsv","PATCH_READY","flat","Verify against the newest development graph before integration"),
("002","rgGraph.markSurvivors","Intern exact prefix identities once","performance",pr,"survivor-pairs.tsv","PATCH_READY","prefix","No change to selected survivors or retained storage"),
("003","rgEval.jointMoves","Format same decimal keys with a local buffer","performance","66 to 1 allocation for 64-member keys; order exact","holder-pairs.tsv","PATCH_READY","holder","Do not substitute a reordered binary sort key"),
("004","rgEval.localSearch;rgEval.jointMoves","Budget guards operate at coarse work boundaries","resource","Native cap 1 used 9 transitions; large shared group 67616 vs cap 32768","strict-quality.txt","CONFIRMED_NO_DEFAULT","budget-trial","Strict lane changes decisions; do not widen the claim to all optimizers"),
("005","rgGraph.repOpts;planRepGroupsUnion","Out-of-range enumeration price conversion removes valid structural options","correctness",f"Actual-price 14 options to zero on modeled oversized groups; fixed restores 14 and {opts[0]} in wide control","rep-wide-enum-check.txt","PATCH_READY","rep-enumeration","Replay against the current development source; retain migration gates"),
("006","rgGraph.markSurvivors","Bounded survivor top-K sorting has no stable stand-alone win","performance","Exact mask, variable timing; no allocation benefit","survivor-pairs.tsv","NEGATIVE_WITH_EVIDENCE","cut","Retain sort for now; distinguish prefix benefit"),
("007","rgGraph.partition","Zero-value owner side table and same-owner skip","performance","Exact arrays; no allocation gain and variable fanout timing","partition-pairs.tsv","PROTOTYPE","owner","Do not infer causal improvement from combined timings"),
("008","rgGraph.partition;rgGraph.markSurvivors;rgEval.jointMoves","Composed allocation changes preserve full native options and decisions","performance",f"Native tiny-object partition allocation {kb(small['stock_B'])} to {kb(small['candidate_B'])} kB","native-partition-pairs.tsv","PATCH_READY","selected","Apply together only after upstream native validation"),
]
with (R/"admissions.tsv").open("w",newline="") as f:
    w=csv.writer(f,delimiter="\t",lineterminator="\n")
    w.writerow("id symbols mechanism class effect evidence status patch next".split())
    w.writerows(notes)
