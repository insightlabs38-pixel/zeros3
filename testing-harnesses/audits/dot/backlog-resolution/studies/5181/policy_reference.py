"""Compare genuine byte caps and safe cardinality lower bound, same real fixture."""
import pathlib,sys,json,random,struct,hashlib
s=pathlib.Path(sys.argv[4]).read_text();s=s[:s.index('\nA,B=load_file_proxy()')];ns={};exec(compile(s,'rateless5181','exec'),ns)
A,B=ns['load_file_proxy']()
rng=random.Random(5179);aa=sorted(A);bb=sorted(B-A);rng.shuffle(aa);rng.shuffle(bb)
for label,b in [('actual',B),('large_replace',set(aa[1024:])|set(bb[:min(1024,len(bb))])),('half',set(aa[::2])),('empty',set())]:
 for frac in (.2,.25,.35):
  full=40*len(b)+40;lower=49*abs(len(A)-len(b));skip=lower>int(full*frac)
  results=[]
  if skip:results=[dict(exact_full=True,wire=full,cells=0)]*5
  else:
   for i in range(5):
    k=hashlib.sha256(b'ZeroS3 reference session'+struct.pack('>I',i)).digest();results.append(ns['reconcile'](A,b,k,frac))
  print(json.dumps(dict(case=label,fraction=frac,lower_bound=lower,diff=len(A^b),full=full,skip=skip,results=results)),flush=True)
