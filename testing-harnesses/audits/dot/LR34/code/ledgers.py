from pathlib import Path
import subprocess,hashlib,sys
out,repo,parent=sys.argv[1:];out=Path(out)
root='testing-harnesses/audits/dot/'
pin='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
def prev(f):
    return subprocess.check_output(['git','-C',repo,'show',parent+':'+root+f]).rstrip(b'\n')+b'\n'
def add(f,rows):
    (out/f).write_bytes(prev(f)+''.join('\t'.join(map(str,x))+'\n' for x in rows).encode())
rows=[
 ("001","authRebaseCountRefs","Saturating 0/1/many in existing integer table","exact state reduction, near baseline bytes with mode-dependent CPU","kernel-summary.tsv","capint","No deletions or persistence."),
 ("002","authRebaseCountRefs","Byte-sized saturated counters","isolated 65,536 sparse 25.18 to 20.99 MB/op; native 517-body reduction about 14 KB/op","native-summary.tsv","saturate","Too small in the tested native planner for a default."),
 ("003","authRebaseProjection;authorityRebase","Bounded projection from candidate non-root pins","kernel 25.18 MB to 37.8 KB on sparse shape; actual wide native 28.279 to 28.190 MB/op","native-summary.tsv","project","Requires selective workload and full validation; no default."),
 ("004","authorityRebase","Standalone typed ownership composition on DF39","thin/wide exact persisted plans and native apply; wide only 0.32% less allocated","wide-applied-project.receipt","project-composed-df39","Audit-only; includes earlier MA50."),
]
add('RESEARCH_INDEX.tsv',[('LR34','LR34/SOURCES.md','Five complete 2026 papers, 89 pages; browser exports and official PDF hashes','Exact snapshot saturation and prepass-projected enumeration, bound/error fallback','native verified rebase and complete representation closures with cloned persisted fixtures','PARTIAL: isolated large savings; native end-to-end allocations barely changed')])
add('FINDINGS.tsv',[(f'LR34-{i}',pin,s,method,'LOW','resource','final verified body snapshot and exact-one owner predicate',effect,'native ownership accounting and local kernel lanes',f'LR34/raw/{e}','exact plan/body receipts and scoped one-host performance','PROTOTYPE',nxt)for i,s,method,effect,e,m,nxt in rows])
add('PATCH_INDEX.tsv',[(f'LR34-{i}',pin,path:=f'LR34/patches/{m}.patch',hashlib.sha256((out/path).read_bytes()).hexdigest(),s,'LR34/REPRODUCE.md','PROTOTYPE',nxt+(" Applies to MA50 reference." if m!="project-composed-df39" else ""))for i,s,method,effect,e,m,nxt in rows])
(out/'IDEAS.md').write_bytes(prev('IDEAS.md')+b"""
### LR34-IDEA-01: Profile exact anchor construction before optimizing census further
Stock and projected native-wide profiles both attributed about 35-36% of sampled process CPU to insertMixed (cumulative). Audit exact anchor creation and possible pass-local reuse with provenance for pinned source bytes, duplicate-base identities, options and a hard memory cap. Warm rebase controls showed little room for projected counts alone. Keep physical plan checks before choosing a patch.

### LR34-IDEA-02: Consider a verified request-local census during the primary walk
A future measured experiment might consume the authoritative reachability walker once instead of repeating metadata reads. This requires retaining complete verified closure, exact per-body ownership, ordered diagnostics and no state across mutation. The optional small projection preserves all checks now; do not turn saturated counts into decrementable GC state.
""")
