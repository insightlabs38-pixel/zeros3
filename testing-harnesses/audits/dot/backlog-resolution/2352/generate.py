import argparse,sys,json,hashlib
from pathlib import Path
import numpy as np
sys.path.insert(0,str(Path(__file__).resolve().parent.parent/"2350"))
from reference import source,order,pack,digest,P,NPER,best
p=argparse.ArgumentParser();p.add_argument("data",type=Path);p.add_argument("out",type=Path);p.add_argument("result",type=Path);args=p.parse_args()
a0,_=source(args.data/"train-images-idx3-ubyte.gz",60000,"8d4fb7e6c68d591d4c3dfef9ec88bf0d")
q0,_=source(args.data/"t10k-images-idx3-ubyte.gz",10000,"bef4ecab320f06d8554ea6380940ec79")
a=a0[::6].copy();q=q0[::400].copy();ids=np.arange(len(a));expected=json.loads(args.result.read_text())
assert digest(a.tobytes())==expected["selected_sha256"] and len(q)==25
args.out.mkdir(exist_ok=True,parents=True)
m={"BaseSHA":digest(a.tobytes()),"QuerySHA":digest(q.tobytes()),"Layouts":[]}
(args.out/"source.bin").write_bytes(a.tobytes());(args.out/"queries.bin").write_bytes(q.tobytes())
base=order(a,ids[:9000]); layouts=[("base",base),("append_clustered",base+order(a,ids[9000:])),("recluster",order(a,ids))]
for name,groups in layouts:
 ps=pack(a,groups);g=np.stack(groups);sums=a[g].sum(1,dtype=np.int64);cent=sums.astype("<u2").tobytes()
 sh=[digest(b) for b in ps]
 if name!="base":assert sh==expected["arms"][name]["page_sha256"]
 (args.out/(name+".bin")).write_bytes(b"".join(ps));(args.out/(name+".cent")).write_bytes(cent)
 l={"Name":name,"PageSHA":sh,"DirectorySHA":digest(cent),"Results":[]}
 for x in q:
  d0=a.astype(np.int32)-x.astype(np.int32);d=np.einsum("ij,ij->i",d0,d0,dtype=np.int64)
  truth=best(d[:len(g)*NPER],ids[:len(g)*NPER])
  r=sums-x.astype(np.int64)*NPER;cd=np.einsum("ij,ij->i",r,r,dtype=np.int64)
  route=np.lexsort((np.arange(len(g)),cd))[:32]
  top={}
  for k in (8,16,32):
   sel=g[route[:k]].ravel();top[str(k)]=[int(i) for i in best(d[sel],sel)]
  l["Results"].append({"Route":[int(x) for x in route],"Top":top,"Truth":[int(x) for x in truth]})
 m["Layouts"].append(l)
(args.out/"manifest.json").write_text(json.dumps(m,separators=(",",":"))+"\n")
print(digest((args.out/"manifest.json").read_bytes()))
