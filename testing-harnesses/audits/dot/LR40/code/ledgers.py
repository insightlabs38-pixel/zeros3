import hashlib,subprocess,sys
from pathlib import Path
dest,repo,parent=sys.argv[1:]
dest=Path(dest)
root="testing-harnesses/audits/dot/"
pin="a87a40f288f58495b4ec8049522ff31cd2fb4d43"
def old(f):
 return subprocess.check_output(["git","-C",repo,"show",parent+":"+root+f]).rstrip(b"\n")+b"\n"
def write(f,rows):
 (dest/f).write_bytes(old(f)+"".join("\t".join(row)+"\n" for row in rows).encode())
write("FINDINGS.tsv",[
 ("LR40-001",pin,"rgPlanCache frame path; lr40Lookup","Pack immutable native cache frames without changing compression","LOW","space","full keys and CRC; guarded sorted checked spans; same accepted frame set","wide native 16.63 to 4.51 MB and 21.98 to 6.04 MB; 3434/4546 to 18/24 files","exact independent indexed pack","LR40/raw/geometry-pairs.tsv","high","PROTOTYPE_ONLY","measure full accounting and persistent eviction"),
 ("LR40-002",pin,"rgPlanCache.get; warm frame bridge","Native exact planned-state proof on packed cached frames","LOW","I/O","read-only scratch bridge; no newly generated writes","ladder packed warm paired wall ratio 0.81; same plan/hit counts","three native families, three order-reversed pairs","LR40/raw/bridge-pairs.tsv","high for lanes","PROTOTYPE_ONLY","live integration with MA63 and explicit feature/fallback"),
 ("LR40-003",pin,"lr40Punch; retained mask","Release only aligned pages disjoint from all live frames","LOW","space","reopened mask bound to entire index; 4 KiB filesystem blocks","ladder bounded 6.04 to 0.65 MB physical without frame rewrites; loose accounting floor still ~6.01 MB","shadow retention and three contrast lanes; all real frames verified","LR40/raw/clean-pairs.tsv","high","PROTOTYPE_ONLY","physical ledger and interruption qualification"),
 ("LR40-004",pin,"completed-pass retention model","Compare coarse grouping and exact per-key rewrite at fixed host budget","LOW","cache policy","observed history versus held-out phase demand; no regeneration cost model","coarse FIFO outperforms recent-member LRU in some shift cases; no universal policy","864 cells and independent 400 cost checks","LR40/raw/retention-replay.tsv","high within model","NEGATIVE_WITH_EVIDENCE","measure actual work per missed cache kind before new policy"),
])
for_bridge=[]
for f,part in (("capture", "003"),("bridge","002")):
 p=f"LR40/patches/{f}-instrumentation.patch"
 for_bridge.append((f"LR40-{part}",pin,p,hashlib.sha256((dest/p).read_bytes()).hexdigest(),
  "lab-only native cache instrumentation", "LR40/REPRODUCE.md","PROTOTYPE_ONLY","never an engine default; full mixed-cache lifecycle remains"))
write("PATCH_INDEX.tsv",for_bridge)
write("RESEARCH_INDEX.tsv",[("LR40","LR40/SOURCES.md","Eight complete primary PDFs (148 pages)","Immutable local cache frames, held-FD exact routing, aligned reclamation and shadow retention","4 native datasets, 3 bridge families, verified cleanup, 864 replay cells","PROMISING")])
(dest/"IDEAS.md").write_bytes(old("IDEAS.md")+b"""
### LR40-IDEA-01: Separate the data path, cache budget, and policy
Packing authentic frame bytes saved about three-quarters of wide host allocations and preserved a full warm native plan. This does not implement persistent recency or a conservative peak-write budget. Compare a real mixed loose/packed layout against the MA63 pooled reader/writer before changing defaults.

### LR40-IDEA-02: Charge physical holes only with a bound view of live ownership
Native-order masked holes saved 5.39 MB in one ladder shadow lane; isolated small survivors still pinned disproportionately many pages. A sparse host allocation needs a checked live map and its own physical accounting. The current max(logical, allocated) plan-cache price intentionally obscures most hole relief.

### LR40-IDEA-03: Measure miss cost before choosing a segment eviction rule
Recent-member LRU can preserve a very large sparse group's phase-specific members and give up many smaller keys. Whole-segment FIFO and per-key rewrite trade hit counts, payload worth, cleaning allocation and write work rather than determining one universal answer.
""")
