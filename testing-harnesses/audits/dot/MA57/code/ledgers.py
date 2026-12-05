import csv
import hashlib
import subprocess
import sys
from pathlib import Path

out,repo,parent=sys.argv[1:]
out=Path(out)
root="testing-harnesses/audits/dot/"
pin="a87a40f288f58495b4ec8049522ff31cd2fb4d43"
def old(p):
    return subprocess.check_output(["git","-C",repo,"show",parent+":"+root+p]).rstrip(b"\n")+b"\n"
def add(path,rows):
    (out/path).write_bytes(old(path)+''.join('\t'.join(map(str,x))+'\n' for x in rows).encode())
with (out/"MA57/raw/admissions.tsv").open() as f: rows=list(csv.DictReader(f,delimiter="\t"))
add("FINDINGS.tsv",[(f'MA57-{v["id"]}',pin,v["symbols"],v["mechanism"],v["severity"],v["class"],v["contract"],v["effect"],v["scope"],f'MA57/raw/{v["evidence"]}',v["confidence"],v["status"],v["next"]) for v in rows])
add("PATCH_INDEX.tsv",[(f'MA57-{v["id"]}',pin,path:=f'MA57/patches/{v["patch"]}.patch',hashlib.sha256((out/path).read_bytes()).hexdigest(),v["symbols"],"MA57/REPRODUCE.md",v["status"],v["next"]) for v in rows if v["patch"]])
sha=(out/"MA57/raw/scope.sha256").read_text().split()[0]
add("COVERAGE.tsv",[("MA57",pin,"zeros3.go",89563,90392,"rgCandSet .. rgGraph.readStats",sha,"REVIEWED",f'MA57-{rows[0]["id"]}..{rows[-1]["id"]}',pin)])
(out/"IDEAS.md").write_bytes(old("IDEAS.md")+b"""
### MA57-IDEA-01: Profile actual pack-projection occupancy before using a retained rank bitmap
A rank-indexed active projection preserves physical and rewrite arithmetic and wins dramatically on sparse synthetic native evaluator graphs. Above the sparse cutoff it falls back to the stock scan but still charges transition maintenance and rank/bitmap residency. Capture authenticated large real optimizer cohorts, the active fraction across trials and tail batches, and the end-to-end opportunity before adopting it.
""")
