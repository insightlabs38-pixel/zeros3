from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
k="func (s *Store) verifyBodiesDeep(rr reachabilityResult, res *VerifyResult) {"
assert s.count(k)==1
s=s.replace(k,"var ma3261BodyTrace func(*authCtx,*authRecord,*authPiecePool)\n\n"+k)
k="errs[i] = s.verifyBodyIn(ctx, jobs[i].sha, *buf)"
assert s.count(k)==1
s=s.replace(k,k+"\n        if errs[i]==nil && ma3261BodyTrace!=nil {ma3261BodyTrace(ctx,jobs[i].rec,pool)}")
b.write_text(s)
