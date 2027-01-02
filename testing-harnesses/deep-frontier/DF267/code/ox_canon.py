import sys,time,hashlib,pyoxigraph as ox
t=time.time(); f=ox.RdfFormat.N_QUADS if sys.argv[1].endswith('nq') else ox.RdfFormat.N_TRIPLES
d=ox.Dataset(ox.parse(open(sys.argv[1],'rb'),format=f)); a=time.time()-t
d.canonicalize(ox.CanonicalizationAlgorithm.RDFC_1_0); b=time.time()-t
import io
L=sorted(ox.serialize(d,format=ox.RdfFormat.N_QUADS).splitlines(True))
print(len(L),hashlib.sha256(b''.join(L)).hexdigest(),'load %.1f canon %.1f'%(a,b))
