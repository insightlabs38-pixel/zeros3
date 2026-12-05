import hashlib,subprocess,sys
from pathlib import Path
out,repo,parent=sys.argv[1:];out=Path(out)
root='testing-harnesses/audits/dot/'
pin='a87a40f288f58495b4ec8049522ff31cd2fb4d43'
def old(f):
    return subprocess.check_output(['git','-C',repo,'show',parent+':'+root+f]).rstrip(b'\n')+b'\n'
def add(f,rows):
    (out/f).write_bytes(old(f)+''.join('\t'.join(map(str,x))+'\n' for x in rows).encode())
rows=[
 ("001","discoverAuthorityRepair;repairTypedDamage","Bounded binary membership for Pin/Delta damage checks","20.19 MB to 19.59 KB isolated late-hit list; alias-heavy actual scan 36.70 to 36.69 MB","summary.tsv","discover","PATCH_READY","Canonical lower true keys only; do not claim manifest-scan savings."),
 ("002","Store.proveRepairClosure","Typed membership/physical reads with complete existing proof","native combined proof exact; not separately credited in the aggregate signed allocation","qualify.txt","prove","PROTOTYPE","Retarget independently to characterize native allocation magnitude."),
 ("003","Store.repairScopedAuthorityCandidate","Use one private buffer for verified exact signed response slices","5.9 MB physical repair 21.14 to 15.60 MB loose; 21.10 to 15.55 MB grouped","summary.tsv","stream","PATCH_READY","No changed response/accounting checks and no buffer aliasing beyond CAS staging."),
 ("004","Scoped authority discovery and recovery","Qualify independent exact stream and component edits together","normal in-process signed recovery, normalized discovery, exact reopen and race/build checks","native-combined-1.receipt","combined","PATCH_READY","Change allocation only, not protocol, trust, fixture physical assumptions, or on-disk bytes."),
]
add('FINDINGS.tsv',[(f'MA52-{i}',pin,s,method,'LOW','resource','verified scratch authority repair and stable scoped damage query',eff,'actual native signed recovery and exact graph scoped experiments',f'MA52/raw/{e}','exact combined proof and separate allocation controls',st,nxt)for i,s,method,eff,e,m,st,nxt in rows])
add('PATCH_INDEX.tsv',[(f'MA52-{i}',pin,path:=f'MA52/patches/{m}.patch',hashlib.sha256((out/path).read_bytes()).hexdigest(),s,'MA52/REPRODUCE.md',st,nxt)for i,s,method,eff,e,m,st,nxt in rows])
add('COVERAGE.tsv',[('MA52',pin,'zeros3.go',86203,86885,'recoverAuthorityFromPeer .. repairObjectsFromPeer',(out/'MA52/raw/scope.sha256').read_text().split()[0],'REVIEWED','MA52-001..004',pin)])
(out/'IDEAS.md').write_bytes(old('IDEAS.md')+b"""
### MA52-IDEA-01: Keep borrowed scratch out of lazy representation byte paths
A linear scoped repair callback drains one exact response into synchronous CAS staging. Lazy representation recovery sources can retain payload slices beyond the call, so that ownership proof does not transfer. Quantify independent memory lifetimes before considering reusable storage there.

### MA52-IDEA-02: Match discovery optimization to distinct body count, not alias count
The 8,192-alias trial visits only four committed body records after memoization; its heap is driven by manifest enumeration. Measure a naturally wider verified authority graph before attributing cache benefits to per-record membership speed.
""")
