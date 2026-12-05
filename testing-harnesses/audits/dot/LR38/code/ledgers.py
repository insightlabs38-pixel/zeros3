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
with (out/"LR38/raw/admissions.tsv").open() as f:
    rows=list(csv.DictReader(f,delimiter="\t"))
add("FINDINGS.tsv",[(f"LR38-{r['id']}",pin,r["symbols"],r["mechanism"],r["severity"],r["class"],r["contract"],r["effect"],r["scope"],f"LR38/raw/{r['evidence']}",r["confidence"],r["status"],r["next"]) for r in rows])
def patch(r):
    p=f"LR38/patches/{r['patch']}.patch"
    return f"LR38-{r['id']}",pin,p,hashlib.sha256((out/p).read_bytes()).hexdigest(),r["symbols"],"LR38/REPRODUCE.md",r["status"],r["next"]
add("PATCH_INDEX.tsv",[patch(r) for r in rows if r["patch"]])
add("RESEARCH_INDEX.tsv",[("LR38","LR38/SOURCES.md","Seven complete primary PDFs (186 pages) and complete recent backup publisher HTML","Cost-aware and size-aware bounded index caching; fixed-order fractional bound; exact schedule and layout ablations","20 native traces, 200 brute-force bounds, two dense-schedule cohorts, authentic grouped and three generated layout cases",(out/"LR38/raw/verdict.txt").read_text().strip())])
(out/"IDEAS.md").write_bytes(old("IDEAS.md")+b"""
### LR38-IDEA-01: Keep information from phased access, not more eviction metadata
At the native 48 MiB budget, no tested policy beat LRU across the measured 10 serial traces. The optimistic fixed-sequence cost bound left only 4.6--9.5% rebuild work to save. A schedule that changes only when independent verification is done can shift the request sequence instead. Keep exact graphs, verified counts, timing and varying cohorts coupled before proposing another cache policy.

### LR38-IDEA-02: Try safe compact tables on genuinely memory-constrained stores
The complete 24-bit tag and bounded offset fit six bytes. Preserve strict scope and physical end-to-end measurements: cumulative allocation fell on native lanes, but fewer table bytes did not reduce the modeled rebuild count, and some elapsed comparisons regressed. Test where the residency limit is operationally binding and calibrate allocator/RSS rather than assuming byte layout equals RSS. Never truncate a tag or bypass offset verification to improve benchmarks.

### LR38-IDEA-03: Price snapshot lineage separately from cache equivalence
The cross-backup first paper suggests prioritizing earlier exact history candidates before unrelated within-snapshot candidates in some ingestion systems. That mechanism changes candidate sets and can make anchor retention or survivor pricing worse. Test only on a clearly snapshotted native family and actual post-prune storage before assigning it a wider scope; a cache hit alone is insufficient.
""")
