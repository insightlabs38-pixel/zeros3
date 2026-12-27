import argparse,hashlib,io,json,tarfile,sys,zlib
from pathlib import Path
import numpy as np
import importlib.util
spec=importlib.util.spec_from_file_location("sparse_sequence2360",Path(__file__).resolve().parent.parent/"2360"/"reference.py")
ref=importlib.util.module_from_spec(spec);spec.loader.exec_module(ref)
PIN,coo,canonical,pack,unpack,sha,crcpack=ref.PIN,ref.coo,ref.canonical,ref.pack,ref.unpack,ref.sha,ref.crcpack
def epochs(records,period):
 u=np.array([],dtype=np.uint64);seen=set();previous=np.array([],dtype=np.uint64);out=[]
 for vi,(k,s,v) in enumerate(records):
  fresh=np.array(sorted(set(map(int,k))-seen),dtype=np.uint64);seen.update(map(int,fresh))
  u=np.concatenate((u,fresh))
  if period and vi>0 and vi%period==0:u=np.sort(u)
  out.append((u.copy(),fresh,vi==0 or bool(period and vi%period==0)))
 return out
def main():
 ap=argparse.ArgumentParser();ap.add_argument("archive",type=Path);ap.add_argument("prior",type=Path);ap.add_argument("out",type=Path);args=ap.parse_args()
 raw=args.archive.read_bytes();assert sha(raw)==PIN;prior=json.loads(args.prior.read_text())
 rec=[];source=prior["source"]["versions"]
 with tarfile.open(fileobj=io.BytesIO(raw)) as t:
  official,_,_=coo(t,"extr1b_S");official=np.sort(official)
  for i in range(1,45):
   k,v,ah=coo(t,f"extr1b_A_{i:02d}");z,_,zh=coo(t,f"extr1b_Zeros_{i:02d}")
   k=np.concatenate((k,z));s=np.concatenate((np.full(len(v),2,dtype="u1"),np.full(len(z),1,dtype="u1")));v=np.concatenate((v,np.zeros(len(z),dtype="<u8")))
   assert sha(canonical(k,s,v).tobytes())==source[i-1]["semantic_sha256"]
   rec.append((k,s,v))
 rng=np.random.default_rng(2369);qs=[]
 for vi,(k,s,v) in enumerate(rec):
  # Two actual active-derived queries and deterministic random row/rectangle.
  z=int(k[np.flatnonzero(s==1)[0]]);r,c=divmod(z,2836);qs.append((vi,(r,r+1,c,c+1)))
  z=int(k[len(k)//2]);r,c=divmod(z,2836);qs.append((vi,(r,r+1,0,2836)))
  r=int(rng.integers(0,2800));c=int(rng.integers(0,2800));qs.append((vi,(r,r+32,c,c+32)))
 def select(k,s,v,q):
  r0,r1,c0,c1=q;rr=k//2836;cc=k%2836;t=(rr>=r0)&(rr<r1)&(cc>=c0)&(cc<c1)&(s!=0);return canonical(k[t],s[t],v[t])
 schedules={"online":epochs(rec,0),"epoch8":epochs(rec,8),"epoch16":epochs(rec,16),"offline":[(official,official if i==0 else np.array([],dtype=np.uint64),i==0) for i in range(len(rec))]}
 out={"archive_sha256":PIN,"layouts":[]}
 for cap in (128,512,1024):
  arms={}
  for name,plan in schedules.items():
   allpages={};allcoord={};versions=[];directory=[];prev=[];queries=[];drefs=0
   for vi,((k,s,v),(u,fresh,reset)) in enumerate(zip(rec,plan)):
    if name!="offline":assert set(map(int,u))==set(map(int,np.concatenate([x[0] for x in rec[:vi+1]])))
    positions={int(key):i for i,key in enumerate(u)}
    ix=np.array([positions[int(key)] for key in k]);ss=np.zeros(len(u),dtype="u1");vv=np.zeros(len(u),dtype="<u8");ss[ix]=s;vv[ix]=v
    assert sha(canonical(u[ss!=0],ss[ss!=0],vv[ss!=0]).tobytes())==source[vi]["semantic_sha256"]
    zcoord=crcpack((u if reset else fresh).astype("<u8").tobytes()) if reset or len(fresh) else None
    if reset:directory=[]
    if zcoord is not None:
     assert np.array_equal(np.frombuffer(zlib.decompress(zcoord),"<u8"),u if reset else fresh)
     allcoord[sha(zcoord)]=len(zcoord);directory.append(zcoord)
    # Reconstruct slot order from actually serialized current immutable directory components.
    restored=np.concatenate([np.frombuffer(zlib.decompress(z),"<u8") for z in directory]);assert np.array_equal(restored,u)
    drefs+=len(directory)*36
    pages=[];pageids=[]
    for j in range(0,len(u),cap):
     b=pack(ss[j:j+cap],vv[j:j+cap]);z=crcpack(b);x,y=unpack(zlib.decompress(z),len(ss[j:j+cap]))
     assert np.array_equal(x,ss[j:j+cap]) and np.array_equal(y,vv[j:j+cap])
     pid=sha(z);allpages[pid]=len(z);pageids.append(pid);pages.append(z)
    change=sum(j>=len(prev) or prev[j]!=pid for j,pid in enumerate(pageids))+max(0,len(prev)-len(pageids));prev=pageids
    versions.append({"version":vi+1,"known_slots":len(u),"new_slots":len(fresh),"pages":len(pages),"changed_pages":change,"value_wire":sum(map(len,pages)),"cold_directory_bytes":sum(map(len,directory))})
    for version,q in qs:
     if version!=vi:continue
     rr=u//2836;cc=u%2836;r0,r1,c0,c1=q;keep=(rr>=r0)&(rr<r1)&(cc>=c0)&(cc<c1);ids=np.unique(np.flatnonzero(keep)//cap)
     x=np.zeros(len(u),dtype="u1");y=np.zeros(len(u),dtype="<u8")
     for j in ids:
      p=int(j)*cap;xx,yy=unpack(zlib.decompress(pages[j]),len(x[p:p+cap]));x[p:p+len(xx)]=xx;y[p:p+len(yy)]=yy
     got,want=select(u,x,y,q),select(k,s,v,q);assert np.array_equal(got,want)
     queries.append({"version":vi+1,"bounds":q,"entries":len(got),"sha":sha(got.tobytes()),"pages":len(ids),"value_payload":sum(len(pages[j]) for j in ids),"cold_directory_bytes":sum(map(len,directory))})
   arms[name]={"unique_pages":sum(allpages.values()),"unique_coordinate_segments":sum(allcoord.values()),"coordinate_refs":drefs,"page_refs":sum(v["pages"]*36 for v in versions),"versions":versions,"queries":queries}
  out["layouts"].append({"capacity":cap,"arms":arms})
 args.out.write_text(json.dumps(out,separators=(",",":"))+"\n")
if __name__=="__main__":main()
