import pathlib,json,hashlib,struct,shutil
import pyarrow as pa,pyarrow.parquet as pq
from hudi import HudiTable,HudiReadOptions,__version__
root=pathlib.Path(__file__).parent/"data";root.mkdir(exist_ok=True)
source=pathlib.Path("/tmp/zs-resume/studies/1936/data")
def rows(name,start,count,part,revision):
 t=pq.read_table(source/(name+".parquet")).slice(0,count)
 return pa.table({"id":pa.array([f"r{i:05d}" for i in range(start,start+len(t))]),"row_id":pa.array(range(start,start+len(t)),type=pa.int64()),"line":t["line"],"size":t["size"],"part":pa.array([part]*len(t)),"revision":pa.array([revision]*len(t),type=pa.int64())})
def digest(rows):
 h=hashlib.sha256()
 for x in sorted(rows,key=lambda r:r["id"]):
  idb=x["id"].encode();p=x["part"].encode();b=x["line"]
  h.update(struct.pack("<I",len(idb)));h.update(idb);h.update(struct.pack("<qii",x["row_id"],x["size"],len(b)));h.update(b);h.update(struct.pack("<I",len(p)));h.update(p);h.update(struct.pack("<q",x["revision"]))
 return h.hexdigest()
fields=["id","row_id","line","size","part","revision"]
def data(t):
 b=t.read(HudiReadOptions().with_projection(fields));return pa.Table.from_batches(b).to_pylist() if b else []
def val(x,key):
 v=getattr(x,key);return v() if callable(v) else v
def capture(name,p,t,index,result,expected):
 actual=data(t);assert len(actual)==len(expected) and digest(actual)==digest(expected.values())
 slices=[]
 for sl in t.get_file_slices():
  base=val(sl,"base_file_relative_path");logs=val(sl,"log_files_relative_paths")
  slices.append({"file_id":val(sl,"file_id"),"partition":val(sl,"partition_path"),"base":base,"logs":logs,"creation":val(sl,"creation_instant_time")})
 active={x for s in slices for x in ([s["base"]] if s["base"] else [])+s["logs"]}
 allfiles={str(f.relative_to(p)) for f in p.rglob("*") if f.is_file()}
 assert active.issubset(allfiles),(active-allfiles)
 metadata={x for x in allfiles if x.startswith(".hoodie/") or pathlib.PurePosixPath(x).name.startswith(".hoodie_partition_metadata")}
 selected=active|metadata
 dst=root/"captures"/name/str(index)
 receipts=[]
 for rel in sorted(selected):
  f=p/rel;q=dst/rel;q.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(f,q)
  a=f.read_bytes();b=q.read_bytes();assert a==b
  receipts.append({"path":rel,"bytes":len(a),"sha256":hashlib.sha256(a).hexdigest()})
 reread=HudiTable(str(dst));restored=data(reread)
 assert len(restored)==len(actual) and digest(restored)==digest(actual)
 rec={"table":name,"step":index,"requested":result.requested_time,"completion":result.completion_time,"rows":len(actual),"digest":digest(actual),"slices":slices,"selected":receipts,"all_count":len(allfiles),"all_bytes":sum((p/x).stat().st_size for x in allfiles),"selected_bytes":sum(x["bytes"] for x in receipts),"data_files":len(active),"metadata_files":len(metadata)}
 print(name,index,result.requested_time,result.completion_time,len(actual),len(active),sum(len(s["logs"]) for s in slices),rec["selected_bytes"],rec["all_bytes"])
 return rec
if __name__=="__main__":
 allreceipts=[]
 for name,kind,version in [("cow-v9","cow",9),("mor-v9","mor",9),("cow-v8","cow",8)]:
  p=root/name;t=HudiTable.create(str(p),record_key="id",partition_by="part",ordering_fields="revision",table_type=kind,table_version=version,metadata_table_enabled=True,record_index_enabled=True,hive_style_partitioning=True,hudi_options={"hoodie.clean.automatic":"false","hoodie.compact.inline":"false"})
  expected={}
  def apply(tab):
   for x in tab.to_pylist():expected[x["id"]]=x
  a=rows("actual-major-old",0,1800,"alpha space",1);r=t.append(a);apply(a);allreceipts.append(capture(name,p,t,1,r,expected))
  b=rows("actual-near-old",20000,1200,"unicode-β",1);r=t.append(b);apply(b);allreceipts.append(capture(name,p,t,2,r,expected))
  c=rows("actual-near-new",20000,125,"unicode-β",2);r=t.upsert(c);apply(c);allreceipts.append(capture(name,p,t,3,r,expected))
  e=rows("stable-edit-old",30000,301,"pct%literal",1);r=t.append(e);apply(e);allreceipts.append(capture(name,p,t,4,r,expected))
  r=t.delete("row_id < 53")
  expected={k:v for k,v in expected.items() if v["row_id"]>=53};allreceipts.append(capture(name,p,t,5,r,expected))
  if kind=="mor":
   r=t.compact();allreceipts.append(capture(name,p,t,6,r,expected))
  (root/"producer-receipts.json").write_text(json.dumps({"version":__version__,"snapshots":allreceipts},indent=2)+"\n")
 print("actual captured steps",len(allreceipts))
