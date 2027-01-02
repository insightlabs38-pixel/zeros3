import gzip,hashlib,sys
from pathlib import Path
import pyoxigraph as ox
src,dest=map(Path,sys.argv[1:]);h=hashlib.sha256();n=m=0
with gzip.open(src,'rb') as f,dest.open('wb') as o:
 for q in ox.parse(f,format=ox.RdfFormat.TURTLE,rename_blank_nodes=False):
  n+=1
  if (n-1)%32:continue
  b=(f'{q.subject} {q.predicate} {q.object} .\n').encode();o.write(b);h.update(b);m+=1
print('producer',ox.__version__,'sourceRows',n,'selected',m,'bytes',dest.stat().st_size,'sha256',h.hexdigest())
assert ox.__version__=='0.5.14' and n==3786784 and m==(n+31)//32
