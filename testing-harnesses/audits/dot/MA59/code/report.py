from pathlib import Path
import csv
ROOT=Path("raw")
def read(name):
    with (ROOT/name).open() as f:return list(csv.DictReader(f,delimiter="\t"))
def one(rows,**where):
    return next(r for r in rows if all(r[k]==v for k,v in where.items()))
def number(x):return float(x)
def ms(x):return f"{number(x)/1e6:.1f}"
def mb(x):return f"{number(x)/1e6:.1f}"
def gib(x):return f"{number(x)/2**30:.2f}"
def mib_rss(x):return f"{number(x)/1024:.0f}"
def end_mib(x):return f"{number(x)/2**20:.0f}"
ref=read("refine-pairs.tsv")
wp=read("writer-native-pairs.tsv")
wd=read("writer-direct-pairs.tsv")
ww=read("window-pairs.tsv")
tables=[]
for f in ("text-wide","binary-wide","ladder-wide"):
    r=one(ref,family=f,mode="warm")
    tables.append(f"| {f} | {ms(r['stock_ns'])} → {ms(r['variant_ns'])} ms | {mb(r['stock_B'])} → {mb(r['variant_B'])} MB | {int(number(r['stock_encodes'])):,} → 0 |")
wire=one(wd,raw_bytes="8000")
cold=one(wp,mode="cold")
win={m:one(ww,size_mib="34",mode=m) for m in ("stock","target","none")}
pairs=cold["pairs"]
s="""# MA59: Candidate generation, recovery and cache lifetimes

**Verdict: EFFECTIVE.** Exact closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43, lines 91,193–92,272. Three independent changes and their composition were qualified: transient read recovery, whole-set sketch refinement reuse, and metadata writer reuse. No on-disk format change.

## Two missed recovery paths

In ordinary parallel and sparse planning, a temporarily unavailable target made one later candidate look conclusively empty. With one legitimate cached hit, stock incorrectly skipped one viable pair after recovery. [The fix](patches/recovery.patch) leaves incomplete work uncached, without discarding a prior valid hit or counting the one read failure twice. Four native cases (regular/sparse × one/four workers) matched the healthy candidate graph after retry. This was a planning omission, not lost or corrupted data.

## Warm sketch refinement on native stores

Whole-set reuse binds ordered base digests and lengths, local exact policy, and previously present delta digests that can suppress duplicates. It does not change work accounting in bounded/online passes and never replaces record publication proof.
| Fixture | Generation median | Allocated during generation | Encodes |
| --- | ---: | ---: | ---: |
"""+ "\n".join(tables) +f"""

{pairs} alternating matched pairs per family. Complete cold, warm and budgeted graph hashes agreed; cold and budgeted encode counts/work/deferrals agreed. The refinement patch adds a cold cache write per candidate set; its main benefit is reopening and repeat work, not the first exploration. A warmed dry plan and cache-disabled plan published the same 20 records; bytes, ranges and verification matched after reopening. The composed text lane also retained the exact warm and bounded graphs.

## Cold cache writer

Reusing the compressor cut native cold region-generation allocation on text-wide from {gib(cold['stock_B'])} to {gib(cold['variant_B'])} GiB ({ms(cold['stock_ns'])} → {ms(cold['variant_ns'])} ms median; paired ratio {number(cold['paired_ratio']):.2f}, range {number(cold['min_ratio']):.2f}–{number(cold['max_ratio']):.2f}). The allocation win is clear; the whole cold-generation elapsed difference is not. The same 6,591 encodes and complete graph were produced. The isolated 8,000-byte write allocated {number(wire['stock_B'])/1000:.0f} → {number(wire['variant_B'])/1000:.1f} kB per operation. Fresh and reset writers emitted identical validated payloads across 54 controls. This reuses scratch, not compressed or decoded content.

## Other decisions

- Retain per-candidate window trimming. With 34 MiB inputs and two bases, process peak RSS was {mib_rss(win['stock']['median_peak_kib'])} MiB stock, {mib_rss(win['target']['median_peak_kib'])} MiB when trimming once per target, and {mib_rss(win['none']['median_peak_kib'])} MiB without forced trimming. End RSS was {end_mib(win['stock']['median_end_RSS'])}, {end_mib(win['target']['median_end_RSS'])}, and {end_mib(win['none']['median_end_RSS'])} MiB respectively. Windows were identical; no timing advantage justified raising memory.
- Pass-local ordered multi-base reuse is a weak lead on this panel (0/277 text, 26/276 binary, 3/352 ladder repeats before eviction). Existing single-base caching still rebuilds ~44% of anchors, a stronger measured next question.
- Opt-in compiled candidates ran the same 30 trials with a nominal 1-byte budget or no budget. The feature path deferred four of five objects correctly. No quick gate was selected because compiled results are not resumable and naive deferral can starve later work.

See [reproduction](REPRODUCE.md), [method](METHOD.md), [combined patch](patches/composed.patch) and [next research](NEXT.md). Focused DF24/DF32/DF3 tests, targeted race run, vet and standalone build passed. Generated benchmark inputs and cumulative allocation are not representative workload percentiles or production memory maxima.
"""
Path("README.md").write_text(s)
notes=[
["001","rgGraph.memOptsPar","Shared target failure persisted later empty pair","medium","correctness","A valid prepared pair does not establish absence from failed target read","Recovered 2 missed locality options on first healthy retry","Native delta workers 1/4","recovery-fixed-expanded.txt","high","PATCH_READY","recovery","Revalidate on live development head before adopting"],
["002","rgGraph.sparseOpts;pairOpts","Sticky failed target persisted a later empty sparse result","medium","correctness","Transient source read is not a result","Recovered 1 missed sparse option; one prior hit survives","Native sparse workers 1/4","recovery-fixed-expanded.txt","high","PATCH_READY","recovery","Preserve actual gap accounting"],
["003","rgGraph.memOpts","Whole ordered sketch refinement result reuse","medium","performance","Full ordered identity; unbounded non-paced generation only","6062–8062 to zero warm encodes; 20 applied records match","Three native generated histories and warm publication","refine-pairs.tsv","high","PATCH_READY","refine","Consider first-pass overhead and live branch applicability"],
["004","rgPlanCache.put","Reuse exact metadata deflate workspace","medium","resource","Deflate bytes, cache framing and proofs unchanged",f"{gib(cold['stock_B'])} to {gib(cold['variant_B'])} GiB cold text allocations","Region generation, isolated same-format writer","writer-native-pairs.tsv","high","PATCH_READY","writer-pool","Recheck native concurrency and cache invalidation on live head"],
["005","rgGraph.windowedOpts","Reducing forced trims raises resident peak","medium","resource","Window bytes and text semantics unchanged",f"{mib_rss(win['stock']['median_peak_kib'])} to {mib_rss(win['none']['median_peak_kib'])} MiB peak with no trim","34 MiB, two bases, four true window trials","window-pairs.tsv","medium","NEGATIVE_WITH_EVIDENCE","","Retain existing trim; no streamed-scale extrapolation"],
["006","dwDcoreBuildIndex;authIdxCache.get","Few repeated ordered multi-base tuples; many repeated single builds","medium","research","Separate families, stable slot order, phase-specific traces","multi repeat 0/277, 26/276, 3/352; single repeat ~44%","Native generated region and sketch phase receipts","phases.txt","high","PROMISING","","LR38 exact cache economics at fixed memory"],
["007","rgGraph.compiledOpts","Compiled search ignores nominal work budget","medium","resource","Opt-in compile; yield and fresh-work accounting apply only to other generation","30 compile trials with or without nominal 1 B budget","Five native gzip objects in an isolated store","compiled-budget.txt","high","CONFIRMED_NO_PATCH","","Design resumable analysis and define budget units; avoid a starvation-prone gate"],
["008","rgGraph.generate;rgPlanCache.put","Combined cache recovery and exact reuse","medium","performance","Exact plan/replay compatibility and unchanged budgeted trials","Native warm application and focused qual pass","Composed production-file patch plus DF24/DF32/DF3 tests","composed-suite.txt","high","PATCH_READY","composed","Benchmark actual deployment and validate against latest closed source"],
]
with (ROOT/"admissions.tsv").open("w",newline="") as f:
    csv.writer(f,delimiter="\t",lineterminator="\n").writerows([["id","symbols","mechanism","severity","class","contract","effect","scope","evidence","confidence","status","patch","next"],*notes])
