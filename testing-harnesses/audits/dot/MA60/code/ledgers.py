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
with (out/"MA60/raw/admissions.tsv").open() as f:
    rows=list(csv.DictReader(f,delimiter="\t"))
add("FINDINGS.tsv",[(f"MA60-{r['id']}",pin,r["symbols"],r["mechanism"],"medium" if r["id"] in ("004","005") else "low",r["class"],"Pinned engine; see individual exactness and lane preconditions",r["effect"],"Matched synthetic and native evidence, separate interpretation",f"MA60/raw/{r['evidence']}","high" if r["id"] not in ("006","007") else "medium",r["status"],r["next"]) for r in rows])
def patch(r):
    p=f"MA60/patches/{r['patch']}.patch"
    return f"MA60-{r['id']}",pin,p,hashlib.sha256((out/p).read_bytes()).hexdigest(),r["symbols"],"MA60/REPRODUCE.md",r["status"],r["next"]
add("PATCH_INDEX.tsv",[patch(r) for r in rows if r["patch"]])
fp=(out/"MA60/raw/scope.sha256").read_text().split()[0]
add("COVERAGE.tsv",[("MA60",pin,"zeros3.go",92273,92694,"repOpts .. rgEval.jointMoves",fp,"REVIEWED","MA60-001..MA60-008",pin)])
(out/"IDEAS.md").write_bytes(old("IDEAS.md")+b"""
### MA60-IDEA-01: Budget full work without cutting joint cohorts mid-transaction
The native one-unit cap issued nine selection transitions; a shared-group case with nominal cap 32,768 explored 67,616. A strict local/joint prototype can reserve rollback safely, but missed the entire shared component gain in the same example. Future hard-cap work must define what budget is advertised, share a counter across other search phases, and compare quality at equal actual work. Do not reinterpret the current option silently.

### MA60-IDEA-02: Generalize safe group pricing only under a distinct contract
The optimizer's negative float sentinel lost valid structural options once group prices crossed the conversion range. The selected independent fix uses explicit option enumeration instead. Migration remains price-gated and its independent extreme-threshold validation remains a separate question. A future policy should bound user thresholds and write progress together with result provenance rather than rely on signed conversions.

### MA60-IDEA-03: Count unique shared groups before formatting
Exact decimal formatting avoids boxing/allocation on each key. If identical holder sequences are still common enough to dominate future traces, add a verified collision-resolving sequence dedup stage before formatting unique keys. Do not reorder first-improving groups.
""")
