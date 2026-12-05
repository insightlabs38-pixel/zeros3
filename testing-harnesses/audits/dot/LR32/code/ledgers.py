from pathlib import Path
import hashlib,subprocess,sys
out,repo,ref=sys.argv[1:];out=Path(out)
root='testing-harnesses/audits/dot/'
pin='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
def existing(f):
    data=subprocess.check_output(['git','-C',repo,'show',ref+':'+root+f])
    return data if data.endswith(b'\n') else data+b'\n'
def add(f,rows):
    (out/f).write_bytes(existing(f)+''.join('\t'.join(map(str,r))+'\n' for r in rows).encode())
data=[
 ('001','native digestTable vs frozen prefix table','Exact compact prefix and diagnostic-order code','retains less but native hash build, lookup and iteration win for tested workloads','probe-summary.csv','NO_BENEFIT','','Do not replace mutable table by default; preserve experiment only'),
 ('002','scratch liveness table','Bounded exact prefix streams and ordered reconstruction','1 MiB explicit row-array/buffer max at uniformly distributed 131,072 records; 5.77 MB read and 11.01 MB written; protected skew refusal','spool-summary.csv','PROTOTYPE','','Rerun only for a demonstrable severe memory limit; no deletion decisions or persistence in this format'),
 ('003','digestTable.put;digestTable.add','Avoid allocating and rehashing on duplicate at load threshold','8,192-key repeated update no longer doubles 16,384 slots; 65,536 boundary 4.19 to 3.15 MB/op','native-summary-defer.csv','PATCH_READY','defer','Retarget and check real full reachability before adoption'),
 ('004','digestTable.grow','Reserve whole dense arrays on a large growth epoch','unique build bytes 13.12 to 5.90 MB/op in combined arm; shortly after boundary retained bytes 3.83 to 6.29 MB','native-summary-both.csv','PROTOTYPE','both','Avoid default if peak/steady memory is the main goal; proof-only reference'),
 ('005','digestTable.grow','Cap dense reserve at 1.5 times the old key count','65,537 keys retain 4.98 MB versus 3.83 MB native; at 65,536 build allocations 13.12 to 14.40 MB','native-capped-exact.log','PROTOTYPE','capped','Consider only if full-retained-capacity cost and allocator costs warrant it'),
 ('006','digestTable.grow','Ablate dense reserve without a miss-only gate','can spend extra growth allocation on duplicate; combined separates the two mechanisms','native-summary-reserve.csv','NO_BENEFIT','reserve','Not recommended separately'),
]
add('FINDINGS.tsv',[(f'LR32-{i}',pin,s,what,'LOW','resource','exact full-SHA liveness and metadata',result,'native table, research liveness and scratch',f'LR32/raw/{ev}','high exact checks; scoped performance',status,next) for i,s,what,result,ev,status,p,next in data])
add('PATCH_INDEX.tsv',[(f'LR32-{i}',pin,path:=f'LR32/patches/{p}.patch',hashlib.sha256((out/path).read_bytes()).hexdigest(),s,'LR32/REPRODUCE.md',st,nxt) for i,s,what,r,ev,st,p,nxt in data if p])
add('RESEARCH_INDEX.tsv',[('LR32','LR32/SOURCES.md','Five primary full PDFs exported, 84 pages; PVLDB 2026, ESA 2026, FAST 2026 and FAST 2027 prepublication','exact prefix partitioning, duplicate/overlap sensitivity and bounded scratch stream; native growth-stop ablation','native digestTable, authenticated CDC digests, 1,001,692 ordered checks, actual ext4 scratch and native maintenance regression','Effective miss-only native patch; wholesale packed/spool replacements not admitted; confined reserve tradeoffs')])
idea="""
### LR32-IDEA-01: Admission only under an explicit scan-memory ceiling
Exact ordered scratch partitions can shrink the explicit active arrays while writing and reading many additional metadata bytes. Do not select the layout because its final memory is small or a paper reports large gains. If a real store cannot retain a normal live table, compare partitioning with adaptive re-splitting, sequential output/join rather than random diagnostic replay, and explicit short/corrupt scratch proof and refusal. Current experiment rejects a concentrated oversized partition before writing. No migration, deletion or crash proof.

### LR32-IDEA-02: Observe real occupancy before dense reserve
Whole-epoch dense capacity reduces size-class churn near full native tables but can be much more expensive just beyond a boundary. Inspect existing reachability events vs unique keys on multiple stores before hint tuning. Preserve full exact hashes and existing ordinal semantics; capacity uncertainty must affect cost only, never result validity.
"""
(out/'IDEAS.md').write_bytes(existing('IDEAS.md')+idea.encode())
