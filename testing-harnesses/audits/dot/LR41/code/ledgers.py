import hashlib,subprocess,sys
from pathlib import Path
out,repo,parent=sys.argv[1:4]
out=Path(out);root="testing-harnesses/audits/dot/"
pin="a87a40f288f58495b4ec8049522ff31cd2fb4d43"
def old(name):
 return subprocess.check_output(["git","-C",repo,"show",parent+":"+root+name]).rstrip(b"\n")+b"\n"
def add(name,rows):
 (out/name).write_bytes(old(name)+''.join("\t".join(map(str,x))+"\n" for x in rows).encode())
add("RESEARCH_INDEX.tsv",[("LR41","LR41/SOURCES.md","Ten complete primary PDFs, 243 pages; six additions beyond LR38","Final-plan-only fixed-byte index advice; variable-size count and weighted flow; lag fallback; source-union shape check","Native apply profiles, 3 wide decks including binary holdout, bounded outcome and exact bytes","PROMISING resource work; no default speedup")])
add("FINDINGS.tsv",[
 ("LR41-001",pin,"authIdxCache.get; rgGraph.apply","Plan-known bypass and bounded future advice under measured residency","LOW","research","no authority/encoder change; only final apply choices","guarded 48 MiB 213/286/346 vs stock 96 MiB 234/314/375 builds","3 wide native traces, held-out binary, exact records","LR41/raw/native-budget.tsv","high for counts; CPU/latency not uniformly better","PROMISING_NEEDS_VALIDATION","keep independent guarded prototype; requalify on live pin and quiet hardware"),
 ("LR41-002",pin,"authIdxCache.get","Exact small oracle and variable-size flow lower bound","LOW","research","bypass and fixed recorded request order; exact rational fractional arcs","feasible counts 209/273 vs lower ceilings 208/272","520 tiny controls and native sequential tapes, not actual concurrency","LR41/raw/policies.tsv","high for model","HYPOTHESIS","study execution ordering and body-clock budgets separately"),
 ("LR41-003",pin,"rgApplyIndexAdvice.observe","Limit forecast trust under reordered phases","LOW","correctness of research","latency cost stress, not a formal paging guarantee","phase-reversal rotated forecast up to 1.97x stock without lag brake; reproduces valid native work when guarded","200 generated skew traces; guarded native/standalone proof","LR41/raw/stress.tsv","high for tested shapes","PROMISING_NEEDS_VALIDATION","observe false positives with larger bounds and incomplete switches"),
 ("LR41-004",pin,"rgGraph.encodeBlob; dwDcoreBuildIndex","Count exact ordered union reuse and compatible leading table opportunities","LOW","research","same sampling, table shape and virtual offsets","1 repeated union out of 213; 0 compatible leading tables in seed","three wide families and two controls; not a cost claim for redesigned anchor streams","LR41/raw/union-summary.tsv","high for measured tapes","NEGATIVE_WITH_EVIDENCE","only revisit with different union construction or workload"),
 ("LR41-005",pin,"authIdxCache.get","Distinguish index occupancy and rebuild time","LOW","measurement","trace build timers and held-out shape bucket fit; not a production estimator","p50 absolute time-prediction error about 28 percent on binary; fixed-memory counts robust","trained on text and ladder; fanout contains no builds","LR41/raw/cost-fit.tsv","high for failure to get a precise cost proxy","PROTOTYPE_ONLY","derive robust cost estimator only with same applied phase/host"),
])
for rid,p,status,s,gate in [
 ("001","dead","PROTOTYPE_ONLY","only skip entries without future demand and prefer dead resident keys","native CPU gate and separate performance compared with ranked future"),
 ("001","future","PROMISING_NEEDS_VALIDATION","fixed byte resident cache and preplanned horizon with fallback on unknown keys","unguarded phase drift; prefer guarded as porting base"),
 ("003","guarded","PROMISING_NEEDS_VALIDATION","ranked future plus ordinal drift brake under same fixed budget","apply-phase CPU and foreground latency gate; no default promotion")]:
 add("PATCH_INDEX.tsv",[("LR41-"+rid,pin,"LR41/patches/"+p+".patch",hashlib.sha256((out/"LR41"/"patches"/(p+".patch")).read_bytes()).hexdigest(),s,"LR41/REPRODUCE.md",status,gate)])
(out/"IDEAS.md").write_bytes(old("IDEAS.md")+b"""
### LR41-IDEA-01: Reserve useful index residency only where the future is really known
Final apply selection supplied good native advice at 48 MiB; LR38's generation measurements did not. Preserve this phase boundary. Revisit only if paired end-to-end CPU and foreground latency or pressure justify the added lock-path logic.

### LR41-IDEA-02: Separate rolling-anchor reuse from exact union table reuse
The measured sum of ordered combinations almost never repeated, and compatible single-prefix seed tables were absent. A future exact experiment may reuse pure rolling-window fingerprints while still rebuilding the combined probes in the original order. Do not transfer union wins from single-base admission.
""")
