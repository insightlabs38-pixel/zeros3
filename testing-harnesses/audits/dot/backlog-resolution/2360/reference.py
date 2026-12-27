import argparse,hashlib,io,json,struct,tarfile,zlib
from pathlib import Path
import numpy as np
import scipy,scipy.io
PIN="f8e645f41ada53076a6db80f760d4f40237c310d2cedff19177760141a2cbd19"
def sha(x):return hashlib.sha256(x).hexdigest()
def crcpack(x):return zlib.compress(x,6)
def coo(t,n):
 b=t.extractfile("extr1b/"+n+".mtx").read();a=scipy.io.mmread(io.BytesIO(b)).tocoo();assert a.shape==(2836,2836)
 k=a.row.astype(np.uint64)*2836+a.col.astype(np.uint64)
 assert len(np.unique(k))==len(k)
 return k,np.ascontiguousarray(a.data,dtype="<f8").view("<u8"),sha(b)
def canonical(k,states,v):
 p=np.argsort(k,kind="stable");r=np.empty(len(k),dtype=[("k","<u8"),("s","u1"),("v","<u8")]);r["k"]=k[p];r["s"]=states[p];r["v"]=v[p];return r
def statebits(s):
 b=np.zeros((len(s)+3)//4,dtype="u1")
 for i in range(4):b[:len(s[i::4])]|=s[i::4]<<(2*i)
 return b.tobytes()
def statesfrom(b,n):
 a=np.frombuffer(b,dtype="u1");s=np.empty(n,dtype="u1")
 for i in range(4):s[i::4]=(a[:len(s[i::4])]>>(2*i))&3
 assert np.all(s<=2)
 return s
def pack(s,v):return statebits(s)+v[s==2].astype("<u8").tobytes()
def unpack(b,n):
 m=(n+3)//4;s=statesfrom(b[:m],n)
 v=np.zeros(n,dtype="<u8");v[s==2]=np.frombuffer(b[m:],dtype="<u8")
 assert pack(s,v)==b
 return s,v
def edit(s,v,ns,nv):
 changed=np.where((s!=ns)|((ns==2)&(v!=nv)))[0]
 out=bytearray(struct.pack("<I",len(changed)))
 for i in changed:
  out.extend(struct.pack("<HB",int(i),int(ns[i])))
  if ns[i]==2:out.extend(struct.pack("<Q",int(nv[i])))
 return bytes(out),len(changed)
def apply(b,s,v):
 s=s.copy();v=v.copy();n,=struct.unpack_from("<I",b);off=4;prior=-1
 for _ in range(n):
  i,x=struct.unpack_from("<HB",b,off);off+=3
  assert prior<i<len(s) and x<=2;prior=i;s[i]=x;v[i]=0
  if x==2:v[i],=struct.unpack_from("<Q",b,off);off+=8
 assert off==len(b);return s,v
def main():
 ap=argparse.ArgumentParser();ap.add_argument("archive",type=Path);ap.add_argument("out",type=Path);args=ap.parse_args()
 raw=args.archive.read_bytes();assert sha(raw)==PIN
 with tarfile.open(fileobj=io.BytesIO(raw),mode="r:gz") as t:
  u,_,us=coo(t,"extr1b_S");u=np.sort(u)
  orig,ov,os=coo(t,"extr1b");actual=[];source=[]
  for i in range(1,45):
   k,v,ah=coo(t,f"extr1b_A_{i:02d}");z,zv,zh=coo(t,f"extr1b_Zeros_{i:02d}")
   assert np.all(v.view("<f8")!=0) and np.all(zv.view("<f8")==1) and not np.intersect1d(k,z).size
   idx=np.searchsorted(u,k);zi=np.searchsorted(u,z);assert np.array_equal(u[idx],k) and np.array_equal(u[zi],z)
   s=np.zeros(len(u),dtype="u1");val=np.zeros(len(u),dtype="<u8");s[idx]=2;val[idx]=v;s[zi]=1
   rows=canonical(np.concatenate((k,z)),np.concatenate((np.full(len(k),2,dtype="u1"),np.full(len(z),1,dtype="u1"))),np.concatenate((v,np.zeros(len(z),dtype="<u8"))))
   assert np.array_equal(canonical(u[s!=0],s[s!=0],val[s!=0]),rows)
   actual.append((s,val,rows));source.append({"version":i,"numeric":len(k),"explicit_zero":len(z),"absent":int(np.sum(s==0)),"a_sha256":ah,"zero_pattern_sha256":zh,"semantic_sha256":sha(rows.tobytes())})
  st=np.where(ov.view("<f8")==0,1,2).astype("u1")
  assert np.array_equal(canonical(orig,st,ov),actual[0][2])
  assert np.all(np.any(np.stack([s!=0 for s,v,r in actual]),axis=0))
 coords=struct.pack("<I",len(u))+u.astype("<u8").tobytes();cz=crcpack(coords);assert zlib.decompress(cz)==coords
 rng=np.random.default_rng(2360);qs=[]
 for _ in range(64):
  vi=int(rng.integers(0,len(actual)));r0=int(rng.integers(0,2836));c0=int(rng.integers(0,2836));q=(r0,min(2836,r0+int(rng.choice([1,8,64]))),c0,min(2836,c0+int(rng.choice([1,16,128]))))
  qs.append((vi,q))
 # also actual populated point/row and explicitly zero cells, not only random mostly-empty rectangles.
 for vi,(s,v,r) in enumerate(actual):
  j=int(np.flatnonzero(s==1)[0]);row,col=divmod(int(u[j]),2836);qs.append((vi,(row,row+1,col,col+1)))
  j=int(np.flatnonzero(s==2)[len(np.flatnonzero(s==2))//2]);row,col=divmod(int(u[j]),2836);qs.append((vi,(row,row+1,0,2836)))
 out={"source":{"archive_sha256":PIN,"archive_bytes":len(raw),"original_sha256":os,"official_union_sha256":us,"union_slots":len(u),"coordinate_raw":len(coords),"coordinate_compressed":len(cz),"versions":source},"np":np.__version__,"scipy":scipy.__version__,"layouts":[]}
 for cap in (128,512,1024):
  # All metadata and bytes counted, separate logical before-native estimates.
  npage=(len(u)+cap-1)//cap;stable=[];unshared=0;independent=[];indptr=[];refcost=36
  for s,v,rows in actual:
   a=[]
   for i in range(0,len(u),cap):
    p=pack(s[i:i+cap],v[i:i+cap]);z=crcpack(p);rs,rv=unpack(zlib.decompress(z),len(s[i:i+cap]))
    assert np.array_equal(rs,s[i:i+cap]) and np.array_equal(rv,v[i:i+cap]);a.append(z);unshared+=len(z)
   stable.append(a)
   p=[crcpack(rows[i:i+cap].tobytes()) for i in range(0,len(rows),cap)];independent.append(p)
   # Fixed MBR and page ordinal references for each independent active page.
   indptr.append(len(p)*(refcost+16))
  def dedup(p):return sum(len(z) for z in {sha(x):x for row in p for x in row}.values())
  stats={"capacity":cap,"independent":{"unshared":sum(map(len,[z for v in independent for z in v])),"unique_payload":dedup(independent),"directory_bytes":sum(indptr)},"stable":{"unshared":unshared,"unique_payload":dedup(stable),"directory_bytes":len(actual)*npage*refcost+len(cz)},"versions":[],"delta":{}}
  # Actual query coordinate selection, use stable coordinate catalog and independently select exact rows.
  rr=u//2836;cc=u%2836
  def qrows(vi,q,s,v):
   r0,r1,c0,c1=q;keep=(rr>=r0)&(rr<r1)&(cc>=c0)&(cc<c1)&(s!=0)
   return canonical(u[keep],s[keep],v[keep])
  for vi,(s,v,rows) in enumerate(actual):
   prev=actual[vi-1] if vi else None
   stats["versions"].append({"version":vi+1,"independent_bytes":sum(map(len,independent[vi])),"stable_bytes":sum(map(len,stable[vi])),"unchanged_pages":0 if not vi else sum(x==y for x,y in zip(stable[vi],stable[vi-1])),"changed_slots":len(u) if prev is None else int(np.sum((s!=prev[0])|((s==2)&(v!=prev[1]))))})
  for limit in (4,8,16):
   # policy uses latest previous full or edit, exact bounded chain. Include mode, base version and content ID, length.
   records=[];depth=np.zeros(npage,dtype=int);full=delta=unchanged=0;changed_total=0
   for vi,(s,v,rows) in enumerate(actual):
    outrow=[]
    for pi,i in enumerate(range(0,len(u),cap)):
     ns,nv=s[i:i+cap],v[i:i+cap];z=stable[vi][pi]
     if vi:
      ps,pv=actual[vi-1][0][i:i+cap],actual[vi-1][1][i:i+cap];e,n=edit(ps,pv,ns,nv);changed_total+=n
      ez=crcpack(e);rs,rv=apply(zlib.decompress(ez),ps,pv)
      assert np.array_equal(rs,ns) and np.array_equal(rv,nv)
      if n==0:outrow.append(("reuse",None,vi-1));unchanged+=1;continue
      if depth[pi]<limit-1 and len(ez)<len(z):
       outrow.append(("delta",ez,vi-1));depth[pi]+=1;delta+=1;continue
     outrow.append(("full",z,None));depth[pi]=0;full+=1
    records.append(outrow)
   # query full chain exact and count unique payload objects per query; reuse links have no payload, still relation metadata.
   def page(vi,pi,read):
    mode,z,base=records[vi][pi];n=min(cap,len(u)-cap*pi)
    read["links"]+=1
    if z is not None:read["objects"][sha(z)]=len(z)
    if mode=="full":return unpack(zlib.decompress(z),n),0
    (s,v),dep=page(base,pi,read)
    if mode=="reuse":return (s,v),dep
    return apply(zlib.decompress(z),s,v),dep+1
   # Full reconstruction through the selected actual stored chain for every version.
   full_proofs=[]
   for vi,(os,ov,rows) in enumerate(actual):
    restoreds=[];restoredv=[];read={"links":0,"objects":{}};maxdepth=0
    for pi in range(npage):
     (x,y),d=page(vi,pi,read);restoreds.append(x);restoredv.append(y);maxdepth=max(maxdepth,d)
    ss=np.concatenate(restoreds);vv=np.concatenate(restoredv)
    assert np.array_equal(ss,os) and np.array_equal(vv,ov) and maxdepth<limit
    sem=sha(canonical(u[ss!=0],ss[ss!=0],vv[ss!=0]).tobytes());assert sem==source[vi]["semantic_sha256"]
    full_proofs.append({"version":vi+1,"semantic_sha256":sem,"chain_payload_bytes":sum(read["objects"].values()),"chain_links":read["links"],"max_delta_depth":maxdepth})
   queries=[]
   for vi,q in qs:
    r0,r1,c0,c1=q;sel=(rr>=r0)&(rr<r1)&(cc>=c0)&(cc<c1);pg=np.unique(np.flatnonzero(sel)//cap)
    s=np.zeros(len(u),dtype="u1");v=np.zeros(len(u),dtype="<u8");read={"links":0,"objects":{}};maxdepth=0
    for pi in pg:
     (x,y),d=page(vi,int(pi),read);i=int(pi)*cap;s[i:i+len(x)]=x;v[i:i+len(y)]=y;maxdepth=max(maxdepth,d)
    want=qrows(vi,q,*actual[vi][:2]);got=qrows(vi,q,s,v);assert np.array_equal(want,got) and maxdepth<limit
    queries.append({"version":vi+1,"bounds":q,"semantic_sha256":sha(got.tobytes()),"selected":len(got),"pages":len(pg),"full_stable_bytes":sum(len(stable[vi][int(i)]) for i in pg),"chain_payload_bytes":sum(read["objects"].values()),"chain_links":read["links"],"max_delta_depth":maxdepth})
   payloads=[z for rv in records for mode,z,base in rv if z is not None];unique={sha(z):z for z in payloads}
   # 1 byte mode, 4-byte previous generation or sentinel, 32-byte content ID, 4-byte size.
   stats["delta"][str(limit)]={"unique_payload":sum(map(len,unique.values())),"unshared_payload":sum(map(len,payloads)),"directory_bytes":len(actual)*npage*41+len(cz),"full_pages":full,"delta_pages":delta,"reuses":unchanged,"changed_slots":changed_total,"queries":queries,"full_replay":full_proofs}
  out["layouts"].append(stats)
 args.out.write_text(json.dumps(out,separators=(",",":"))+"\n")
if __name__=="__main__":main()
