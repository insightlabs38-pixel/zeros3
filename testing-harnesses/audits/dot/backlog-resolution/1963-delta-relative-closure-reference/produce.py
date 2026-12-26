import pathlib,json,hashlib,struct
import pyarrow as pa,pyarrow.parquet as pq
from deltalake import DeltaTable,write_deltalake,__version__
root=pathlib.Path(__file__).parent/"data";root.mkdir(exist_ok=True)
src=pathlib.Path("/tmp/zs-resume/studies/1936/data")
def table(name,part,start,limit=None):
 t=pq.read_table(src/(name+".parquet"))
 if limit is not None:t=t.slice(0,limit)
 return t.append_column("row_id",pa.array(range(start,start+len(t)),type=pa.int64())).append_column("part",pa.array([part]*len(t),type=pa.string()))
def digest(t):
 h=hashlib.sha256();rows=sorted(zip(t["row_id"].to_pylist(),t["line"].to_pylist(),t["size"].to_pylist(),t["part"].to_pylist(),strict=True))
 for i,v,z,p in rows:
  pb=p.encode();h.update(struct.pack("<qii",i,z,len(v)));h.update(v);h.update(struct.pack("<i",len(pb)));h.update(pb)
 return h.hexdigest()
a=table("actual-major-old","alpha space",0)
b=table("actual-near-old","unicode-β",20000)
c=table("stable-edit-old","percent%slash/",30000)
n=table("actual-major-new","alpha space",50000)
receipts=[]
def capture(p):
 t=DeltaTable(str(p));v=t.version();a=t.to_pyarrow_table(engine="datafusion")
 receipts.append({"table":p.name,"version":v,"rows":len(a),"digest":digest(a),"file_uris":t.file_uris()})
 return t
def produce(name,config):
 p=root/name
 opts={"partition_by":["part"],"configuration":config}
 write_deltalake(str(p),a,mode="error",**opts);capture(p)
 write_deltalake(str(p),b,mode="append");capture(p).create_checkpoint()
 write_deltalake(str(p),c,mode="append");capture(p)
 t=DeltaTable(str(p));t.delete("row_id >= 20000 and row_id < 20513");capture(p).create_checkpoint()
 write_deltalake(str(p),n,mode="overwrite",predicate="part = 'alpha space'");capture(p).create_checkpoint()
 return p
if __name__=="__main__":
 cases={}
 for name,config in [
  ("classic",{"delta.enableChangeDataFeed":"true","delta.checkpointInterval":"2"}),
  ("v2",{"delta.checkpointPolicy":"v2","delta.checkpointInterval":"2"}),
  ("dv",{"delta.enableDeletionVectors":"true","delta.checkpointInterval":"2"})
 ]:
  try:
   p=produce(name,config);cases[name]={"complete":True}
  except Exception as e:
   if name=="classic":raise
   cases[name]={"complete":False,"error":type(e).__name__+": "+str(e)}
   print(name,cases[name])
 files=[]
 for p in sorted(root.rglob("*")):
  if p.is_file():
   b=p.read_bytes();files.append({"path":str(p.relative_to(root)),"bytes":len(b),"sha256":hashlib.sha256(b).hexdigest()})
 (root/"producer-receipts.json").write_text(json.dumps({"version":__version__,"cases":cases,"snapshots":receipts,"files":files},indent=2)+"\n")
 print(__version__,cases,[(r["table"],r["version"],r["rows"]) for r in receipts])
