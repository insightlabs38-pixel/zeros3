from pathlib import Path, PurePosixPath
from hashlib import sha256
from itertools import combinations
import sys,tarfile
r=Path(sys.argv[1])
mem={}
for f in sorted(r.glob('*.tar.gz')):
 with tarfile.open(f,'r:gz') as a:
  mem[f.name]={}
  for m in a:
   p=PurePosixPath(m.name)
   if not m.isfile() or len(p.parts)<2 or m.size<2048 or m.size>65536 or '..' in p.parts: continue
   b=a.extractfile(m).read()
   assert len(b)==m.size
   mem[f.name]['/'.join(p.parts[1:])]=sha256(b).digest()
for a,b in combinations(mem,2):
 if a.split('-')[0]!=b.split('-')[0]:continue
 x,y=mem[a],mem[b]
 common=x.keys()&y.keys()
 changed=sum(x[k]!=y[k] for k in common)
 print(a,b,len(x),len(y),len(common),changed,sep='\t')
