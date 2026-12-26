import json,pathlib,sys,math,hashlib,ast,collections
from fractions import Fraction
import numpy as np,zarr
d=pathlib.Path(sys.argv[1])
# Import only the exact tested facts function from the immutable first receipt,
# without rerunning the producer or its global initialization.
src=(d/"zarr_facts.py").read_text();tree=ast.parse(src)
f=next(x for x in tree.body if isinstance(x,ast.FunctionDef) and x.name=="facts")
exec(compile(ast.Module(body=[f],type_ignores=[]),"facts-source","exec"))
rows=[]
for name in ("t5-zstd-base","t5-shard-edit","bert-gzip-big","llama-raw"):
 p=d/"data"/name;a=np.asarray(zarr.open_array(str(p))[:]);chunks=[a[i:i+256] for i in range(0,len(a),256)];fs=[facts(x) for x in chunks]
 assert all(x[2]==0 and x[3]==0 for x in fs)
 norms=sorted(x[4] for x in fs)
 def integer_value_squared(v):
  q=Fraction(*float(v).as_integer_ratio())**2
  z=q*(1<<298);assert z.denominator==1;return z.numerator
 bounds=[max(integer_value_squared(x[0]),integer_value_squared(x[1]))*x[5] for x in fs]
 for k in (0.5,0.9,0.99):
  t=norms[min(len(norms)-1,int(k*len(norms)))]
  true=sum(x[4]>=t for x in fs);coarse=sum(b>=t for b in bounds)
  assert all(x[4]<=b for x,b in zip(fs,bounds))
  np_ref=[float(np.linalg.norm(x.astype("float64"))**2) for x in chunks]
  ft=float(Fraction(t,1<<298))
  for x,n in zip(fs,np_ref):
   if abs(n-ft)>max(1e-12,abs(ft)*1e-12):assert (x[4]>=t)==(n>=ft)
  rows.append(dict(name=name,kind="chunk_norm_squared",quantile=k,groups=len(fs),exact=true,coarse_maxabs=coarse))
 for q in (.99,.999,.9999):
  th=float(np.quantile(a,q))
  exact=sum(bool(np.any(x>=th)) for x in chunks)
  keep=sum(f[1]>=th for f in fs)
  assert exact==keep
  rows.append(dict(name=name,kind="element_ge",quantile=q,groups=len(fs),exact=exact,range_keep=keep))
 print(name,rows[-6:],flush=True)
(d/"query_holdout.json").write_text(json.dumps({"facts_source_sha256":hashlib.sha256(src.encode()).hexdigest(),"rows":rows},indent=2)+"\n")
