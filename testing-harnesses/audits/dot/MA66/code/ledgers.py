import hashlib,subprocess,sys
from pathlib import Path
out,repo,parent=sys.argv[1:4]
out=Path(out);root="testing-harnesses/audits/dot/"
pin="a87a40f288f58495b4ec8049522ff31cd2fb4d43"
def old(name):
 return subprocess.check_output(["git","-C",repo,"show",parent+":"+root+name]).rstrip(b"\n")+b"\n"
def add(name,rows):
 (out/name).write_bytes(old(name)+''.join("\t".join(map(str,x))+"\n" for x in rows).encode())
add("FINDINGS.tsv",[
 ("MA66-001",pin,"rsScan; rsParams.features","Inline single partition and keep exact sampling with cheap rolled-mask path","LOW","CPU/heap","same sampling level, offsets, nil shape and normalizer; keep final copy","isolated kernel improves; no-copy retains 10 to 22 percent more heap on tested shapes","source exact tests and native extraction matrix","MA66/raw/native-core-pairs.tsv","high for exactness; timing subject to fixture/workload","PROMISING_NEEDS_VALIDATION","reuse the copy-preserving extraction patch; micro-only alternatives stay separate"),
 ("MA66-002",pin,"newRSIndex","Scatter directly into final postings with bounded per-bucket scratch","LOW","allocation","node ties stable, large disordered buckets retain exact sort","8.48 to 4.24 MB index construction alloc on captured text before grouping","captured related and unique controls, native exact records","MA66/raw/bounded-pairs.tsv","high memory","PATCH_READY","live source check; compare alone against grouped footprint"),
 ("MA66-003",pin,"newRSIndex; rsIndex.postings; Discovery.Features","Adaptive exact grouped fingerprints, offsets and small directory","LOW","memory","only when key density pays; preserve native count from postings, not distinct keys","retained text 3.71 to 1.90 MB, ladder 4.85 to 2.68 MB, binary 4.16 to 2.05 MB","4 native cold/warm datasets, exact binary holdout and physical after-GC heap","MA66/raw/resident-pairs.tsv","high memory and record exactness","PATCH_READY","native cold/warm and current source acceptance; no default throughput guarantee"),
 ("MA66-004",pin,"rsIndex.postings","Packed 48-bit within-directory-bucket suffixes","LOW","memory","prefix directory proves exact remaining high bits","~14 to 15 percent index bytes saved on wide captures; related synthetic lookups about 1.55x","isolated native inputs, lookup tradeoff; not selected","MA66/raw/index-pairs.tsv","high for measured lookup","NEGATIVE_WITH_EVIDENCE","select only if a mostly-unique memory pressure case warrants extra decode"),
 ("MA66-005",pin,"rsIndex.rank","Test compact posting ranges and exact top-k on broad score maps","LOW","allocation/CPU","same candidate validity and tie order","heap fast on synthetic 4096 map stress; never triggered in four normal native fixtures; range reduces per-feature scratch only","mixed native region hypotheses and synthetic stress","MA66/raw/rank-pairs.tsv","high synthetic; native activation absent","PROTOTYPE_ONLY","wait for measured broad real shortlist before adopting the heap"),
 ("MA66-006",pin,"rsShare; rsCand.marginal; verifyShortlist","Bounded chunk share lookups and exact uniform-bound popcounts","LOW","CPU/heap","raw share vector unchanged; multiply rounded per-bit integer weight","all measured targets have <=8 chunks, 83 to 96 percent uniform on wide fixtures","synthetic exact boundary cases and native rank-shape probes","MA66/raw/native-core-pairs.tsv","high exactness, shape-dependent time","PROMISING_NEEDS_VALIDATION","qualify on current source and retain per-shape proof"),
 ("MA66-007",pin,"rsIndex.rank","Feature-major intersection over small canonical posting lists","LOW","allocation/CPU","each candidate updated once per fingerprint; same integer weight/order and warm cache keys","captured rank allocations lower; mixed timing and native exact holdouts","4 captured datasets, 3 cold/warm native exactness controls","MA66/raw/featurelane-pairs.tsv","high for exactness; weak speed evidence","PROTOTYPE_ONLY","only integrate if native phase-specific CPU improves"),
])
items=[
 ("001","inline","single partition, skip original copy","REGRESSION","physical retained feature heap grows on some common inputs"),
 ("001","inline-copy","one slice, copy retained","PROTOTYPE_ONLY","combined alternative tested separately"),
 ("001","rolling","same rolling fingerprint and sampling mask","PROMISING_NEEDS_VALIDATION","independent current code/performance"),
 ("001","inline-roll","roll/inline experiment without final copy","REGRESSION","retained feature heap grows on common tested shapes"),
 ("001","inline-copy-roll","roll/inline with final copy retained","PROMISING_NEEDS_VALIDATION","live phase-specific timing and heap parity"),
 ("002","scatter","direct scattered postings without grouping","PROTOTYPE_ONLY","many interface allocations in dense buckets"),
 ("002","scatter-bounded","direct scatter with bounded scratch and stock retained representation","PATCH_READY","qualification against current source"),
 ("003","groups","groups with original directory sizing","PROTOTYPE_ONLY","distinct-key directory is stronger"),
 ("003","groups-dir","groups plus smaller directory with original AoS staging","PROTOTYPE_ONLY","composed candidate saves staging allocation"),
 ("003","scatter-groups","groups plus final arrays without AoS staging","PROTOTYPE_ONLY","bounded scratch ablates per-bucket allocation"),
 ("003","scatter-groups-bounded","adaptive groups and bounded direct layout","PATCH_READY","port independently; verify native latency on live source"),
 ("004","pack48","memory-oriented packed suffix candidate","NEGATIVE_WITH_EVIDENCE","slow lookup; only investigate severe pressure with mostly unique keys"),
 ("005","range","bounded posting range vectors","PROTOTYPE_ONLY","allocation win but heavier local lookup"),
 ("005","rank-heap","exact bounded shortlist reducer","PROTOTYPE_ONLY","not activated on tested native candidate populations"),
 ("007","feature-rank","exact feature-major intersection under sorted small list gate","PROTOTYPE_ONLY","candidate capture wins inconsistent; native timing isolated separately"),
 ("006","coverage","nil-share popcount plus exact symmetric overlap","PROTOTYPE_ONLY","native share usually nonnil"),
 ("006","share-fast","bounded reference range lookup","PROMISING_NEEDS_VALIDATION","native common sizes match; measure native phase CPU"),
 ("006","coverage-share","integer-exact uniform popcount and symmetric overlap","PROMISING_NEEDS_VALIDATION","native uniform coverage varies by dataset"),
 ("005+006","rank-core","exact rank/share composition","PROTOTYPE_ONLY","consider independently, not broad-order tuning"),
 ("001+002+003+005+006","region-core","tested composition, not a default recommendation","PROTOTYPE_ONLY","compare live individual effects and resource tradeoffs"),
]
add("PATCH_INDEX.tsv",[("MA66-"+i,pin,"MA66/patches/"+p+".patch",hashlib.sha256((out/"MA66"/"patches"/(p+".patch")).read_bytes()).hexdigest(),s,"MA66/REPRODUCE.md",st,gate) for i,p,s,st,gate in items])
finger=(out/"MA66"/"raw"/"scope.sha256").read_text().splitlines()[1].split()[0]
add("COVERAGE.tsv",[("MA66",pin,"zeros3.go",95448,96224,"Region-aware similarity discovery .. verifyShortlist",finger,"REVIEWED","MA66-001..MA66-007",pin)])
(out/"IDEAS.md").write_bytes(old("IDEAS.md")+b"""
### MA66-IDEA-01: Virtual exact share runs in a shortlist key
Wide fixtures frequently have uniform share reference counts per target, while the physical lists and every member currently bind the shortlist cache key. An alternative representation would need to replay the unnormalized integer sequence exactly, including differences between zero and one. Compare both retained feature/rank memory and CPU before changing the representation.
""")
