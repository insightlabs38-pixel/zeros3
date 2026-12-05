import hashlib,subprocess,sys
from pathlib import Path
stage,repo,parent = sys.argv[1:]
stage=Path(stage)
root="testing-harnesses/audits/dot/"
pin="a87a40f288f58495b4ec8049522ff31cd2fb4d43"
def old(name):
    return subprocess.check_output(["git","-C",repo,"show",parent+":"+root+name]).rstrip(b"\n")+b"\n"
def append(name,rows):
    (stage/name).write_bytes(old(name)+"".join("\t".join(map(str,r))+"\n" for r in rows).encode())
append("FINDINGS.tsv",[
    ("MA62-001",pin,"rgGraph.solve; snapshotSel; restoreSel; searchB7; searchGroups","Partition-local typed selection snapshots","LOW","allocation","restore in original part order; exact incumbent semantics","isolated 8192 local 269.3 to 0.871 MB; independent oracle stack global 1346 to 3.95 MB","synthetic/4 real fixtures","MA62/raw/scope-pairs.tsv","high","PATCH_READY","reapply to live tip with explicit MA61 dependency resolution"),
    ("MA62-002",pin,"rgEval.state","Correct classification of required CDC pin","LOW","report correctness","nonlive modeled holder or outside dependent with req=1","native one undercount restored; charged 4096 metadata and record set unchanged","actual scoped CDC alternate and modeled nonlive control","MA62/raw/native-exact.txt","high","PATCH_READY","verify report expectations on live tip"),
    ("MA62-003",pin,"rgEval.state; readStats","Avoid duplicate feature tally for reporting","LOW","CPU","existing price/read counters only; maintain float order","native effect varies by family; scratch alone usually neutral","prepared native reporting only","MA62/raw/native-timing-pairs.tsv","high exactness; mixed latency","PROTOTYPE_ONLY","qualify touch-dense production reports"),
    ("MA62-004",pin,"rgGraph.partSig","Bound warm signature scratch by partition and capacity","LOW","allocation","existing sequential solve owner; exactly same keys","512 warm synthetic 290 to 2.33 kB; real cache lifecycle exact","derived cache/large route unchanged; no native timing claim","MA62/raw/signature-gated-pairs.tsv","high","PROTOTYPE_ONLY","measure end-to-end cache-warm solver"),
])
records=[
  ("001","scope-lazy","partition-local; no format change","PATCH_READY","live-tip integration"),
  ("001","scope","non-lazy experimental comparison","PROTOTYPE_ONLY","less selective snapshot creation"),
  ("001","scope-oracle-composed","scope plus MA61 oracle compact dependency","DEPENDENCY_EXPERIMENT","apply verified live equivalents independently"),
  ("002","report-pins","diagnostic only, no persistence change","PATCH_READY","live-tip integration"),
  ("001+002","selected","scoped search plus diagnostic correction","PATCH_READY","live-tip integration"),
  ("003","report-features","isolated duplicate tally removal","PROTOTYPE_ONLY","matched native breadth"),
  ("003","report-scratch","isolated touch reuse","NEGATIVE_WITH_EVIDENCE","neutral small probes"),
  ("003","report-both","feature/touch kernel comparison","PROTOTYPE_ONLY","no broad gain"),
  ("004","signature","initial ungated-case scratch prototype","PROTOTYPE_ONLY","large partition variability"),
  ("004","signature-gated","small and medium signature scratch","PROTOTYPE_ONLY","native throughput and live integration"),
]
append("PATCH_INDEX.tsv",[
    ("MA62-"+i,pin,"MA62/patches/"+p+".patch",hashlib.sha256((stage/"MA62"/"patches"/(p+".patch")).read_bytes()).hexdigest(),s,"MA62/REPRODUCE.md",status,next)
    for i,p,s,status,next in records
])
checksum=(stage/"MA62/raw/scope.sha256").read_text().split()[0]
append("COVERAGE.tsv",[("MA62",pin,"zeros3.go",93018,93686,"OptimizeState .. rgGraph.multiIn",checksum,"REVIEWED","MA62-001..MA62-004",pin)])
(stage/"IDEAS.md").write_bytes(old("IDEAS.md")+b"""
### MA62-IDEA-01: Eliminate graph-wide copies on each independent hot path
The scope snapshot improvement is separate from MA61's oracle clone. Composing both gave the strongest allocation reduction on many-partition cases. Retain the original per-node transitions and report objective; do not presume an optimization in one path cures all quadratic copying.

### MA62-IDEA-02: Do not conflate report counts and authority state
A CDC-selected payload can require a pin at req=1. The modeled accounting of required roots and outside dependents is the proof source, not merely the number of currently modeled users. Audit adjacent report counts against the evaluator before using them for investigation estimates.

### MA62-IDEA-03: Reuse small cache signature buffers, not unbounded history
At 512 nodes per part, bounded scratch materially reduces temporary encoding allocations. Variability on very wide parts argues for preserving their old path while measuring actual warm optimizer gains. Analyze top-level planner memo I/O separately in MA63.
""")
