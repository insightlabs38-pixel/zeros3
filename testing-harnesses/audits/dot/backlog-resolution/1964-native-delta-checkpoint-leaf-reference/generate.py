import pathlib,json,hashlib,shutil
import pyarrow as pa,pyarrow.parquet as pq
from deltalake import DeltaTable,write_deltalake
root=pathlib.Path(__file__).parent;data=root/"data";src=pathlib.Path("/tmp/zs-resume/studies/1963/data")
# Exact controlled DV table is already independently read; ask actual delta-rs
# to persist a Parquet checkpoint with its real nonnull DV descriptors.
dst=data/"dv-checkpoint";shutil.copytree(src/"dv-state",dst)
t=DeltaTable(str(dst),version=6);t.create_checkpoint()
# Actual producer creates a larger partitioned file inventory from real rows.
large=data/"large";source=pq.read_table("/tmp/zs-resume/studies/1936/data/actual-major-old.parquet")
source=source.append_column("part",pa.array([f"p{i%1024:04d}" for i in range(len(source))]))
write_deltalake(str(large),source,partition_by=["part"])
DeltaTable(str(large)).create_checkpoint()
largecp=large/"_delta_log/00000000000000000000.checkpoint.parquet"
# Actual Arrow multi-row-group physical rewrite of the same producer actions.
multi=data/"large-multigroup.parquet";pq.write_table(pq.read_table(largecp),multi,row_group_size=32,compression="snappy")
wanted=["add.path","add.size","add.modificationTime","add.stats","remove.path","protocol.minReaderVersion","protocol.minWriterVersion","metaData.id","sidecar.path","sidecar.sizeInBytes"]
for top in ("add","remove"):
 for leaf in ("storageType","pathOrInlineDv","offset","sizeInBytes","cardinality"):wanted.append(top+".deletionVector."+leaf)
paths=[]
for name in ("classic","v2","dv"):
 for p in sorted((src/name/"_delta_log").glob("*.checkpoint.parquet")):paths.append((name+"-"+p.name,p))
for p in sorted((src/"v2-feature/_delta_log/_sidecars").glob("*.parquet")):paths.append(("sidecar-"+p.name,p))
paths.extend([("dv-nonnull",dst/"_delta_log/00000000000000000006.checkpoint.parquet"),("actual-large",largecp),("actual-large-multigroup",multi)])
rows=[]
def val(x,path):
 for k in path.split("."):
  if x is None:return None
  x=x.get(k)
 return x
for name,p in paths:
 f=pq.ParquetFile(p);schema={f.schema.column(i).path for i in range(f.metadata.num_columns)}
 # PyArrow path property is string containing nested dots.
 selected=[x for x in wanted if x in schema]
 # Explicit nulls and per-row ordered positions, not aggregates.
 values=[]
 for obj in f.read().to_pylist():values.append({col:val(obj,col) for col in selected})
 b=p.read_bytes()
 rows.append(dict(name=name,file=str(p),sha256=hashlib.sha256(b).hexdigest(),bytes=len(b),rows=f.metadata.num_rows,groups=f.num_row_groups,columns=selected,values=values))
(data/"expected.json").write_text(json.dumps(rows,separators=(",",":"))+"\n")
print("physical checkpoints",[(x["name"],x["rows"],x["groups"],x["bytes"]) for x in rows])
