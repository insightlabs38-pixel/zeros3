from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
x='func (s *Store) Verify(deep bool) (VerifyResult, error) {'
assert s.count(x)==1
p0=s.index(x);p1=s.index('\nfunc ',p0+len(x))
fn=s[p0:p1]
for line,phase in [('s.verifyPacksProven(deep, &res, rr.remotePacks)',0),('s.agVerify(&res)',1),('s.verifyWholeObjects(&rr, &res)',2),('s.verifyRepresentationsDeep(rr, &res)',3),('s.verifyBodiesDeep(rr, &res)',4)]:
 assert fn.count(line)==1
 hook=f'if ma2459Mark != nil {{ ma2459Mark({phase}) }}'
 if phase==0: fn=fn.replace(line,hook+'\n\t'+line)
 else: fn=fn.replace(line,line+'\n\t'+hook)
p.write_text(s[:p0]+'var ma2459Mark func(int)\n\n'+fn+s[p1:])
