import hashlib,subprocess,sys
from pathlib import Path
out,repo,parent=sys.argv[1:]
out=Path(out)
root="testing-harnesses/audits/dot/"
pin="a87a40f288f58495b4ec8049522ff31cd2fb4d43"
def old(name):
 return subprocess.check_output(["git","-C",repo,"show",parent+":"+root+name]).rstrip(b"\n")+b"\n"
def add(name,rows):
 (out/name).write_bytes(old(name)+''.join("\t".join(map(str,x))+"\n" for x in rows).encode())
add("FINDINGS.tsv",[
 ("MA63-001",pin,"rgPlanCache.room; put","Account successful retained entry size, not gross replacement allocation","LOW","cache accounting","sequential writer accounting and full staging reserve","same-pass/reopened/shrink correct; failed write no phantom 4 KiB","native 1 MiB real cap equal; proof cases are isolated","MA63/raw/proof-reserve.txt","high","PATCH_READY","qualify against live source"),
 ("MA63-002",pin,"rgPlanCache.put","Bounded reusable raw flate writers","LOW","allocation","two idle editors always detached; byte-identical entries","4 KiB writes 816 to 2.17 kB; 41% less cumulative alloc on wide native lanes","full native cold planning, shape-dependent CPU","MA63/raw/native-timing-pairs.tsv","high","PATCH_READY","validate with live toolchain and planner source"),
 ("MA63-003",pin,"rgPlanCache.scan","Skip duplicate sorts then measure direct FileInfo batches","LOW","inventory","same time/name LRU; preserve staging policy","8192-file allocation 6.37 to 3.87 MB; native reuse unchanged","isolated stat traversal; actual cache lifecycle","MA63/raw/scan-deep-pairs.tsv","high for tested lane","PROTOTYPE_ONLY","measure end-to-end on crowded native cache"),
 ("MA63-004",pin,"authorityMemoKey; optimizeWithMemo","Measure executable rereads and metadata encode separately","LOW","opt-in memo","new disposable memo namespace; exact metadata predicates","fresh-process hits no clear improvement; misses lower paired median","standalone CLI 16 and 640 objects; 6 pairs","MA63/raw/cli-pairs.tsv","high exactness; noisy elapsed","PROTOTYPE_ONLY","only consider if opt-in misses matter"),
 ("MA63-005",pin,"rgPlanCache.get","Bounded raw flate reader reuse","LOW","allocation","detach source; preserve all read limits and byte content","lower warm allocation at same plans and cache hit count","isolated tiny reads and two native warm graphs","MA63/raw/warm-pairs.tsv","high for tested lanes","PATCH_READY","revalidate independently or explicitly qualify composition"),
])
defs=[
 ("001","reserve","per-key accounting only","PATCH_READY","live pin"),
 ("002","writer","encoder reuse only","PATCH_READY","live pin"),
 ("001+002","cache-core","measured writer plus retained ledger","PATCH_READY","live pin"),
 ("002","buffer","alternative output assembly","NEGATIVE_WITH_EVIDENCE","small frames no worthwhile gain"),
 ("002","encode-both","engine encoder and buffer composition","PROTOTYPE_ONLY","not needed for core gain"),
 ("003","scan","remove redundant name sort","NEGATIVE_WITH_EVIDENCE","not reliable alone"),
 ("003","scan-bulk","direct bulk FileInfo","PROTOTYPE_ONLY","native large-cache throughput"),
 ("003","scan-batch","bounded FileInfo batches plus fallback","PROTOTYPE_ONLY","native large-cache throughput"),
 ("004","memo-exe","single process executable fingerprint; disposable v2 memo","PROTOTYPE_ONLY","actual repeated Linux CLI hits unchanged"),
 ("004","memo-meta","binary inventory before hashing; disposable v2 memo","PROTOTYPE_ONLY","overall tiny"),
 ("004","memo-both","combined memo prototypes","PROTOTYPE_ONLY","actual repeated Linux CLI hits unchanged"),
 ("005","reader","independent warm reader candidate, same format","PATCH_READY","live pin and composition"),
]
add("PATCH_INDEX.tsv",[
 ("MA63-"+i,pin,"MA63/patches/"+p+".patch",hashlib.sha256((out/"MA63"/"patches"/(p+".patch")).read_bytes()).hexdigest(),s,"MA63/REPRODUCE.md",status,gate)
 for i,p,s,status,gate in defs
])
finger=(out/"MA63"/"raw"/"scope.sha256").read_text().split()[0]
add("COVERAGE.tsv",[("MA63",pin,"zeros3.go",93687,94289,"Store.AuthorityOptimize .. rgPlanCacheTrim",finger,"REVIEWED","MA63-001..MA63-005",pin)])
(out/"IDEAS.md").write_bytes(old("IDEAS.md")+b"""
### MA63-IDEA-01: Put block/inode tax beside cache compression work
Wide cold plans wrote 3,434 and 4,546 derived files with unchanged selected plans. The flate writer fix reduces work, not small-file footprint. Evaluate indexed cached segments with exact lookup, true admission, ordered usage and bounded interruption recovery versus the current disposable layout.

### MA63-IDEA-02: Fresh processes differ from warmed hash kernels
Opt-in no-change memo hits still pay the first executable hash. The new-process evidence does not support generalizing a warm in-process microbenchmark. Keep actual CLI miss/hit receipts and account for immutable executable identity when changing memo serialization.

### MA63-IDEA-03: Audit duplicate explicit report solves separately
Current and local modes each build a diagnostic evaluator and later request the same selected solver again. Pareto repeated weights may duplicate more work. This is a static lead, not a verified change. Check exact graph reads, evaluator transitions and visible reuse/report counters before retaining any evaluator or postponing the extra stats.
""")
