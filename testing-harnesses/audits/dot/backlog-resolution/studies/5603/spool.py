from pathlib import Path
import gzip,hashlib,struct,sys
import pyoxigraph as ox
src=Path(sys.argv[1]);dest=Path(sys.argv[2])
h=hashlib.sha256();total=sample=0;terms=0
def term(x):
 # Exact producer textual term with explicit kind and one dataset scope for bnodes.
 if isinstance(x,ox.NamedNode):return b'I'+str(x).encode()
 if isinstance(x,ox.BlankNode):return b'B' + str(x).encode()
 if isinstance(x,ox.Literal):return b'L'+str(x).encode()
 raise TypeError(x)
with gzip.open(src,'rb') as f,dest.open('wb') as out:
 for q in ox.parse(f,format=ox.RdfFormat.TURTLE,rename_blank_nodes=False):
  total+=1
  if (total-1)%8:continue
  for x in (q.subject,q.predicate,q.object):
   k=term(x);b=struct.pack('>I',len(k))+k;out.write(b);h.update(b);terms+=1
  sample+=1
print('producer',ox.__version__,'total',total,'sample',sample,'terms',terms,'spoolBytes',dest.stat().st_size,'orderedSHA256',h.hexdigest())
