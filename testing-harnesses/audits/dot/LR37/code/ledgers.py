import hashlib
import subprocess
import sys
from pathlib import Path

out, repo, parent = sys.argv[1:]
out = Path(out)
prefix="testing-harnesses/audits/dot/"
pin="a87a40f288f58495b4ec8049522ff31cd2fb4d43"

def prior(file):
    return subprocess.check_output(["git","-C",repo,"show",parent+":"+prefix+file]).rstrip(b"\n")+b"\n"
def add(file, rows):
    (out/file).write_bytes(prior(file)+"".join("\t".join(str(v) for v in r)+"\n" for r in rows).encode())

x=(out/"LR37/raw/close-load-note.txt").read_text().strip()
add("RESEARCH_INDEX.tsv",[
    ("LR37","LR37/SOURCES.md","Six complete official PDFs, 82 pages, plus full 2026 Rabbit publisher article",
     "Exact block decimals/exceptions, byte planes, XOR, dictionary and key prefix controls; complete-frame fallback",
     "11 actual R cache frames; three wide held-out families, old/native format parity and same-format map preallocation",
     "NEGATIVE_WITH_EVIDENCE for general codec; only one of three holdouts passed physical gate; independent preallocation retained")
])
add("FINDINGS.tsv",[
    ("LR37-001",pin,"rgGraph.saveReadTab;rgPlanCache.put","Registered decimal scaling with exact complete-frame admission","LOW","research","Native model cost data lossless, all keys and flags retained","One of three wide holdouts saved a 4 KiB block; 1.39–2.30x encode on those lanes","real native R size and decoder/encoder receipts","LR37/raw/holdout-final-screen.txt","frozen gate, matched pairs, bitwise exact reference","NO_BENEFIT","Do not promote the general codec"),
    ("LR37-002",pin,"rgGraph.readTab;rgPlanCache.put","Native disposable-cache codec interoperability","LOW","storage","Closed/reopened optimizer plans, legacy flags and CRC unchanged","Actual scale variant chose the two suitable checked histories, preserved three plans and their full warm read-cost reuse","three generated real optimizer stores","LR37/raw/native-scale.txt","actual legacy and new marker controls, standalone","PROMISING_NEEDS_VALIDATION","Experimental only; same data shapes outside the frozen gate"),
    ("LR37-003",pin,"rgGraph.readTab","Preallocate legacy lookup map from validated per-row count","LOW","resource","No payload/keys/plan decision or wire changes",x,"real cache-loader path on typed bounded tables; cloned native stores","LR37/raw/load-summary.tsv","paired native map loads, integrated parity and focused qualification","PATCH_READY","Revalidate representative large native cache usage"),
    ("LR37-004",pin,"rgGraph.saveReadTab","Order sensitivity of temporal coding in SHA-keyed rows","LOW","research","Same key-value mapping in both orderings","131072-row control XOR frame grew from 2.31 to 3.61 MB after SHA sorting","independent same data/changed-order control","LR37/raw/order-control.txt","direct exact Go codec probe","NO_BENEFIT","Do not infer temporal locality from telemetry studies"),
])
paths=[("LR37-002","scale","experimental full-frame codec with legacy fallback","PROMISING_NEEDS_VALIDATION","general holdout gate failed"),("LR37-003","prealloc","legacy read-cost table preallocation plus MA56","PATCH_READY","representative large store integration")]
add("PATCH_INDEX.tsv",[(id,pin,f"LR37/patches/df39-{tag}.patch",hashlib.sha256((out/f"LR37/patches/df39-{tag}.patch").read_bytes()).hexdigest(),sc,"LR37/REPRODUCE.md",status,gate) for id,tag,sc,status,gate in paths])
(out/"IDEAS.md").write_bytes(prior("IDEAS.md")+b"""
### LR37-IDEA-01: Exact numeric encoding only after a cheap all-file eligibility signal
For unusually diverse modeled costs, a fixed-frame exact decimal probe is promising, but SHA order loses telemetry adjacency and two compressions cost CPU on no-gain files. Price large real R maps and physical disk pages before another format experiment. Keep the legacy reader allocation improvement independent.
""")
