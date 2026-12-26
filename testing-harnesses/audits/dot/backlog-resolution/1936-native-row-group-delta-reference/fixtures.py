import pathlib,sys,hashlib,json
import pyarrow as pa,pyarrow.parquet as pq
source=pathlib.Path(sys.argv[1]);d=pathlib.Path(sys.argv[2]);d.mkdir(exist_ok=True,parents=True)
catalog=json.loads((source/"manifest.json").read_text())
for e in catalog["members"]:
 b=(source/e["file"]).read_bytes();assert hashlib.sha256(b).hexdigest()==e["sha256"]
sch=pa.schema([pa.field("line",pa.binary(),False),pa.field("size",pa.int32(),False)])
def read(i,v):return (source/f"{i}-{v}.bin").read_bytes().splitlines(keepends=True)
def chunks(r):return [r[i:i+512] for i in range(0,len(r),512)]
def write(p,groups):
 with pq.ParquetWriter(p,sch,compression="zstd",use_dictionary=False,data_page_version="2.0",write_page_index=True) as w:
  for r in groups:
   if r:w.write_table(pa.table({"line":r,"size":[len(x) for x in r]},schema=sch))
 assert pq.read_table(p).column("line").to_pylist()==[x for g in groups for x in g]
rows=[]
base=chunks(read(1,"8.24.0"))
fixtures=[("actual-major",chunks(read(0,"8.19.0")),chunks(read(0,"8.23.0"))),("actual-near",chunks(read(5,"8.23.0")),chunks(read(5,"8.24.0"))),("stable-edit",base,[*base[:3],[*base[3][:100],b"controlled edit\n",*base[3][101:]],*base[4:],[b"controlled appended row\n"]]),("reorder-duplicate",base,[*base[4:],*base[:4],base[0]])]
for name,a,b in fixtures:
 paths=[d/(name+"-old.parquet"),d/(name+"-new.parquet")]
 write(paths[0],a);write(paths[1],b)
 rows.append(dict(name=name,old_sha256=hashlib.sha256(paths[0].read_bytes()).hexdigest(),new_sha256=hashlib.sha256(paths[1].read_bytes()).hexdigest(),old_bytes=paths[0].stat().st_size,new_bytes=paths[1].stat().st_size,old_groups=len(a),new_groups=len(b),old_rows=sum(map(len,a)),new_rows=sum(map(len,b))))
 print(rows[-1])
(d/"manifest.json").write_text(json.dumps(rows,indent=2)+"\n")
