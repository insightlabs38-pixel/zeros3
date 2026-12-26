import pathlib,json,hashlib
import pyarrow as pa,pyarrow.parquet as pq
root=pathlib.Path(__file__).parent;data=root/"data";prev=pathlib.Path("/tmp/zs-resume/studies/1964/data/expected.json")
files=[]
for x in json.loads(prev.read_text()):
 if x["name"].startswith("sidecar"):continue
 files.append((x["name"],pathlib.Path(x["file"])))
v2=pathlib.Path("/tmp/zs-resume/studies/1963/data/v2-feature/_delta_log/00000000000000000005.checkpoint.parquet.reference")
files.append(("actual-v2-feature-protocol",v2))
control=data/"lists-control.parquet"
schema=pa.schema([pa.field("items",pa.list_(pa.field("element",pa.string(),nullable=True)),nullable=True)])
values=[None,[],[None],["a"],["a",None,"β"],["","deletionVectors","v2Checkpoint"]]
t=pa.Table.from_pylist([{"items":values[i%len(values)]*(1+i%4) if values[i%len(values)] is not None else None} for i in range(1201)],schema=schema)
pq.write_table(t,control,row_group_size=128,data_page_size=128,write_batch_size=16,data_page_version="2.0",compression="snappy")
files.append(("controlled-null-empty",control))
out=[]
for name,p in files:
 f=pq.ParquetFile(p)
 # Expected optional lists, with absent parent treated as null.
 cols=[("items.list.element",["items"],1)] if name=="controlled-null-empty" else [("protocol.readerFeatures.list.element",["protocol","readerFeatures"],2),("protocol.writerFeatures.list.element",["protocol","writerFeatures"],2),("metaData.partitionColumns.list.element",["metaData","partitionColumns"],2)]
 schema={f.schema.column(i).path:f.schema.column(i) for i in range(f.metadata.num_columns)}
 rows=f.read().to_pylist();expect=[]
 for phys,logical,listdef in cols:
  if phys not in schema:continue
  col=schema[phys];values=[]
  if name!="controlled-null-empty":listdef=col.max_definition_level-1
  for row in rows:
   x=row
   for k in logical:
    if x is None:break
    x=x.get(k)
   values.append(x)
  assert len(values)==f.metadata.num_rows
  expect.append(dict(path=phys,list_def=listdef,max_def=col.max_definition_level,max_rep=col.max_repetition_level,values=values))
 if not expect:continue
 b=p.read_bytes();out.append(dict(name=name,file=str(p),bytes=len(b),sha256=hashlib.sha256(b).hexdigest(),rows=len(rows),groups=f.num_row_groups,leaves=expect))
(data/"expected.json").write_text(json.dumps(out,separators=(",",":"))+"\n")
print("repeated leaves",[(r["name"],r["rows"],r["groups"],[(l["path"],l["max_def"],l["max_rep"]) for l in r["leaves"]]) for r in out])
