from pathlib import Path
from hashlib import sha256
import subprocess, sys
out,repo,parent=sys.argv[1:];out=Path(out)
root='testing-harnesses/audits/dot/'
pin='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
def append(file, rows):
    old=subprocess.check_output(['git','-C',repo,'show',parent+':'+root+file])
    (out/file).write_bytes(old.rstrip(b'\n')+b'\n'+''.join('\t'.join(x)+'\n' for x in rows).encode())
subject="authMigrator.candidates"
rows=[
  ("001","binary","Exact history-only pruning with unit bonus and newer-index ties","allocates less on very long histories but regresses dense 512/1,024 histories","PROTOTYPE","Keep as ablation; qualify only after score-density guard.","summary.tsv"),
  ("002","bound","Prevent any eligible-tail scan once k known candidates strictly exceed one","65,536 with ineligible tail: about 0.76 to 0.037 ms vs binary-only, local method","PROTOTYPE","Keep isolated threshold evidence; does not cure dense crossover alone.","summary.tsv"),
  ("003","merge","Ordered merge for dense score memberships","Restores neither dense allocation nor dense timing at 512 or 1,024; more temporary bytes","NO_BENEFIT","Do not replace binary lookup for these shapes.","summary.tsv"),
  ("004","density-composed-df39","Use a density guard before exact history-only pruning","Keeps original scoring in dense 512/1,024; large allocation reduction with identical native plans","PATCH_READY","Try long naturally retained histories on an independent host before promoting; composed patch also includes MA48 reference.","recheck.tsv"),
  ("005","tracked","Monitor ordered appends to avoid validating the full history per query","Optional append-path state trades away validation scans; append cost unqualified","PROTOTYPE","Do not add bookkeeping to the selected patch without full append-lifecycle value.","recheck.tsv"),
]
findings=[];patches=[]
for j,m,method,effect,status,nxt,e in rows:
    ident='LR33-'+j
    findings.append((ident,pin,subject,method,"LOW","resource","exact additive scores and descending index tie order",effect,"native planner plus isolated complete-score shape controls",f'LR33/raw/{e}',"strong exactness; one host and workload-sensitive",status,nxt))
    rel=f'LR33/patches/{m}.patch'
    note=nxt if m=="density-composed-df39" else "Applies after exact MA48 reference. " + nxt
    patches.append((ident,pin,rel,sha256((out/rel).read_bytes()).hexdigest(),subject,"LR33/REPRODUCE.md",status,note))
append('FINDINGS.tsv',findings)
append('PATCH_INDEX.tsv',patches)
append('RESEARCH_INDEX.tsv',[('LR33','LR33/SOURCES.md','Five full primary PDFs, 74 pages and browser exports; two 2026 preprints','Exact score upper bounds and sorted history; reject dense ordered merge; benchmark crossover','native version-history planner with real snapshot and similarity publication; unchanged ordered plan receipts','EFFECTIVE in long-history planner ranking; density guard qualified; no format change')])
old=subprocess.check_output(['git','-C',repo,'show',parent+':'+root+'IDEAS.md'])
with (out/'IDEAS.md').open('wb') as f:
    f.write(old.rstrip(b'\n')+b'\n')
    f.write(b"""
### LR33-IDEA-01: Classify long-tail candidate work by live version depth
A perfect score-one bound does not help if the native query must scan a long suffix of ineligible bases and has fewer than k proven higher-score positions. Test a cheap eligibility summary only if production history profiles actually show this shape, with windowed and whole-object limits plus depth and scoped-index invariants. Do not add a persisted field for an unconfirmed bottleneck.

### LR33-IDEA-02: Port append-validated monotonicity only if planning profiles pay
Checking all entries costs time when history has tens of thousands of candidates and almost none score. The optional tracked patch witnesses each append and preserves deliberate corruption-shaped in-memory test fallback; benchmark whole planner construction and realistic multi-key retention before adopting the extra bit and hot append check.
""")
