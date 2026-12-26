import argparse, pathlib, hashlib, json, collections, struct, tempfile, time
import pyarrow as pa, pyarrow.parquet as pq
P=argparse.ArgumentParser();P.add_argument("source",type=pathlib.Path);P.add_argument("out",type=pathlib.Path);A=P.parse_args()
source=json.loads((A.source/"manifest.json").read_text())
def field(n,t,id):return pa.field(n,t,nullable=False,metadata={b"PARQUET:field_id":str(id).encode()})
schema=pa.schema([field("source_path",pa.string(),1),field("line",pa.binary(),2),field("line_size",pa.int32(),3)])
dschema=pa.schema([field("file_path",pa.string(),2147483546),field("pos",pa.int64(),2147483545)])
source_rows={}
for e in source["members"]:
 raw=(A.source/e["file"]).read_bytes();assert len(raw)==e["bytes"] and hashlib.sha256(raw).hexdigest()==e["sha256"]
 lines=raw.splitlines(keepends=True);assert b"".join(lines)==raw
 source_rows[e["file"]]=[(e["member"],l,len(l)) for l in lines]
def table(rows,sch=schema):
 return pa.Table.from_pylist([dict(zip(sch.names,r)) for r in rows],schema=sch)
def write(rows,p,mode):
 with pq.ParquetWriter(p,schema,compression="zstd",use_dictionary=["source_path"],write_statistics=True,data_page_version="2.0") as w:
  start=0
  for n,r in enumerate(rows,1):
   k=n-start
   cut=k>=512 if mode=="fixed" else k>=1024 or k>=128 and int.from_bytes(hashlib.sha256(r[1]).digest()[:2],"little")&511==0
   if cut:w.write_table(table(rows[start:n]));start=n
  if start<len(rows):w.write_table(table(rows[start:]))
def tuples(t):return [tuple(x[n] for n in t.schema.names) for x in t.to_pylist()]
def groups(p):
 b=p.read_bytes();f=pq.ParquetFile(p);out=[];at=0
 assert f.schema_arrow==schema
 for i in range(f.num_row_groups):
  g=f.metadata.row_group(i);h=hashlib.sha256(schema.serialize().to_pybytes()+struct.pack("<Q",g.num_rows));pieces=[]
  for j in range(g.num_columns):
   c=g.column(j);starts=[x for x in (c.data_page_offset,c.dictionary_page_offset) if x is not None and x>=4];st=min(starts);ln=c.total_compressed_size
   assert st+ln<=len(b)-8
   z=b[st:st+ln];tag=(str(c.physical_type)+"\0"+str(c.compression)+"\0"+str(c.encodings)).encode()
   h.update(struct.pack("<QQ",len(tag),ln));h.update(tag);h.update(z);pieces.append((tag,z))
  out.append((h.digest(),at,g.num_rows,pieces,sum(len(z) for _,z in pieces)));at+=g.num_rows
 return f,out
def diff(old,new,oldrows,newrows,mode,root,tag):
 p0=root/"old.parquet";p1=root/"new.parquet";write(oldrows,p0,mode);write(newrows,p1,mode)
 f0,g0=groups(p0);f1,g1=groups(p1)
 assert tuples(f0.read())==oldrows and tuples(f1.read())==newrows
 available=collections.defaultdict(list)
 for j,g in enumerate(g1):available[g[0]].append(j)
 skip0=set();skip1=set();skippedBytes=0;skippedRows=0
 for i,g in enumerate(g0):
  for j in list(available[g[0]]):
   if g[2]==g1[j][2] and g[3]==g1[j][3]:
    # Independent Arrow proof of semantic equivalence of every skipped group.
    assert tuples(f0.read_row_group(i))==tuples(f1.read_row_group(j))
    skip0.add(i);skip1.add(j);available[g[0]].remove(j);skippedBytes+=g[4]+g1[j][4];skippedRows+=g[2];break
 a=[];b=[]
 for i,g in enumerate(g0):
  if i not in skip0:a+= [(g[1]+k,r) for k,r in enumerate(tuples(f0.read_row_group(i)))]
 for j,g in enumerate(g1):
  if j not in skip1:b+=tuples(f1.read_row_group(j))
 wants=collections.Counter(b);dels=[]
 for pos,r in a:
  if wants[r]:wants[r]-=1
  else:dels.append(pos)
 inserts=[]
 for r in b:
  if wants[r]:inserts.append(r);wants[r]-=1
 assert not +wants
 old_uri="s3://table/data/"+hashlib.sha256(p0.read_bytes()).hexdigest()+".parquet"
 dp=root/"position-delete.parquet";ip=root/"insert.parquet"
 pq.write_table(table([(old_uri,i) for i in dels],dschema),dp,compression="zstd",use_dictionary=["file_path"])
 pq.write_table(table(inserts),ip,compression="zstd",use_dictionary=["source_path"])
 actuald=tuples(pq.read_table(dp));actuali=tuples(pq.read_table(ip))
 assert actuald==[(old_uri,i) for i in sorted(set(dels))] and actuali==inserts
 dset={i for _,i in actuald};assert all(0<=i<len(oldrows) for i in dset)
 assert collections.Counter(r for i,r in enumerate(oldrows) if i not in dset)+collections.Counter(actuali)==collections.Counter(newrows)
 total=sum(g[4] for g in g0+g1)
 result=dict(case=tag,mode=mode,old_rows=len(oldrows),new_rows=len(newrows),old_groups=len(g0),new_groups=len(g1),identical_groups=len(skip0),identical_rows=skippedRows,all_compressed_column_bytes=total,decoded_column_bytes=total-skippedBytes,full_new_bytes=p1.stat().st_size,delta_bytes=dp.stat().st_size+ip.stat().st_size,deleted=len(dels),inserted=len(inserts),old_sha=hashlib.sha256(p0.read_bytes()).hexdigest(),new_sha=hashlib.sha256(p1.read_bytes()).hexdigest(),delete_sha=hashlib.sha256(dp.read_bytes()).hexdigest(),insert_sha=hashlib.sha256(ip.read_bytes()).hexdigest())
 return result
out=[]
with tempfile.TemporaryDirectory(prefix="zs-rowdiff1934-") as z:
 root=pathlib.Path(z)
 for i in range(6):
  for old,new in [("8.19.0","8.23.0"),("8.23.0","8.24.0")]:
   a=source_rows[f"{i}-{old}.bin"];b=source_rows[f"{i}-{new}.bin"]
   for mode in ("fixed","content"):
    row=diff(old,new,a,b,mode,root,f"{i}-{old}-{new}");out.append(row);print(json.dumps(row),flush=True)
 # Multiplicity and reordering controls from real source rows, not independent upstream versions.
 a=source_rows["1-8.24.0.bin"]
 for mode in ("fixed","content"):
  for label,b in [("reorder",a[len(a)//2:]+a[:len(a)//2]),("duplicate",a+a[:13]),("sparse",a[:256]+a[257:]+a[:1])]:
   row=diff("control","control",a,b,mode,root,label);out.append(row);print(json.dumps(row),flush=True)
A.out.write_text(json.dumps({"pyarrow":pa.__version__,"source_manifest_sha256":hashlib.sha256((A.source/"manifest.json").read_bytes()).hexdigest(),"rows":out},indent=2)+"\n")
