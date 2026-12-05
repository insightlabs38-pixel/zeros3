from pathlib import Path
import hashlib,subprocess,sys
out,repo,parent=sys.argv[1:];out=Path(out)
root='testing-harnesses/audits/dot/'
pin='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
def prev(f):
    return subprocess.check_output(['git','-C',repo,'show',parent+':'+root+f]).rstrip(b'\n')+b'\n'
def add(f,rows):
    (out/f).write_bytes(prev(f)+''.join('\t'.join(map(str,x))+'\n' for x in rows).encode())
rows=[
 ("001","Store.AuthorityRevertAll;authVisitRetireOrder","Visit occupied depths over already sorted verified SHA inventory","65,536 mixed ordered bodies: 10.23 to 0 MB/op, 56.4 to 10.5 ms isolated","order-summary.tsv","PATCH_READY","stream","Keep root-enumeration and materialization barrier unchanged; pricing IO not included"),
 ("002","Store.AuthorityRevertAll","Try stable per-depth bucket storage","65,536 mixed bodies: 3.8 ms with 2.10 MB order scratch versus 10.5 ms/zero for the stream","order-summary.tsv","PROTOTYPE","bucket","Not selected for memory-first bounded maintenance"),
 ("003","Store.materializeCDC","Reuse a chunk buffer after synchronous CAS staging","authentic local CDC reconstruction 10.23 to 6.56 MB/op; physical contents/format unchanged","native-summary.tsv","PATCH_READY","reuse","The staged-file metadata, not the input slice, crosses the async flush"),
 ("004","Store.authorityStorage","Use already-binary digests for pin/delta statistics","grouped actual metrics 428,776 to 406,584 B/op, 3,020 to 2,584 allocations; no consistent CPU win","native-summary.tsv","PATCH_READY","typed","Keep checked representation path and all physical location accounting"),
 ("005","Store.authorityRebase;Store.authRebaseCountRefs","Typed exact owner counts and bounded reuse of per-body dedup state","512 records × 24 source-derived references: 2.60 MB to 92.94 KB; actual scored/reopened rebase decisions unchanged","census-summary.tsv","PATCH_READY","rebase","Only the census is timed; no native rebase speed or storage gain claim"),
 ("006","AuthorityRevertAll/materializeCDC/authorityStorage/authorityRebase","Qualify all exact independent updates as a composition","authentic and synthetic grouped/loose lifecycle, physical receipts, native order and rebase checks","receipts-selected.txt","PATCH_READY","selected","Retarget and independently profile durable/fsync-heavy runs before deployment"),
]
add('FINDINGS.tsv',[(f'MA50-{i}',pin,s,method,"LOW","resource","complete verified maintenance/root and manifest data",eff,"scoped authority maintenance",f"MA50/raw/{e}","exact receipts and single-host resource evidence",status,nxt)for i,s,method,eff,e,status,m,nxt in rows])
add('PATCH_INDEX.tsv',[(f'MA50-{i}',pin,path:=f'MA50/patches/{m}.patch',hashlib.sha256((out/path).read_bytes()).hexdigest(),s,"MA50/REPRODUCE.md",status,nxt)for i,s,method,eff,e,status,m,nxt in rows])
add('COVERAGE.tsv',[('MA50',pin,'zeros3.go',84953,85708,'authPinFor .. AuthTransferMode and transfer boundary',(out/'MA50/raw/scope.sha256').read_text().split()[0],'REVIEWED','MA50-001..006',pin)])
(out/'IDEAS.md').write_bytes(prev('IDEAS.md')+b"""
### MA50-IDEA-01: Preserve exactly the old-pin single-owner predicate without an unbounded census
The localized rebase candidate ultimately asks for exactly one verified body owner per candidate component, not exact counts for all unrelated digests. A two-phase projected digest set and saturating 0/1/many cells may reduce retained state if projection is selective. Preserve complete graph, scope, per-body dedup and full checked representation closure even without any eligible pin. Test actual plan or refusal identity and mutation boundaries before proposing an engine change.

### MA50-IDEA-02: Choose depth enumeration by tested budgets, not universal CPU claims
Stable depth buckets use fewer lookups at scale but materially increase scratch over streaming. Compare heavy real namespaces with propagation costs included before considering automatic dispatch, and preserve explicit ascending SHA tie order and first failed-retirement position.
""")
