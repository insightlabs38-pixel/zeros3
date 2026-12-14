from pathlib import Path
import sys
target,old,new,out=map(Path,sys.argv[1:])
a,b,c=[p.read_text()for p in (target,old,new)]
q="func (s *Store) queryChunkRootMembership("
m="// readVerifiedManifestRows"
i,j=a.index(q),a.index(m,a.index(q))
assert a[i:j]==b[b.index(q):b.index(m,b.index(q))]
k=c.index(q)
l=c.index(m,k)
assert q in c[k:l] and "reachabilityRootCounter" in c[k:l] and "ma2996" not in c[k:l]
Path(out).write_text(a[:i]+c[k:l]+a[j:])
