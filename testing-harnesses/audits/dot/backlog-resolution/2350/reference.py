import argparse,gzip,hashlib,json,math,struct,zlib,time
from pathlib import Path
import numpy as np
P=16384; ROW=788; NPER=20
def digest(x):return hashlib.sha256(x).hexdigest()
def source(p,n,md5):
 b=p.read_bytes()
 if hashlib.md5(b).hexdigest()!=md5:raise ValueError("published image checksum")
 raw=gzip.decompress(b)
 if struct.unpack(">IIII",raw[:16])!=(2051,n,28,28) or len(raw)!=16+n*784:raise ValueError("IDX geometry")
 return np.frombuffer(raw,dtype=np.uint8,offset=16).reshape(n,784),{"gzip_sha256":digest(b),"raw_sha256":digest(raw),"gzip_len":len(b)}
def order(a,idx):
 if len(idx)<=NPER:
  assert len(idx)==NPER
  return [idx]
 sub=a[idx].astype(np.float64)
 dim=int(np.argmax(sub.var(axis=0)))
 ids=idx[np.lexsort((idx,sub[:,dim]))]
 k=NPER*((len(ids)//NPER)//2)
 return order(a,ids[:k])+order(a,ids[k:])
def pack(a,groups):
 pages=[]
 for idx in groups:
  b=b"".join(struct.pack("<I",int(i))+a[i].tobytes() for i in idx)
  assert len(b)==NPER*ROW
  pages.append(b+bytes(P-len(b)))
 return pages
def prove(a,ps,n):
 restored={}
 for p in ps:
  assert len(p)==P and not any(p[NPER*ROW:])
  for j in range(NPER):
   i,=struct.unpack_from("<I",p,j*ROW)
   assert i not in restored and i<n
   restored[i]=p[j*ROW+4:(j+1)*ROW]
 assert len(restored)==n
 out=b"".join(restored[i] for i in range(n))
 assert out==a[:n].tobytes()
 return digest(out)
def chunks(i):return list(i.reshape(-1,NPER))
def best(d,ids,n=10):return ids[np.lexsort((ids,d))[:n]]
def main():
 p=argparse.ArgumentParser();p.add_argument("data",type=Path);p.add_argument("output",type=Path);args=p.parse_args()
 raw,train=source(args.data/"train-images-idx3-ubyte.gz",60000,"8d4fb7e6c68d591d4c3dfef9ec88bf0d")
 query,test=source(args.data/"t10k-images-idx3-ubyte.gz",10000,"bef4ecab320f06d8554ea6380940ec79")
 a=raw[::6].copy(); qs=query[::100].copy(); ids=np.arange(len(a)); first=ids[:9000]; tail=ids[9000:]; baseline=order(a,first); old=pack(a,baseline)
 prove(a,old,len(first)); assert len(a)==10000 and len(qs)==100
 # Independent exhaustive oracle with integer arithmetic. Stored query distance values cached only in the offline reference.
 qdist=[]; oracle=[]
 for q in qs:
  v=np.subtract(a.astype(np.int32),q.astype(np.int32));d=np.einsum("ij,ij->i",v,v,dtype=np.int64);qdist.append(d);oracle.append(best(d,ids))
 result={"source":{"train":train,"test":test},"np":np.__version__,"selected_sha256":digest(a.tobytes()),"query_sha256":digest(qs.tobytes()),"initial":{"pages":len(old),"deflate":sum(len(zlib.compress(b,6)) for b in old)},"arms":{}}
 for name,groups in [("ordered",chunks(ids)),("recluster",order(a,ids)),("append_ordered",baseline+chunks(tail)),("append_clustered",baseline+order(a,tail))]:
  ps=pack(a,groups);g=np.stack(groups);assert len(ps)==500
  restored=prove(a,ps,len(a)); src=a[g]; sums=src.sum(1,dtype=np.int64);lo=src.min(1).astype(np.int64);hi=src.max(1).astype(np.int64)
  # Exact squared centroid ranking with fixed population; integer bounding box lower bound.
  # Directory serialization: uint16 coordinate sums and byte extrema.
  assert sums.max()<=20*255
  cent=sums.astype("<u2").tobytes(); bounds=lo.astype("u1").tobytes()+hi.astype("u1").tobytes()
  assert np.array_equal(np.frombuffer(cent,dtype="<u2").reshape(sums.shape),sums)
  assert np.array_equal(np.frombuffer(bounds[:lo.size],dtype="u1").reshape(lo.shape),lo)
  counts={k:[] for k in (8,16,32)}; boundcounts=[]; boundrec={k:[] for k in counts}; selected_receipts=[]
  for q,d,o in zip(qs,qdist,oracle):
   v=sums-q.astype(np.int64)*NPER
   cd=np.einsum("ij,ij->i",v,v,dtype=np.int64)
   csort=np.lexsort((np.arange(len(g)),cd))
   x=q.astype(np.int64)
   out=np.maximum(np.maximum(lo-x,x-hi),0)
   lb=np.einsum("ij,ij->i",out,out,dtype=np.int64)
   assert np.all(lb<=d[g].min(1))
   bsort=np.lexsort((np.arange(len(g)),lb))
   def hits(ii):return len(set(best(d[ii],ii)).intersection(o))
   for k in counts:
    counts[k].append(hits(g[csort[:k]].ravel()))
    boundrec[k].append(hits(g[bsort[:k]].ravel()))
   visited=[]
   for page in bsort:
    if len(visited)>=10:
     vi=np.array(visited);top=best(d[vi],vi);kth=int(d[top[-1]])
     if lb[page]>kth:break
    visited.extend(g[page])
   vi=np.array(visited);assert np.array_equal(best(d[vi],vi),o)
   boundcounts.append(len(visited)//NPER)
   selected_receipts.append([int(x) for x in o])
  def summary(c):return {str(k):{"mean_recall":sum(v)/(10*len(v)),"min_recall":min(v)/10,"exact_queries":v.count(10),"logical_read_bytes":k*P*len(v)} for k,v in c.items()}
  old_hashes={digest(b) for b in old}; reused=sum(digest(b) in old_hashes for b in ps)
  result["arms"][name]={"page_count":len(ps),"page_bytes":len(ps)*P,"full_restore_sha256":restored,"page_sha256":[digest(b) for b in ps],"deflate_bytes":sum(len(zlib.compress(b,6)) for b in ps),"centroid_directory":len(cent),"centroid_deflate":len(zlib.compress(cent,6)),"bounds_directory":len(bounds),"bounds_deflate":len(zlib.compress(bounds,6)),"exact_reused_pages":reused,"new_page_bytes":(len(ps)-reused)*P,"exact_oracle_sha256":digest(json.dumps(selected_receipts,separators=(",",":")).encode()),"centroid":summary(counts),"bounds":summary(boundrec),"exact_bounds_pages":{"mean":sum(boundcounts)/len(boundcounts),"min":min(boundcounts),"max":max(boundcounts)}}
 args.output.write_text(json.dumps(result,indent=2)+"\n")
if __name__=="__main__":main()
