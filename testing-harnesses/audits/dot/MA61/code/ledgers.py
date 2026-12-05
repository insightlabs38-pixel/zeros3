import csv,hashlib,subprocess,sys
from pathlib import Path
out,repo,parent=sys.argv[1:]
out=Path(out)
root="testing-harnesses/audits/dot/"
pin="a87a40f288f58495b4ec8049522ff31cd2fb4d43"
def old(name):
    return subprocess.check_output(["git","-C",repo,"show",parent+":"+root+name]).rstrip(b"\n")+b"\n"
def add(name,rows):
    (out/name).write_bytes(old(name)+"".join("\t".join(map(str,row))+"\n" for row in rows).encode())
with (out/"MA61/raw/admissions.tsv").open() as f:rows=list(csv.DictReader(f,delimiter="\t"))
add("FINDINGS.tsv",[(f"MA61-{r['id']}",pin,r["symbols"],r["mechanism"],"low",r["class"],"Exact input order, full edge choices and native plan proof",r["effect"],"Generated solver and native scope; caveats in unit README",f"MA61/raw/{r['evidence']}","high",r["status"],r["next"]) for r in rows])
def patch(r):
    p=f"MA61/patches/{r['patch']}.patch"
    return f"MA61-{r['id']}",pin,p,hashlib.sha256((out/p).read_bytes()).hexdigest(),r["symbols"],"MA61/REPRODUCE.md",r["status"],r["next"]
add("PATCH_INDEX.tsv",[patch(r) for r in rows])
fp=(out/"MA61/raw/scope.sha256").read_text().split()[0]
add("COVERAGE.tsv",[("MA61",pin,"zeros3.go",92695,93017,"rgEval.arborescence .. feasibleAll",fp,"REVIEWED","MA61-001..MA61-006",pin)])
(out/"IDEAS.md").write_bytes(old("IDEAS.md")+b"""
### MA61-IDEA-01: Do not replace Edmonds on a synthetic worst case alone
Exact in-place contraction cut dense nested allocation roughly in half, but native contracted parts on this panel had at most four levels and small size. Measure native edge and depth distributions before considering a more complex asymptotic implementation. Retain exact ordered choices, not only equal total weight.

### MA61-IDEA-02: Scope snapshots by their own indexing convention
Reusing a global restore helper with a local selection snapshot changed native results even while contiguous synthetic tests passed. Keep local ordinal and global node identity explicit; scope tests must include sparse IDs and unchanged outside nodes. Generalize cautiously to other callers that may require full arrays.

### MA61-IDEA-03: Preserve finite-weight tie behavior through contractions
Two same-endpoint arcs with different initial weights tied on a measured floating reweight. Initial numeric dominance alone is not an exact-edge-order optimization. A safe duplicate ablation can require equality of the original bitwise cost and preserve the first occurrence; measure its extra bookkeeping before admission.
""")
