import hashlib, subprocess, sys
from pathlib import Path
out,repo,parent = sys.argv[1:]
out = Path(out)
scope="testing-harnesses/audits/dot/"
pin="a87a40f288f58495b4ec8049522ff31cd2fb4d43"
def old(f):
    return subprocess.check_output(["git","-C",repo,"show",parent+":"+scope+f]).rstrip(b"\n")+b"\n"
def append(f,rows):
    (out/f).write_bytes(old(f)+"".join("\t".join(row)+"\n" for row in rows).encode())
append("FINDINGS.tsv",[
    ("LR39-001",pin,"rgEval.jointMoves; lr39Problem.solve","Exact binary closure for shared component occupancy","LOW","search","fixed one alternate per permanently required holder; integer component prices","MA60 stress same 384 modeled bytes with 32 transitions instead of 67,616; strict cap missed","generated stress and four native option graphs","LR39/raw/native-full.txt","high for lanes","PROTOTYPE_ONLY","no smaller plan than stock global; seek native hard-cap bottleneck"),
    ("LR39-002",pin,"lr39Flow; lr39Link","Compact residual indices and exact arc reservation","LOW","allocation","bounded vertex and residual index span","dense 2048 38.0 to 6.94 MB alloc; sparse 2048 4.87 to 1.24 MB","isolated CLR graph prototype","LR39/raw/variant-summary.tsv","high memory; mixed time","PROTOTYPE_ONLY","no need to promote flow kernel without native wins"),
    ("LR39-003",pin,"lr39ExtractDeck; lr39Apply","Fixed-anchor occupancy and ancestry eligibility","LOW","search","frozen anchors; exact CDC pin terms; unsupported-weight refusal","post-stock 500 to 30 compensated transitions; 209 to 14 feasibility rejections; zero saved","native frozen pure-byte panel","LR39/raw/native-full.txt","high for lanes","NEGATIVE_NATIVE","retain native scope proof and avoid a default"),
])
patch="LR39/patches/residual-compact.patch"
append("PATCH_INDEX.tsv",[("LR39-002",pin,patch,hashlib.sha256((out/patch).read_bytes()).hexdigest(),"isolated LR39 graph prototype, not engine root","LR39/REPRODUCE.md","PROTOTYPE_ONLY","native end-to-end optimizer benefit")])
append("RESEARCH_INDEX.tsv",[("LR39","LR39/SOURCES.md","Eight complete primary PDFs (213 pages)","Restricted exact/max-closure solver, signed gate, native fixed-anchor bridge, compact residual capacity","900 generated signed gates, 256 tie rechecks, four native graphs, stock global comparators","NEGATIVE_WITH_EVIDENCE")])
(out/"IDEAS.md").write_bytes(old("IDEAS.md")+b"""
### LR39-IDEA-01: Search for actual capped shared-component misses
Exact restricted closure rescued a shaped MA60 cap miss. On four native graphs its solutions were worse than full stock global and none improved the stock-global incumbent. Acquisition must locate truly cap-limited shared cohorts before we attempt richer solver integration. One alternate per holder is not equivalent to all program choices.

### LR39-IDEA-02: Keep cost, depth and transition budgets separate
Frozen anchors can depend on mutable targets. The exact byte model is not a dependency-feasibility model. Freezing the new ancestry cut rejections, but some remain due to native constraints. A no-answer after checking an unconstrained optimum against a transition cap is not proof that no feasible budgeted improvement exists.

### LR39-IDEA-03: Pre-size sparse residual arrays
A checked compatibility range and accurate arc counting can save substantially more than changing the cut algorithm. The independent packed/capacity ablations are preserved; require native residency/timing evidence before porting.
""")
