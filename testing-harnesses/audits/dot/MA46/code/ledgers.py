from pathlib import Path
import hashlib,subprocess,sys
out,repo,ref=sys.argv[1:];out=Path(out)
pin='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
root='testing-harnesses/audits/dot/'
def existing(f):
    v=subprocess.check_output(['git','-C',repo,'show',ref+':'+root+f])
    return v if v.endswith(b'\n') else v+b'\n'
def add(f,rows):
    (out/f).write_bytes(existing(f)+''.join('\t'.join(map(str,r))+'\n' for r in rows).encode())
findings=[
 ('001','authReachCtx.markPieces;reachabilityScan Stage 3','Use authenticated native binary piece SHA/length when observer is nil','96.12 to 48.08 MB/op at 8,192 synthetic records; native grouped and loose receipts unchanged','screen-binary.csv','PATCH_READY','binary','Do not bypass text observers or alter verified membership'),
 ('002','authReachCtx.mark','Reserve the exact chunkRef slice when text is needed','96.12 to 90.02 MB/op at 8,192 synthetic records; same text, order and lengths','screen-exact.csv','PATCH_READY','exact','Keep identity and CAS validation unchanged'),
 ('003','authReachCtx.mark;authReachCtx.finish','Remove duplicate live/visited and separate depth maps','96.12 to 93.24 MB/op on isolated 8,192 synthetic records','ext-small-state.csv','PATCH_READY','small-state','Fault classification and summary life are unchanged'),
 ('004','Store.verifyBodiesDeep','Reuse one transient output buffer across sequential full proofs','native 32-body proof 20.38 to 12.25 MB/op and exactly 31 fewer allocations; every body remains verified','verify-verify-buf.csv','PATCH_READY','verify-buf','Context, per-body digest and error reporting stay per body'),
 ('005','newAuthReachCtx;authReachCtx.load','Lazy empty context and sized file map','Empty 864 to 576 B/op, 11 to 5 allocations; populated synthetic path sees no effect (adapter seeds the maps)','ext-lazy.csv','PROTOTYPE','lazy','Evidence mostly empty-context kernel; not part of the reference'),
 ('006','authReachCtx.observe;authReachCtx.finish','Exact binary search over existing sorted file digests instead of map+resort','96.12 to 94.81 MB synthetic; covers external binary+sort control; different search cost','ext-sorted.csv','PROTOTYPE','sorted','Prefer separately if measured membership costs benefit actual scans'),
 ('007','authReachCtx.mark','Bounded explicit stack ancestry','exact isolated receipts, no allocation gain, elapsed mixed','ext-ancestry.csv','NO_BENEFIT','ancestry','Do not add a second ancestry path without evidence'),
 ('009','authReachCtx.observePieces;authReachCtx.finish','Combine the sorted authority file view with the binary sink and exact observer sizing','native time improved in one grouped fixture; B/op and exact observers scored separately','native-binary-sorted.csv','PROTOTYPE','binary-sorted','Alternate to the reference; no general latency claim'),
 ('008','authReachCtx;Store.verifyBodiesDeep;reachabilityScan Stage 3','Compose binary sink, exact refs, compact state and deep buffer','96.12 to 45.20 MB/op for synthetic scan without observer independently of separate native proof gain','qualified-extract.log','PATCH_READY','reference','Rerun on active qualified development, including safe live-set maintenance'),
]
add('FINDINGS.tsv',[(f'MA46-{i}',pin,s,m,'LOW','resource','exact live-set / per-body proof',effect,'authority scan and sequential scratch Verify',f'MA46/raw/{ev}','high scoped counters and exactness',st,n) for i,s,m,effect,ev,st,patch,n in findings])
add('PATCH_INDEX.tsv',[(f'MA46-{i}',pin,loc:=f'MA46/patches/{patch}.patch',hashlib.sha256((out/loc).read_bytes()).hexdigest(),s,'MA46/REPRODUCE.md',st,n) for i,s,m,effect,ev,st,patch,n in findings])
add('COVERAGE.tsv',[('MA46',pin,'zeros3.go',82285,82954,'authReachCtx .. chunkPriceMemo and exact Stage 3 dependency',(out/'MA46/raw/scope.sha256').read_text().split()[0],'REVIEWED','MA46-001..009',pin)])
(out/'IDEAS.md').write_bytes(existing('IDEAS.md')+b'\n'+Path('IDEAS-APPEND.md').read_bytes())
