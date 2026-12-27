#!/usr/bin/env python3
import pathlib,sys,hashlib,gzip,json,struct,zlib,heapq
import numpy as np
S=pathlib.Path(sys.argv[1]);F=pathlib.Path(sys.argv[2]);O=pathlib.Path(sys.argv[3]);P=16384
def sha(b):return hashlib.sha256(b).hexdigest()
def checkfile(p,expected):b=p.read_bytes();assert sha(b)==expected,p.name;return b
def source_fashion():
 train=checkfile(F/'train-images-idx3-ubyte.gz','3aede38d61863908ad78613f6a32ed271626dd12800ba2636569512369268a84')
 test=checkfile(F/'t10k-images-idx3-ubyte.gz','346e55b948d973a97e58d2351dde16a484bd415d4595297633bb08f03db6a073')
 def unpack(b,n):
  r=gzip.decompress(b);assert struct.unpack('>IIII',r[:16])==(2051,n,28,28)
  return np.frombuffer(r[16:],np.uint8).reshape(n,784)
 a=unpack(train,60000)[::6].copy();q=unpack(test,10000)[::100].copy()
 td=F/'tree-fixtures';m=json.loads(checkfile(td/'manifest.json','296b956f8f96ee21c85c3a11f9b7031e4cf7e4d834fa591ff9341fb1892f6e5e'))
 assert sha(a.tobytes())==m['BaseSHA']
 layouts={}
 for l in m['Layouts']:
  if l['Name']=='base':continue
  b=(td/(l['Name']+'.bin')).read_bytes();ps=[b[i:i+P] for i in range(0,len(b),P)]
  assert [sha(x) for x in ps]==l['PageSHA']
  groups=[]
  for pg in ps:
   ids=[]
   for j in range(20):
    r=pg[j*788:(j+1)*788];i=struct.unpack('<I',r[:4])[0];assert r[4:]==a[i].tobytes();ids.append(i)
   assert not any(pg[20*788:]);groups.append(np.array(ids))
  layouts[l['Name']]=groups
 return a.astype(np.int64),q.astype(np.int64),layouts
def source_sift():
 a0=checkfile(S/'base.bin','14a29b145a50cd62bf2b184d88dc7180604dadbb0208fb183ea0e2bf7654ad72')
 q0=checkfile(S/'queries.bin','f6e0c79fee652f62671ac06621c3846d859c21d1fa823c02ecfb942fed4f233f')
 a=np.frombuffer(a0,'<f4').reshape(-1,128);q=np.frombuffer(q0,'<f4').reshape(-1,128)
 assert np.all(a==a.astype(np.int64)) and np.all(q==q.astype(np.int64)) # actual SIFT values are integer-exact
 m=json.loads(checkfile(S/'manifest.json','c6aa946ded1df6ec8cef4ff17aca55c7155ff0bd7f334508abe5d5535b9de0c7'))
 layouts={}
 for l in m['layouts']:
  b=checkfile(S/(l['name']+'.bin'),l['sha']);ps=[b[i:i+P] for i in range(0,len(b),P)]
  assert [sha(x) for x in ps]==l['page_sha']
  groups=[]
  for pg in ps:
   n=struct.unpack('<I',pg[:4])[0];ids=[]
   for j in range(n):
    row=pg[4+j*516:4+(j+1)*516];i=struct.unpack('<I',row[:4])[0];assert row[4:]==a[i].tobytes();ids.append(i)
   groups.append(np.array(ids))
  layouts[l['name']]=groups
 return a.astype(np.int64),q.astype(np.int64),layouts
def partitions(a,mode,domain):
 D=a.shape[1];K={'coarse':0,'hybrid-small':32 if domain=='sift' else 64,'hybrid-large':64 if domain=='sift' else 256,'full':D}[mode]
 # Source-only ranks, exact variance numerator proportional to true population variance.
 var=(a*a).sum(0,dtype=np.int64)*len(a)-a.sum(0,dtype=np.int64)**2
 take=np.lexsort((np.arange(D),-var))[:K]
 selected=set(map(int,take));groups=[[int(i)] for i in take]
 if domain=='fashion':
  for r in range(0,28,4):
   for c in range(0,28,4):
    g=[i*28+j for i in range(r,r+4) for j in range(c,c+4) if i*28+j not in selected]
    if g:groups.append(g)
 else:
  for i in range(0,D,8):
   g=[j for j in range(i,min(D,i+8)) if j not in selected]
   if g:groups.append(g)
 assert sorted(sum(groups,[]))==list(range(D))
 return groups
def summary(a,qs,pages,groups):
 Y=np.stack([a[:,g].sum(1,dtype=np.int64) for g in groups],axis=1)
 Q=np.stack([qs[:,g].sum(1,dtype=np.int64) for g in groups],axis=1);sizes=np.array([len(g) for g in groups],dtype=np.int64)
 lo=np.stack([Y[g].min(0) for g in pages]);hi=np.stack([Y[g].max(0) for g in pages])
 # Fixed exact wire widths chosen by source geometry; singleton extrema bytes, grouped extrema uint16.
 row=[]
 for i in range(len(pages)):
  b=bytearray()
  for j,k in enumerate(sizes):
   fmt='<BB' if k==1 else '<HH';b+=struct.pack(fmt,int(lo[i,j]),int(hi[i,j]))
  row.append(bytes(b))
 # Independent raw parse of every serialized bound row (not merely array equality).
 for i,b in enumerate(row):
  at=0
  for j,k in enumerate(sizes):
   fmt='<BB' if k==1 else '<HH';v=struct.unpack_from(fmt,b,at);at+=struct.calcsize(fmt);assert v==(lo[i,j],hi[i,j])
  assert at==len(b)
 return lo,hi,Q,sizes,row
def haar(a,qs,pages,domain,count):
 # Disjoint blocks, mutually orthogonal signed integer vectors; no float rounding.
 # Parseval projection lower bound: sum(coeff_diff^2)/block_width <= exact L2.
 D=a.shape[1]
 if domain=="fashion":
  blocks=[[i*28+j for i in range(r,r+4) for j in range(c,c+4)] for r in range(0,28,4) for c in range(0,28,4)]
  W=np.array([[1]*16,[1 if i%4<2 else -1 for i in range(16)],[1 if i//4<2 else -1 for i in range(16)],[1 if (i%4<2)==(i//4<2) else -1 for i in range(16)]],np.int64)[:count]
 else:
  blocks=[list(range(i,i+8)) for i in range(0,D,8)]
  W=np.array([[1 if ((q&i).bit_count()%2)==0 else -1 for i in range(8)] for q in (0,1,2,3)],np.int64)[:count]
 width=len(blocks[0]);assert np.array_equal(W@W.T,width*np.eye(count,dtype=np.int64))
 assert sorted(sum(blocks,[]))==list(range(D))
 Y=np.concatenate([a[:,g]@W.T for g in blocks],axis=1);Q=np.concatenate([qs[:,g]@W.T for g in blocks],axis=1)
 lo=np.stack([Y[g].min(0) for g in pages]);hi=np.stack([Y[g].max(0) for g in pages])
 assert np.max(np.abs(lo))<32768 and np.max(np.abs(hi))<32768
 rows=[np.stack([lo[i],hi[i]],axis=1).astype("<i2").tobytes() for i in range(len(pages))]
 for i,b in enumerate(rows):
  a0=np.frombuffer(b,"<i2").reshape(-1,2);assert np.array_equal(a0[:,0],lo[i]) and np.array_equal(a0[:,1],hi[i])
 return lo,hi,Q,np.full(Q.shape[1],width,dtype=np.int64),rows
def pair_quantized(a,qs,pages,domain,count):
 # Source-only pairing inside actual coordinate neighborhoods. Bounds use exact
 # integer sums/differences and outward 2-unit quantization, independent of pairing taste.
 D=a.shape[1]
 if domain=="fashion":
  blocks=[[i*28+j for i in range(r,r+4) for j in range(c,c+4)] for r in range(0,28,4) for c in range(0,28,4)]
 else:blocks=[list(range(D))]
 pairs=[]
 for block in blocks:
  x=a[:,block].astype(np.float64);x-=x.mean(0);cov=x.T@x
  diag=np.sqrt(np.maximum(np.diag(cov),1));cor=np.abs(cov)/(diag[:,None]*diag[None,:])
  remaining=list(range(len(block)))
  while remaining:
   i,j=max(((i,j) for i in remaining for j in remaining if i<j),key=lambda p:(cor[p],-p[0],-p[1]))
   pairs.append((block[i],block[j]));remaining.remove(i);remaining.remove(j)
 assert sorted(sum([list(x)for x in pairs],[]))==list(range(D))
 yy=[];qq=[];offsets=[]
 for i,j in pairs:
  y=np.stack([a[:,i]+a[:,j],a[:,i]-a[:,j]],axis=1);z=np.stack([qs[:,i]+qs[:,j],qs[:,i]-qs[:,j]],axis=1)
  # One coefficient is an orthogonal projection, two reproduce the full pair norm.
  order=[int(np.argmax(y.var(0)))] if count==1 else [0,1]
  for k in order:yy.append(y[:,k]);qq.append(z[:,k]);offsets.append(0 if k==0 else -255)
 Y=np.stack(yy,axis=1);Q=np.stack(qq,axis=1);offsets=np.array(offsets,dtype=np.int64)
 lo=np.stack([Y[g].min(0) for g in pages]);hi=np.stack([Y[g].max(0) for g in pages])
 a0=(lo-offsets)//2;b0=(hi-offsets+1)//2
 assert a0.min()>=0 and b0.max()<=255
 rows=[np.stack([a0[i],b0[i]],axis=1).astype("u1").tobytes() for i in range(len(pages))]
 lo1=a0*2+offsets;hi1=b0*2+offsets
 assert np.all(lo1<=lo) and np.all(hi1>=hi)
 for i,b in enumerate(rows):
  v=np.frombuffer(b,"u1").reshape(-1,2).astype(np.int64);assert np.array_equal(v[:,0]*2+offsets,lo1[i]) and np.array_equal(v[:,1]*2+offsets,hi1[i])
 return lo1,hi1,Q,np.full(Q.shape[1],2,dtype=np.int64),rows
def search(L,d,groups,oracle):
 order=np.lexsort((np.arange(len(groups)),L));best=[];read=0
 for i in order:
  if len(best)>=10 and L[i]>-best[0][0]:break
  read+=1
  for v in groups[i]:
   key=(-int(d[v]),-int(v))
   if len(best)<10:heapq.heappush(best,key)
   elif key>best[0]:heapq.heapreplace(best,key)
 assert np.array_equal(np.array([-b for a,b in sorted(best,reverse=True)]),oracle)
 return read
def lazy(C,F,d,groups,oracle):
 h=[(int(v),i,0) for i,v in enumerate(C)];heapq.heapify(h);best=[];fine=[];data=0
 while h:
  v,i,stage=heapq.heappop(h)
  if len(best)>=10 and v>-best[0][0]:break
  if not stage:
   fine.append(i);heapq.heappush(h,(max(v,int(F[i])),i,1));continue
  data+=1
  for j in groups[i]:
   k=(-int(d[j]),-int(j))
   if len(best)<10:heapq.heappush(best,k)
   elif k>best[0]:heapq.heapreplace(best,k)
 assert np.array_equal(np.array([-b for a,b in sorted(best,reverse=True)]),oracle)
 return fine,data
def measure(domain,a,q,layouts):
 out={}
 ds=[];oracles=[];ids=np.arange(len(a))
 for v in q:
  diff=a-v;d=np.einsum('ij,ij->i',diff,diff,dtype=np.int64)
  ds.append(d);oracles.append(ids[np.lexsort((ids,d))[:10]])
 for layout,pg in layouts.items():
  assert sorted(int(i) for p in pg for i in p)==list(range(len(a)))
  ss={mode:summary(a,q,pg,partitions(a,mode,domain)) for mode in ('coarse','hybrid-small','hybrid-large','full')}
  ss.update({f"haar{k}":haar(a,q,pg,domain,k) for k in (2,4)})
  ss.update({f"pair{k}":pair_quantized(a,q,pg,domain,k) for k in (1,2)})
  results={}
  for mode,(lo,hi,Q,sz,rows) in ss.items():
   finez=[len(zlib.compress(r,6)) for r in rows]
   rawbytes=sum(map(len,rows));zbytes=len(zlib.compress(b''.join(rows),6))
   reads=[];lbs=[]
   for qi,d in enumerate(ds):
    x=Q[qi];diff=np.maximum(np.maximum(lo-x,x-hi),0)
    l=(((diff*diff).sum(1,dtype=np.int64)+sz[0]-1)//sz[0]) if mode.startswith(("haar","pair")) else ((diff*diff)//sz).sum(1,dtype=np.int64)
    assert all(l[i]<=d[p].min() for i,p in enumerate(pg)),(domain,layout,mode,qi)
    read=search(l,d,pg,oracles[qi]);reads.append(read);lbs.append(l)
   results[mode]={'groups':len(sz),'directory_raw':rawbytes,'directory_deflate':zbytes,'independent_row_deflate':sum(finez),'mean_exact_pages':float(np.mean(reads)),'p95_exact_pages':float(np.quantile(reads,.95)),'mean_cold_raw_bytes':float(rawbytes+P*np.mean(reads)),'mean_warm_data_bytes':float(P*np.mean(reads))}
   ss[mode]=(lbs,rows,finez)
  full,fr,fz=ss['full']
  for mode in ('coarse','hybrid-small','hybrid-large','haar2','haar4','pair1','pair2'):
   lbs,rows,rz=ss[mode];finecounts=[];datacounts=[];physical=[]
   for qi,d in enumerate(ds):
    fine,data=lazy(lbs[qi],full[qi],d,pg,oracles[qi]);finecounts.append(len(fine));datacounts.append(data);physical.append(sum(fz[i] for i in fine))
   rawcoarse=results[mode]['directory_raw'];zcoarse=results[mode]['directory_deflate']
   results[mode+'+lazy-full']={'mean_fine_rows':float(np.mean(finecounts)),'mean_exact_pages':float(np.mean(datacounts)),'mean_cold_raw_bytes':float(rawcoarse+len(fr[0])*np.mean(finecounts)+P*np.mean(datacounts)),'mean_cold_independent_deflate_directory_plus_uncompressed_data':float(zcoarse+np.mean(physical)+P*np.mean(datacounts)),'mean_warm_data_bytes':float(P*np.mean(datacounts))}
  out[layout]=results
 return out
if __name__=="__main__":
 a,q,l=source_fashion();f=measure('fashion',a,q,l);a,q,l=source_sift();s=measure('sift',a,q,l)
 O.write_text(json.dumps({'fashion':f,'sift':s},sort_keys=True,indent=2)+'\n')
 for dom,sets in [('fashion',f),('sift',s)]:
  for layout,v in sets.items():
   for mode,x in v.items():
    print(dom,layout,mode,'pages',round(x['mean_exact_pages'],2),'cold_raw',round(x['mean_cold_raw_bytes']), 'directory',x.get('directory_raw','lazy'), 'fine',round(x.get('mean_fine_rows',0),2))
