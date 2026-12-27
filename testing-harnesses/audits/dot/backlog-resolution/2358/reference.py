import argparse,hashlib,io,json,struct,tarfile,zlib
from pathlib import Path
import numpy as np
import scipy,scipy.io
SOURCES={"bcsstk14":("c991b4801adde149520d18969cf57dc2ed4c1ded7b147f6631f6c9edb2ec84ba",1806,1806,63454),"ca-GrQc":("ded7c817aa5deb5d1f19a6b49fada0376be2f136d40cc62d77b8eb4a63c31fc7",5242,5242,28980),"Maragal_2":("eea4e237f62b038f40d96124d989f2f46e7b3baa50ce9454f0f387f06b6a8860",555,350,4357)}
DT=np.dtype([("r","<u4"),("c","<u4"),("v","<u8")])
def sha(b):return hashlib.sha256(b).hexdigest()
def canonical(a):return np.sort(a,order=("r","c","v"))
def digest(a):return sha(canonical(a).tobytes())
def source(root,name,s):
 b=(root/(name+".tar.gz")).read_bytes()
 if sha(b)!=s[0]:raise ValueError("source identity")
 with tarfile.open(fileobj=io.BytesIO(b),mode="r:gz") as t:
  f=t.extractfile(name+"/"+name+".mtx");assert f is not None
  raw=f.read()
 coo=scipy.io.mmread(io.BytesIO(raw)).tocoo()
 assert coo.shape==(s[1],s[2]) and coo.nnz==s[3]
 a=np.empty(coo.nnz,DT);a["r"]=coo.row;a["c"]=coo.col;a["v"]=np.ascontiguousarray(coo.data,dtype="<f8").view("<u8")
 a=canonical(a)
 if np.any((a["r"][1:]==a["r"][:-1])&(a["c"][1:]==a["c"][:-1])):raise ValueError("duplicate coordinate requires separate semantics")
 return a,{"archive_sha256":sha(b),"archive_bytes":len(b),"matrix_market_sha256":sha(raw),"matrix_market_bytes":len(raw),"header":raw.splitlines()[0].decode(),"shape":list(coo.shape),"nnz":len(a),"semantic_sha256":digest(a),"explicit_zero":int(np.count_nonzero(a["v"].view("<f8")==0))}
def morton(a):
 r=a["r"].astype(np.uint64);c=a["c"].astype(np.uint64);z=np.zeros(len(a),np.uint64)
 for k in range(32):z|=((r>>k)&1)<<(2*k+1);z|=((c>>k)&1)<<(2*k)
 return np.argsort(z,kind="stable")
def payload(a):return a["r"].tobytes()+a["c"].tobytes()+a["v"].tobytes()
def unpack(b,n):
 assert len(b)==16*n
 a=np.empty(n,DT);a["r"]=np.frombuffer(b,"<u4",n,0);a["c"]=np.frombuffer(b,"<u4",n,n*4);a["v"]=np.frombuffer(b,"<u8",n,n*8);return a
def selection(a,q):
 r0,r1,c0,c1=q
 return a[(a["r"]>=r0)&(a["r"]<r1)&(a["c"]>=c0)&(a["c"]<c1)]
def geom(b,q):
 r0,r1,c0,c1=q
 return b[0]<r1 and b[1]>=r0 and b[2]<c1 and b[3]>=c0
def generate(a,order,capacity,ncols):
 groups=[]
 for off in range(0,len(a),capacity):
  p=a[order[off:off+capacity]]
  b=payload(p);z=zlib.compress(b,6);box=(int(p["r"].min()),int(p["r"].max()),int(p["c"].min()),int(p["c"].max()))
  assert np.array_equal(unpack(zlib.decompress(z),len(p)),p)
  groups.append((box,len(p),sha(b),z))
 # exact MBR serialized with actual object-byte offset/length and digest.
 d=bytearray();off=0;posts=[[] for _ in range(ncols)]
 for n,(box,count,h,z) in enumerate(groups):
  d.extend(struct.pack("<5I2Q",*box,count,off,len(z)));d.extend(bytes.fromhex(h));off+=len(z)
  for col in np.unique(a[order[n*capacity:(n+1)*capacity]]["c"]):posts[int(col)].append(n)
 ptr=[0];flat=[]
 for p in posts:flat.extend(p);ptr.append(len(flat))
 inv=np.array(ptr,dtype="<u4").tobytes()+np.array(flat,dtype="<u4").tobytes()
 # Reopen the serialized compressed directories independently before querying.
 rd=zlib.decompress(zlib.compress(bytes(d),6));ri=zlib.decompress(zlib.compress(inv,6))
 assert len(rd)==len(groups)*68
 for i,(box,count,h,z) in enumerate(groups):
  rec=rd[68*i:68*(i+1)];geom=struct.unpack("<5I2Q",rec[:36])
  assert geom[:4]==box and geom[4]==count and geom[5]==sum(len(g[3]) for g in groups[:i]) and geom[6]==len(z) and rec[36:].hex()==h
 pointers=np.frombuffer(ri,dtype="<u4",count=ncols+1);rows=np.frombuffer(ri,dtype="<u4",offset=4*(ncols+1))
 assert pointers[0]==0 and pointers[-1]==len(rows) and np.all(pointers[1:]>=pointers[:-1])
 restored=[rows[pointers[i]:pointers[i+1]].tolist() for i in range(ncols)]
 assert restored==posts
 return groups,rd,ri,restored
def main():
 p=argparse.ArgumentParser();p.add_argument("data",type=Path);p.add_argument("output",type=Path);args=p.parse_args()
 out={"scipy":scipy.__version__,"numpy":np.__version__,"matrices":{}}
 for name,s in SOURCES.items():
  a,meta=source(args.data,name,s);nr,nc=s[1:3];rng=np.random.default_rng(2358)
  qs=[]
  for label,hr,hc in [("row",1,nc),("col",nr,1),("row8",min(8,nr),nc),("col8",nr,min(8,nc)),("rect16",min(16,nr),min(16,nc)),("rect128",min(128,nr),min(128,nc)),("full",nr,nc)]:
   for _ in range(1 if label=="full" else 32):
    r=int(rng.integers(0,nr-hr+1));c=int(rng.integers(0,nc-hc+1));q=(r,r+hr,c,c+hc);v=selection(a,q);qs.append((label,q,len(v),digest(v)))
  layouts=[]
  for cap in (128,1024):
   arms={}
   for order in ("row","col","morton"):
    idx=np.arange(len(a)) if order=="row" else np.lexsort((a["r"],a["c"])) if order=="col" else morton(a)
    groups,d,inv,posts=generate(a,idx,cap,nc)
    allcells=np.concatenate([unpack(zlib.decompress(z),n) for _,n,_,z in groups]);assert digest(allcells)==meta["semantic_sha256"]
    variants=[("row","mbr")] if order=="row" else [(order,"mbr")]
    if order=="row":variants.append(("row+inverted","postings"))
    for arm,how in variants:
     result=[]
     for label,q,n,h in qs:
      cand=[i for i,g in enumerate(groups) if geom(g[0],q)]
      if how=="postings":
       wanted={i for c in range(q[2],q[3]) for i in posts[c]};cand=[i for i in cand if i in wanted]
      acc=[];wire=decoded=0
      for i in cand:
       box,k,hp,z=groups[i];b=zlib.decompress(z)
       assert sha(b)==hp
       acc.append(selection(unpack(b,k),q));wire+=len(z);decoded+=len(b)
      v=np.concatenate(acc) if acc else np.empty(0,DT)
      assert len(v)==n and digest(v)==h
      result.append({"q":label,"bounds":q,"rows":n,"semantic_sha256":h,"pages":len(cand),"payload_bytes":wire,"decoded_bytes":decoded})
     md=len(zlib.compress(d,6));secondary=len(zlib.compress(inv,6)) if how=="postings" else 0
     arms[arm]={"pages":len(groups),"compressed_payload":sum(len(g[3]) for g in groups),"mbr_raw":len(d),"mbr_compressed":md,"secondary_raw":len(inv) if how=="postings" else 0,"secondary_compressed":secondary,"total_storage":sum(len(g[3]) for g in groups)+md+secondary,"query":result}
   # Explicit second copy chooses cheaper exact payload bytes and accounts both compressed physical sources/directory costs.
   a1,a2=arms["row"],arms["col"];best=[min([x,y],key=lambda z:(z["payload_bytes"],z["pages"])) for x,y in zip(a1["query"],a2["query"])]
   arms["dual"]={"total_storage":a1["total_storage"]+a2["total_storage"],"query":best}
   layouts.append({"capacity":cap,"arms":arms})
  out["matrices"][name]={"source":meta,"layouts":layouts}
 args.output.write_text(json.dumps(out,separators=(",",":"))+"\n")
if __name__=="__main__":main()
