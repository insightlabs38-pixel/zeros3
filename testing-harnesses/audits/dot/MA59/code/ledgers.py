import csv
import hashlib
import subprocess
import sys
from pathlib import Path
out,repo,parent=sys.argv[1:]
out=Path(out)
root="testing-harnesses/audits/dot/"
pin="a87a40f288f58495b4ec8049522ff31cd2fb4d43"
def old(name):
    return subprocess.check_output(["git","-C",repo,"show",parent+":"+root+name]).rstrip(b"\n")+b"\n"
def add(name,rows):
    (out/name).write_bytes(old(name)+"".join("\t".join(map(str,row))+"\n" for row in rows).encode())
with (out/"MA59/raw/admissions.tsv").open() as f:
    records=list(csv.DictReader(f,delimiter="\t"))
add("FINDINGS.tsv",[(f"MA59-{r['id']}",pin,r["symbols"],r["mechanism"],r["severity"],r["class"],r["contract"],r["effect"],r["scope"],f"MA59/raw/{r['evidence']}",r["confidence"],r["status"],r["next"]) for r in records])
def patchrec(r):
    p=f"MA59/patches/{r['patch']}.patch"
    return f"MA59-{r['id']}",pin,p,hashlib.sha256((out/p).read_bytes()).hexdigest(),r["symbols"],"MA59/REPRODUCE.md",r["status"],r["next"]
add("PATCH_INDEX.tsv",[patchrec(r) for r in records if r["patch"]])
fp=(out/"MA59/raw/scope.sha256").read_text().split()[0]
add("COVERAGE.tsv",[("MA59",pin,"zeros3.go",91193,92272,"rgGraph.generate .. windowedOpts",fp,"REVIEWED","MA59-001..MA59-008",pin)])
(out/"IDEAS.md").write_bytes(old("IDEAS.md")+b"""
### MA59-IDEA-01: Keep repeated single-anchor builds within the existing budget
Phase attribution found 384/864, 448/1008, and 510/1150 repeated single-index builds, but 0/277, 26/276, and 3/352 repeated ordered multi-base builds. Track the exact single-base trace through lookup, admission, eviction, and live reference release. Compare observed LRU with an offline byte-constrained upper bound and deterministic bounded admission before implementing. Origin MA59; confidence high on counts, unproven gain. Continue in LR38.

### MA59-IDEA-02: Make compiled candidate analysis obey paced budgets
Opt-in compilation ignored a one-byte work budget and ran 30 prepared candidates. Treat repetition and persistence as part of any real fix: simply spending at the inner loop would starve candidates in bounded runs when compiled results cannot be resumed. First model exact restartable grouped entries or explicitly restrict the budget contract and test steady progress. No change to existing CLI semantics proposed in this unit.

### MA59-IDEA-03: Profile immutable window anchor reuse independently of GC
Windowed index reuse can retain a bounded table without keeping decoded data, but streamed reuse must not substitute for proof that source reads are sound. Try exact reuse only after complete verified materialization on repeat-heavy native histories. Reject any skip of required byte verification or a shift from short-lived allocation to unacceptable peak RSS.
""")
