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
 ("MA65-001",pin,"rgGraph.apply; OptimizeChange","Index report row updates instead of repeated quadratic scans","LOW","scaling","printable identity, duplicate and partially produced reports retained","512 rows 0.98ms to 0.057ms; 8192 347ms to 1.06ms in isolated test","actual fixtures 20 to 490 changes, no whole throughput claim","MA65/raw/status.tsv","high isolated","PROMISING_NEEDS_VALIDATION","qualify where real changes exceed low thousands"),
 ("MA65-002",pin,"rgGraph.apply; prepareDeltas; writeBlob","Carry sorted position and reserve known temporary result capacity","LOW","allocation","unchanged queue, readiness, proof, stream order and shapes","separate source diffs pass exact selected native composition; no isolated end-to-end speed claim","mostly small benefit at actual tested widths","MA65/raw/selected-pairs.tsv","high for exactness","PROTOTYPE_ONLY","only favor a change justified in isolation"),
 ("MA65-003",pin,"prepareDeltas; encodeBlob","Share repeated immutable payloads only in one preparation batch","LOW","read IO","bounded retained bytes, retry read errors, same digest and proof","44 to 38 DF32 reads; 128 to 72 fanout reads; wide source byte change below 1 percent","3 pairs per main fixture plus shaped fanout warm/retained controls","MA65/raw/sources-pairs.tsv","high for reads and bytes","PROMISING_NEEDS_VALIDATION","choose based on measured base fanout and memory tradeoff"),
 ("MA65-004",pin,"prepareDeltas; encodeFor","Prepare misses while opt-in retention covers other selected plans","LOW","parallel scheduling","same retained checks, prepares missed selected descriptors, FastReencode stays serial","text 162 and ladder 189 of previously serial misses prepared with equal products","only compares RetainDeltaPlans opt-in and includes fully retained controls","MA65/raw/hybrid-pairs.tsv","high for exact opt-in work counts; ladder paired time improved","PATCH_READY","qualify opt-in at live pin; text timing variable"),
 ("MA65-005",pin,"deltaShell; authRecord.marshal","Price exact Delta metadata bytes without marshaling placeholders","LOW","allocation","same size limits, version, record shape and rounder","zero allocs in kernel; text cold count 1.10M to 1.05M with cumulative byte parity","ancillary planner change, exact native plan and complete records","MA65/raw/cold-pairs.tsv","high for tested schema","PROMISING_NEEDS_VALIDATION","keep formula differential on authority format updates"),
 ("MA65-006",pin,"encodeBlob; authIdxCache.get","Profile and replay real single-base index workloads","LOW","research","timed apply label, true hits, in-flight joins, builds and union bypass","index construction 38 to 41 percent of sampled apply CPU; lookahead model cuts builds under fixed memory","observed async a separate line from sequential sensitivity; no engine output change","MA65/raw/index-replay.tsv","high for trace; provisional model","HYPOTHESIS","LR41 compare byte-aware and cost-aware paths with native validation"),
])
items=[
 ("001","status","exact indexed status updates","PROMISING_NEEDS_VALIDATION","native very large change count"),
 ("002","positions","carry known queue position","PROTOTYPE_ONLY","whole-phase effect of individual work"),
 ("002","inventory","pre-size checked publication inventory","PROTOTYPE_ONLY","high record counts, allocation qualification"),
 ("002","pieces","pre-size existing output piece list","PROTOTYPE_ONLY","large naturally selected multi-piece descriptors"),
 ("003","sources","scoped source reads and success-only sharing","PROMISING_NEEDS_VALIDATION","use measured fanout, same host and live pin"),
 ("001+002+003","selected","combined test composition only","PROTOTYPE_ONLY","mixed-to-slower wide paired timing; do not promote as bundle"),
 ("004","hybrid","independent opt-in retained-plan miss preparation","PATCH_READY","prefer opt-in live pin qualification; no default change"),
 ("005","meta","exact Delta placeholder size-only metadata","PROMISING_NEEDS_VALIDATION","preserve direct test against the actual serializer"),
]
add("PATCH_INDEX.tsv",[("MA65-"+i,pin,"MA65/patches/"+p+".patch",hashlib.sha256((out/"MA65"/"patches"/(p+".patch")).read_bytes()).hexdigest(),s,"MA65/REPRODUCE.md",st,gate) for i,p,s,st,gate in items])
finger=(out/"MA65"/"raw"/"scope.sha256").read_text().splitlines()[1].split()[0]
add("COVERAGE.tsv",[("MA65",pin,"zeros3.go",94849,95447,"rgGraph.apply .. writeBlob",finger,"REVIEWED","MA65-001..MA65-006",pin)])
(out/"IDEAS.md").write_bytes(old("IDEAS.md")+b"""
### MA65-IDEA-01: Cost-aware index admission from the final plan
The inherited 48 MiB access-ordered cache rebuilds 267 and 343 single-base indexes during text and ladder apply. See measured futures, seed residency and union bypass traces. Study variable-size and cost-aware admission before widening the budget; a sequential clairvoyant tape is not the execution order of parallel workers.

### MA65-IDEA-02: Prepared batch locality versus order
Greedy replay in windows of 64 found 5.5 MB and 7.25 MB extra repeat-source bytes for text and ladder, at thousands of probe comparisons and a larger selected position span. It does not account for extra residency or changed boundary behavior. Do not reorder authoritative publication, and compare against fixed batches and isolated source sharing.

### MA65-IDEA-03: Union anchor construction is separate
87 and 113 actual union builds bypass the single-base index cache. Look into exact sharing of fingerprint/anchor work without changing combined-table tie resolution or program output. A successful single-base admission policy cannot remove these builds by itself.
""")
