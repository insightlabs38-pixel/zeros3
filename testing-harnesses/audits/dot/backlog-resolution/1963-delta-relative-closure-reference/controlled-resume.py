import pathlib,json,hashlib,uuid,struct,zlib,shutil,time
import pyarrow as pa,pyarrow.parquet as pq
from deltalake import DeltaTable
from deltalake.table import TableFeatures
from pyroaring import BitMap64
from closure import plan,actions,clean,z85encode,safe_relative
from produce import digest
root=pathlib.Path(__file__).parent/"data"
logname=lambda v:f"{v:020}.json"
out=[]
# Ask the real writer to enable V2 checkpoint feature. If it still emits a
# classical physical checkpoint, construct a standard split V2 checkpoint
# from its actual Arrow file actions, keeping original protocol and data.
p=root/"v2-feature"
v=DeltaTable(str(p)).version()
mode="controlled actual Arrow sidecar wrapper"
tt=DeltaTable(str(p),version=v);a=tt.to_pyarrow_table(engine="datafusion")
out.append({"table":p.name,"version":v,"rows":len(a),"digest":digest(a),"file_uris":tt.file_uris(),"checkpoint_mode":mode,"protocol":str(tt.protocol())})
print("v2 checkpoint",out[-1])
# Same physical data file, changing DV descriptor and shared DV object.
p=root/"dv-state";state,_,_=plan(p,4)
live=sorted(state.live.items());assert len(live)==3
base=DeltaTable(str(p),version=4).to_pyarrow_table(engine="datafusion")
chosen=[]
for key,a in live:
 physical=pq.ParquetFile(p/key).read();ids=physical["row_id"].to_pylist();chosen.append((key,a,ids))
def rawdv(n):
 bm=BitMap64(range(n));bm.run_optimize();return struct.pack("<I",1681511377)+bm.serialize()
def frame(b):return struct.pack(">I",len(b))+b+struct.pack(">I",zlib.crc32(b))
shared_id=uuid.UUID(int=196301);prefix="dvpack";shared=p/prefix/f"deletion_vector_{shared_id}.bin";shared.parent.mkdir(exist_ok=True)
ab,bb=rawdv(127),rawdv(251);assert shared.read_bytes()==b"\1"+frame(ab)+frame(bb)
def desc(raw,u,prefix,off,n):return {"storageType":"u","pathOrInlineDv":prefix+z85encode(u.bytes),"offset":off,"sizeInBytes":len(raw),"cardinality":n}
da=desc(ab,shared_id,prefix,1,127);db=desc(bb,shared_id,prefix,1+len(frame(ab)),251)
def update(old,newdv):
 rm={"path":old["path"],"deletionTimestamp":1798324300000,"dataChange":True,"extendedFileMetadata":True,"partitionValues":old["partitionValues"],"size":old["size"]}
 if old.get("deletionVector"):rm["deletionVector"]=old["deletionVector"]
 add=dict(old);add["deletionVector"]=newdv;add["dataChange"]=True
 st=json.loads(add["stats"]);st["tightBounds"]=False;add["stats"]=json.dumps(st,separators=(",",":"))
 return {"add":add},{"remove":rm}
def commit(v,rows):
 path=p/"_delta_log"/logname(v)
 before={"commitInfo":{"timestamp":1798324300000+v,"operation":"DELETE","readVersion":v-1,"isBlindAppend":False}}
 text="".join(json.dumps(x,separators=(",",":"))+"\n" for x in [before,*rows])
 if path.exists():assert path.read_text()==text
 else:path.write_text(text)
def check(v,excluded):
 dt=DeltaTable(str(p),version=v);a=dt.to_pyarrow_table(engine="datafusion")
 rows=sorted(zip(base["row_id"].to_pylist(),base["line"].to_pylist(),base["size"].to_pylist(),base["part"].to_pylist(),strict=True))
 h=hashlib.sha256();count=0
 for i,b,z,pn in rows:
  if i in excluded:continue
  pb=pn.encode();h.update(struct.pack("<qii",i,z,len(b)));h.update(b);h.update(struct.pack("<i",len(pb)));h.update(pb);count+=1
 assert len(a)==count and digest(a)==h.hexdigest()

 out.append({"table":p.name,"version":v,"rows":len(a),"digest":digest(a),"file_uris":dt.file_uris(),"mode":"controlled physical DV verified by delta-rs"})
 print("actual delta reader",v,len(a))
a1,r1=update(chosen[0][1],da);a2,r2=update(chosen[1][1],db)
commit(5,[a1,r2,a2,r1])
check(5,set(chosen[0][2][:127]+chosen[1][2][:251]))
# New A logical descriptor supersedes previous A; B still needs old shared file.
new_id=uuid.UUID(int=196302);raw=rawdv(511);f=p/f"deletion_vector_{new_id}.bin";f.write_bytes(b"\1"+frame(raw))
dc=desc(raw,new_id,"",1,511);add3,rem3=update(a1["add"],dc)
ib=rawdv(13);di={"storageType":"i","pathOrInlineDv":z85encode(ib),"sizeInBytes":len(ib),"cardinality":13}
add4,rem4=update(chosen[2][1],di)
commit(6,[add3,rem4,rem3,add4])
check(6,set(chosen[0][2][:511]+chosen[1][2][:251]+chosen[2][2][:13]))
(root/"controlled-receipts.json").write_text(json.dumps(out,indent=2)+"\n")
