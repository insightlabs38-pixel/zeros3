import argparse,sys,importlib.util,heapq,json,hashlib,pathlib
import numpy as np
p=argparse.ArgumentParser();p.add_argument("reference",type=pathlib.Path);p.add_argument("sift",type=pathlib.Path);p.add_argument("fashion",type=pathlib.Path);p.add_argument("out",type=pathlib.Path);a=p.parse_args();a.out.mkdir(exist_ok=True,parents=True)
# Import author's local reference functions without re-running the full offline analysis.
sys.argv=["reference",str(a.sift),str(a.fashion),str(a.out/"unused")]
spec=importlib.util.spec_from_file_location("ref2434",a.reference);r=importlib.util.module_from_spec(spec);spec.loader.exec_module(r)
base,queries,layouts=r.source_fashion();sha=lambda b:hashlib.sha256(b).hexdigest()
qidx=list(range(0,len(queries),8));queries=queries[qidx];src=base.astype(np.uint8);ids=np.arange(len(base));doc={"SourceSHA":sha(src.tobytes()),"QuerySHA":sha(queries.astype(np.uint8).tobytes()),"QueryIdx":qidx,"Layouts":[]}
(a.out/"queries.bin").write_bytes(queries.astype(np.uint8).tobytes())
for name,groups in layouts.items():
 full=r.summary(base,queries,groups,r.partitions(base,"full","fashion"));coarse=r.haar(base,queries,groups,"fashion",2)
 fr=full[4];cr=coarse[4];F=b"".join(fr);C=b"".join(cr)
 (a.out/(name+".fine")).write_bytes(F);(a.out/(name+".coarse")).write_bytes(C)
 pages=(a.fashion/"tree-fixtures"/(name+".bin")).read_bytes()
 out={"Name":name,"DataSHA":sha(pages),"FineSHA":sha(F),"CoarseSHA":sha(C),"FineRow":len(fr[0]),"CoarseRow":len(cr[0]),"FineRows":[sha(x)for x in fr],"Pages":[sha(pages[i:i+r.P])for i in range(0,len(pages),r.P)],"Queries":[]}
 for qi,q in enumerate(queries):
  v=base-q;d=np.einsum("ij,ij->i",v,v,dtype=np.int64);oracle=ids[np.lexsort((ids,d))[:10]]
  bounds=[]
  for j,y in enumerate([full,coarse]):
   lo,hi,Q,sz,_=y;diff=np.maximum(np.maximum(lo-Q[qi],Q[qi]-hi),0)
   lb=(diff*diff).sum(1,dtype=np.int64)
   if j:lb=(lb+sz[0]-1)//sz[0]
   assert all(lb[i]<=d[g].min()for i,g in enumerate(groups));bounds.append(lb)
  schedules=[]
  for lazy in [False,True]:
   h=[(int(v),i,0 if lazy else 1)for i,v in enumerate(bounds[int(lazy)])];heapq.heapify(h);best=[];events=[]
   while h:
    v,i,stage=heapq.heappop(h)
    if len(best)>=10 and v>-best[0][0]:break
    if not stage:
     events.append(-i-1);heapq.heappush(h,(max(v,int(bounds[0][i])),i,1));continue
    events.append(i+1)
    for k in groups[i]:
     key=(-int(d[k]),-int(k))
     if len(best)<10:heapq.heappush(best,key)
     elif key>best[0]:heapq.heapreplace(best,key)
   assert np.array_equal(np.array([-b for a,b in sorted(best,reverse=True)]),oracle)
   schedules.append(events)
  out["Queries"].append({"Truth":[int(i)for i in oracle],"Full":schedules[0],"Lazy":schedules[1]})
 doc["Layouts"].append(out)
(a.out/"manifest.json").write_text(json.dumps(doc,sort_keys=True,separators=(",",":"))+"\n")
