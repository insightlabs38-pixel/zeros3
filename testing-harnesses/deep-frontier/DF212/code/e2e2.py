from lib import *
import pyarrow.parquet as pq, pyarrow as pa, pyarrow.compute as pc, datetime as dt, io, sys
s=Srv(9322,"e2e2"); s.fs.mkdir("raw"); q=s.duck()
d=pq.read_table("data/green_2024-01.parquet",columns=["VendorID","lpep_pickup_datetime","store_and_fwd_flag","PULocationID","trip_distance","fare_amount"])
d=d.append_column("fare",pc.cast(pc.round(d["fare_amount"],2),pa.decimal128(9,2))).drop_columns(["fare_amount"])
day=pc.cast(d["lpep_pickup_datetime"],pa.date32())
def put(name,t,**k):
    b=io.BytesIO(); pq.write_table(t,b,**k); s.fs.pipe(f"raw/{name}",b.getvalue()); return t
days=[dt.date(2024,1,i) for i in range(1,29)]
parts={x:put(f"g/{x}.parquet",d.filter(pc.equal(day,x))) for x in days}
def same(sql,want,cols=None):
    cols=cols or want.schema.names; c=", ".join(f'"{x}"' for x in cols)
    q.register("want",want); r=q.execute(f"select (select count(*) from {sql}),(select count(*) from want),(select count(*) from (select {c} from {sql} except all select {c} from want))").fetchall()[0]
    assert r[0]==r[1] and r[2]==0,(sql,r)
def both(meta,want,snap=None,ref=None,cols=None):
    t=s.ice(meta); g=(t.scan(snapshot_id=snap) if snap else t.scan() if not ref else t.scan().use_ref(ref)).to_arrow()
    q.register("got",g); same("got",want,cols)
    same(f"iceberg_scan('{meta}'"+(f", snapshot_from_id={snap}" if snap else "")+")",want,cols) if not ref else None
r=s.z("table","create","-partition","day(lpep_pickup_datetime)",*[f"s3://raw/g/{x}.parquet" for x in days[:10]]); T=r["table"]; s1=r["snapshot_id"]
print({k:r[k] for k in r if k!="commitment"}); w1=pa.concat_tables([parts[x] for x in days[:10]]); both(r["metadata"],w1)
f=s.z("table","files",T); assert all(x["partition"]=={"lpep_pickup_datetime_day":x["path"].split("=")[1].split("/")[0]} for x in f["files"]); print(f["files"][3]["path"],f["plan"])
r=s.z("table","add",T,*[f"s3://raw/g/{x}.parquet" for x in days[10:20]]); s2=r["snapshot_id"]; w2=pa.concat_tables([parts[x] for x in days[:20]]); both(r["metadata"],w2); both(r["metadata"],w1,snap=s1)
print("whole month:",s.z("table","add",T,"s3://raw/x.parquet",ok=False)); put("month.parquet",d); print(s.z("table","add",T,"s3://raw/month.parquet",ok=False))
# where: files found must hold every row that matches
for w,sql in (("lpep_pickup_datetime>=2024-01-05T12:00:00","lpep_pickup_datetime>='2024-01-05T12:00:00'"),("lpep_pickup_datetime<2024-01-03","lpep_pickup_datetime<'2024-01-03'"),("trip_distance>100","trip_distance>100")):
    f=s.z("table","files","-where",w,T); q.register("want",w2); n=q.execute(f"select count(*) from want where {sql}").fetchall()[0][0]
    g=pa.concat_tables([pq.read_table(io.BytesIO(s.fs.cat(f"tree-{T}/{x['path']}"))) for x in f["files"]]); q.register("g",g); assert q.execute(f"select count(*) from g where {sql}").fetchall()[0][0]==n; print(w,f["plan"],n)
print(s.z("table","remove","-where","lpep_pickup_datetime<2024-01-03T12:00:00",T,ok=False)[:200])
r=s.z("table","tag",T,"before"); 
r=s.z("table","replace","-where","lpep_pickup_datetime<2024-01-03",T); w3=pa.concat_tables([parts[x] for x in days[2:20]]); both(r["metadata"],w3); both(r["metadata"],w2,ref="before"); print(r["files_removed"],r["manifests_written"],r["manifests_reused"])
# schema: rename, widen, add; old files are read by name mapping
r=s.z("table","evolve",T,"rename:PULocationID:pickup","add:note:string","widen:fare:decimal(12,2)"); print(r["schema_id"],r["status"])
w=w3.rename_columns(["VendorID","lpep_pickup_datetime","store_and_fwd_flag","pickup","trip_distance","fare"]).append_column("note",pa.nulls(w3.num_rows,pa.string())); w=w.set_column(5,"fare",w["fare"].cast(pa.decimal128(12,2)))
both(r["metadata"],w); 
print(s.z("table","evolve",T,"add:PULocationID:long",ok=False))
# another specification, with files of the new form
n=parts[days[20]].rename_columns(["VendorID","lpep_pickup_datetime","store_and_fwd_flag","pickup","trip_distance","fare"]).append_column("note",pa.array(["x"]*parts[days[20]].num_rows)); n=n.set_column(5,"fare",n["fare"].cast(pa.decimal128(12,2))); put("n/1.parquet",n)
r=s.z("table","partition",T,"month(lpep_pickup_datetime)"); r=s.z("table","add",T,"s3://raw/n/"); w4=pa.concat_tables([w,n]); both(r["metadata"],w4); print(r["spec_id"],s.z("table","files","-where","lpep_pickup_datetime>=2024-01-21",T)["plan"]); 
for name,x in s.z("table","show",T)["refs"].items(): print(name,x)
# branch, audit, publish
s.z("table","branch",T,"audit"); s.z("table","replace","-ref","audit","-all",T); r=s.z("table","show",T); both(r["metadata"],w4); r=s.z("table","tag",T,"x",ok=True)
s.z("table","rollback","-ref","audit",T,s2); both(r["metadata"],w4)
F=s.z("table","fork",T); both(F["metadata"],w4); both(F["metadata"],w2,ref="before"); print("fork",{k:F[k] for k in F if k!="commitment"})
c=s.z("table","check","-deep",T); print(c); c=s.z("table","check","-deep",F["table"]); assert not c.get("problems") and not c.get("unused"),c
r=s.z("table","branch","-rm",T,"audit"); r=s.z("table","tag","-rm",T,"before"); r=s.z("table","tag","-rm",T,"x")
r=s.z("table","expire","-keep","1","-keep-generations","1",T); print(r); both(r["metadata"],w4); c=s.z("table","check","-deep",T); assert not c.get("problems") and not c.get("unused"),c
both(F["metadata"],w2,ref="before")
import fastavro
for p in s.fs.find(f"tree-{T}/metadata"):
    if p.endswith(".avro"): list(fastavro.reader(io.BytesIO(s.fs.cat(p))))
# import of a table that pyiceberg made
from pyiceberg.catalog.sql import SqlCatalog
from pyiceberg.transforms import DayTransform
from pyiceberg.expressions import EqualTo
s.fs.mkdir("wh"); [os.path.exists("c2.db") and os.remove("c2.db")]
c=SqlCatalog("c",uri="sqlite:///c2.db",warehouse="s3://wh/w",**s.props); c.create_namespace("n"); t=c.create_table("n.t",schema=parts[days[0]].schema)
with t.update_spec() as u: u.add_field("lpep_pickup_datetime",DayTransform(),"d")
for x in days[:4]: t.append(parts[x])
t.delete(pc.field("VendorID")==1 if False else EqualTo("VendorID",1)); live=pa.concat_tables([parts[x] for x in days[:4]]); live=live.filter(pc.not_equal(live["VendorID"],1)); q.register("live",live); 
I=s.z("table","import",t.metadata_location); print("import",{k:I[k] for k in I if k!="commitment"}); both(I["metadata"],t.scan().to_arrow()); 
for h in t.history(): both(I["metadata"],t.scan(snapshot_id=h.snapshot_id).to_arrow(),snap=h.snapshot_id)
r=s.z("table","add",I["table"],f"s3://raw/g/{days[5]}.parquet"); both(r["metadata"],pa.concat_tables([t.scan().to_arrow(),parts[days[5]].cast(t.scan().to_arrow().schema)])); c=s.z("table","check","-deep",I["table"]); print(c)
